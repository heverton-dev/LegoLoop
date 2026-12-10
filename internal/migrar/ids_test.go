package migrar

import (
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
)

func noLegado(id string, deps ...string) dag.Node {
	return dag.Node{ID: id, Type: dag.TypeScript, DependsOn: deps}
}

func mapaIDs(pares []ParID) map[string]string {
	m := map[string]string{}
	for _, p := range pares {
		m[p.LegacyID] = p.ID
	}
	return m
}

func TestIDsV5Validos(t *testing.T) {
	d := dag.DAG{Nodes: []dag.Node{noLegado("TICK-1.2", "TICK-1.1"), noLegado("TICK-1.1"), noLegado("SG-E1", "TICK-1.2")}}
	pares, err := TabelaIDs(d)
	if err != nil {
		t.Fatal(err)
	}
	vistos := map[string]bool{}
	for _, p := range pares {
		if !idCompativel(p.ID) {
			t.Errorf("id %q fora do padrao", p.ID)
		}
		if vistos[p.ID] {
			t.Errorf("id %q repetido", p.ID)
		}
		vistos[p.ID] = true
	}
	m := mapaIDs(pares)
	if m["TICK-1.1"] != "n01_tick_1_1" || m["TICK-1.2"] != "n02_tick_1_2" || m["SG-E1"] != "n03_sg_e1" {
		t.Errorf("tabela inesperada: %v", m)
	}
}

// Id legado que já segue o padrão v5 também ganha o prefixo: o montador do v5 exige a mesma regra para todos.
func TestIDsV5IdCompativelGanhaPrefixo(t *testing.T) {
	d := dag.DAG{Nodes: []dag.Node{noLegado("A"), noLegado("n02_x", "A"), noLegado("X", "n02_x")}}
	pares, err := TabelaIDs(d)
	if err != nil {
		t.Fatal(err)
	}
	m := mapaIDs(pares)
	if m["n02_x"] != "n02_n02_x" || m["X"] != "n03_x" || m["A"] != "n01_a" {
		t.Errorf("tabela inesperada: %v", m)
	}
}

func TestIDsV5DobraAcentosEVazio(t *testing.T) {
	if got := slugDe("Etapa Ação"); got != "etapa_acao" {
		t.Errorf("slug %q", got)
	}
	if got := slugDe("---"); got != "etapa" {
		t.Errorf("slug vazio %q", got)
	}
}

func TestIDsV5Erros(t *testing.T) {
	ciclo := dag.DAG{Nodes: []dag.Node{noLegado("a", "b"), noLegado("b", "a")}}
	if _, err := TabelaIDs(ciclo); err == nil {
		t.Error("ciclo deveria falhar")
	}
	repetido := dag.DAG{Nodes: []dag.Node{noLegado("a"), noLegado("a")}}
	if _, err := TabelaIDs(repetido); err == nil {
		t.Error("id legado repetido deveria falhar")
	}
}
