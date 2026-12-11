package v5

import (
	"errors"
	"strings"
	"testing"
)

func TestVersaoExigeLinters(t *testing.T) {
	casos := map[string]bool{
		"5.3.0": false, "5.4.0": true, "5.9.2": true, "5.10.0": true,
		"4.9.0": false, "6.4.0": false, "5": false, "": false, "5.x.0": false,
	}
	for v, esperado := range casos {
		if got := versaoExigeLinters(v); got != esperado {
			t.Errorf("versaoExigeLinters(%q) = %v, esperava %v", v, got, esperado)
		}
	}
}

func TestNoAgenticoCriterioUnico(t *testing.T) {
	casos := []struct {
		nome string
		no   obj
		esp  bool
	}{
		{"cluster sem orcamento", obj{"execution_type": "agentic_cluster"}, true},
		{"ramo paralelo com tokens", obj{"execution_type": "parallel_branch", "context_budget": obj{"llm_tokens_budget": 100.0}}, true},
		{"deterministico zero", obj{"execution_type": "deterministic", "context_budget": obj{"llm_tokens_budget": 0.0}}, false},
		{"sem orcamento", obj{"execution_type": "deterministic"}, false},
		{"orcamento texto", obj{"context_budget": obj{"llm_tokens_budget": "9"}}, false},
	}
	for _, c := range casos {
		if got := noAgentico(c.no); got != c.esp {
			t.Errorf("%s: noAgentico = %v, esperava %v", c.nome, got, c.esp)
		}
	}
}

func TestLinterPorID(t *testing.T) {
	for _, l := range Linters() {
		if l.ID == "" || len(l.Comando) == 0 || l.LimiteSeg <= 0 {
			t.Errorf("item incompleto no cadastro: %+v", l)
		}
		if got, ok := LinterPorID(l.ID); !ok || got.ID != l.ID {
			t.Errorf("LinterPorID(%q) não achou", l.ID)
		}
	}
	if _, ok := LinterPorID("inventado"); ok {
		t.Error("id fora do cadastro não pode existir")
	}
	Linters()[0].ID = "mudou"
	if Linters()[0].ID == "mudou" {
		t.Error("o cadastro deve ser imutável entre chamadas")
	}
}

// docLinters monta um documento mínimo com 1 nó agêntico e roda só a regra A7.
func rodarRegraLinters(versao string, no obj) []Erro {
	c := &ctx{}
	regraLinters(c, obj{"version": versao, "nodes": []any{no}})
	return c.erros
}

func TestRegraLintersFormas(t *testing.T) {
	agentico := func(extra any, tem bool) obj {
		n := obj{"execution_type": "agentic_cluster"}
		if tem {
			n["deterministic_linters"] = extra
		}
		return n
	}
	casos := []struct {
		nome   string
		versao string
		no     obj
		erros  int
		trecho string
	}{
		{"5.3 ignora", "5.3.0", agentico(nil, false), 0, ""},
		{"ausente", "5.4.0", agentico(nil, false), 1, "ao menos 1"},
		{"nulo equivale a ausente", "5.4.0", agentico(nil, true), 1, "ao menos 1"},
		{"nulo em zero token", "5.4.0", obj{"execution_type": "deterministic", "deterministic_linters": nil}, 0, ""},
		{"lista vazia", "5.4.0", agentico([]any{}, true), 1, "lista"},
		{"nao e lista", "5.4.0", agentico("taxlinter", true), 1, "lista"},
		{"item nao texto", "5.4.0", agentico([]any{7.0}, true), 1, "esperado texto"},
		{"desconhecido", "5.4.0", agentico([]any{"inventado"}, true), 1, "fora do cadastro"},
		{"repetido", "5.4.0", agentico([]any{"taxlinter", "taxlinter"}, true), 1, "repetido"},
		{"valido", "5.4.0", agentico([]any{"taxlinter", "funclen"}, true), 0, ""},
		{"zero token sem campo", "5.4.0", obj{"execution_type": "deterministic"}, 0, ""},
		{"zero token com id ruim", "5.4.0", obj{"execution_type": "deterministic", "deterministic_linters": []any{"x"}}, 1, "fora do cadastro"},
	}
	for _, c := range casos {
		erros := rodarRegraLinters(c.versao, c.no)
		if len(erros) != c.erros {
			t.Errorf("%s: %d erros, esperava %d (%v)", c.nome, len(erros), c.erros, erros)
			continue
		}
		for _, e := range erros {
			if !errors.Is(e, ErrV5A7) || !strings.Contains(e.Mensagem, c.trecho) {
				t.Errorf("%s: erro inesperado %v", c.nome, e)
			}
		}
	}
}
