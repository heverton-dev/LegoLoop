package oraculo

import (
	"os"
	"regexp"
	"testing"
)

const caminhoSpecInicial = "../../../../docs/specs/2026-12-10_SPEC_adequacao-dag-v5.md"

// TestDecisoesRegistradas conta as linhas das tabelas D, AJ, L e I na SPEC inicial.
func TestDecisoesRegistradas(t *testing.T) {
	b, err := os.ReadFile(caminhoSpecInicial)
	if err != nil {
		t.Fatalf("SPEC ausente: %v", err)
	}
	casos := []struct {
		nome string
		er   string
		qtd  int
	}{
		{"D", `(?m)^\| D[1-7] \|`, 7},
		{"AJ", `(?m)^\| AJ[1-3] \|`, 3},
		{"L", `(?m)^\| L[0-9]+ \|`, 11},
		{"I", `(?m)^\| I[0-9]+ \|`, 14},
	}
	for _, c := range casos {
		if got := len(regexp.MustCompile(c.er).FindAll(b, -1)); got != c.qtd {
			t.Errorf("tabela %s: esperado %d linhas, veio %d", c.nome, c.qtd, got)
		}
	}
}
