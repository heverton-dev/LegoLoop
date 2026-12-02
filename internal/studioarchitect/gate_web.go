package studioarchitect

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// limiteAchados limita as ocorrências citadas no detalhe de um check de web/.
const limiteAchados = 5

// errWebAusente sinaliza projeto sem a pasta web/ que o Studio Apps exige.
var errWebAusente = errors.New("web/ ausente")

func checkOK(id string) Check { return Check{ID: id, Status: statusAprovado} }

func checkErro(id, detalhe string) Check {
	return Check{ID: id, Status: statusReprovado, Detalhe: detalhe}
}

// limitar devolve no máximo n itens da lista.
func limitar(itens []string, n int) []string {
	if len(itens) > n {
		return itens[:n]
	}
	return itens
}

func temExtensao(caminho string, exts []string) bool {
	e := strings.ToLower(filepath.Ext(caminho))
	for _, x := range exts {
		if e == x {
			return true
		}
	}
	return false
}

// arquivosWeb lista os arquivos de dest/web com uma das extensões.
func arquivosWeb(dest string, exts []string) ([]string, error) {
	raiz := filepath.Join(dest, "web")
	if st, err := os.Stat(raiz); err != nil || !st.IsDir() {
		return nil, errWebAusente
	}
	var out []string
	err := filepath.WalkDir(raiz, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if temExtensao(p, exts) {
			out = append(out, p)
		}
		return nil
	})
	return out, err
}

// regraWeb descreve uma varredura linha a linha em dest/web.
type regraWeb struct {
	id     string
	exts   []string
	rotulo string
	casa   func(linha string) bool
	ignora func(caminho string) bool // nulo não ignora nada
}

// varrerWeb aplica a regra e cita até limiteAchados ocorrências como arquivo:linha.
func varrerWeb(dest string, r regraWeb) Check {
	arqs, err := arquivosWeb(dest, r.exts)
	if err != nil {
		return checkErro(r.id, err.Error())
	}
	var achados []string
	for _, p := range arqs {
		if r.ignora != nil && r.ignora(p) {
			continue
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return checkErro(r.id, err.Error())
		}
		rel, _ := filepath.Rel(dest, p)
		for i, l := range strings.Split(string(raw), "\n") {
			if r.casa(l) {
				achados = append(achados, fmt.Sprintf("%s:%d", filepath.ToSlash(rel), i+1))
			}
		}
	}
	if len(achados) == 0 {
		return checkOK(r.id)
	}
	return checkErro(r.id, r.rotulo+": "+strings.Join(limitar(achados, limiteAchados), ", "))
}

// checarModais reprova alert(, confirm( e prompt( em web/ (AC-MODAL-001).
func checarModais(dest string) Check {
	re := regexp.MustCompile(`\b(alert|confirm|prompt)\s*\(`)
	return varrerWeb(dest, regraWeb{
		id:     "web-modais",
		exts:   []string{".html", ".htm", ".js", ".mjs"},
		rotulo: "chamada nativa de modal",
		casa:   re.MatchString,
	})
}

// checarEmojis reprova emoji em web/ (zero emojis).
func checarEmojis(dest string) Check {
	return varrerWeb(dest, regraWeb{
		id:     "web-emoji",
		exts:   []string{".html", ".htm", ".css", ".js", ".mjs", ".svg", ".json"},
		rotulo: "emoji",
		casa:   temEmoji,
	})
}

// temEmoji detecta emoji, símbolos diversos, dingbats e o seletor de variante.
func temEmoji(s string) bool {
	for _, r := range s {
		if r >= 0x1F000 && r <= 0x1FAFF || r >= 0x2600 && r <= 0x27BF || r == 0x2B50 || r == 0x2B55 || r == 0xFE0F {
			return true
		}
	}
	return false
}

// checarHex reprova cor hexadecimal fora de tokens.css (AC-002). O check olha o
// valor de propriedade CSS depois de dois pontos e não confunde seletor de id.
func checarHex(dest string) Check {
	re := regexp.MustCompile(`:[^;{}]*#(?:[0-9a-fA-F]{3,4}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})\b`)
	return varrerWeb(dest, regraWeb{
		id:     "web-hex",
		exts:   []string{".css"},
		rotulo: "cor literal fora de tokens.css",
		casa:   re.MatchString,
		ignora: func(p string) bool { return filepath.Base(p) == "tokens.css" },
	})
}
