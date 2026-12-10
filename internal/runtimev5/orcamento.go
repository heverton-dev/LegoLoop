package runtimev5

import (
	"errors"
	"fmt"

	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
)

const execAgentico = "agentic_cluster"

var (
	// ErrSemOrcamento indica nó agêntico com llm_tokens_budget igual a zero.
	ErrSemOrcamento = errors.New("runtimev5: nó agêntico sem orçamento de tokens")
	// ErrAndon indica entrada maior que max_input_tokens. A execução deve parar.
	ErrAndon = errors.New("runtimev5: andon, entrada acima de max_input_tokens")
)

// EstimarTokens usa a conta do runner legado: bytes divididos por 4, com mínimo 1 quando há bytes.
func EstimarTokens(bytes int) int {
	if bytes <= 0 {
		return 0
	}
	return max(bytes/4, 1)
}

// ConferirOrcamento recusa nó agêntico sem orçamento e dispara o andon quando a entrada passa do limite.
func ConferirOrcamento(n v5.Node, tokens int) error {
	if n.ExecutionType == execAgentico && n.ContextBudget.LLMTokensBudget == 0 {
		return fmt.Errorf("%w: %s", ErrSemOrcamento, n.ID)
	}
	limite := n.ContextBudget.MaxInputTokens
	if limite > 0 && tokens > limite {
		return fmt.Errorf("%w: %s tem %d tokens e o limite é %d", ErrAndon, n.ID, tokens, limite)
	}
	return nil
}
