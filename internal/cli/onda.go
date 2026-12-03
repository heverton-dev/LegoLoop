package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// raizArtefatos é a única pasta onde o macroprocesso legoloop-studio-apps grava artefatos.
// Cada onda ganha uma subpasta e cada nó do DAG ganha a dele: projetos/studio-apps/<onda>/<nó>/.
// A pasta projetos/ é ignorada pelo git.
const raizArtefatos = "projetos/studio-apps"

// ondaValida aceita nome em minúscula, números e hífen, sem barra nem "..".
func ondaValida(nome string) bool {
	return regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`).MatchString(nome)
}

// dirDaOnda monta projetos/studio-apps/<onda>/<nó>.
func dirDaOnda(onda, no string) string {
	return filepath.Join(raizArtefatos, onda, no)
}

// resolverDestino devolve a pasta do nó. Valor explícito da flag vale (e passa pela jaula depois).
// Sem ele, --onda monta a pasta pelo nó. Sem os dois, recusa: nada grava na raiz do repositório.
func resolverDestino(d Deps, rotulo, flag, valor, onda, no string) (string, bool) {
	if strings.TrimSpace(valor) != "" {
		return valor, true
	}
	if ondaValida(onda) {
		dir := dirDaOnda(onda, no)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fmt.Fprintf(d.Stderr, "%s: não criou %s: %v\n", rotulo, dir, err)
			return "", false
		}
		return dir, true
	}
	fmt.Fprintf(d.Stderr, "%s: informe --onda NOME (os artefatos ficam em %s/<onda>/%s) ou --%s DIR dentro de %s\n", rotulo, raizArtefatos, no, flag, raizArtefatos)
	return "", false
}

// destinoSeguro resolve a pasta do nó (flag, ou --onda) e a confere na jaula numa chamada só.
func destinoSeguro(d Deps, rotulo, valor, onda, no string) (string, bool) {
	dest, ok := resolverDestino(d, rotulo, "dest", valor, onda, no)
	if !ok || !jaulaFlags(rotulo, d, map[string]string{"dest": dest}) {
		return "", false
	}
	return dest, true
}

// recibosDaOnda é a pasta que guarda juntos os recibos de um app (auditorias, deploy e smoke).
func recibosDaOnda(onda, slug string) string {
	return filepath.Join(raizArtefatos, onda, "recibos", slug)
}

// pastaDoAppNaOnda resolve a pasta do app em n02_studio_architect: prefere studio-<slug>,
// mas aceita <slug> quando criado pelo harness sem prefixo.
func pastaDoAppNaOnda(onda, slug string) string {
	base := dirDaOnda(onda, "n02_studio_architect")
	comPrefixo := filepath.Join(base, "studio-"+slug)
	semPrefixo := filepath.Join(base, slug)
	zipNome := "studio-" + slug + ".zip"
	if _, err := os.Stat(filepath.Join(comPrefixo, zipNome)); err == nil {
		return comPrefixo
	}
	if _, err := os.Stat(filepath.Join(semPrefixo, zipNome)); err == nil {
		return semPrefixo
	}
	if _, err := os.Stat(comPrefixo); err == nil {
		return comPrefixo
	}
	if _, err := os.Stat(semPrefixo); err == nil {
		return semPrefixo
	}
	return comPrefixo
}

// dirDoDiscovery escolhe a pasta da onda do discovery (--dir, --saida ou --onda) e a confere na jaula.
func dirDoDiscovery(d Deps, rotulo, dir, saida, onda string) (string, bool) {
	valor := strings.TrimSpace(dir)
	if valor == "" {
		valor = strings.TrimSpace(saida)
	}
	dest, ok := resolverDestino(d, rotulo, "dir", valor, onda, "n01_studio_discovery")
	if !ok || !jaulaFlags(rotulo, d, map[string]string{"dir": dest}) {
		return "", false
	}
	return dest, true
}
