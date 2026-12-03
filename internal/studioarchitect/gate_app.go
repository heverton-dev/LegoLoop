package studioarchitect

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// arquivosGo lista os .go de dest que não são teste, sem entrar em .git, vendor, node_modules e web.
func arquivosGo(dest string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(dest, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "vendor", "node_modules", "web":
				if p != dest {
					return fs.SkipDir
				}
			}
			return nil
		}
		if filepath.Ext(p) == ".go" && !strings.HasSuffix(p, "_test.go") {
			out = append(out, p)
		}
		return nil
	})
	return out, err
}

// rotaMux é uma rota registrada no ServeMux: método (pode ser vazio) e caminho.
type rotaMux struct{ metodo, caminho string }

func (r rotaMux) texto() string { return strings.TrimSpace(r.metodo + " " + r.caminho) }

// manifestoAPI traz do studio-app.json só o que a conferência de rotas usa.
type manifestoAPI struct {
	API struct {
		BasePath string `json:"basePath"`
	} `json:"api"`
	Operations []struct {
		ID     string `json:"id"`
		Method string `json:"method"`
		Path   string `json:"path"`
	} `json:"operations"`
}

// checarRotasManifesto compara as rotas do ServeMux sob api.basePath com as operations
// do studio-app.json, nos dois sentidos (AC-MANIFEST-001).
func checarRotasManifesto(dest string) Check {
	const id = "rotas-manifesto"
	raw, err := lerDentro(dest, "studio-app.json")
	if err != nil {
		return checkErro(id, err.Error())
	}
	var m manifestoAPI
	if err := json.Unmarshal(raw, &m); err != nil {
		return checkErro(id, "studio-app.json: "+err.Error())
	}
	base := m.API.BasePath
	if base == "" {
		base = "/api"
	}
	rotas, err := rotasDoMux(dest, base)
	if err != nil {
		return checkErro(id, err.Error())
	}
	if v := divergenciasRotas(m, base, rotas); len(v) > 0 {
		return checkErro(id, strings.Join(limitar(v, limiteAchados), "; "))
	}
	return checkOK(id)
}

// rotasDoMux lê Handle e HandleFunc nos .go de dest e guarda as rotas sob base, sem repetição.
func rotasDoMux(dest, base string) ([]rotaMux, error) {
	arqs, err := arquivosGo(dest)
	if err != nil {
		return nil, err
	}
	re := regexp.MustCompile("\\.Handle(?:Func)?\\(\\s*(?:\"([^\"]+)\"|`([^`]+)`)")
	visto := map[rotaMux]bool{}
	var out []rotaMux
	for _, p := range arqs {
		raw, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		for _, m := range re.FindAllStringSubmatch(string(raw), -1) {
			r, ok := lerPadrao(m[1] + m[2])
			if ok && (r.caminho == base || strings.HasPrefix(r.caminho, base+"/")) && !visto[r] {
				visto[r] = true
				out = append(out, r)
			}
		}
	}
	return out, nil
}

// lerPadrao separa método e caminho de um padrão do ServeMux ("POST /api/v1/x"). Padrão sem barra inicial não conta.
func lerPadrao(p string) (rotaMux, bool) {
	campos := strings.Fields(p)
	switch {
	case len(campos) == 1 && strings.HasPrefix(campos[0], "/"):
		return rotaMux{caminho: campos[0]}, true
	case len(campos) == 2 && strings.HasPrefix(campos[1], "/"):
		return rotaMux{metodo: campos[0], caminho: campos[1]}, true
	}
	return rotaMux{}, false
}

// divergenciasRotas lista o que o código registra e o manifesto não declara, e o inverso.
func divergenciasRotas(m manifestoAPI, base string, rotas []rotaMux) []string {
	var v []string
	casa := func(r rotaMux, metodo, caminho string) bool {
		return r.caminho == base+caminho && (r.metodo == "" || r.metodo == metodo)
	}
	for _, r := range rotas {
		achou := false
		for _, op := range m.Operations {
			achou = achou || casa(r, op.Method, op.Path)
		}
		if !achou {
			v = append(v, r.texto()+" ausente do studio-app.json")
		}
	}
	for _, op := range m.Operations {
		achou := false
		for _, r := range rotas {
			achou = achou || casa(r, op.Method, op.Path)
		}
		if !achou {
			v = append(v, fmt.Sprintf("operação %s sem rota %s %s%s no código", op.ID, op.Method, base, op.Path))
		}
	}
	return v
}

