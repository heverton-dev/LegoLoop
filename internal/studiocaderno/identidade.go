package studiocaderno

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/jail"
)

func reSlug() *regexp.Regexp { return regexp.MustCompile(`^[a-z][a-z0-9-]*$`) }

// lerManifesto devolve o nome do binário e o nome visível de studio-app.json. Sem o arquivo, deriva do slug.
func lerManifesto(cfg Config) (string, string, error) {
	binario, nome := "studio-"+cfg.Slug, "Studio "+humanizar(cfg.Slug)
	raw, err := os.ReadFile(filepath.Join(cfg.Dest, "studio-app.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return binario, nome, nil
	}
	if err != nil {
		return "", "", err
	}
	var m struct {
		Slug string `json:"slug"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return "", "", fmt.Errorf("studio-app.json ilegível: %w", err)
	}
	if reSlug().MatchString(m.Slug) {
		binario = m.Slug
	}
	if n := strings.TrimSpace(m.Name); n != "" {
		nome = n
	}
	return binario, nome, nil
}

// ProximaRodada devolve a rodada pedida ou a seguinte à do caderno anterior (r1 se não houver).
// Cada rodada tem a própria chave no localStorage, então a rodada nova nasce limpa.
func ProximaRodada(dest, pedida string) (string, error) {
	re := regexp.MustCompile(`^r[0-9]+$`)
	if pedida != "" {
		if !re.MatchString(pedida) {
			return "", fmt.Errorf("rodada inválida %q: use r1, r2, ...", pedida)
		}
		return pedida, nil
	}
	alvo, err := jail.DentroDaRaiz(dest, ArquivoCaderno)
	if err != nil {
		return "", err
	}
	raw, err := os.ReadFile(alvo)
	if errors.Is(err, fs.ErrNotExist) {
		return "r1", nil
	}
	if err != nil {
		return "", err
	}
	m := regexp.MustCompile(`const ROUND_ID = 'r([0-9]+)';`).FindSubmatch(raw)
	if m == nil {
		return "r1", nil
	}
	n, err := strconv.Atoi(string(m[1]))
	if err != nil {
		return "", err
	}
	return "r" + strconv.Itoa(n+1), nil
}

// LerLogo usa web/favicon.svg ou web/icon.svg do app, quando seguros; senão, um logo padrão na cor da marca.
func LerLogo(dest, cor string) (string, error) {
	for _, nome := range []string{"favicon.svg", "icon.svg"} {
		raw, err := os.ReadFile(filepath.Join(dest, "web", nome))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if svg, ok := svgSeguro(string(raw)); ok {
			return svg, nil
		}
	}
	return logoPadrao(cor), nil
}

// svgSeguro aceita só SVG puro: sem script, sem manipulador de evento, sem foreignObject e sem CDATA.
func svgSeguro(s string) (string, bool) {
	s = regexp.MustCompile(`(?s)^\s*(?:<\?xml.*?\?>\s*)?(?:<!--.*?-->\s*)*`).ReplaceAllString(s, "")
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "<svg") || len(s) > 64<<10 {
		return "", false
	}
	if regexp.MustCompile(`(?i)<script|javascript:|\son[a-z]+\s*=|<foreignObject|<!\[CDATA`).MatchString(s) {
		return "", false
	}
	if !strings.Contains(s, "xmlns=") {
		s = `<svg xmlns="http://www.w3.org/2000/svg"` + s[len("<svg"):]
	}
	return s, true
}

func logoPadrao(cor string) string {
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32" fill="none"><rect width="32" height="32" rx="9" fill="` + cor +
		`"/><path d="M10 8.5h12v15H10zM13 13h6M13 17h6" stroke="#111827" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/></svg>`
}

// identidade monta o que o caderno diz sobre o app: nomes, rodada, data, cor e logo.
func identidade(cfg Config, agora time.Time) (Dados, error) {
	binario, nome, err := lerManifesto(cfg)
	if err != nil {
		return Dados{}, err
	}
	cor, err := CorDaMarca(cfg.Dest)
	if err != nil {
		return Dados{}, err
	}
	logo, err := LerLogo(cfg.Dest, cor)
	if err != nil {
		return Dados{}, err
	}
	rodada, err := ProximaRodada(cfg.Dest, cfg.Rodada)
	if err != nil {
		return Dados{}, err
	}
	return Dados{Slug: cfg.Slug, Binario: binario, Nome: nome, Onda: cfg.Onda, Rodada: rodada,
		Data: agora.UTC().Format("02/01/2006"), Cor: cor, Logo: logo}, nil
}
