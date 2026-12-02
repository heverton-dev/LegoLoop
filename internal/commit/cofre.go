package commit

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// raizDoRepo devolve a raiz do repositório git atual.
func raizDoRepo(ctx context.Context) (string, error) {
	out, err := exec.CommandContext(ctx, "git", "rev-parse", "--show-toplevel").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("raiz do repositório: %s", strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

// cofrePadrao devolve ~/.aidd/canonical.
func cofrePadrao() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".aidd", "canonical"), nil
}

// sincronizarCofreDoRepo resolve raiz e Cofre e sincroniza as skills do repositório.
func sincronizarCofreDoRepo(ctx context.Context, stdout io.Writer, opt Opcoes) error {
	raiz, err := raizDoRepo(ctx)
	if err != nil {
		return err
	}
	cofre := opt.Cofre
	if cofre == "" {
		if cofre, err = cofrePadrao(); err != nil {
			return err
		}
	}
	_, err = SincronizarCofre(raiz, cofre, opt.DryRun, stdout)
	return err
}

// SincronizarCofre copia para <cofre>/skills/<nome>/SKILL.md cada skills/<nome>/SKILL.md do repositório
// que difere do Cofre (o repositório é a fonte). O arquivo antigo vira SKILL.md.bak. Skill que só existe
// no Cofre não é tocada, e a raiz do Cofre nunca é criada. Devolve quantas skills mudaram (ou mudariam).
func SincronizarCofre(raiz, cofre string, dryRun bool, stdout io.Writer) (int, error) {
	origem, destino := filepath.Join(raiz, "skills"), filepath.Join(cofre, "skills")
	if !ehPasta(origem) || !ehPasta(destino) {
		return 0, nil
	}
	entradas, err := os.ReadDir(origem)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, e := range entradas {
		if !e.IsDir() {
			continue
		}
		mudou, err := sincronizarSkill(filepath.Join(origem, e.Name(), "SKILL.md"), filepath.Join(destino, e.Name(), "SKILL.md"), dryRun)
		if err != nil {
			return n, fmt.Errorf("skill %s: %w", e.Name(), err)
		}
		if mudou {
			n++
		}
	}
	if n > 0 {
		rotulo := ""
		if dryRun {
			rotulo = "[dry-run] "
		}
		fmt.Fprintf(stdout, "%sCofre sincronizado: %d skill(s) atualizada(s) em %s\n", rotulo, n, destino)
	}
	return n, nil
}

func ehPasta(cam string) bool {
	info, err := os.Stat(cam)
	return err == nil && info.IsDir()
}

// sincronizarSkill grava dst com o conteúdo de src se diferir. Sem src, ignora a pasta.
func sincronizarSkill(src, dst string, dryRun bool) (bool, error) {
	novo, err := os.ReadFile(src)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	atual, err := os.ReadFile(dst)
	existe := err == nil
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	if existe && bytes.Equal(atual, novo) {
		return false, nil
	}
	if dryRun {
		return true, nil
	}
	return true, gravarSkill(dst, novo, atual, existe)
}

func gravarSkill(dst string, novo, antigo []byte, existe bool) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if existe {
		if err := os.WriteFile(dst+".bak", antigo, 0o644); err != nil {
			return err
		}
	}
	tmp := dst + ".novo"
	if err := os.WriteFile(tmp, novo, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}
