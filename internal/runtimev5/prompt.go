package runtimev5

import (
	"errors"
	"fmt"
	"os"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
	"github.com/heverton-dev/LegoLoop/internal/orchestrix"
)

// ErrContextoAberto indica política que herda histórico pai ou permite varredura total do repositório.
var ErrContextoAberto = errors.New("runtimev5: política de contexto não hermética")

// Entrada reúne o que o nó v5 não carrega no documento: skill, artefato de saída, gate e as entradas declaradas.
type Entrada struct {
	Ref       string
	Artefato  string
	Gate      string
	ContextIn []string
	Inputs    map[string]string
	Tooling   map[string]any
}

// MontarPrompt recusa política aberta, monta o prompt hermético com o construtor do orchestrix
// e dispara o andon quando o prompt passa de max_input_tokens.
func MontarPrompt(o *orchestrix.Orchestrix, n v5.Node, d v5.Document, e Entrada, work *os.Root) (string, error) {
	if err := conferirContexto(d.Politica.Contexto); err != nil {
		return "", err
	}
	legado := dag.Node{
		ID: n.ID, Ref: e.Ref, ContextIn: e.ContextIn, Inputs: e.Inputs, Tooling: e.Tooling,
		Output: dag.HandoffContract{Artifact: e.Artefato, Gate: e.Gate},
	}
	prompt, err := o.PromptHermetico(legado, work)
	if err != nil {
		return "", err
	}
	if err := ConferirOrcamento(n, EstimarTokens(len(prompt))); err != nil {
		return "", err
	}
	return prompt, nil
}

// conferirContexto aceita só a política sem histórico pai e sem varredura total.
func conferirContexto(c v5.ContextoHerm) error {
	if c.InheritParentHistory {
		return fmt.Errorf("%w: inherit_parent_history está ligado", ErrContextoAberto)
	}
	if c.AllowFullRepoScan {
		return fmt.Errorf("%w: allow_full_repo_scan está ligado", ErrContextoAberto)
	}
	return nil
}