// checarSaudePronto sobe o app e exige GET /health com 200 e GET /ready com 200 ou 503.
func checarSaudePronto(ctx context.Context, deps Deps, dest string) Check {
	const id = "saude-pronto"
	ctx, cancel := context.WithTimeout(ctx, timeoutComando)
	defer cancel()
	url, parar, err := deps.servir()(ctx, dest)
	if err != nil {
		return checkErro(id, "o app não subiu: "+err.Error())
	}
	defer parar()
	codigo, err := sondarCaminho(ctx, url, "/health", tentativasSonda, intervaloSonda)
	switch {
	case err != nil:
		return checkErro(id, "GET /health falhou: "+err.Error())
	case codigo != http.StatusOK:
		return checkErro(id, fmt.Sprintf("GET /health devolveu %d (esperado 200)", codigo))
	}
	codigo, err = sondarCaminho(ctx, url, "/ready", 1, intervaloSonda)
	switch {
	case err != nil:
		return checkErro(id, "GET /ready falhou: "+err.Error())
	case codigo != http.StatusOK && codigo != http.StatusServiceUnavailable:
		return checkErro(id, fmt.Sprintf("GET /ready devolveu %d (esperado 200 ou 503)", codigo))
	}
	return checkOK(id)
}

// checarPdfCinza confere de forma estática que o PDF sai em cinza: CSS de impressão,
// tokens --kf-pdf-* e operações de cor no código Go (AC-PDF-001, Lei 14).
func checarPdfCinza(dest string) Check {
	const id = "pdf-cinza-estatico"
	var partes []string
	if st, err := os.Stat(filepath.Join(dest, "web")); err == nil && st.IsDir() {
		c := varrerWeb(dest, regraWeb{id: id, exts: []string{".css"}, rotulo: "cor fora da escala de cinza no CSS", linhas: coresForaDoCinza})
		if c.Status == statusReprovado {
			partes = append(partes, c.Detalhe)
		}
	}
	achados, err := coresNoCodigoPdf(dest)
	if err != nil {
		return checkErro(id, err.Error())
	}
	if len(achados) > 0 {
		partes = append(partes, "cor fora da escala de cinza no código de PDF: "+strings.Join(limitar(achados, limiteAchados), ", "))
	}
	if len(partes) > 0 {
		return checkErro(id, strings.Join(partes, "; "))
	}
	return checkOK(id)
}

// coresNoCodigoPdf acha operações de cor fora do cinza nos .go que citam PDF.
func coresNoCodigoPdf(dest string) ([]string, error) {
	arqs, err := arquivosGo(dest)
	if err != nil {
		return nil, err
	}
	cita := regexp.MustCompile(`(?i)pdf`)
	var out []string
	for _, p := range arqs {
		raw, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		if !cita.Match(raw) {
			continue
		}
		rel, _ := filepath.Rel(dest, p)
		for i, l := range strings.Split(string(raw), "\n") {
			if linhaPdfColorida(l) {
				out = append(out, fmt.Sprintf("%s:%d", filepath.ToSlash(rel), i+1))
			}
		}
	}
	return out, nil
}

// linhaPdfColorida detecta rg, RG, k, K e SetFillColor, SetTextColor, SetDrawColor com cor fora do cinza.
func linhaPdfColorida(l string) bool {
	num := `([\d.]+)`
	rgb := regexp.MustCompile(num + `\s+` + num + `\s+` + num + `\s+(?:rg|RG)\b`)
	cmyk := regexp.MustCompile(num + `\s+` + num + `\s+` + num + `\s+` + num + `\s+[kK]\b`)
	fun := regexp.MustCompile(`Set(?:Fill|Text|Draw)Color\(\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)`)
	for _, re := range []*regexp.Regexp{rgb, fun} {
		for _, m := range re.FindAllStringSubmatch(l, -1) {
			if !canaisIguais(m[1], m[2], m[3]) {
				return true
			}
		}
	}
	for _, m := range cmyk.FindAllStringSubmatch(l, -1) {
		if !canaisIguais(m[1], "0", "0") || !canaisIguais(m[2], "0", "0") || !canaisIguais(m[3], "0", "0") {
			return true
		}
	}
	return false
}

