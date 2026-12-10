package runtimev5_test

import (
	"errors"
	"testing"

	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
	"github.com/heverton-dev/LegoLoop/internal/runtimev5"
)

func noOrcamento(tipo string, llm, entrada int) v5.Node {
	return v5.Node{ID: "n1", ExecutionType: tipo, ContextBudget: v5.Orcamento{LLMTokensBudget: llm, MaxInputTokens: entrada}}
}

// TestOrcamentoZero prova que o nó agêntico sem orçamento é recusado e o determinístico passa.
func TestOrcamentoZero(t *testing.T) {
	if err := runtimev5.ConferirOrcamento(noOrcamento("agentic_cluster", 0, 0), 0); !errors.Is(err, runtimev5.ErrSemOrcamento) {
		t.Errorf("agêntico com 0: esperava ErrSemOrcamento, veio %v", err)
	}
	if err := runtimev5.ConferirOrcamento(noOrcamento("deterministic", 0, 0), 0); err != nil {
		t.Errorf("determinístico com 0 recusado: %v", err)
	}
	if err := runtimev5.ConferirOrcamento(noOrcamento("agentic_cluster", 3000, 10000), 10); err != nil {
		t.Errorf("agêntico com orçamento recusado: %v", err)
	}
}

// TestOrcamentoAndon prova que a entrada acima de max_input_tokens dispara o andon.
func TestOrcamentoAndon(t *testing.T) {
	n := noOrcamento("agentic_cluster", 3000, 100)
	if err := runtimev5.ConferirOrcamento(n, 100); err != nil {
		t.Errorf("100 tokens no limite de 100 recusado: %v", err)
	}
	if err := runtimev5.ConferirOrcamento(n, 500); !errors.Is(err, runtimev5.ErrAndon) {
		t.Errorf("500 tokens: esperava ErrAndon, veio %v", err)
	}
}

// TestEstimarTokens prova a mesma conta do runner legado: bytes divididos por 4, mínimo 1.
func TestEstimarTokens(t *testing.T) {
	casos := map[int]int{0: 0, 1: 1, 3: 1, 4: 1, 400: 100}
	for bytes, esperado := range casos {
		if got := runtimev5.EstimarTokens(bytes); got != esperado {
			t.Errorf("%d bytes: %d tokens, esperado %d", bytes, got, esperado)
		}
	}
}
