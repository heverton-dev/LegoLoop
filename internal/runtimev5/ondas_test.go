package runtimev5_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
	"github.com/heverton-dev/LegoLoop/internal/processo"
	"github.com/heverton-dev/LegoLoop/internal/runtimev5"
)

func no(id string, onda int, deps ...string) v5.Node {
	return v5.Node{ID: id, Wave: onda, DependsOn: deps}
}

// TestConferirOndas prova que a onda declarada confere com a camada real do grafo.
func TestConferirOndas(t *testing.T) {
	valido := v5.Document{Nodes: []v5.Node{no("a", 0), no("b", 1, "a"), no("c", 1, "a"), no("d", 2, "b", "c")}}
	if err := runtimev5.ConferirOndas(valido); err != nil {
		t.Fatalf("grafo válido recusado: %v", err)
	}
	inflado := v5.Document{Nodes: []v5.Node{no("a", 0), no("b", 1, "a"), no("c", 5, "a")}}
	err := runtimev5.ConferirOndas(inflado)
	if !errors.Is(err, runtimev5.ErrOnda) {
		t.Fatalf("esperava ErrOnda, veio %v", err)
	}
	if !strings.Contains(err.Error(), "c: declarada 5, real 1") {
		t.Errorf("a mensagem não aponta o nó: %v", err)
	}
}

// TestConferirOndasCiclo prova que ciclo e dependência inexistente viram ErrOnda.
func TestConferirOndasCiclo(t *testing.T) {
	ciclo := v5.Document{Nodes: []v5.Node{no("a", 1, "b"), no("b", 0, "a")}}
	if err := runtimev5.ConferirOndas(ciclo); !errors.Is(err, runtimev5.ErrOnda) {
		t.Errorf("ciclo: esperava ErrOnda, veio %v", err)
	}
	solta := v5.Document{Nodes: []v5.Node{no("a", 1, "x")}}
	if err := runtimev5.ConferirOndas(solta); !errors.Is(err, runtimev5.ErrOnda) {
		t.Errorf("dependência solta: esperava ErrOnda, veio %v", err)
	}
}

// TestConferirOndasReal prova que o DAG gerado do processo real passa na conferência.
func TestConferirOndasReal(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "processos", "legoloop-fabricar.processo.json"))
	if err != nil {
		t.Fatal(err)
	}
	var p processo.Processo
	if err := json.Unmarshal(b, &p); err != nil {
		t.Fatal(err)
	}
	dag, err := processo.GerarDAGV5(p)
	if err != nil {
		t.Fatal(err)
	}
	d, err := v5.Decodificar(dag)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtimev5.ConferirOndas(*d); err != nil {
		t.Errorf("DAG gerado recusado: %v", err)
	}
}
