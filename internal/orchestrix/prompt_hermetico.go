package orchestrix

import (
	"os"

	"github.com/heverton-dev/LegoLoop/internal/dag"
)

// PromptHermetico monta o prompt de um nó só com o que ele declara: núcleo mínimo, skill, ferramentas,
// ContextIn e Inputs. Nenhum histórico pai entra. A função delega ao mesmo construtor do runner atual.
func (o *Orchestrix) PromptHermetico(n dag.Node, work *os.Root) (string, error) {
	return o.buildPrompt(n, work)
}
