package migrar

import (
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
)

// O schema_version 2 trata nil como campo ausente; o omitempty derrubaria [] e {} ao gravar.
func TestParaMapaPreservaVaziosNaoNulos(t *testing.T) {
	n := dag.Node{
		ID:         "n01",
		ContextIn:  []string{},
		ContextOut: []string{},
		Limits:     map[string]any{},
		Tooling:    map[string]any{},
	}
	m, err := paraMapa(n)
	if err != nil {
		t.Fatal(err)
	}
	for _, chave := range []string{"context_in", "context_out", "limits", "tooling"} {
		if _, ok := m[chave]; !ok {
			t.Errorf("%s vazio e não nulo sumiu do mapa", chave)
		}
	}
	if _, ok := m["verification"]; ok {
		t.Error("verification nulo não pode aparecer")
	}
}

func TestParaMapaPreservaVaziosDoTopo(t *testing.T) {
	d := dag.DAG{Name: "x", ExecutionStrategy: map[string]any{}, UpstreamSignatures: map[string]any{}}
	m, err := paraMapa(d)
	if err != nil {
		t.Fatal(err)
	}
	for _, chave := range []string{"execution_strategy", "upstream_signatures"} {
		if _, ok := m[chave]; !ok {
			t.Errorf("%s vazio e não nulo sumiu do mapa", chave)
		}
	}
}
