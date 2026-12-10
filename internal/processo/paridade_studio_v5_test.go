package processo_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/dag/v5"
	"github.com/heverton-dev/LegoLoop/internal/processo"
	"github.com/heverton-dev/LegoLoop/internal/studiodoc"
)

// dagV5Misto gera o DAG v5 do caso misto: agentic, deterministic, barrier, humano e subprocesso.
func dagV5Misto(t *testing.T) []byte {
	t.Helper()
	b, err := processo.GerarDAGV5(mistoV5())
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// tipoEsperadoStudio é o mapa da D48: execution_type do v5 para o tipo de nó do Studio.
var tipoEsperadoStudio = map[string]dag.NodeType{
	processo.ExecAgentico: dag.TypeSkill, processo.ExecDeterministico: dag.TypeScript, processo.ExecBarreira: dag.TypeScript,
	processo.ExecHumano: dag.TypeStopGate, processo.ExecSubprocesso: dag.TypeSubprocesso,
}

// TestDerivarStudioV5 prova que o Studio lê o DAG v5: um nó por nó, tipo da D48, id igual ao legacy_id.
func TestDerivarStudioV5(t *testing.T) {
	bruto := dagV5Misto(t)
	doc, err := v5.Decodificar(bruto)
	if err != nil {
		t.Fatal(err)
	}
	b, err := processo.DerivarStudio(bruto, time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("DerivarStudio: %v", err)
	}
	var s studiodoc.Processo
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	if len(s.Nodes) != len(doc.Nodes) {
		t.Fatalf("o Studio tem %d nós e o DAG v5 tem %d", len(s.Nodes), len(doc.Nodes))
	}
	for i, n := range doc.Nodes {
		if s.Nodes[i].ID != n.LegacyID {
			t.Errorf("nó %d: id %q, esperado o legacy_id %q", i, s.Nodes[i].ID, n.LegacyID)
		}
		if s.Nodes[i].Type != tipoEsperadoStudio[n.ExecutionType] {
			t.Errorf("nó %s: tipo %q para %s", n.ID, s.Nodes[i].Type, n.ExecutionType)
		}
	}
}

// TestDerivarStudioV5DependenciasEmIdDoStudio prova que depends_on usa os ids do Studio, não os ids do v5.
func TestDerivarStudioV5DependenciasEmIdDoStudio(t *testing.T) {
	b, err := processo.DerivarStudio(dagV5Misto(t), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	var s studiodoc.Processo
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, n := range s.Nodes {
		ids[n.ID] = true
	}
	for _, n := range s.Nodes {
		for _, d := range n.DependsOn {
			if !ids[d] {
				t.Errorf("nó %s depende de %q, que não existe no Studio", n.ID, d)
			}
		}
	}
}
