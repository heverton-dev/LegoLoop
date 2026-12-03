package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/jail"
)

// destinoNaJaula resolve alvo contra as únicas raízes permitidas: projetos/studio-apps, a pasta única de
// artefatos, e a pasta temporária (pasta de trabalho dos pacotes extraídos). Recusa vazio, "..", UNC, a raiz
// do repositório e qualquer pasta fora dessas raízes.
func destinoNaJaula(alvo string) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(alvo) == "" {
		return "", fmt.Errorf("%w: caminho vazio", jail.ErrEscapeRaiz)
	}
	raizes := []string{raizDeArtefatos(cwd)}
	if filepath.IsAbs(alvo) {
		raizes = append(raizes, os.TempDir()) // a pasta temporária só vale para caminho absoluto
	} else {
		alvo = filepath.Join(cwd, alvo) // relativo vale a partir do diretório atual, nunca da pasta de artefatos
		if wt, ok := raizDoWorktree(cwd); ok {
			raizes = append(raizes, wt) // o nó de Processo roda num worktree temporário: lá, "." é a pasta do nó
		}
	}
	for _, raiz := range raizes {
		if abs, errJaula := jail.DentroDaRaiz(raiz, alvo); errJaula == nil {
			return abs, nil
		}
	}
	return "", fmt.Errorf("%w: %q", jail.ErrEscapeRaiz, alvo)
}

// raizDeArtefatos devolve a pasta projetos/studio-apps que contém o cwd. Os nós dos Processos rodam com a pasta
// do app como cwd e gravam em ".": essa pasta já está dentro da raiz. Fora dela, vale cwd/projetos/studio-apps.
func raizDeArtefatos(cwd string) string {
	for p := cwd; filepath.Dir(p) != p; p = filepath.Dir(p) {
		if filepath.Base(p) == "studio-apps" && filepath.Base(filepath.Dir(p)) == "projetos" {
			return p
		}
	}
	return filepath.Join(cwd, filepath.FromSlash(raizArtefatos))
}

// raizDoWorktree devolve a pasta legoloop-wt-* (filha direta da pasta temporária) que contém o cwd.
func raizDoWorktree(cwd string) (string, bool) {
	temp := filepath.Clean(os.TempDir())
	for p := cwd; filepath.Dir(p) != p; p = filepath.Dir(p) {
		if strings.HasPrefix(filepath.Base(p), "legoloop-wt-") && strings.EqualFold(filepath.Dir(p), temp) {
			return p, true
		}
	}
	return "", false
}

// pastaAtual devolve o diretório atual para as mensagens de erro da jaula.
func pastaAtual() string {
	cwd, err := os.Getwd()
	if err != nil {
		return "desconhecida"
	}
	return cwd
}

// jaulaFlags confere as pastas dos comandos que gravam (AC-NF.2). Valor vazio fica de fora.
// Devolve false e escreve o motivo no stderr quando alguma pasta sai da pasta única de artefatos.
func jaulaFlags(rotulo string, d Deps, alvos map[string]string) bool {
	for flag, valor := range alvos {
		if strings.TrimSpace(valor) == "" {
			continue
		}
		if _, err := destinoNaJaula(valor); err != nil {
			fmt.Fprintf(d.Stderr, "%s: --%s fora da raiz de artefatos (%s) e da pasta temporária: %q (pasta atual: %s). Use --onda NOME\n", rotulo, flag, raizArtefatos, valor, pastaAtual())
			return false
		}
	}
	return true
}