// canaisIguais diz se os textos numéricos têm o mesmo valor.
func canaisIguais(a, b, c string) bool {
	x, _ := strconv.ParseFloat(strings.TrimSuffix(a, "%"), 64)
	y, _ := strconv.ParseFloat(strings.TrimSuffix(b, "%"), 64)
	z, _ := strconv.ParseFloat(strings.TrimSuffix(c, "%"), 64)
	return x == y && y == z
}

// regioesPrint devolve o intervalo de cada região @media print, com as chaves casadas.
func regioesPrint(texto string) [][2]int {
	var out [][2]int
	for _, m := range regexp.MustCompile(`(?i)@media[^{]*\bprint\b[^{]*\{`).FindAllStringIndex(texto, -1) {
		profundidade, fim := 1, m[1]
		for ; fim < len(texto) && profundidade > 0; fim++ {
			switch texto[fim] {
			case '{':
				profundidade++
			case '}':
				profundidade--
			}
		}
		out = append(out, [2]int{m[1], fim})
	}
	return out
}

// coresForaDoCinza devolve as linhas de cor viva em @media print e nos tokens --kf-pdf-*.
func coresForaDoCinza(texto string) []int {
	valor := regexp.MustCompile(`[a-zA-Z-]+\s*:\s*([^;{}]+)`)
	var out []int
	for _, r := range regioesPrint(texto) {
		for _, m := range valor.FindAllStringSubmatchIndex(texto[r[0]:r[1]], -1) {
			if corViva(texto[r[0]+m[2]:r[0]+m[3]], true) {
				out = append(out, linhaDe(texto, r[0]+m[2]))
			}
		}
	}
	tokens := regexp.MustCompile(`--kf-pdf-[a-z-]+\s*:\s*([^;{}]+)`)
	for _, m := range tokens.FindAllStringSubmatchIndex(texto, -1) {
		if corViva(texto[m[2]:m[3]], false) {
			out = append(out, linhaDe(texto, m[2]))
		}
	}
	sort.Ints(out)
	return out
}

// corViva diz se o valor CSS traz cor fora da escala de cinza. Com vivos, também reprova
// os tokens de marca e de status, que não são cinza.
func corViva(v string, vivos bool) bool {
	v = regexp.MustCompile(`(?i)url\([^)]*\)`).ReplaceAllString(v, "")
	if vivos && regexp.MustCompile(`(?i)var\(\s*--kf-(?:app-brand|app-brand-text|brand-ink|status-ok|status-warn|status-crit)\b`).MatchString(v) {
		return true
	}
	v = regexp.MustCompile(`(?i)var\([^)]*\)`).ReplaceAllString(v, "")
	return hexColorido(v) || funcaoColorida(v) || nomeColorido(v)
}

func hexColorido(v string) bool {
	for _, m := range regexp.MustCompile(`#([0-9a-fA-F]{3,8})\b`).FindAllStringSubmatch(v, -1) {
		h := m[1]
		switch len(h) {
		case 3, 4:
			if h[0] != h[1] || h[1] != h[2] {
				return true
			}
		case 6, 8:
			if h[0:2] != h[2:4] || h[2:4] != h[4:6] {
				return true
			}
		}
	}
	return false
}

// funcaoColorida avalia rgb() e rgba() pelos três canais e hsl() e hsla() pela saturação.
func funcaoColorida(v string) bool {
	num := regexp.MustCompile(`-?\d*\.?\d+%?`)
	for _, m := range regexp.MustCompile(`(?i)(rgba?|hsla?)\(([^)]*)\)`).FindAllStringSubmatch(v, -1) {
		n := num.FindAllString(m[2], -1)
		if len(n) < 3 {
			continue
		}
		if strings.HasPrefix(strings.ToLower(m[1]), "rgb") && !canaisIguais(n[0], n[1], n[2]) {
			return true
		}
		if strings.HasPrefix(strings.ToLower(m[1]), "hsl") && !canaisIguais(n[1], "0", "0") {
			return true
		}
	}
	return false
}

