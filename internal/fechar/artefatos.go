package fechar

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	// minLinhasSkill separa a Skill real do stub de três linhas que o fechar gravava.
	minLinhasSkill = 10
)

func relativo(repoDir, caminho string) string {
	if rel, err := filepath.Rel(repoDir, caminho); err == nil {
		return filepath.ToSlash(rel)
	}
	return caminho
}

func erroAusente(repoDir, rotulo, caminho string) error {
	return fmt.Errorf("%w: %s em %s", ErrArtefatoAusente, rotulo, relativo(repoDir, caminho))
}

func erroStub(repoDir, rotulo, caminho, motivo string) error {
	return fmt.Errorf("%w: %s em %s (%s)", ErrArtefatoStub, rotulo, relativo(repoDir, caminho), motivo)
}

// exigirSkill recusa a Skill ausente e a Skill com menos de minLinhasSkill linhas.
func exigirSkill(repoDir, skillPath string) (string, error) {
	dados, err := os.ReadFile(skillPath)
	if err != nil {
		return skillPath, erroAusente(repoDir, "skill canônica (SKILL.md)", skillPath)
	}
	linhas := len(strings.Split(strings.TrimSpace(string(dados)), "\n"))
	if linhas < minLinhasSkill {
		return skillPath, erroStub(repoDir, "skill canônica", skillPath, fmt.Sprintf("%d linhas, mínimo %d", linhas, minLinhasSkill))
	}
	return skillPath, nil
}

// exigirNosDoDAG recusa o DAG ausente e o DAG sem nenhum nó.
func exigirNosDoDAG(repoDir, dagPath string) error {
	dados, err := os.ReadFile(dagPath)
	if err != nil {
		return erroAusente(repoDir, "DAG do processo", dagPath)
	}
	var dag dagNos
	if err := json.Unmarshal(dados, &dag); err != nil {
		return erroStub(repoDir, "DAG do processo", dagPath, "JSON inválido")
	}
	if len(dag.Nodes) == 0 {
		return erroStub(repoDir, "DAG do processo", dagPath, "nodes vazio")
	}
	return nil
}
