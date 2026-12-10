package fechar_test

import (
	"strings"
	"testing"

	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
	"github.com/heverton-dev/LegoLoop/internal/fechar"
)

// nosDoV5 converte os nós do DAG v5 de teste no formato que a paridade lê.
func nosDoV5(t *testing.T) []fechar.NoDAG {
	t.Helper()
	pr := semearProcessoV5(t, t.TempDir())
	doc, err := v5.Decodificar(pr.DAGV5)
	if err != nil {
		t.Fatal(err)
	}
	nos := make([]fechar.NoDAG, len(doc.Nodes))
	for i, n := range doc.Nodes {
		nos[i] = fechar.NoDAG{ID: n.ID, LegacyID: n.LegacyID}
	}
	return nos
}

func TestParidadeSkillDAGV5(t *testing.T) {
	nos := nosDoV5(t)
	var legados, novos []string
	for _, n := range nos {
		if n.LegacyID == "" || n.ID == n.LegacyID {
			t.Fatalf("o DAG v5 de teste deve ter id novo e legacy_id distintos: %+v", n)
		}
		legados, novos = append(legados, n.LegacyID), append(novos, n.ID)
	}
	t.Run("skill cita so legacy_id", func(t *testing.T) {
		if f := fechar.NosNaoCitados(strings.Join(legados, " "), nos); len(f) != 0 {
			t.Errorf("legacy_id basta para citar o nó: faltam %v", f)
		}
	})
	t.Run("skill cita so id", func(t *testing.T) {
		if f := fechar.NosNaoCitados(strings.Join(novos, " "), nos); len(f) != 0 {
			t.Errorf("id basta para citar o nó: faltam %v", f)
		}
	})
	t.Run("skill sem nenhum dos dois", func(t *testing.T) {
		if f := fechar.NosNaoCitados("texto sem nós", nos); len(f) != len(nos) {
			t.Errorf("todo nó deve faltar: %v", f)
		}
	})
}
