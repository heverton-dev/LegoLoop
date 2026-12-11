package runtimev5

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
)

var (
	// ErrVariavelSemValor indica `${NOME}` no caminho do artefato sem valor informado.
	ErrVariavelSemValor = errors.New("runtimev5: variável do artefato sem valor")
	// ErrArtefatoFora indica caminho absoluto ou que sai da pasta raiz.
	ErrArtefatoFora = errors.New("runtimev5: artefato fora da pasta raiz")
)

var padraoVariavel = regexp.MustCompile(`\$\{([A-Za-z0-9_]+)\}`)

// ArtefatoDoNo devolve o caminho de runtime_binding.artifact_path com as variáveis `${NOME}` trocadas por vars.
// Nó sem artifact_path devolve vazio. O valor trocado não passa por nova troca. O caminho final precisa ser
// relativo e ficar dentro da pasta raiz.
func ArtefatoDoNo(n v5.Node, vars map[string]string) (string, error) {
	bruto, _ := n.RuntimeBinding["artifact_path"].(string)
	if bruto == "" {
		return "", nil
	}
	var faltam []string
	caminho := padraoVariavel.ReplaceAllStringFunc(bruto, func(achado string) string {
		nome := padraoVariavel.FindStringSubmatch(achado)[1]
		valor, ok := vars[nome]
		if !ok {
			faltam = append(faltam, nome)
			return achado
		}
		return valor
	})
	if len(faltam) > 0 {
		return "", fmt.Errorf("%w: %s precisa de %s", ErrVariavelSemValor, n.ID, strings.Join(faltam, ", "))
	}
	if !filepath.IsLocal(caminho) {
		return "", fmt.Errorf("%w: %s: %q", ErrArtefatoFora, n.ID, caminho)
	}
	return filepath.ToSlash(filepath.Clean(caminho)), nil
}
