package studioaudit

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func escreverDest(t *testing.T, dest, rel, conteudo string) {
	t.Helper()
	cam := filepath.Join(dest, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(cam), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cam, []byte(conteudo), 0o600); err != nil {
		t.Fatal(err)
	}
}

const tokensBons = `:root {
  --kf-surface-canvas: #F8F9FA;
  --kf-surface-card: #FFFFFF;
  --kf-text-primary: #111827;
  --kf-text-secondary: #4B5563;
  --kf-app-brand: #CBD5E1;
  --kf-brand-ink: #111827;
  --kf-app-brand-text: #111827;
  --kf-scroll-thumb: rgba(17, 24, 39, 0.30);
}
[data-theme="dark"] {
  --kf-surface-canvas: #09090b;
  --kf-surface-card: #18181b;
  --kf-text-primary: #fafafa;
  --kf-text-secondary: #b0b0b8;
  --kf-app-brand-text: #CBD5E1;
  --kf-scroll-thumb: rgba(250, 250, 250, 0.30);
}
`

const visualBom = `{"aprovado": true, "larguras": [1280, 390], "data": "2026-12-02T10:00:00Z", "a11y_violacoes": 0, "rolagem": {"1280": false, "390": false}}`

func projetoUIUX(t *testing.T) ConfigUIUX {
	t.Helper()
	dest := t.TempDir()
	escreverDest(t, dest, "web/index.html", "<!doctype html><title>Studio Agenda • Agenda</title><body><main>ok</main></body>\n")
	escreverDest(t, dest, "web/app.css", "html, body { height: 100dvh; overflow: hidden }\n")
	escreverDest(t, dest, "web/tokens/tokens.css", tokensBons)
	escreverDest(t, dest, "visual.json", visualBom)
	return ConfigUIUX{Dest: dest, DirRecibos: filepath.Join(dest, "auditoria"), Slug: "agenda", SHA256Pacote: shaA, Agora: func() time.Time { return agoraTeste }}
}

func statusDe(r Recibo, id string) string {
	for _, c := range r.Checks {
		if c.ID == id {
			return c.Status
		}
	}
	return "ausente"
}

// AC-E06.1: os seis checks, recibo gravado com o SHA-256 do pacote.
func TestRodarUIUXAprovaProjetoLimpoEGravaORecibo(t *testing.T) {
	cfg := projetoUIUX(t)
	r, err := RodarUIUX(context.Background(), cfg)
	if err != nil || r.Status != StatusAprovado {
		t.Fatalf("projeto limpo: %+v %v", r, err)
	}
	quer := []string{"visual-1280-390", "contraste-aaa", "regras-design", "a11y", "sem-rolagem-pagina", "pdf-cinza-medido"}
	if len(r.Checks) != len(quer) {
		t.Fatalf("checks: %+v", r.Checks)
	}
	for i, id := range quer {
		if r.Checks[i].ID != id {
			t.Fatalf("check %d: esperava %s, obteve %s", i, id, r.Checks[i].ID)
		}
	}
	if statusDe(r, "pdf-cinza-medido") != StatusDispensado {
		t.Fatalf("app sem PDF dispensa o check: %+v", r.Checks)
	}
	got, err := LerRecibo(cfg.DirRecibos, TipoUIUX)
	if err != nil || got.SHA256Pacote != shaA || got.Slug != "agenda" || got.Status != StatusAprovado {
		t.Fatalf("recibo em disco: %+v %v", got, err)
	}
}

func TestRodarUIUXUsaAmostraPrintPadraoQuandoVazia(t *testing.T) {
	cfg := projetoUIUX(t)
	escreverDest(t, cfg.Dest, "web/print.css", "@media print { body { color: var(--kf-pdf-ink); } }\n")
	if err := os.WriteFile(filepath.Join(cfg.Dest, "amostra-print.png"), amostraPNG(100, 100, nil), 0o600); err != nil {
		t.Fatal(err)
	}
	r, err := RodarUIUX(context.Background(), cfg)
	if err != nil || r.Status != StatusAprovado {
		t.Fatalf("deveria usar amostra-print.png padrão: %+v %v", r, err)
	}
}

