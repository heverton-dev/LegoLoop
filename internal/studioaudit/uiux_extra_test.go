package studioaudit

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRodarUIUXBordasDoVisualEDosTokens(t *testing.T) {
	casos := []struct {
		nome, id string
		muda     func(t *testing.T, c ConfigUIUX)
	}{
		{"visual.json inválido", "visual-1280-390", func(t *testing.T, c ConfigUIUX) { escreverDest(t, c.Dest, "visual.json", "{nao json") }},
		{"data inválida", "visual-1280-390", func(t *testing.T, c ConfigUIUX) {
			escreverDest(t, c.Dest, "visual.json", strings.Replace(visualBom, "2026-12-02T10:00:00Z", "ontem", 1))
		}},
		{"tokens sem o tema escuro", "contraste-aaa", func(t *testing.T, c ConfigUIUX) {
			escreverDest(t, c.Dest, "web/tokens/tokens.css", ":root { --kf-surface-canvas: #FFFFFF; }\n")
		}},
		{"tokens sem :root", "contraste-aaa", func(t *testing.T, c ConfigUIUX) {
			escreverDest(t, c.Dest, "web/tokens/tokens.css", "a { color: red }\n")
		}},
	}
	for _, c := range casos {
		cfg := projetoUIUX(t)
		c.muda(t, cfg)
		r, _ := RodarUIUX(context.Background(), cfg)
		if statusDe(r, c.id) != StatusReprovado {
			t.Fatalf("%s: o check %s deve reprovar: %+v", c.nome, c.id, r.Checks)
		}
	}
}

func TestContrasteIgnoraParesOpcionaisAusentes(t *testing.T) {
	cfg := projetoUIUX(t)
	semMarca := ":root{--kf-surface-canvas:#FFFFFF;--kf-surface-card:#FFFFFF;--kf-text-primary:#000000;--kf-text-secondary:#333333;}\n"
	escreverDest(t, cfg.Dest, "web/tokens/tokens.css", semMarca)
	if c := checarContraste(cfg.Dest); c.Status != StatusAprovado || strings.Contains(c.Detalhe, "brand") {
		t.Fatalf("sem tokens de marca os 4 pares obrigatórios bastam: %+v", c)
	}
}

func TestMedirPDFTrataTransparenteComoPapelBranco(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 50, 50))
	img.SetNRGBA(2, 2, color.NRGBA{0, 0, 0, 255})
	img.SetNRGBA(10, 10, color.NRGBA{255, 0, 0, 0}) // vermelho totalmente transparente
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	r, err := MedirPDF(&b)
	if err != nil || r.PixelsColoridos != 0 || !r.TopoNaoBranco {
		t.Fatalf("transparente conta como branco: %+v %v", r, err)
	}
}

func TestChecarPDFMedidoComAmostraQueEPasta(t *testing.T) {
	dest := t.TempDir()
	escreverDest(t, dest, "web/app.css", "@media print { a { color: var(--kf-pdf-ink) } }\n")
	if c := checarPDFMedido(dest, t.TempDir()); c.Status != StatusReprovado {
		t.Fatalf("pasta no lugar da amostra: %+v", c)
	}
	invalida := filepath.Join(t.TempDir(), "x.png")
	_ = os.WriteFile(invalida, []byte("não é png"), 0o600)
	if c := checarPDFMedido(dest, invalida); c.Status != StatusReprovado {
		t.Fatalf("amostra que não é PNG: %+v", c)
	}
}

func TestTemGeracaoPDFIgnoraTestesEPastasDeDependencia(t *testing.T) {
	dest := t.TempDir()
	escreverDest(t, dest, "internal/doc/pdf_test.go", "package doc\n\nconst x = \"application/pdf\"\n")
	escreverDest(t, dest, "node_modules/x/print.css", "@media print { }\n")
	escreverDest(t, dest, "web/index.html", "<p>ok</p>\n")
	if temGeracaoPDF(dest) {
		t.Fatal("teste e node_modules não contam como geração de PDF")
	}
	escreverDest(t, dest, "web/index.html", "<style>@media print { body { color: #000 } }</style>\n")
	if !temGeracaoPDF(dest) {
		t.Fatal("@media print no HTML conta")
	}
}
