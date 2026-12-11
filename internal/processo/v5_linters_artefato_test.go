package processo_test

import (
	"encoding/json"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag/v5"
	"github.com/heverton-dev/LegoLoop/internal/processo"
)

const gatePDFTeste = "file_exists('docs/dossies/x.pdf') && has_pattern('docs/dossies/x.pdf', '^%PDF-')"

// TestLinterPorArtefatoDoDossie prova o ciclo 12: o nó que entrega um PDF recebe verificar_dossie e os outros mantêm taxlinter.
func TestLinterPorArtefatoDoDossie(t *testing.T) {
	p := cadeiaV5(3)
	ultimo := len(p.Etapas) - 1
	p.Etapas[ultimo].Gate = gatePDFTeste
	p.Etapas[ultimo].Produz.Caminho = "docs/dossies/x.pdf"
	p.Etapas[ultimo].Produz.Tipo = "dados"
	b, err := processo.GerarDAGV5(p)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Nodes []struct {
			ID      string   `json:"id"`
			Tipo    string   `json:"execution_type"`
			Linters []string `json:"deterministic_linters"`
		} `json:"nodes"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Nodes[ultimo].Tipo != processo.ExecAgentico {
		t.Fatalf("o último nó devia ser agêntico, é %s; o teste não provaria nada", doc.Nodes[ultimo].Tipo)
	}
	for i, n := range doc.Nodes {
		if n.Tipo != processo.ExecAgentico {
			continue
		}
		esperado := "taxlinter"
		if i == ultimo {
			esperado = "verificar_dossie"
		}
		if len(n.Linters) != 1 || n.Linters[0] != esperado {
			t.Errorf("nó %s: linters %v, esperava [%s]", n.ID, n.Linters, esperado)
		}
	}
}

// TestEscolhaDeLinterNoCadastro prova que todo id escolhido por LintersDoNoV5 existe em v5.Linters.
func TestEscolhaDeLinterNoCadastro(t *testing.T) {
	for _, gate := range []string{gatePDFTeste, "file_exists('docs/x.md')", ""} {
		for _, id := range processo.LintersDoNoV5(gate) {
			if _, ok := v5.LinterPorID(id); !ok {
				t.Errorf("linter %q (gate %q) fora do cadastro", id, gate)
			}
		}
	}
	if l := processo.LintersDoNoV5("file_exists('docs/x.md')"); len(l) != 1 || l[0] != "taxlinter" {
		t.Errorf("padrão %v, esperava [taxlinter]", l)
	}
}
