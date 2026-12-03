package studioaudit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/studioarchitect"
)

// ConfigUIUX reune a entrada da auditoria de UI/UX.
type ConfigUIUX struct {
	Dest         string // projeto extraído
	DirRecibos   string // recebe AUDITORIA_UIUX.json; vazio usa <Dest>/auditoria
	Slug         string
	SHA256Pacote string
	Amostra      string // PNG da tela de impressão em mídia print
	Agora        func() time.Time
	// Parecer gera o texto informativo (UIUX_PARECER.md). Nunca muda o status do recibo.
	Parecer func(ctx context.Context, r Recibo) (string, error)
}

// ArquivoParecer é o nome do parecer informativo de UX.
const ArquivoParecer = "UIUX_PARECER.md"

// RodarUIUX executa os seis checks (visual, contraste AAA, regras de design, a11y, sem rolagem e PDF em
// cinza medido), grava AUDITORIA_UIUX.json e devolve o recibo. Recibo reprovado também é gravado e volta
// com ErrAuditoriaReprovada. Nenhum gate usa LLM: o parecer, se pedido, só informa.
func RodarUIUX(ctx context.Context, cfg ConfigUIUX) (Recibo, error) {
	if err := validarSlug(cfg.Slug); err != nil {
		return Recibo{}, err
	}
	agora := cfg.Agora
	if agora == nil {
		agora = time.Now
	}
	dir := cfg.DirRecibos
	if dir == "" {
		dir = filepath.Join(cfg.Dest, "auditoria")
	}
	v, errVisual := lerVisual(cfg.Dest)
	amostra := resolverAmostraPrint(cfg.Dest, cfg.Amostra)
	checks := []Check{
		checarVisualMedido(v, errVisual), checarContraste(cfg.Dest), checarRegrasDesign(cfg.Dest),
		checarA11y(v, errVisual), checarRolagem(v, errVisual), checarPDFMedido(cfg.Dest, amostra),
	}
	r, err := NovoRecibo(TipoUIUX, cfg.Slug, cfg.SHA256Pacote, checks, agora())
	if err != nil {
		return Recibo{}, err
	}
	errParecer := escreverParecer(ctx, cfg, dir, &r)
	if err := GravarRecibo(dir, r); err != nil {
		return r, err
	}
	if r.Status == StatusReprovado {
		return r, errors.Join(ErrAuditoriaReprovada, errParecer)
	}
	return r, errParecer
}

func resolverAmostraPrint(dest, amostra string) string {
	if strings.TrimSpace(amostra) != "" {
		return amostra
	}
	padrao := filepath.Join(dest, "amostra-print.png")
	if info, err := os.Stat(padrao); err == nil && !info.IsDir() {
		return padrao
	}
	return ""
}

// escreverParecer grava o parecer e referencia o arquivo no recibo. Falha vira ErrParecerFalhou.
func escreverParecer(ctx context.Context, cfg ConfigUIUX, dir string, r *Recibo) error {
	if cfg.Parecer == nil {
		return nil
	}
	texto, err := cfg.Parecer(ctx, *r)
	if err == nil {
		if err = os.MkdirAll(dir, 0o755); err == nil {
			err = os.WriteFile(filepath.Join(dir, ArquivoParecer), []byte(texto), 0o600)
		}
	}
	if err != nil {
		return fmt.Errorf("%w: %v", ErrParecerFalhou, err)
	}
	r.Parecer = ArquivoParecer
	return nil
}

// visualMedido é o visual.json com as medições do web-qa: larguras, a11y (axe-core) e rolagem da página.
type visualMedido struct {
	Aprovado bool            `json:"aprovado"`
	Larguras []int           `json:"larguras"`
	Data     string          `json:"data"`
	A11y     *int            `json:"a11y_violacoes"`
	Rolagem  map[string]bool `json:"rolagem"`
}

func lerVisual(dest string) (visualMedido, error) {
	raw, err := os.ReadFile(filepath.Join(dest, "visual.json"))
	if err != nil {
		return visualMedido{}, errors.New("visual.json ausente; rode o legoloop web-qa e registre as medições")
	}
	var v visualMedido
	if err := json.Unmarshal(raw, &v); err != nil {
		return visualMedido{}, fmt.Errorf("visual.json inválido: %v", err)
	}
	return v, nil
}

func reprovado(id, detalhe string) Check {
	return Check{ID: id, Status: StatusReprovado, Detalhe: detalhe}
}

func tem(larguras []int, w int) bool {
	for _, l := range larguras {
		if l == w {
			return true
		}
	}
	return false
}

func checarVisualMedido(v visualMedido, err error) Check {
	const id = "visual-1280-390"
	switch {
	case err != nil:
		return reprovado(id, err.Error())
	case !v.Aprovado:
		return reprovado(id, "visual.json não aprovado")
	case !tem(v.Larguras, 1280) || !tem(v.Larguras, 390):
		return reprovado(id, "visual.json sem as larguras 1280 e 390")
	}
	if _, e := time.Parse(time.RFC3339, v.Data); e != nil {
		return reprovado(id, "visual.json com data fora de RFC 3339")
	}
	return Check{ID: id, Status: StatusAprovado}
}

func checarA11y(v visualMedido, err error) Check {
	const id = "a11y"
	switch {
	case err != nil:
		return reprovado(id, err.Error())
	case v.A11y == nil:
		return reprovado(id, "visual.json sem a11y_violacoes; rode o web-qa com axe-core")
	case *v.A11y != 0:
		return reprovado(id, fmt.Sprintf("axe-core achou %d violações", *v.A11y))
	}
	return Check{ID: id, Status: StatusAprovado, Detalhe: "axe-core: 0 violações"}
}

