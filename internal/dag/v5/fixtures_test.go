package v5

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// expectativa descreve um fixture e a decisão esperada de cada validador.
type expectativa struct {
	Caso    string `json:"caso"`
	Arquivo string `json:"arquivo"`
	Python  string `json:"python"`
	Go      string `json:"go"`
	Suite   string `json:"suite"`
	Oraculo string `json:"oraculo,omitempty"` // "5.4" usa o oraculo54; vazio ou "5.3" usa o oraculo v5.3
}

func carregarExpectativas(t testing.TB) []expectativa {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "expectativas.json"))
	if err != nil {
		t.Fatalf("lendo expectativas: %v", err)
	}
	var exp []expectativa
	if err := json.Unmarshal(b, &exp); err != nil {
		t.Fatalf("expectativas inválidas: %v", err)
	}
	return exp
}

func lerCaso(t testing.TB, arquivo string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "casos", arquivo))
	if err != nil {
		t.Fatalf("lendo fixture %s: %v", arquivo, err)
	}
	return b
}

func casoPorNome(t testing.TB, nome string) []byte {
	t.Helper()
	for _, e := range carregarExpectativas(t) {
		if e.Caso == nome {
			return lerCaso(t, e.Arquivo)
		}
	}
	t.Fatalf("fixture %q não existe em expectativas.json", nome)
	return nil
}

func contar(exp []expectativa, filtro func(expectativa) bool) int {
	n := 0
	for _, e := range exp {
		if filtro(e) {
			n++
		}
	}
	return n
}

func TestFixtures(t *testing.T) {
	exp := carregarExpectativas(t)
	if len(exp) != 58 {
		t.Fatalf("esperava 58 fixtures, achei %d", len(exp))
	}
	entradas, err := os.ReadDir(filepath.Join("testdata", "casos"))
	if err != nil || len(entradas) != 58 {
		t.Fatalf("esperava 58 arquivos em testdata/casos (erro %v, achei %d)", err, len(entradas))
	}
	for _, e := range exp {
		var v any
		if err := json.Unmarshal(lerCaso(t, e.Arquivo), &v); err != nil {
			t.Errorf("fixture %s não é JSON: %v", e.Arquivo, err)
		}
	}
	base := contar(exp, func(e expectativa) bool { return e.Suite == "base-v5.3" })
	end := contar(exp, func(e expectativa) bool { return e.Suite == "endurecida-go" })
	if base != 38 || end != 13 {
		t.Fatalf("suítes: base=%d endurecida=%d; esperava 38 e 13", base, end)
	}
	passa := contar(exp, func(e expectativa) bool { return e.Go == "PASS" })
	if passa != 9 {
		t.Fatalf("esperava 9 casos com PASS no Go, achei %d", passa)
	}
	lint := contar(exp, func(e expectativa) bool { return e.Suite == "linters-v5.4" })
	if lint != 7 {
		t.Fatalf("suíte linters-v5.4 tem %d casos, esperava 7", lint)
	}
}
