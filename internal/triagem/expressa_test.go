package triagem_test

import (
	"errors"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/triagem"
)

func portoesCompletos() triagem.PortoesExpressos {
	return triagem.PortoesExpressos{
		GoTest:    true,
		GoVet:     true,
		Funclen:   true,
		Gofmt:     true,
		ZeroStubs: true,
	}
}

func TestAvaliarViaExpressa_MicroENanoValidos(t *testing.T) {
	raiz := t.TempDir()
	for _, natureza := range []string{"micro", "nano", "MICRO"} {
		dec, err := triagem.AvaliarViaExpressa(triagem.PedidoExpresso{
			Raiz:     raiz,
			Natureza: natureza,
			Alvos:    []string{"internal/triagem/expressa.go", "internal/upstream/upstream.go"},
			Portoes:  portoesCompletos(),
		})
		if err != nil {
			t.Fatalf("natureza %q deveria liberar via expressa: %v", natureza, err)
		}
		if !dec.Permitida || len(dec.AlvosValidados) != 2 || len(dec.PortoesObrigatorios) != 5 {
			t.Fatalf("decisão inesperada: %+v", dec)
		}
	}
}

func TestAvaliarViaExpressa_RecusaNaturezaInvalidaELimiteAlvos(t *testing.T) {
	raiz := t.TempDir()
	casos := []struct {
		nome     string
		natureza string
		alvos    []string
	}{
		{"padrao", "padrao", []string{"a.go"}},
		{"vazia", "", []string{"a.go"}},
		{"sem alvos", "micro", nil},
		{"quatro alvos", "micro", []string{"a.go", "b.go", "c.go", "d.go"}},
		{"escape jaula", "nano", []string{"../fora.go"}},
	}
	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			_, err := triagem.AvaliarViaExpressa(triagem.PedidoExpresso{
				Raiz:     raiz,
				Natureza: tc.natureza,
				Alvos:    tc.alvos,
				Portoes:  portoesCompletos(),
			})
			if !errors.Is(err, triagem.ErrViaExpressaNegada) {
				t.Fatalf("err = %v, quer ErrViaExpressaNegada", err)
			}
		})
	}
}

func TestAvaliarViaExpressa_ExigeTodosOsPortoesObrigatorios(t *testing.T) {
	raiz := t.TempDir()
	casos := []struct {
		nome   string
		ajuste func(*triagem.PortoesExpressos)
	}{
		{"sem go test", func(p *triagem.PortoesExpressos) { p.GoTest = false }},
		{"sem go vet", func(p *triagem.PortoesExpressos) { p.GoVet = false }},
		{"sem funclen", func(p *triagem.PortoesExpressos) { p.Funclen = false }},
		{"sem gofmt", func(p *triagem.PortoesExpressos) { p.Gofmt = false }},
		{"sem zero stubs", func(p *triagem.PortoesExpressos) { p.ZeroStubs = false }},
	}
	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			portoes := portoesCompletos()
			tc.ajuste(&portoes)
			_, err := triagem.AvaliarViaExpressa(triagem.PedidoExpresso{
				Raiz:     raiz,
				Natureza: "micro",
				Alvos:    []string{"a.go"},
				Portoes:  portoes,
			})
			if !errors.Is(err, triagem.ErrViaExpressaNegada) {
				t.Fatalf("err = %v, quer ErrViaExpressaNegada", err)
			}
		})
	}
}
