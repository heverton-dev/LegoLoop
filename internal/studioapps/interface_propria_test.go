package studioapps_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// AC-NF.4: as telas do Studio e do app usam modal e toast próprios. Zero alert(, confirm( e prompt(.
func TestInterfacePropriaSemDialogoDoNavegador(t *testing.T) {
	raiz := filepath.Join("..", "..")
	padrao := regexp.MustCompile(`\b(alert|confirm|prompt)\(`)
	web := map[string]bool{".html": true, ".js": true, ".mjs": true, ".tmpl": true}
	goDeTela := []string{"studio", "studioapps", "studioarchitect", "studioaudit", "studiodeploy", "studiocatalogo", "studiocaderno", "chatperfil"}
	varridos := 0
	err := filepath.WalkDir(raiz, func(caminho string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() {
			switch e.Name() {
			case ".git", "node_modules", "bin", "docs", "projetos", "archive":
				return fs.SkipDir
			}
			return nil
		}
		if !deTela(caminho, web, goDeTela) {
			return nil
		}
		raw, errLer := os.ReadFile(caminho)
		if errLer != nil {
			return errLer
		}
		varridos++
		if filepath.Ext(caminho) == ".go" {
			raw = semComentarioDeLinha(raw)
		}
		if loc := padrao.FindIndex(raw); loc != nil {
			t.Errorf("%s usa dialogo do navegador: %q", caminho, raw[loc[0]:loc[1]])
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if varridos == 0 {
		t.Fatal("a varredura não leu nenhum arquivo de tela")
	}
}

// semComentarioDeLinha tira as linhas que só têm comentário: a regra que detecta o dialogo cita o nome dele.
func semComentarioDeLinha(raw []byte) []byte {
	var out []string
	for _, linha := range strings.Split(string(raw), "\n") {
		if !strings.HasPrefix(strings.TrimSpace(linha), "//") {
			out = append(out, linha)
		}
	}
	return []byte(strings.Join(out, "\n"))
}

// deTela diz se o arquivo entra na varredura: web em qualquer lugar de internal, cmd e skills, ou Go de tela sem teste.
func deTela(caminho string, web map[string]bool, goDeTela []string) bool {
	slash := filepath.ToSlash(caminho)
	if web[strings.ToLower(filepath.Ext(caminho))] {
		return strings.Contains(slash, "/internal/") || strings.Contains(slash, "/cmd/") || strings.Contains(slash, "/skills/") || strings.HasPrefix(slash, "../../internal/") || strings.HasPrefix(slash, "../../cmd/") || strings.HasPrefix(slash, "../../skills/")
	}
	if filepath.Ext(caminho) != ".go" || strings.HasSuffix(caminho, "_test.go") {
		return false
	}
	for _, pasta := range goDeTela {
		if strings.HasPrefix(slash, "../../internal/"+pasta+"/") {
			return true
		}
	}
	return false
}
