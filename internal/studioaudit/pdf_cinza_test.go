package studioaudit

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// amostraPNG cria uma amostra l x a: fundo branco e faixa do topo com logo e nome em cinza escuro.
func amostraPNG(l, a int, mexe func(img *image.NRGBA)) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, l, a))
	for y := 0; y < a; y++ {
		for x := 0; x < l; x++ {
			img.SetNRGBA(x, y, color.NRGBA{255, 255, 255, 255})
		}
	}
	for x := 5; x < 40; x++ {
		img.SetNRGBA(x, 3, color.NRGBA{20, 20, 20, 255})
	}
	if mexe != nil {
		mexe(img)
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

// AC-E06.2: todo pixel cinza (|R-G| e |G-B| <= 2) e a faixa do topo com pixels não brancos.
func TestMedirPDFAprovaAmostraCinzaComCabecalho(t *testing.T) {
	r, err := MedirPDF(bytes.NewReader(amostraPNG(100, 100, func(img *image.NRGBA) {
		img.SetNRGBA(50, 50, color.NRGBA{100, 102, 101, 255}) // dentro da tolerância de 2
	})))
	if err != nil || r.PixelsColoridos != 0 || !r.TopoNaoBranco || r.Largura != 100 || r.Altura != 100 {
		t.Fatalf("amostra cinza: %+v %v", r, err)
	}
}

func TestMedirPDFReprovaUmPixelDeCor(t *testing.T) {
	r, err := MedirPDF(bytes.NewReader(amostraPNG(100, 100, func(img *image.NRGBA) {
		img.SetNRGBA(70, 80, color.NRGBA{200, 0, 0, 255})
	})))
	if err != nil || r.PixelsColoridos != 1 || r.PrimeiroX != 70 || r.PrimeiroY != 80 {
		t.Fatalf("um pixel de cor: %+v %v", r, err)
	}
	limite, err := MedirPDF(bytes.NewReader(amostraPNG(100, 100, func(img *image.NRGBA) {
		img.SetNRGBA(70, 80, color.NRGBA{100, 103, 100, 255}) // |R-G| = 3
	})))
	if err != nil || limite.PixelsColoridos != 1 {
		t.Fatalf("diferença de 3 já é cor: %+v %v", limite, err)
	}
}

func TestMedirPDFExigeCabecalhoNoTopo(t *testing.T) {
	semLogo := amostraPNG(100, 100, func(img *image.NRGBA) {
		for x := 0; x < 100; x++ {
			img.SetNRGBA(x, 3, color.NRGBA{255, 255, 255, 255})
		}
		img.SetNRGBA(10, 50, color.NRGBA{0, 0, 0, 255}) // fora da faixa de 12%
	})
	r, err := MedirPDF(bytes.NewReader(semLogo))
	if err != nil || r.TopoNaoBranco || r.PixelsColoridos != 0 {
		t.Fatalf("topo branco: %+v %v", r, err)
	}
	fora := amostraPNG(100, 100, func(img *image.NRGBA) {
		img.SetNRGBA(10, 13, color.NRGBA{0, 0, 0, 255}) // linha 13 já está fora dos 12%
		for x := 0; x < 100; x++ {
			img.SetNRGBA(x, 3, color.NRGBA{255, 255, 255, 255})
		}
	})
	if r, _ := MedirPDF(bytes.NewReader(fora)); r.TopoNaoBranco {
		t.Fatalf("a faixa vai até 12%% da altura: %+v", r)
	}
}

func TestMedirPDFRecusaImagemInvalidaOuVazia(t *testing.T) {
	if _, err := MedirPDF(strings.NewReader("não é png")); err == nil {
		t.Fatal("entrada que não é PNG deve falhar")
	}
	var b bytes.Buffer
	_ = png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, 0, 0)))
	if _, err := MedirPDF(&b); err == nil {
		t.Fatal("imagem sem pixels deve falhar")
	}
}

func TestChecarPDFMedidoPorProjeto(t *testing.T) {
	dest := t.TempDir()
	amostra := filepath.Join(t.TempDir(), "print.png")
	if err := os.WriteFile(amostra, amostraPNG(100, 100, nil), 0o600); err != nil {
		t.Fatal(err)
	}
	// sem geração de PDF: dispensado com o motivo exato
	escreverDest(t, dest, "web/app.css", "a { color: red }\n")
	if c := checarPDFMedido(dest, ""); c.ID != "pdf-cinza-medido" || c.Status != StatusDispensado || c.Detalhe != "sem geração de PDF" {
		t.Fatalf("sem PDF: %+v", c)
	}
	// com @media print e sem amostra: reprova
	escreverDest(t, dest, "web/app.css", "@media print { a { color: var(--kf-pdf-ink) } }\n")
	if c := checarPDFMedido(dest, ""); c.Status != StatusReprovado || !strings.Contains(c.Detalhe, "amostra") {
		t.Fatalf("sem amostra: %+v", c)
	}
	if c := checarPDFMedido(dest, amostra); c.Status != StatusAprovado {
		t.Fatalf("amostra cinza: %+v", c)
	}
	colorida := filepath.Join(t.TempDir(), "cor.png")
	_ = os.WriteFile(colorida, amostraPNG(100, 100, func(img *image.NRGBA) { img.SetNRGBA(1, 90, color.NRGBA{0, 0, 255, 255}) }), 0o600)
	if c := checarPDFMedido(dest, colorida); c.Status != StatusReprovado || !strings.Contains(c.Detalhe, "(1, 90)") {
		t.Fatalf("amostra com cor cita o pixel: %+v", c)
	}
	semTopo := filepath.Join(t.TempDir(), "sem.png")
	_ = os.WriteFile(semTopo, amostraPNG(100, 100, func(img *image.NRGBA) {
		img.SetNRGBA(10, 3, color.NRGBA{255, 255, 255, 255})
		for x := 5; x < 40; x++ {
			img.SetNRGBA(x, 3, color.NRGBA{255, 255, 255, 255})
		}
	}), 0o600)
	if c := checarPDFMedido(dest, semTopo); c.Status != StatusReprovado || !strings.Contains(c.Detalhe, "topo") {
		t.Fatalf("sem cabeçalho: %+v", c)
	}
	if c := checarPDFMedido(dest, filepath.Join(t.TempDir(), "nao-existe.png")); c.Status != StatusReprovado {
		t.Fatalf("amostra ausente: %+v", c)
	}
	escreverDest(t, dest, "internal/doc/pdf.go", "package doc\n\nconst tipo = \"application/pdf\"\n")
	escreverDest(t, dest, "web/app.css", "a { color: red }\n")
	if c := checarPDFMedido(dest, ""); c.Status != StatusReprovado {
		t.Fatalf("rota de PDF no código exige amostra: %+v", c)
	}
}
