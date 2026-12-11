package processo_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/processo"
)

// TestProcessosExistentes: os 7 processos do repositório seguem válidos e a contagem de etapas é a registrada na SPEC.
func TestProcessosExistentes(t *testing.T) {
	esperado := map[string]int{
		"legoloop-layers-extract": 3, "legoloop-canonizar": 2, "legoloop-fabricar": 8, "legoloop-fabricar-peca-unica": 1, "legoloop-layers-to-landing": 6, "legoloop-github-publisher": 6, "legoloop-video-generativo": 10, "legoloop-artes-agnostico": 10, "legoloop-video-tutorial": 17,
		"legoloop-video-rea-relatorio": 1, "legoloop-video-rea-transcrever": 1,
	}
	arqs, err := filepath.Glob("../../processos/*.processo.json")
	if err != nil || len(arqs) != len(esperado) {
		t.Fatalf("esperava %d arquivos, achei %d (%v)", len(esperado), len(arqs), err)
	}
	for _, a := range arqs {
		b, err := os.ReadFile(a)
		if err != nil {
			t.Fatal(err)
		}
		var p processo.Processo
		if err := json.Unmarshal(b, &p); err != nil {
			t.Fatalf("%s: %v", a, err)
		}
		// Achado F7b: os gates de legoloop-fabricar foram corrigidos (conteúdo, não só existência). Todos validam.
		if err := p.Validate(); err != nil {
			t.Errorf("%s: Validate deve passar: %v", p.Nome, err)
		}
		if p.Nome == "legoloop-fabricar" {
			if _, err := processo.GerarDAGV5(p); err != nil {
				t.Errorf("%s: GerarDAGV5 deve passar: %v", p.Nome, err)
			}
		}
		if n, ok := esperado[p.Nome]; !ok || n != len(p.Etapas) {
			t.Errorf("%s: %d etapas, esperava %d", p.Nome, len(p.Etapas), n)
		}
	}
}

func TestExecucaoValidada(t *testing.T) {
	for _, ok := range []string{"", processo.ExecDeterministico, processo.ExecBarreira, processo.ExecHumano, processo.ExecAgentico} {
		p := valido()
		p.Etapas[0].Execucao = ok
		if err := p.Validate(); err != nil {
			t.Errorf("execucao %q devia passar: %v", ok, err)
		}
	}
	for _, ruim := range []string{"mcp_call", "parallel_branch", "barrier_router", "conditional_gate", "async_sandbox_eval", "qualquer"} {
		p := valido()
		p.Etapas[0].Execucao = ruim
		if err := p.Validate(); !errors.Is(err, processo.ErrInvalido) {
			t.Errorf("execucao %q devia dar ErrInvalido, deu %v", ruim, err)
		}
	}
	p := valido()
	p.Etapas[1].Natureza, p.Etapas[1].Compoe, p.Etapas[1].Peca = processo.NaturezaProcesso, "legoloop-outro@1.0.0", ""
	p.Etapas[1].Execucao = "deterministic"
	if err := p.Validate(); !errors.Is(err, processo.ErrInvalido) {
		t.Errorf("execucao com compoe devia dar ErrInvalido, deu %v", err)
	}
}

func TestClassificarEtapa(t *testing.T) {
	composta := etapa("e01")
	composta.Compoe, composta.Natureza, composta.Peca = "legoloop-outro@1.0.0", processo.NaturezaProcesso, ""
	casos := []struct {
		nome string
		e    processo.Etapa
		quer string
	}{
		{"vazio", etapa("e01"), processo.ExecAgentico},
		{"agentico", comExec(processo.ExecAgentico), processo.ExecAgentico},
		{"deterministico", comExec(processo.ExecDeterministico), processo.ExecDeterministico},
		{"barreira", comExec(processo.ExecBarreira), processo.ExecBarreira},
		{"humano", comExec(processo.ExecHumano), processo.ExecHumano},
		{"compoe", composta, processo.ExecSubprocesso},
		{"mcp_call", comExec("mcp_call"), ""},
		{"parallel_branch", comExec("parallel_branch"), ""},
		{"barrier_router", comExec("barrier_router"), ""},
		{"conditional_gate", comExec("conditional_gate"), ""},
		{"async_sandbox_eval", comExec("async_sandbox_eval"), ""},
	}
	for _, c := range casos {
		if got := processo.ClassificarEtapa(c.e); got != c.quer {
			t.Errorf("%s: obtido %q, esperado %q", c.nome, got, c.quer)
		}
	}
}

func comExec(v string) processo.Etapa {
	e := etapa("e01")
	e.Execucao = v
	return e
}

func TestExecucaoOmitidaNoJSON(t *testing.T) {
	b, err := json.Marshal(etapa("e01"))
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != string(mustLegado(t)) {
		t.Errorf("a etapa sem Execucao mudou de bytes: %s", b)
	}
}

// mustLegado devolve os bytes que a Etapa tinha antes do campo Execucao.
func mustLegado(t *testing.T) []byte {
	t.Helper()
	type legado struct {
		ID       string            `json:"id"`
		Titulo   string            `json:"titulo"`
		Tipo     string            `json:"tipo"`
		Peca     string            `json:"peca"`
		Natureza string            `json:"natureza,omitempty"`
		Casos    []string          `json:"casos,omitempty"`
		Compoe   string            `json:"compoe,omitempty"`
		Origem   string            `json:"origem,omitempty"`
		Consome  []string          `json:"consome"`
		Produz   processo.Artefato `json:"produz"`
		Gate     string            `json:"gate"`
		Depende  []string          `json:"depende"`
	}
	e := etapa("e01")
	b, err := json.Marshal(legado{ID: e.ID, Titulo: e.Titulo, Tipo: e.Tipo, Peca: e.Peca, Produz: e.Produz, Gate: e.Gate})
	if err != nil {
		t.Fatal(err)
	}
	return b
}
