package studiocaderno

import (
	"fmt"
	"html"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

// reAncoraHash casa href="#/rota" (rota explícita) e href="#nome" (âncora ou rota).
func reAncoraHash() *regexp.Regexp {
	return regexp.MustCompile(`(?i)\bhref\s*=\s*["']#(/?)([A-Za-z0-9][A-Za-z0-9_/-]*)["']`)
}

func reDataRota() *regexp.Regexp {
	return regexp.MustCompile(`(?i)\bdata-route\s*=\s*["']#?/?([A-Za-z0-9][A-Za-z0-9_/-]*)["']`)
}

func reRotaHistorySPA() *regexp.Regexp {
	return regexp.MustCompile(`(?i)(?:navigate\s*\(\s*|pushState\s*\([^,]*,\s*[^,]*,\s*|path\s*===\s*)["'](/[A-Za-z0-9][A-Za-z0-9_/-]*)["']`)
}

func reTituloHTML() *regexp.Regexp {
	return regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
}

// arquivoWeb é um .html ou .js lido de web/.
type arquivoWeb struct {
	rel   string // caminho relativo a web/, com barra
	texto string
}

// DescobrirRotas lista as rotas reais de dest/web: a raiz, cada página .html e cada rota de hash (#/rota).
// Âncora que aponta para um id da própria página (por exemplo "pular para o conteúdo") não é rota.
// A ordem é estável: raiz, páginas em ordem alfabética e hashes na ordem em que aparecem.
func DescobrirRotas(dest string) ([]Rota, error) {
	web := filepath.Join(dest, "web")
	if st, err := os.Stat(web); err != nil || !st.IsDir() {
		return nil, fmt.Errorf("%w: %s", ErrSemWeb, web)
	}
	arqs, err := lerWeb(web)
	if err != nil {
		return nil, err
	}
	rotas := []Rota{{Caminho: "/", Titulo: "Início"}}
	for _, a := range arqs {
		if strings.HasSuffix(a.rel, ".html") && a.rel != "index.html" {
			rotas = append(rotas, Rota{Caminho: "/" + a.rel, Titulo: tituloDaPagina(a)})
		}
	}
	spa := usaHistorySPA(arqs)
	for _, nome := range hashesDosArquivos(arqs, !spa) {
		rotas = append(rotas, Rota{Caminho: "/#/" + nome, Titulo: humanizar(nome)})
	}
	if spa {
		for _, p := range rotasHistorySPA(arqs) {
			rotas = append(rotas, Rota{Caminho: p, Titulo: humanizar(p)})
		}
	}
	return rotas, nil
}

// lerWeb lê os .html e .js de web/, sem o widget do Launcher, arquivos minificados e node_modules.
func lerWeb(web string) ([]arquivoWeb, error) {
	var out []arquivoWeb
	err := filepath.WalkDir(web, func(p string, d fs.DirEntry, errW error) error {
		if errW != nil {
			return errW
		}
		if d.IsDir() {
			if d.Name() == "node_modules" {
				return fs.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(p))
		if (ext != ".html" && ext != ".js") || d.Name() == "widget.js" || strings.HasSuffix(d.Name(), ".min.js") {
			return nil
		}
		raw, errL := os.ReadFile(p)
		if errL != nil {
			return errL
		}
		rel, errR := filepath.Rel(web, p)
		if errR != nil {
			return errR
		}
		out = append(out, arquivoWeb{rel: filepath.ToSlash(rel), texto: string(raw)})
		return nil
	})
	return out, err
}

// hashesDosArquivos devolve os nomes únicos das rotas de hash, na ordem em que aparecem.
func hashesDosArquivos(arqs []arquivoWeb, incluirDataRoute bool) []string {
	var nomes []string
	vistos := map[string]bool{}
	add := func(nome string) {
		nome = strings.Trim(nome, "/")
		if nome != "" && !vistos[nome] {
			vistos[nome] = true
			nomes = append(nomes, nome)
		}
	}
	for _, a := range arqs {
		for _, m := range reAncoraHash().FindAllStringSubmatch(a.texto, -1) {
			if m[1] == "/" || !idExiste(arqs, m[2]) {
				add(m[2])
			}
		}
		if incluirDataRoute {
			for _, m := range reDataRota().FindAllStringSubmatch(a.texto, -1) {
				add(m[1])
			}
		}
	}
	return nomes
}

func usaHistorySPA(arqs []arquivoWeb) bool {
	for _, a := range arqs {
		if strings.Contains(a.texto, "pushState") || strings.Contains(a.texto, "location.pathname") {
			return true
		}
	}
	return false
}

func rotasHistorySPA(arqs []arquivoWeb) []string {
	var caminhos []string
	vistos := map[string]bool{}
	add := func(p string) {
		p = "/" + strings.Trim(p, "/")
		if p == "/" || vistos[p] || strings.HasPrefix(p, "/api/") || strings.HasPrefix(p, "/web/") || p == "/health" || p == "/ready" {
			return
		}
		vistos[p] = true
		caminhos = append(caminhos, p)
	}
	for _, a := range arqs {
		for _, m := range reDataRota().FindAllStringSubmatch(a.texto, -1) {
			add(m[1])
		}
		for _, m := range reRotaHistorySPA().FindAllStringSubmatch(a.texto, -1) {
			add(m[1])
		}
	}
	return caminhos
}

// idExiste diz se algum arquivo declara id="nome": a âncora #nome então só rola a página.
func idExiste(arqs []arquivoWeb, nome string) bool {
	re := regexp.MustCompile(`(?i)\bid\s*=\s*["']` + regexp.QuoteMeta(nome) + `["']`)
	for _, a := range arqs {
		if re.MatchString(a.texto) {
			return true
		}
	}
	return false
}

// tituloDaPagina usa o <title> da página e, sem ele, o nome do arquivo.
func tituloDaPagina(a arquivoWeb) string {
	if m := reTituloHTML().FindStringSubmatch(a.texto); m != nil {
		if t := strings.TrimSpace(html.UnescapeString(m[1])); t != "" {
			return t
		}
	}
	return humanizar(strings.TrimSuffix(filepath.Base(a.rel), ".html"))
}

// humanizar troca separadores por espaço e põe a primeira letra em maiúscula.
func humanizar(nome string) string {
	nome = strings.TrimSpace(strings.NewReplacer("-", " ", "_", " ", "/", " ").Replace(nome))
	if nome == "" {
		return "Tela"
	}
	r := []rune(nome)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}
