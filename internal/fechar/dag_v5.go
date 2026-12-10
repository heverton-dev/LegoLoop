package fechar

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
)

// ErrDAGV5Invalido indica que o DAG v5.3 do processo reprovou no validador.
var ErrDAGV5Invalido = errors.New("fechar: DAG v5 do processo reprovado")

// auditDAGV5 valida o DAG v5.3 que fica ao lado do DAG legado em docs/dags (*_DAG_<SLUG>.v5.json).
// Sem esse arquivo o processo não usa o v5 e a auditoria não muda nada.
func auditDAGV5(repoDir, slug, procDAGPath string) error {
	caminho := dagV5Do(repoDir, slug)
	if caminho == "" {
		return nil
	}
	b, err := os.ReadFile(caminho)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrDAGV5Invalido, err)
	}
	if res := v5.Validar(b, v5.Opcoes{}); !res.Aprovado {
		return fmt.Errorf("%w: %s (%s)", ErrDAGV5Invalido, filepath.Base(caminho), resumirErrosV5(res.Erros))
	}
	return exigirLegacyID(b, procDAGPath)
}

// exigirLegacyID exige que todo nó do DAG legado apareça como legacy_id de algum nó do DAG v5.
func exigirLegacyID(v5Bytes []byte, procDAGPath string) error {
	doc, err := v5.Decodificar(v5Bytes)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrDAGV5Invalido, err)
	}
	cobertos := map[string]bool{}
	for _, n := range doc.Nodes {
		cobertos[n.LegacyID] = true
	}
	b, err := os.ReadFile(procDAGPath)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrDAGV5Invalido, err)
	}
	var legado dagNos
	if err := json.Unmarshal(b, &legado); err != nil {
		return fmt.Errorf("%w: DAG legado ilegível: %v", ErrDAGV5Invalido, err)
	}
	var faltam []string
	for _, n := range legado.Nodes {
		if !cobertos[n.ID] {
			faltam = append(faltam, n.ID)
		}
	}
	if len(faltam) > 0 {
		return fmt.Errorf("%w: nós do DAG legado sem legacy_id no v5: %s", ErrDAGV5Invalido, strings.Join(faltam, ", "))
	}
	return nil
}

// dagV5Do devolve o DAG v5 mais recente do processo em docs/dags, ou vazio quando não existe.
func dagV5Do(repoDir, slug string) string {
	padrao := filepath.Join(repoDir, "docs", "dags", fmt.Sprintf("*_DAG_%s.v5.json", upperSlug(slug)))
	achados, _ := filepath.Glob(padrao)
	if len(achados) == 0 {
		return ""
	}
	return achados[len(achados)-1]
}

// resumirErrosV5 junta até 3 erros do validador em uma linha.
func resumirErrosV5(erros []v5.Erro) string {
	partes := make([]string, 0, 3)
	for i, e := range erros {
		if i == 3 {
			partes = append(partes, fmt.Sprintf("e mais %d", len(erros)-3))
			break
		}
		partes = append(partes, e.Error())
	}
	return strings.Join(partes, "; ")
}
