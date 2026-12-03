package studioarchitect

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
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
	// linhas varre o arquivo inteiro e devolve as linhas (base 1) com achado; tem prioridade sobre casa.
	linhas func(texto string) []int
	ignora func(caminho string) bool // nulo não ignora nada
}

// achar devolve as linhas com achado no texto do arquivo.
func (r regraWeb) achar(texto string) []int {
	if r.linhas != nil {
		return r.linhas(texto)
	}
	var out []int
	for i, l := range strings.Split(texto, "\n") {
		if r.casa(l) {
			out = append(out, i+1)
		}
	}
	return out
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
		for _, n := range r.achar(string(raw)) {
			achados = append(achados, fmt.Sprintf("%s:%d", filepath.ToSlash(rel), n))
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

// linhaDe devolve a linha (base 1) do deslocamento off no texto.
func linhaDe(texto string, off int) int { return strings.Count(texto[:off], "\n") + 1 }

// dentroDe acha cada região casada por reRegiao e devolve a linha de cada trecho de
// reItem dentro dele.
func dentroDe(reRegiao, reItem *regexp.Regexp) func(string) []int {
	return func(texto string) []int {
		var out []int
		for _, b := range reRegiao.FindAllStringIndex(texto, -1) {
			for _, m := range reItem.FindAllStringIndex(texto[b[0]:b[1]], -1) {
				out = append(out, linhaDe(texto, b[0]+m[0]))
			}
		}
		return out
	}
}

func extsHTML() []string { return []string{".html", ".htm"} }

// checarCabecalho reprova badge, chip, pill e tag dentro de <header> (AC-HEADER-001, Lei 10).
func checarCabecalho(dest string) Check {
	item := regexp.MustCompile(`(?i)class\s*=\s*"[^"]*\b(?:badge|chip|pill|tag)\b[^"]*"`)
	return varrerWeb(dest, regraWeb{
		id:     "web-cabecalho-sem-badge",
		exts:   extsHTML(),
		rotulo: "badge, chip, pill ou tag no cabeçalho",
		linhas: dentroDe(regexp.MustCompile(`(?is)<header\b.*?</header>`), item),
	})
}

// checarRodape reprova botão, papel de botão e badge dentro de <footer> (AC-FOOTER-001, Lei 11).
func checarRodape(dest string) Check {
	item := regexp.MustCompile(`(?i)<button\b|role\s*=\s*"button"|class\s*=\s*"[^"]*\b(?:btn|button|badge|chip|pill)\b[^"]*"`)
	return varrerWeb(dest, regraWeb{
		id:     "web-rodape-sem-botao",
		exts:   extsHTML(),
		rotulo: "botão ou badge no rodapé de créditos",
		linhas: dentroDe(regexp.MustCompile(`(?is)<footer\b.*?</footer>`), item),
	})
}

// checarBotnav exige SVG e palavra em cada botão de .app-botnav (AC-BOTNAV-001, Lei 12).
func checarBotnav(dest string) Check {
	return varrerWeb(dest, regraWeb{
		id:     "web-botnav-svg-palavra",
		exts:   extsHTML(),
		rotulo: "botão da barra inferior sem SVG ou sem palavra",
		linhas: botnavInvalidos,
	})
}

// botnavInvalidos devolve a linha de cada botão de app-botnav sem SVG ou sem palavra.
func botnavInvalidos(texto string) []int {
	nav := regexp.MustCompile(`(?is)<nav\b[^>]*app-botnav[^>]*>.*?</nav>`)
	item := regexp.MustCompile(`(?is)<(?:button|a)\b[^>]*>(.*?)</(?:button|a)>`)
	var out []int
	for _, n := range nav.FindAllStringIndex(texto, -1) {
		regiao := texto[n[0]:n[1]]
		for _, m := range item.FindAllStringSubmatchIndex(regiao, -1) {
			if !temSvgEPalavra(regiao[m[2]:m[3]]) {
				out = append(out, linhaDe(texto, n[0]+m[0]))
			}
		}
	}
	return out
}

// temSvgEPalavra confere um <svg> e texto visível fora do SVG.
func temSvgEPalavra(inner string) bool {
	if !strings.Contains(strings.ToLower(inner), "<svg") {
		return false
	}
	semSvg := regexp.MustCompile(`(?is)<svg\b.*?</svg>`).ReplaceAllString(inner, "")
	palavra := regexp.MustCompile(`(?s)<[^>]*>`).ReplaceAllString(semSvg, "")
	return strings.TrimSpace(palavra) != ""
}

// checarBorderLeft reprova border-left colorida de 2 px ou mais (AC-SLOP-001).
func checarBorderLeft(dest string) Check {
	re := regexp.MustCompile(`(?i)border-left\s*:\s*(\d+(?:\.\d+)?)px([^;}"]*)`)
	return varrerWeb(dest, regraWeb{
		id:     "web-border-left",
		exts:   []string{".css", ".html", ".htm"},
		rotulo: "border-left colorida de 2 px ou mais",
		casa: func(l string) bool {
			for _, m := range re.FindAllStringSubmatch(l, -1) {
				n, _ := strconv.ParseFloat(m[1], 64)
				if n >= 2 && !semCor(m[2]) {
					return true
				}
			}
			return false
		},
	})
}

// semCor diz se o resto da declaração de borda não pinta nada.
func semCor(resto string) bool {
	r := strings.ToLower(resto)
	return strings.Contains(r, "transparent") || strings.Contains(r, "none") || strings.Contains(r, "hidden")
}

// checarAriaLive reprova toast sem aria-live (AC-A11Y).
func checarAriaLive(dest string) Check {
	return varrerWeb(dest, regraWeb{
		id:     "web-aria-live",
		exts:   extsHTML(),
		rotulo: "toast sem aria-live",
		linhas: toastsSemLive,
	})
}

func toastsSemLive(texto string) []int {
	tag := regexp.MustCompile(`(?is)<[a-z][^>]*\bclass\s*=\s*"(?:[^"]*\s)?(?:kf-)?toasts?(?:\s[^"]*)?"[^>]*>`)
	var out []int
	for _, m := range tag.FindAllStringIndex(texto, -1) {
		if !strings.Contains(strings.ToLower(texto[m[0]:m[1]]), "aria-live") {
			out = append(out, linhaDe(texto, m[0]))
		}
	}
	return out
}

// linhasDeGrupo devolve a linha de cada trecho de re cujo grupo 1 reprova em ruim.
func linhasDeGrupo(texto string, re *regexp.Regexp, ruim func(string) bool) []int {
	var out []int
	for _, m := range re.FindAllStringSubmatchIndex(texto, -1) {
		if ruim(texto[m[2]:m[3]]) {
			out = append(out, linhaDe(texto, m[0]))
		}
	}
	return out
}

const tokenScroll = "var(--kf-scroll-thumb)"

// scrollbarFora devolve as linhas que violam a Lei 13 no CSS.
func scrollbarFora(texto string) []int {
	dim := regexp.MustCompile(`(?i)\b(?:width|height)\s*:\s*(\d+(?:\.\d+)?)px`)
	largaGrossa := func(corpo string) bool {
		for _, m := range dim.FindAllStringSubmatch(corpo, -1) {
			if n, _ := strconv.ParseFloat(m[1], 64); n > 3 {
				return true
			}
		}
		return false
	}
	semToken := func(v string) bool { return !strings.Contains(v, tokenScroll) && !strings.Contains(v, "transparent") }
	var out []int
	out = append(out, linhasDeGrupo(texto, regexp.MustCompile(`(?is)::-webkit-scrollbar\s*\{([^}]*)\}`), largaGrossa)...)
	out = append(out, linhasDeGrupo(texto, regexp.MustCompile(`(?i)scrollbar-width\s*:\s*([^;}]*)`), func(v string) bool {
		v = strings.ToLower(v)
		return strings.Contains(v, "auto") || strings.Contains(v, "thick")
	})...)
	out = append(out, linhasDeGrupo(texto, regexp.MustCompile(`(?i)scrollbar-color\s*:\s*([^;}]*)`), semToken)...)
	out = append(out, linhasDeGrupo(texto, regexp.MustCompile(`(?is)::-webkit-scrollbar-thumb\s*\{([^}]*)\}`), func(c string) bool {
		return strings.Contains(c, "background") && semToken(c)
	})...)
	sort.Ints(out)
	return out
}

// checarScrollbar confere a Lei 13 no CSS e o token --kf-scroll-thumb com alfa 0,3 (AC-SCROLL-001).
func checarScrollbar(dest string) Check {
	c := varrerWeb(dest, regraWeb{
		id:     "web-scrollbar",
		exts:   []string{".css"},
		rotulo: "scrollbar fora da Lei 13 (use width/height<=3px, scrollbar-width:thin e var(--kf-scroll-thumb))",
		linhas: scrollbarFora,
	})
	if c.Status == statusReprovado {
		return c
	}
	if det := problemaTokenScroll(dest); det != "" {
		return checkErro(c.ID, det)
	}
	return c
}

// problemaTokenScroll confere cada definição de --kf-scroll-thumb em tokens.css. Sem o arquivo, não há o que conferir.
func problemaTokenScroll(dest string) string {
	raw, err := lerDentro(dest, "web/tokens/tokens.css")
	if err != nil {
		return ""
	}
	defs := regexp.MustCompile(`--kf-scroll-thumb\s*:[^;]*;`).FindAllString(string(raw), -1)
	if len(defs) == 0 {
		return "tokens.css sem --kf-scroll-thumb"
	}
	alfa := regexp.MustCompile(`rgba\([^)]*,\s*0?\.30?\s*\)`)
	for _, d := range defs {
		if !alfa.MatchString(d) {
			return "--kf-scroll-thumb com alfa diferente de 0,3: " + strings.TrimSpace(d)
		}
	}
	return ""
}

// ChecagensDeDesign roda as checagens estáticas de design do gate (Leis 10 a 14, modais, emoji, hex, borda
// lateral, aria-live, PDF em cinza, título com • e 100dvh) e devolve os resultados. A auditoria de UI/UX reaproveita as mesmas regras.
func ChecagensDeDesign(dest string) []Check {
	return []Check{
		checarModais(dest), checarEmojis(dest), checarHex(dest),
		checarCabecalho(dest), checarRodape(dest), checarBotnav(dest),
		checarScrollbar(dest), checarBorderLeft(dest), checarAriaLive(dest), checarPdfCinza(dest),
		checarTituloMarcador(dest), checar100dvh(dest),
	}
}

func checarTituloMarcador(dest string) Check {
	const id = "web-title-marcador"
	if webContem(dest, ".html", regexp.MustCompile(`(?is)<title>[^<]*•[^<]*</title>`)) {
		return checkOK(id)
	}
	return checkErro(id, "AC-UI-001: <title> em web/ sem o marcador •")
}

func checar100dvh(dest string) Check {
	const id = "web-100dvh"
	if webContem(dest, ".css", regexp.MustCompile(`100dvh`)) {
		return checkOK(id)
	}
	return checkErro(id, "AC-UI-003: nenhum CSS em web/ usa 100dvh")
}

func webContem(dest, ext string, re *regexp.Regexp) bool {
	arqs, err := arquivosWeb(dest, []string{ext})
	if err != nil {
		return false
	}
	for _, p := range arqs {
		if raw, e := os.ReadFile(p); e == nil && re.Match(raw) {
			return true
		}
	}
	return false
}
