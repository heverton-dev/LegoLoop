package migrar

import (
	"encoding/json"
	"path/filepath"
	"testing"

	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
)

// TestMontarDocumentoV5GravaLinters prova o ciclo 11: a migração grava 5.4.0 e declara linter em todo nó agêntico.
func TestMontarDocumentoV5GravaLinters(t *testing.T) {
	pasta := filepath.Join(raizRepositorio, "processos", "legoloop-addy-osmani")
	doc, _, err := MontarDocumentoV5(lerDagLegado(t, pasta))
	if err != nil {
		t.Fatal(err)
	}
	var d struct {
		Version string    `json:"version"`
		Nodes   []v5.Node `json:"nodes"`
	}
	if err := json.Unmarshal(doc, &d); err != nil {
		t.Fatal(err)
	}
	if d.Version != "5.4.0" {
		t.Errorf("version %q, esperava 5.4.0", d.Version)
	}
	agenticos := 0
	for _, n := range d.Nodes {
		if !v5.NoAgenticoDecl(n) {
			continue
		}
		agenticos++
		if len(n.Linters) != 1 || n.Linters[0] != "taxlinter" {
			t.Errorf("nó %s agêntico com linters %v", n.ID, n.Linters)
		}
	}
	if agenticos == 0 {
		t.Fatal("o Processo de teste não tem nó agêntico; o teste não provaria nada")
	}
}
