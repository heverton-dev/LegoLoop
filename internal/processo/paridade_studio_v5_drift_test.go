package processo_test

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/processo"
	"github.com/heverton-dev/LegoLoop/internal/studiodoc"
)

// studioDerivadoV5 deriva o Studio do caso misto e devolve o DAG v5 e o documento decodificado.
func studioDerivadoV5(t *testing.T) ([]byte, studiodoc.Processo) {
	t.Helper()
	bruto := dagV5Misto(t)
	b, err := processo.DerivarStudio(bruto, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	var s studiodoc.Processo
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	return bruto, s
}

// TestParidadeStudioV5 prova o gate de deriva no v5: o derivado passa; tipo trocado e nó removido dão ErrDriftStudio.
func TestParidadeStudioV5(t *testing.T) {
	bruto, s := studioDerivadoV5(t)
	bom, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	if err := processo.ParidadeStudio(bruto, bom); err != nil {
		t.Errorf("o derivado não passa na paridade: %v", err)
	}
	trocado := s
	trocado.Nodes = append([]dag.Node(nil), s.Nodes...)
	trocado.Nodes[0].Type = dag.TypeScript
	semNo := s
	semNo.Nodes = s.Nodes[1:]
	for nome, doc := range map[string]studiodoc.Processo{"tipo trocado": trocado, "nó removido": semNo} {
		adulterado, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		if err := processo.ParidadeStudio(bruto, adulterado); !errors.Is(err, processo.ErrDriftStudio) {
			t.Errorf("%s: erro = %v, quero ErrDriftStudio", nome, err)
		}
	}
}
