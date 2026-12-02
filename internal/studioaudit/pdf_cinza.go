package studioaudit

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	_ "image/png" // registra o decodificador de PNG
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// ResultadoPDF é a medição por pixels de uma amostra renderizada em mídia print.
type ResultadoPDF struct {
	Largura, Altura      int
	PixelsColoridos      int  // pixels com |R-G| ou |G-B| maior que 2
	PrimeiroX, PrimeiroY int  // posição do primeiro pixel colorido
	TopoNaoBranco        bool // a faixa dos primeiros 12% da altura tem pixel não branco
}

// MedirPDF decodifica a amostra (PNG) e mede: todo pixel precisa ser cinza (|R-G| <= 2 e |G-B| <= 2) e a
// faixa do topo (12% da altura) precisa ter pixel não branco (canal abaixo de 250): o logo e o nome do app.
func MedirPDF(r io.Reader) (ResultadoPDF, error) {
	img, _, err := image.Decode(r)
	if err != nil {
		return ResultadoPDF{}, fmt.Errorf("studioaudit: amostra de PDF ilegível: %w", err)
	}
	b := img.Bounds()
	if b.Dx() == 0 || b.Dy() == 0 {
		return ResultadoPDF{}, fmt.Errorf("studioaudit: amostra de PDF sem pixels")
	}
	res := ResultadoPDF{Largura: b.Dx(), Altura: b.Dy()}
	topo := (b.Dy()*12 + 99) / 100
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			p := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			if p.A == 0 {
				continue // transparente conta como papel branco
			}
			if absInt(int(p.R)-int(p.G)) > 2 || absInt(int(p.G)-int(p.B)) > 2 {
				if res.PixelsColoridos == 0 {
					res.PrimeiroX, res.PrimeiroY = x-b.Min.X, y-b.Min.Y
				}
				res.PixelsColoridos++
			}
			if y-b.Min.Y < topo && (p.R < 250 || p.G < 250 || p.B < 250) {
				res.TopoNaoBranco = true
			}
		}
	}
	return res, nil
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// checarPDFMedido mede a amostra de impressão (AC-PDF-001, Lei 14). App sem geração de PDF dispensa o check.
func checarPDFMedido(dest, amostra string) Check {
	const id = "pdf-cinza-medido"
	if !temGeracaoPDF(dest) {
		return Check{ID: id, Status: StatusDispensado, Detalhe: "sem geração de PDF"}
	}
	if amostra == "" {
		return Check{ID: id, Status: StatusReprovado, Detalhe: "o app gera PDF; informe a amostra renderizada em mídia print"}
	}
	raw, err := os.ReadFile(amostra)
	if err != nil {
		return Check{ID: id, Status: StatusReprovado, Detalhe: "amostra ilegível: " + err.Error()}
	}
	res, err := MedirPDF(bytes.NewReader(raw))
	switch {
	case err != nil:
		return Check{ID: id, Status: StatusReprovado, Detalhe: err.Error()}
	case res.PixelsColoridos > 0:
		return Check{ID: id, Status: StatusReprovado, Detalhe: fmt.Sprintf("%d pixels com cor; o primeiro em (%d, %d)", res.PixelsColoridos, res.PrimeiroX, res.PrimeiroY)}
	case !res.TopoNaoBranco:
		return Check{ID: id, Status: StatusReprovado, Detalhe: "topo da amostra (12% da altura) sem logo nem nome do app"}
	}
	return Check{ID: id, Status: StatusAprovado, Detalhe: fmt.Sprintf("amostra %dx%d em cinza, com cabeçalho", res.Largura, res.Altura)}
}

// temGeracaoPDF acha CSS de impressão ou código que devolve PDF no projeto.
func temGeracaoPDF(dest string) bool {
	reImpressao := regexp.MustCompile(`(?i)@media[^{]*\bprint\b`)
	pdf := regexp.MustCompile(`application/pdf|%PDF`)
	achou := false
	err := filepath.WalkDir(dest, func(p string, d fs.DirEntry, err error) error {
		if err != nil || achou {
			return nil
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", "vendor":
				return fs.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(p, "_test.go") {
			return nil
		}
		raw, errLer := os.ReadFile(p)
		if errLer != nil {
			return nil
		}
		switch filepath.Ext(p) {
		case ".css", ".html", ".htm":
			achou = reImpressao.Match(raw)
		case ".go":
			achou = pdf.Match(raw)
		}
		return nil
	})
	return err == nil && achou
}
