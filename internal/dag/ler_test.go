package dag_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/migrar"
)

const legadoParaLer = `{"id":"b-misto","name":"b-misto","version":"1.0.0","nodes":[
 {"id":"a","type":"script","command":["echo","oi"],"routing":{"mode":"auto","combo":"c1"},"output":{"artifact":"a.txt","gate":"exit_code == 0"}},
 {"id":"b","type":"skill","ref":"minha-skill","depends_on":["a"],"routing":{"mode":"auto","combo":"c1"},"output":{"artifact":"b.txt","gate":"exit_code == 0"}},
 {"id":"c","type":"stop_gate","depends_on":["b"],"routing":{"mode":"auto","combo":"c1"},"output":{"artifact":"c.txt","gate":"exit_code == 0"}}]}`

func v5ParaLer(t *testing.T) (*dag.DAG, []byte) {
	t.Helper()
	d, err := dag.Parse([]byte(legadoParaLer))
	if err != nil {
		t.Fatal(err)
	}
	doc, _, err := migrar.MontarDocumentoV5(*d)
	if err != nil {
		t.Fatal(err)
	}
	return d, doc
}

func canonico(t *testing.T, d *dag.DAG) string {
	t.Helper()
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestLerLegadoIgualParse(t *testing.T) {
	esperado, err := dag.Parse([]byte(legadoParaLer))
	if err != nil {
		t.Fatal(err)
	}
	obtido, err := dag.Ler([]byte(legadoParaLer))
	if err != nil {
		t.Fatal(err)
	}
	if canonico(t, obtido) != canonico(t, esperado) {
		t.Error("Ler(legado) difere de Parse(legado)")
	}
}

func TestLerV5ReconstroiOLegado(t *testing.T) {
	legado, doc := v5ParaLer(t)
	obtido, err := dag.Ler(doc)
	if err != nil {
		t.Fatal(err)
	}
	if canonico(t, obtido) != canonico(t, legado) {
		t.Errorf("Ler(v5) difere do legado:\n%s\n%s", canonico(t, obtido), canonico(t, legado))
	}
}

func TestLerV5PreservaAOrdemDosNos(t *testing.T) {
	_, doc := v5ParaLer(t)
	d, err := dag.Ler(doc)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Nodes) != 3 || d.Nodes[0].ID != "a" || d.Nodes[2].ID != "c" {
		t.Errorf("ordem dos nós: %+v", d.Nodes)
	}
}

func TestLerV5SemDadoLegado(t *testing.T) {
	_, doc := v5ParaLer(t)
	var m map[string]any
	if err := json.Unmarshal(doc, &m); err != nil {
		t.Fatal(err)
	}
	delete(m["metadata"].(map[string]any), migrar.ChaveProcessoLegado)
	sem, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := dag.Ler(sem); !errors.Is(err, dag.ErrV5SemDado) {
		t.Fatalf("esperava ErrV5SemDado, veio %v", err)
	}
}

func TestLerV5SemNoLegado(t *testing.T) {
	_, doc := v5ParaLer(t)
	var m map[string]any
	if err := json.Unmarshal(doc, &m); err != nil {
		t.Fatal(err)
	}
	no := m["nodes"].([]any)[0].(map[string]any)
	delete(no["runtime_binding"].(map[string]any), migrar.ChaveNoLegado)
	sem, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := dag.Ler(sem); !errors.Is(err, dag.ErrV5SemDado) {
		t.Fatalf("esperava ErrV5SemDado, veio %v", err)
	}
}

func TestLerV5Invalido(t *testing.T) {
	if _, err := dag.Ler([]byte(`{"version":"5.3.0","nodes":[]}`)); err == nil {
		t.Fatal("v5 inválido deveria dar erro")
	}
}

func TestParseContinuaRecusandoOV5(t *testing.T) {
	_, doc := v5ParaLer(t)
	if _, err := dag.Parse(doc); !errors.Is(err, dag.ErrMajor5) {
		t.Fatalf("Parse deve seguir recusando o v5: %v", err)
	}
}

// JSONLegadoDeV5 devolve o JSON legado antes do Parse, sem perder campos vazios porque não nulos.
func TestJSONLegadoDeV5LeIgualAoLegado(t *testing.T) {
	legado, doc := v5ParaLer(t)
	decodificado, err := dag.ParseV5(doc)
	if err != nil {
		t.Fatal(err)
	}
	bruto, err := dag.JSONLegadoDeV5(decodificado)
	if err != nil {
		t.Fatal(err)
	}
	lido, err := dag.Parse(bruto)
	if err != nil {
		t.Fatal(err)
	}
	if canonico(t, lido) != canonico(t, legado) {
		t.Error("Parse(JSONLegadoDeV5) difere do legado")
	}
}

func TestJSONLegadoDeV5ComDocumentoNulo(t *testing.T) {
	if _, err := dag.JSONLegadoDeV5(nil); !errors.Is(err, dag.ErrV5SemDado) {
		t.Fatalf("esperava ErrV5SemDado, veio %v", err)
	}
}

func TestDeV5ComDocumentoNulo(t *testing.T) {
	if _, err := dag.DeV5(nil); err == nil {
		t.Fatal("documento nulo deveria dar erro")
	}
}
