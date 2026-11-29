package runner

import (
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
)

func dagComVariaveis() *dag.DAG {
	spec := "docs/specs/${DATA}_SPEC_${TEMA}.md"
	return &dag.DAG{Nodes: []dag.Node{{
		ID:         "a",
		Output:     dag.HandoffContract{Artifact: spec, SubArtifact: spec},
		ContextIn:  []string{"docs/intents/${DATA}_INTENT_${TEMA}.md", "fixo.md"},
		ContextOut: []string{spec},
	}}}
}

func TestExpandirArtefatos_ExpandeArtifactEContexto(t *testing.T) {
	d := dagComVariaveis()
	out, err := expandirArtefatos(d, map[string]string{"DATA": "2026-11-28", "TEMA": "AUTONOMIA"})
	if err != nil {
		t.Fatal(err)
	}
	n := out.Nodes[0]
	want := "docs/specs/2026-11-28_SPEC_AUTONOMIA.md"
	if n.Output.Artifact != want || n.Output.SubArtifact != want || n.ContextOut[0] != want {
		t.Errorf("artefato nao expandido: %+v", n)
	}
	if n.ContextIn[0] != "docs/intents/2026-11-28_INTENT_AUTONOMIA.md" || n.ContextIn[1] != "fixo.md" {
		t.Errorf("context_in errado: %v", n.ContextIn)
	}
	if !strings.Contains(d.Nodes[0].Output.Artifact, "${TEMA}") {
		t.Error("o DAG do chamador nao pode mudar")
	}
}

func TestExpandirArtefatos_VariavelSemValorFalha(t *testing.T) {
	_, err := expandirArtefatos(dagComVariaveis(), map[string]string{"DATA": "2026-11-28"})
	if err == nil || !strings.Contains(err.Error(), "TEMA") {
		t.Fatalf("esperava erro citando TEMA, veio %v", err)
	}
}

func TestExpandirArtefatos_SemVariavelDevolveOMesmoDAG(t *testing.T) {
	d := &dag.DAG{Nodes: []dag.Node{{ID: "a", Output: dag.HandoffContract{Artifact: "saida.md"}}}}
	out, err := expandirArtefatos(d, nil)
	if err != nil || out != d {
		t.Fatalf("DAG sem variavel deve voltar intacto: %v", err)
	}
}