func checarRolagem(v visualMedido, err error) Check {
	const id = "sem-rolagem-pagina"
	if err != nil {
		return reprovado(id, err.Error())
	}
	for _, w := range []string{"1280", "390"} {
		rola, ok := v.Rolagem[w]
		switch {
		case !ok:
			return reprovado(id, "visual.json sem a medição de rolagem em "+w+" px")
		case rola:
			return reprovado(id, "a página rola em "+w+" px; a tela deve caber em 100dvh")
		}
	}
	return Check{ID: id, Status: StatusAprovado}
}

// checarRegrasDesign junta as regras do gate do architect (Leis 10 a 14, modais, emoji e hex) com
// AC-UI: 100dvh em algum CSS e título da página com o marcador •.
func checarRegrasDesign(dest string) Check {
	const id = "regras-design"
	var falhas []string
	for _, c := range studioarchitect.ChecagensDeDesign(dest) {
		if c.Status == "reprovado" {
			falhas = append(falhas, c.ID+": "+c.Detalhe)
		}
	}
	if !arquivoContem(dest, ".css", regexp.MustCompile(`100dvh`)) {
		falhas = append(falhas, "AC-UI-003: nenhum CSS usa 100dvh")
	}
	if !arquivoContem(dest, ".html", regexp.MustCompile(`(?is)<title>[^<]*•[^<]*</title>`)) {
		falhas = append(falhas, "AC-UI-001: <title> sem o marcador •")
	}
	if len(falhas) > 0 {
		return reprovado(id, strings.Join(falhas, "; "))
	}
	return Check{ID: id, Status: StatusAprovado}
}

// arquivoContem diz se algum arquivo de web/ com a extensão casa o padrão.
func arquivoContem(dest, ext string, re *regexp.Regexp) bool {
	achou := false
	err := filepath.WalkDir(filepath.Join(dest, "web"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || achou || filepath.Ext(p) != ext {
			return nil
		}
		if raw, e := os.ReadFile(p); e == nil {
			achou = re.Match(raw)
		}
		return nil
	})
	return err == nil && achou
}

// paresDeContraste são os pares texto e fundo que precisam de 7:1. Os quatro primeiros são obrigatórios.
func paresDeContraste() [][2]string {
	return [][2]string{
		{"text-primary", "surface-canvas"}, {"text-primary", "surface-card"},
		{"text-secondary", "surface-canvas"}, {"text-secondary", "surface-card"},
		{"brand-ink", "app-brand"}, {"app-brand-text", "surface-card"},
	}
}

// checarContraste calcula a razão WCAG de cada par de tokens.css, nos temas claro e escuro, e a grava no detalhe.
func checarContraste(dest string) Check {
	const id = "contraste-aaa"
	raw, err := os.ReadFile(filepath.Join(dest, "web", "tokens", "tokens.css"))
	if err != nil {
		return reprovado(id, "web/tokens/tokens.css ausente")
	}
	claro := tokensDoTema(string(raw), `:root`)
	escuro := map[string]string{}
	for k, v := range claro {
		escuro[k] = v
	}
	for k, v := range tokensDoTema(string(raw), `\[data-theme="dark"\]`) {
		escuro[k] = v
	}
	var linhas, falhas []string
	for _, tema := range []struct {
		nome string
		mapa map[string]string
	}{{"claro", claro}, {"escuro", escuro}} {
		l, f := paresDoTema(tema.nome, tema.mapa)
		linhas, falhas = append(linhas, l...), append(falhas, f...)
	}
	detalhe := strings.Join(linhas, "; ")
	if len(falhas) > 0 {
		return reprovado(id, strings.Join(falhas, "; ")+" | "+detalhe)
	}
	return Check{ID: id, Status: StatusAprovado, Detalhe: detalhe}
}

func paresDoTema(nome string, tokens map[string]string) (linhas, falhas []string) {
	for i, p := range paresDeContraste() {
		a, b := tokens[p[0]], tokens[p[1]]
		rotulo := nome + " " + p[0] + "/" + p[1]
		if a == "" || b == "" {
			if i < 4 {
				falhas = append(falhas, rotulo+": token ausente")
			}
			continue
		}
		r := razaoContraste(a, b)
		linha := fmt.Sprintf("%s %.2f:1", rotulo, r)
		linhas = append(linhas, linha)
		if r < 7 {
			falhas = append(falhas, linha+" abaixo de 7:1")
		}
	}
	return linhas, falhas
}

// tokensDoTema lê as cores #RRGGBB do primeiro trecho do seletor, sem o prefixo --kf-.
func tokensDoTema(css, seletor string) map[string]string {
	out := map[string]string{}
	m := regexp.MustCompile(`(?s)` + seletor + `\s*\{([^}]*)\}`).FindStringSubmatch(css)
	if m == nil {
		return out
	}
	for _, p := range regexp.MustCompile(`--kf-([a-z-]+)\s*:\s*(#[0-9a-fA-F]{6})\b`).FindAllStringSubmatch(m[1], -1) {
		out[p[1]] = p[2]
	}
	return out
}

func luminancia(cor string) float64 {
	var c [3]float64
	for i := range c {
		v, _ := strconv.ParseUint(cor[1+2*i:3+2*i], 16, 8)
		x := float64(v) / 255
		if x <= 0.03928 {
			c[i] = x / 12.92
		} else {
			c[i] = math.Pow((x+0.055)/1.055, 2.4)
		}
	}
	return 0.2126*c[0] + 0.7152*c[1] + 0.0722*c[2]
}

// razaoContraste calcula a razão de contraste WCAG entre duas cores #RRGGBB, sem depender da ordem.
func razaoContraste(a, b string) float64 {
	x, y := luminancia(a), luminancia(b)
	if x < y {
		x, y = y, x
	}
	return (x + 0.05) / (y + 0.05)
}