func TestRodarUIUXContrasteGravaAsRazoes(t *testing.T) {
	r, err := RodarUIUX(context.Background(), projetoUIUX(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range r.Checks {
		if c.ID == "contraste-aaa" && (!strings.Contains(c.Detalhe, "claro text-primary/surface-canvas") || !strings.Contains(c.Detalhe, "escuro text-secondary/surface-card") || !strings.Contains(c.Detalhe, ":1")) {
			t.Fatalf("a razão de cada par entra no detalhe: %s", c.Detalhe)
		}
	}
}

func TestRodarUIUXCadaDefeitoReprovaSoOCheckDele(t *testing.T) {
	casos := []struct {
		nome, id string
		muda     func(t *testing.T, c ConfigUIUX)
	}{
		{"visual sem 390", "visual-1280-390", func(t *testing.T, c ConfigUIUX) {
			escreverDest(t, c.Dest, "visual.json", strings.Replace(visualBom, "[1280, 390]", "[1280]", 1))
		}},
		{"visual ausente", "visual-1280-390+a11y+sem-rolagem-pagina", func(t *testing.T, c ConfigUIUX) { _ = os.Remove(filepath.Join(c.Dest, "visual.json")) }},
		{"visual não aprovado", "visual-1280-390", func(t *testing.T, c ConfigUIUX) {
			escreverDest(t, c.Dest, "visual.json", strings.Replace(visualBom, "true", "false", 1))
		}},
		{"contraste fraco", "contraste-aaa", func(t *testing.T, c ConfigUIUX) {
			escreverDest(t, c.Dest, "web/tokens/tokens.css", strings.Replace(tokensBons, "--kf-text-secondary: #4B5563", "--kf-text-secondary: #9CA3AF", 1))
		}},
		{"secundário escuro abaixo de 7", "contraste-aaa", func(t *testing.T, c ConfigUIUX) {
			escreverDest(t, c.Dest, "web/tokens/tokens.css", strings.Replace(tokensBons, "#b0b0b8", "#a1a1aa", 1))
		}},
		{"tokens ausentes", "contraste-aaa", func(t *testing.T, c ConfigUIUX) { _ = os.Remove(filepath.Join(c.Dest, "web/tokens/tokens.css")) }},
		{"badge no cabeçalho", "regras-design", func(t *testing.T, c ConfigUIUX) {
			escreverDest(t, c.Dest, "web/index.html", "<title>Studio A • B</title><header><span class=\"badge\">x</span></header>\n")
		}},
		{"sem 100dvh", "regras-design", func(t *testing.T, c ConfigUIUX) { escreverDest(t, c.Dest, "web/app.css", "body { height: 100vh }\n") }},
		{"título sem bolinha", "regras-design", func(t *testing.T, c ConfigUIUX) {
			escreverDest(t, c.Dest, "web/index.html", "<title>Studio Agenda</title>\n")
		}},
		{"a11y com violação", "a11y", func(t *testing.T, c ConfigUIUX) {
			escreverDest(t, c.Dest, "visual.json", strings.Replace(visualBom, `"a11y_violacoes": 0`, `"a11y_violacoes": 2`, 1))
		}},
		{"a11y sem medição", "a11y", func(t *testing.T, c ConfigUIUX) {
			escreverDest(t, c.Dest, "visual.json", strings.Replace(visualBom, `, "a11y_violacoes": 0`, "", 1))
		}},
		{"página rola no mobile", "sem-rolagem-pagina", func(t *testing.T, c ConfigUIUX) {
			escreverDest(t, c.Dest, "visual.json", strings.Replace(visualBom, `"390": false`, `"390": true`, 1))
		}},
		{"sem medição de rolagem", "sem-rolagem-pagina", func(t *testing.T, c ConfigUIUX) {
			escreverDest(t, c.Dest, "visual.json", strings.Replace(visualBom, `, "rolagem": {"1280": false, "390": false}`, "", 1))
		}},
		{"PDF sem amostra", "pdf-cinza-medido", func(t *testing.T, c ConfigUIUX) {
			escreverDest(t, c.Dest, "web/print.css", "@media print { a { color: var(--kf-pdf-ink) } }\n")
		}},
	}
	for _, c := range casos {
		cfg := projetoUIUX(t)
		c.muda(t, cfg)
		r, err := RodarUIUX(context.Background(), cfg)
		if !errors.Is(err, ErrAuditoriaReprovada) || r.Status != StatusReprovado {
			t.Fatalf("%s: esperava reprovado: %+v %v", c.nome, r, err)
		}
		for _, ch := range r.Checks {
			if quer := strings.Contains("+"+c.id+"+", "+"+ch.ID+"+"); quer != (ch.Status == StatusReprovado) {
				t.Fatalf("%s: check %s com status %s", c.nome, ch.ID, ch.Status)
			}
		}
		if got, e := LerRecibo(cfg.DirRecibos, TipoUIUX); e != nil || got.Status != StatusReprovado {
			t.Fatalf("%s: recibo reprovado também é gravado: %+v %v", c.nome, got, e)
		}
	}
}

func TestRodarUIUXRecusaConfigInvalida(t *testing.T) {
	cfg := projetoUIUX(t)
	cfg.Slug = "Agenda"
	if _, err := RodarUIUX(context.Background(), cfg); !errors.Is(err, ErrReciboInvalido) {
		t.Fatalf("slug inválido: %v", err)
	}
	cfg = projetoUIUX(t)
	cfg.SHA256Pacote = "curto"
	if _, err := RodarUIUX(context.Background(), cfg); !errors.Is(err, ErrReciboInvalido) {
		t.Fatalf("sha inválido: %v", err)
	}
	cfg = projetoUIUX(t)
	cfg.Agora = nil
	if r, err := RodarUIUX(context.Background(), cfg); err != nil || r.CriadoEm == "" {
		t.Fatalf("relógio padrão: %+v %v", r, err)
	}
}

// AC-E06.3: o parecer informa e nunca muda o status do recibo.
func TestParecerNaoMudaOStatusDoRecibo(t *testing.T) {
	negativo := func(context.Context, Recibo) (string, error) { return "# Parecer\nUX ruim: nada funciona.\n", nil }
	positivo := func(context.Context, Recibo) (string, error) { return "# Parecer\nUX excelente.\n", nil }
	cfg := projetoUIUX(t)
	cfg.Parecer = negativo
	r, err := RodarUIUX(context.Background(), cfg)
	if err != nil || r.Status != StatusAprovado || r.Parecer != "UIUX_PARECER.md" {
		t.Fatalf("parecer negativo, recibo aprovado: %+v %v", r, err)
	}
	if raw, err := os.ReadFile(filepath.Join(cfg.DirRecibos, "UIUX_PARECER.md")); err != nil || !strings.Contains(string(raw), "UX ruim") {
		t.Fatalf("arquivo do parecer: %v %s", err, raw)
	}
	cfg2 := projetoUIUX(t)
	escreverDest(t, cfg2.Dest, "visual.json", strings.Replace(visualBom, `"390": false`, `"390": true`, 1))
	cfg2.Parecer = positivo
	r2, err := RodarUIUX(context.Background(), cfg2)
	if !errors.Is(err, ErrAuditoriaReprovada) || r2.Status != StatusReprovado || r2.Parecer != "UIUX_PARECER.md" {
		t.Fatalf("parecer positivo, recibo reprovado: %+v %v", r2, err)
	}
}

func TestParecerQueFalhaNaoDerrubaOReciboEFicaRegistrado(t *testing.T) {
	cfg := projetoUIUX(t)
	cfg.Parecer = func(context.Context, Recibo) (string, error) { return "", errors.New("llm fora do ar") }
	r, err := RodarUIUX(context.Background(), cfg)
	if !errors.Is(err, ErrParecerFalhou) || r.Status != StatusAprovado || r.Parecer != "" {
		t.Fatalf("falha do parecer: %+v %v", r, err)
	}
	if got, e := LerRecibo(cfg.DirRecibos, TipoUIUX); e != nil || got.Status != StatusAprovado {
		t.Fatalf("o recibo segue gravado: %+v %v", got, e)
	}
}

func TestRazaoDeContrasteWCAG(t *testing.T) {
	if r := razaoContraste("#000000", "#FFFFFF"); r < 20.99 || r > 21.01 {
		t.Fatalf("preto sobre branco é 21:1: %f", r)
	}
	if a, b := razaoContraste("#111827", "#F8F9FA"), razaoContraste("#F8F9FA", "#111827"); a != b || a < 15 {
		t.Fatalf("a razão não depende da ordem: %f %f", a, b)
	}
}
