package runner

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/dag"
)

var varRe = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

// expandirArtefatos troca ${NOME} pelo valor de vars em output.artifact, output.sub_artifact, context_in e
// context_out de cada nó. Os artefatos do ciclo (INTENT, SPEC, PLAN, ROUTE, DAG) têm nome datado
// (YYYY-MM-DD_TIPO_TEMA), que o DAG escreve como ${DATA}_SPEC_${TEMA}. DAG sem variável volta intacto.
// Com variável, devolve uma cópia: o DAG do chamador não muda. Variável sem valor é erro: o runner nunca
// grava um arquivo chamado literalmente "${TEMA}".
func expandirArtefatos(d *dag.DAG, vars map[string]string) (*dag.DAG, error) {
	if !temVariavel(d) {
		return d, nil
	}
	copia := *d
	copia.Nodes = make([]dag.Node, len(d.Nodes))
	for i, n := range d.Nodes {
		n, err := expandirNo(n, vars)
		if err != nil {
			return nil, fmt.Errorf("runner: nó %q: %w", n.ID, err)
		}
		copia.Nodes[i] = n
	}
	return &copia, nil
}

func temVariavel(d *dag.DAG) bool {
	for _, n := range d.Nodes {
		for _, s := range caminhosDoNo(n) {
			if strings.Contains(s, "${") {
				return true
			}
		}
	}
	return false
}

func caminhosDoNo(n dag.Node) []string {
	out := []string{n.Output.Artifact, n.Output.SubArtifact}
	out = append(out, n.ContextIn...)
	return append(out, n.ContextOut...)
}

func expandirNo(n dag.Node, vars map[string]string) (dag.Node, error) {
	var err error
	n.Output.Artifact, err = expandirTexto(n.Output.Artifact, vars, err)
	n.Output.SubArtifact, err = expandirTexto(n.Output.SubArtifact, vars, err)
	n.ContextIn, err = expandirLista(n.ContextIn, vars, err)
	n.ContextOut, err = expandirLista(n.ContextOut, vars, err)
	return n, err
}

func expandirLista(in []string, vars map[string]string, prev error) ([]string, error) {
	if len(in) == 0 {
		return in, prev
	}
	out := make([]string, len(in))
	for i, s := range in {
		out[i], prev = expandirTexto(s, vars, prev)
	}
	return out, prev
}

// expandirTexto guarda o primeiro erro: depois dele, devolve o texto como veio.
func expandirTexto(s string, vars map[string]string, prev error) (string, error) {
	if prev != nil {
		return s, prev
	}
	var falta string
	out := varRe.ReplaceAllStringFunc(s, func(m string) string {
		nome := varRe.FindStringSubmatch(m)[1]
		if v, ok := vars[nome]; ok && v != "" {
			return v
		}
		falta = nome
		return m
	})
	if falta != "" {
		return s, fmt.Errorf("a variável ${%s} não tem valor (use --var %s=...)", falta, falta)
	}
	return out, nil
}