// nomeColorido reconhece nomes de cor CSS que não são cinza.
func nomeColorido(v string) bool {
	nomes := "red|green|blue|yellow|orange|purple|pink|brown|cyan|magenta|lime|teal|navy|maroon|olive|aqua|fuchsia|gold|indigo|violet|crimson|coral|salmon|tomato|turquoise|khaki|lavender|tan|beige|plum|orchid|chocolate|firebrick|skyblue|steelblue|royalblue|darkgreen|darkred|darkblue"
	return regexp.MustCompile(`(?i)\b(?:` + nomes + `)\b`).MatchString(v)
}

// checarSegurancaHTTP verifica rate-limit no código, cabeçalhos HTTP em GET / e CSRF 403 em POST com Origin externo.
func checarSegurancaHTTP(ctx context.Context, deps Deps, dest string) Check {
	const id = "seguranca-http"
	var falhas []string
	if !codigoTemRateLimit(dest) {
		falhas = append(falhas, "código sem limite de taxa (StatusTooManyRequests)")
	}
	ctx, cancel := context.WithTimeout(ctx, timeoutComando)
	defer cancel()
	url, parar, err := deps.servir()(ctx, dest)
	if err != nil {
		return checkErro(id, "o app não subiu: "+err.Error())
	}
	defer parar()
	if _, err := sondarRaiz(ctx, url, tentativasSonda, intervaloSonda); err != nil {
		return checkErro(id, "servidor indisponível: "+err.Error())
	}
	falhas = append(falhas, checarCabecalhosHTTP(ctx, url)...)
	falhas = append(falhas, checarCSRFOrigemExterna(ctx, url, dest)...)
	if len(falhas) > 0 {
		return checkErro(id, strings.Join(falhas, "; "))
	}
	return checkOK(id)
}

func codigoTemRateLimit(dest string) bool {
	arqs, err := arquivosGo(dest)
	if err != nil {
		return false
	}
	for _, p := range arqs {
		if raw, e := os.ReadFile(p); e == nil && strings.Contains(string(raw), "StatusTooManyRequests") {
			return true
		}
	}
	return false
}

func checarCabecalhosHTTP(ctx context.Context, baseURL string) []string {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(baseURL, "/")+"/", nil)
	if err != nil {
		return []string{err.Error()}
	}
	resp, err := (&http.Client{Timeout: 2 * time.Second}).Do(req)
	if err != nil {
		return []string{"GET /: " + err.Error()}
	}
	defer resp.Body.Close()
	obrigatorios := []string{"Content-Security-Policy", "Referrer-Policy", "X-Frame-Options", "Permissions-Policy"}
	var faltam []string
	for _, h := range obrigatorios {
		if strings.TrimSpace(resp.Header.Get(h)) == "" {
			faltam = append(faltam, h)
		}
	}
	if strings.ToLower(strings.TrimSpace(resp.Header.Get("X-Content-Type-Options"))) != "nosniff" {
		faltam = append(faltam, "X-Content-Type-Options: nosniff")
	}
	if len(faltam) == 0 {
		return nil
	}
	return []string{"faltam em GET /: " + strings.Join(faltam, ", ")}
}

func checarCSRFOrigemExterna(ctx context.Context, baseURL, dest string) []string {
	caminho := "/api/v1/items"
	if raw, err := lerDentro(dest, "studio-app.json"); err == nil {
		var m manifestoAPI
		if json.Unmarshal(raw, &m) == nil {
			base := m.API.BasePath
			for _, op := range m.Operations {
				if op.Method == http.MethodPost {
					caminho = base + op.Path
					break
				}
			}
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(baseURL, "/")+caminho, strings.NewReader("{}"))
	if err != nil {
		return []string{err.Error()}
	}
	req.Header.Set("Origin", "https://malicioso.exemplo")
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 2 * time.Second}).Do(req)
	if err != nil {
		return []string{"CSRF POST: " + err.Error()}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		return []string{fmt.Sprintf("POST %s com Origin externo devolveu %d (esperado 403)", caminho, resp.StatusCode)}
	}
	return nil
}
