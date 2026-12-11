package migrar

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/dag/v5"
)

type nosFidelidade struct {
	Metadata map[string]any `json:"metadata"`
	Nodes    []struct {
		LegacyID       string         `json:"legacy_id"`
		Command        []string       `json:"command"`
		RuntimeBinding map[string]any `json:"runtime_binding"`
	} `json:"nodes"`
}

func docEnriquecidoDoPiloto(t *testing.T) (dag.DAG, []byte) {
	t.Helper()
	slug, err := SelecionarPiloto(raizRepositorio)
	if err != nil {
		t.Fatal(err)
	}
	d := lerDagLegado(t, filepath.Join(raizRepositorio, "processos", slug))
	doc, _, err := MontarDocumentoV5(d)
	if err != nil {
		t.Fatal(err)
	}
	return d, doc
}

// TestFidelidadeV5 prova o AC-E02.1: o v5 guarda o que o legado tem e os três validadores seguem em PASS.
func TestFidelidadeV5(t *testing.T) {
	d, doc := docEnriquecidoDoPiloto(t)
	var lido nosFidelidade
	if err := json.Unmarshal(doc, &lido); err != nil {
		t.Fatal(err)
	}
	comandos := map[string][]string{}
	for _, n := range lido.Nodes {
		comandos[n.LegacyID] = n.Command
		if _, ok := n.RuntimeBinding["legacy_node"].(map[string]any); !ok {
			t.Errorf("nó %s sem runtime_binding.legacy_node", n.LegacyID)
		}
	}
	for _, n := range d.Nodes {
		if !slices.Equal(comandos[n.ID], n.Command) {
			t.Errorf("nó %s: command %v, esperado %v", n.ID, comandos[n.ID], n.Command)
		}
	}
	legado, ok := lido.Metadata["legacy"].(map[string]any)
	if !ok {
		t.Fatal("metadata.legacy ausente")
	}
	if ordem, _ := legado["node_order"].([]any); len(ordem) != len(d.Nodes) {
		t.Errorf("node_order com %d itens, esperado %d", len(ordem), len(d.Nodes))
	}
	if _, tem := legado["trigger"]; tem != (d.Trigger != nil) {
		t.Errorf("trigger no v5: %v, no legado: %v", tem, d.Trigger != nil)
	}
	provarValidadores(t, d, doc)
}

func provarValidadores(t *testing.T, d dag.DAG, doc []byte) {
	t.Helper()
	if _, err := v5.Decodificar(doc); err != nil {
		t.Errorf("validador Go reprovou: %v", err)
	}
	if cob, err := ConferirCobertura(d, doc); err != nil || !cob.Completa() {
		t.Errorf("cobertura incompleta: %+v (%v)", cob, err)
	}
	script := filepath.Join(raizRepositorio, "internal", "dag", "v5", "oraculo54", "validate_dag_ir_v5.4.py")
	if r, err := ValidarComPython(script, doc); err != nil || r.Status != "PASS" {
		t.Errorf("oráculo Python: %+v (%v)", r, err)
	}
}
