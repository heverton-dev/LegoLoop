package migrar

import (
	"errors"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/processo"
)

func noTipado(id string, tipo dag.NodeType, deps ...string) dag.Node {
	return dag.Node{
		ID: id, Name: "Etapa " + id, Type: tipo, DependsOn: deps, Ref: "x",
		Output: dag.HandoffContract{Artifact: id + ".txt", Gate: "exit_code == 0"},
	}
}

func dagMista() dag.DAG {
	return dag.DAG{Name: "legoloop-mista", Version: "1.0.0", Nodes: []dag.Node{
		noTipado("a", dag.TypeScript),
		noTipado("b", dag.TypeSkill, "a"),
		noTipado("c", dag.TypeUnitNo, "a"),
		noTipado("d", dag.TypeStopGate, "b", "c"),
		noTipado("e", dag.TypeSubprocesso, "d"),
	}}
}

func TestMontaV5Tipos(t *testing.T) {
	entrada, err := MontarEntradaV5(dagMista())
	if err != nil {
		t.Fatal(err)
	}
	esperado := map[string]string{
		"a": processo.ExecDeterministico, "b": processo.ExecAgentico, "c": processo.ExecAgentico,
		"d": processo.ExecHumano, "e": processo.ExecSubprocesso,
	}
	for _, n := range entrada.Nos {
		if n.Execucao != esperado[n.LegacyID] {
			t.Errorf("no %s: execucao %q, esperado %q", n.LegacyID, n.Execucao, esperado[n.LegacyID])
		}
	}
}

func TestMontaV5IDsOndasEDependencias(t *testing.T) {
	entrada, err := MontarEntradaV5(dagMista())
	if err != nil {
		t.Fatal(err)
	}
	por := map[string]processo.NoEntradaV5{}
	for _, n := range entrada.Nos {
		por[n.LegacyID] = n
	}
	if por["a"].ID != "n01_a" || por["d"].ID != "n04_d" || por["e"].ID != "n05_e" {
		t.Errorf("ids: %q %q %q", por["a"].ID, por["d"].ID, por["e"].ID)
	}
	if por["a"].Onda != 0 || por["b"].Onda != 1 || por["d"].Onda != 2 || por["e"].Onda != 3 {
		t.Errorf("ondas: %d %d %d %d", por["a"].Onda, por["b"].Onda, por["d"].Onda, por["e"].Onda)
	}
	if len(por["d"].Depende) != 2 || por["d"].Depende[0] != "b" || por["d"].Depende[1] != "c" {
		t.Errorf("depende de d: %v", por["d"].Depende)
	}
	if por["b"].ContratoOut != "N02BIR@1.0.0" {
		t.Errorf("contrato de b: %q", por["b"].ContratoOut)
	}
}

func TestMontaV5SemMapaDireto(t *testing.T) {
	d := dag.DAG{Name: "legoloop-m", Nodes: []dag.Node{noTipado("a", dag.TypeScript), noTipado("b", dag.TypeMCP, "a")}}
	if _, err := MontarEntradaV5(d); !errors.Is(err, ErrSemMapa) {
		t.Errorf("mcp deveria dar ErrSemMapa, deu %v", err)
	}
}

func TestMontaV5DependenciaDesconhecida(t *testing.T) {
	d := dag.DAG{Name: "legoloop-m", Nodes: []dag.Node{noTipado("a", dag.TypeScript, "zzz")}}
	if _, err := MontarEntradaV5(d); err == nil {
		t.Error("dependencia desconhecida deveria falhar")
	}
}

func TestMontaV5NomeProcessoKebab(t *testing.T) {
	casos := map[string]string{
		"addy-osmani": "addy-osmani",
		"Lauren_Tan":  "lauren-tan",
	}
	for id, esperado := range casos {
		d := dagMista()
		d.ID, d.Name = id, "Processo com espaços & símbolos (8 Sub-Processos)"
		if got := nomeProcessoDe(d); got != esperado {
			t.Errorf("id %q: nome %q, esperado %q", id, got, esperado)
		}
		if _, _, err := MontarDocumentoV5(d); err != nil {
			t.Errorf("id %q: %v", id, err)
		}
	}
}
