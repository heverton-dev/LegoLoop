package studiocaderno

import (
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const (
	nivelAAA        = "AAA"
	nivelAA         = "AA"
	nivelReprovado  = "reprovado"
	nivelSemMedicao = "sem medição"
	corMarcaPadrao  = "#CBD5E1"
)

type cor struct{ r, g, b float64 }

func reComentarioCSS() *regexp.Regexp { return regexp.MustCompile(`(?s)/\*.*?\*/`) }
func reBlocoRaiz() *regexp.Regexp     { return regexp.MustCompile(`(?s):root\s*\{([^}]*)\}`) }
func reBlocoEscuro() *regexp.Regexp {
	return regexp.MustCompile(`(?s)\[data-theme\s*=\s*["']dark["']\]\s*\{([^}]*)\}`)
}
func reVariavel() *regexp.Regexp { return regexp.MustCompile(`(--[A-Za-z0-9-]+)\s*:\s*([^;}]+)`) }
func reUsoDeVar() *regexp.Regexp {
	return regexp.MustCompile(`^var\(\s*(--[A-Za-z0-9-]+)\s*(?:,[^)]*)?\)$`)
}

// paresDeLeitura são os pares de texto sobre fundo medidos. Os tokens terciário e fraco ficam fora porque
// servem a dica e a texto desativado, nunca à leitura principal.
func paresDeLeitura() [][2]string {
	return [][2]string{
		{"--kf-text-primary", "--kf-surface-canvas"},
		{"--kf-text-primary", "--kf-surface-card"},
		{"--kf-text-secondary", "--kf-surface-canvas"},
		{"--kf-text-secondary", "--kf-surface-card"},
		{"--kf-app-brand-text", "--kf-surface-card"},
		{"--kf-brand-ink", "--kf-app-brand"},
	}
}

// MedirContraste calcula a menor razão WCAG entre os pares de leitura dos tokens, nos temas claro e escuro.
// Sem token mensurável o nível é "sem medição": o caderno não inventa número.
func MedirContraste(dest string) (Contraste, error) {
	claro, escuro, err := temasDoCSS(filepath.Join(dest, "web"))
	if err != nil {
		return Contraste{}, err
	}
	c := Contraste{Nivel: nivelSemMedicao}
	menor := math.Inf(1)
	for _, tema := range []map[string]string{claro, escuro} {
		for _, par := range paresDeLeitura() {
			if r, ok := razaoDoPar(tema, par[0], par[1]); ok {
				c.Pares++
				menor = math.Min(menor, r)
			}
		}
	}
	if c.Pares > 0 {
		c.Razao = math.Round(menor*100) / 100
		c.Nivel = nivelWCAG(menor)
	}
	return c, nil
}

// CorDaMarca devolve --kf-app-brand do tema claro quando é um hex válido; senão, a cor neutra padrão.
func CorDaMarca(dest string) (string, error) {
	claro, _, err := temasDoCSS(filepath.Join(dest, "web"))
	if err != nil {
		return "", err
	}
	if _, ok := resolverCor(claro, "--kf-app-brand", 0); !ok {
		return corMarcaPadrao, nil
	}
	return strings.ToUpper(hexFinal(claro, "--kf-app-brand")), nil
}

// hexFinal segue var(--x) até o valor literal.
func hexFinal(mapa map[string]string, nome string) string {
	v := strings.TrimSpace(mapa[nome])
	for i := 0; i < 5; i++ {
		m := reUsoDeVar().FindStringSubmatch(v)
		if m == nil {
			break
		}
		v = strings.TrimSpace(mapa[m[1]])
	}
	return v
}

// temasDoCSS lê os .css de web/ e devolve as variáveis do tema claro e do escuro (escuro herda o claro).
func temasDoCSS(web string) (map[string]string, map[string]string, error) {
	css, err := lerCSS(web)
	if err != nil {
		return nil, nil, err
	}
	css = semBlocosDePrint(reComentarioCSS().ReplaceAllString(css, ""))
	claro := variaveisDosBlocos(css, reBlocoRaiz())
	escuro := map[string]string{}
	for k, v := range claro {
		escuro[k] = v
	}
	for k, v := range variaveisDosBlocos(css, reBlocoEscuro()) {
		escuro[k] = v
	}
	return claro, escuro, nil
}

func lerCSS(web string) (string, error) {
	var b strings.Builder
	err := filepath.WalkDir(web, func(p string, d fs.DirEntry, errW error) error {
		if errW != nil {
			return errW
		}
		if d.IsDir() || !strings.EqualFold(filepath.Ext(p), ".css") {
			return nil
		}
		raw, errL := os.ReadFile(p)
		if errL != nil {
			return errL
		}
		b.Write(raw)
		b.WriteByte('\n')
		return nil
	})
	return b.String(), err
}

// semBlocosDePrint remove cada bloco @media print, que reescreve os tokens para o papel.
func semBlocosDePrint(css string) string {
	for {
		i := strings.Index(css, "@media print")
		if i < 0 {
			return css
		}
		abre := strings.IndexByte(css[i:], '{')
		if abre < 0 {
			return css[:i]
		}
		css = css[:i] + css[fimDoBloco(css, i+abre):]
	}
}

// fimDoBloco devolve o índice logo após a chave que fecha o bloco aberto em abre.
func fimDoBloco(s string, abre int) int {
	prof := 0
	for k := abre; k < len(s); k++ {
		switch s[k] {
		case '{':
			prof++
		case '}':
			prof--
			if prof == 0 {
				return k + 1
			}
		}
	}
	return len(s)
}

func variaveisDosBlocos(css string, bloco *regexp.Regexp) map[string]string {
	out := map[string]string{}
	for _, b := range bloco.FindAllStringSubmatch(css, -1) {
		for _, v := range reVariavel().FindAllStringSubmatch(b[1], -1) {
			out[v[1]] = strings.TrimSpace(v[2])
		}
	}
	return out
}

func razaoDoPar(tema map[string]string, texto, fundo string) (float64, bool) {
	t, ok := resolverCor(tema, texto, 0)
	if !ok {
		return 0, false
	}
	f, ok := resolverCor(tema, fundo, 0)
	if !ok {
		return 0, false
	}
	return razao(t, f), true
}

// resolverCor segue até cinco níveis de var(--x) e lê o hex final.
func resolverCor(mapa map[string]string, nome string, prof int) (cor, bool) {
	v, ok := mapa[nome]
	if !ok || prof > 5 {
		return cor{}, false
	}
	if m := reUsoDeVar().FindStringSubmatch(strings.TrimSpace(v)); m != nil {
		return resolverCor(mapa, m[1], prof+1)
	}
	return lerHex(v)
}

// lerHex aceita #RGB e #RRGGBB. Cor com alfa ou nome não entra na medição.
func lerHex(s string) (cor, bool) {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "#") {
		return cor{}, false
	}
	h := s[1:]
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	if len(h) != 6 {
		return cor{}, false
	}
	n, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return cor{}, false
	}
	return cor{float64(n >> 16 & 0xff), float64(n >> 8 & 0xff), float64(n & 0xff)}, true
}

func canalLinear(v float64) float64 {
	v /= 255
	if v <= 0.03928 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

func luminancia(c cor) float64 {
	return 0.2126*canalLinear(c.r) + 0.7152*canalLinear(c.g) + 0.0722*canalLinear(c.b)
}

// razao é a razão de contraste WCAG entre duas cores, sempre maior ou igual a 1.
func razao(a, b cor) float64 {
	la, lb := luminancia(a), luminancia(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func nivelWCAG(r float64) string {
	switch {
	case r >= 7:
		return nivelAAA
	case r >= 4.5:
		return nivelAA
	}
	return nivelReprovado
}
