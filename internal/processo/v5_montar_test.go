package processo_test

import (
	"bytes"
	"errors"
	"slices"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/processo"
)

// TestMontarIgualGerar: o montador sobre EntradaDe dá os mesmos bytes de GerarDAGV5 em todo o corpus.
func TestMontarIgualGerar(t *testing.T) {
	for nome, p := range casosGerarV5(t) {
		quer, err := processo.GerarDAGV5(p)
		if err != nil {
			t.Fatalf("%s: %v", nome, err)
		}
		e, err := processo.EntradaDe(p)
		if err != nil {
			t.Fatalf("%s: %v", nome, err)
		}
		got, err := processo.MontarDAGV5(e)
		if err != nil || !bytes.Equal(got, quer) {
			t.Errorf("%s: o montador divergiu de GerarDAGV5 (%v)", nome, err)
		}
	}
}

func entradaBase(t *testing.T) processo.EntradaV5 {
	t.Helper()
	e, err := processo.EntradaDe(cadeiaV5(4))
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// TestMontarRecusa: entrada ruim falha com erro tipado e sem nenhum byte.
func TestMontarRecusa(t *testing.T) {
	casos := []struct {
		nome   string
		muda   func(e *processo.EntradaV5)
		espera error
	}{
		{"dois nós", func(e *processo.EntradaV5) { e.Nos = e.Nos[:2] }, processo.ErrV5Pequeno},
		{"onda errada", func(e *processo.EntradaV5) { e.Nos[1].Onda = 7 }, processo.ErrV5Invalido},
		{"id errado", func(e *processo.EntradaV5) { e.Nos[1].ID = "n99_x" }, processo.ErrV5Invalido},
		{"contrato repetido", func(e *processo.EntradaV5) { e.Nos[2].ContratoOut = e.Nos[1].ContratoOut }, processo.ErrV5Invalido},
		{"dependência desconhecida", func(e *processo.EntradaV5) { e.Nos[1].Depende = []string{"nao-existe"} }, processo.ErrInvalido},
		{"dependência fora de ordem", func(e *processo.EntradaV5) { e.Nos[0].Depende = []string{e.Nos[3].LegacyID} }, processo.ErrInvalido},
		{"nó repetido", func(e *processo.EntradaV5) { e.Nos[2].LegacyID = e.Nos[1].LegacyID }, processo.ErrInvalido},
	}
	for _, c := range casos {
		e := entradaBase(t)
		e.Nos = slices.Clone(e.Nos)
		for i := range e.Nos {
			e.Nos[i].Depende = slices.Clone(e.Nos[i].Depende)
		}
		c.muda(&e)
		b, err := processo.MontarDAGV5(e)
		if !errors.Is(err, c.espera) || b != nil {
			t.Errorf("%s: erro %v, %d bytes", c.nome, err, len(b))
		}
	}
}
