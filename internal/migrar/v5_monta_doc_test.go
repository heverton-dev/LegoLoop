package migrar

import (
	"errors"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/dag/v5"
	"github.com/heverton-dev/LegoLoop/internal/processo"
)

func TestMontaV5DocumentoPassaEmDecodificar(t *testing.T) {
	b, pares, err := MontarDocumentoV5(dagMista())
	if err != nil {
		t.Fatal(err)
	}
	doc, err := v5.Decodificar(b)
	if err != nil {
		t.Fatalf("o v5 proposto reprova: %v", err)
	}
	if len(doc.Nodes) != 5 || len(pares) != 5 {
		t.Fatalf("nos %d, pares %d", len(doc.Nodes), len(pares))
	}
	for i, n := range doc.Nodes {
		if n.LegacyID != pares[i].LegacyID || n.ID != pares[i].ID {
			t.Errorf("no %d: %s/%s, tabela %s/%s", i, n.LegacyID, n.ID, pares[i].LegacyID, pares[i].ID)
		}
	}
}

func TestMontaV5DocumentoTipos(t *testing.T) {
	b, _, err := MontarDocumentoV5(dagMista())
	if err != nil {
		t.Fatal(err)
	}
	doc, err := v5.Decodificar(b)
	if err != nil {
		t.Fatal(err)
	}
	por := map[string]string{}
	for _, n := range doc.Nodes {
		por[n.LegacyID] = n.ExecutionType
	}
	if por["a"] != processo.ExecDeterministico || por["d"] != processo.ExecHumano || por["e"] != processo.ExecSubprocesso {
		t.Errorf("tipos: %v", por)
	}
}

func TestMontaV5DocumentoPequeno(t *testing.T) {
	d := dag.DAG{Name: "legoloop-p", Nodes: []dag.Node{noTipado("a", dag.TypeScript), noTipado("b", dag.TypeSkill, "a")}}
	if _, _, err := MontarDocumentoV5(d); !errors.Is(err, processo.ErrV5Pequeno) {
		t.Errorf("2 nos deveriam dar ErrV5Pequeno, deu %v", err)
	}
}

func TestMontaV5DocumentoDeterministico(t *testing.T) {
	a, _, err := MontarDocumentoV5(dagMista())
	if err != nil {
		t.Fatal(err)
	}
	b, _, err := MontarDocumentoV5(dagMista())
	if err != nil || string(a) != string(b) {
		t.Error("duas montagens deram bytes diferentes")
	}
}
