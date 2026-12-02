package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/jail"
)

// destinoNaJaula resolve alvo contra as raízes permitidas: o diretório atual e a pasta temporária
// (pasta de trabalho dos pacotes extraídos). Recusa vazio, "..", UNC e absoluto fora dessas raízes.
func destinoNaJaula(alvo string) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for _, raiz := range []string{cwd, os.TempDir()} {
		if abs, errJaula := jail.DentroDaRaiz(raiz, alvo); errJaula == nil {
			return abs, nil
		}
	}
	return "", fmt.Errorf("%w: %q", jail.ErrEscapeRaiz, alvo)
}

// jaulaFlags confere as pastas dos comandos novos (AC-NF.2). Valor vazio fica de fora.
// Devolve false e escreve o motivo no stderr quando alguma pasta sai da raiz.
func jaulaFlags(rotulo string, d Deps, alvos map[string]string) bool {
	for flag, valor := range alvos {
		if strings.TrimSpace(valor) == "" {
			continue
		}
		if _, err := destinoNaJaula(valor); err != nil {
			fmt.Fprintf(d.Stderr, "%s: --%s fora da raiz (diretório atual ou pasta temporária): %q\n", rotulo, flag, valor)
			return false
		}
	}
	return true
}
