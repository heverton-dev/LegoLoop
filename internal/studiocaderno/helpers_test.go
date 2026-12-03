package studiocaderno

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const tokensDeTeste = `/* tokens do app de teste */
:root {
  --kf-surface-canvas: #F8F9FA;
  --kf-surface-card: #FFFFFF;
  --kf-text-primary: #111827;
  --kf-text-secondary: #4B5563;
  --kf-app-brand: var(--app-unique-brand);
  --app-unique-brand: #CBD5E1;
  --kf-brand-ink: #111827;
  --kf-app-brand-text: #111827;
}
[data-theme="dark"] {
  --kf-surface-canvas: #09090b;
  --kf-surface-card: #18181b;
  --kf-text-primary: #fafafa;
  --kf-text-secondary: #b0b0b8;
  --kf-app-brand-text: #CBD5E1;
}
@media print {
  :root, [data-theme="dark"] { --kf-text-primary: #7F7F7F; --kf-surface-card: #808080; }
}
`

const indexDeTeste = `<!doctype html><html><head><title>Studio Teste</title>
<link rel="stylesheet" href="/tokens/tokens.css"><link rel="stylesheet" href="/app.css">
<link rel="icon" href="/favicon.svg"></head><body>
<a href="#conteudo">Pular</a>
<nav><a href="#/relatorios">Relatórios</a><a href="#/relatorios">de novo</a><button data-route="config">Config</button>
<a href="https://exemplo.com/x.css">fora</a></nav>
<main id="conteudo"></main>
<script src="/widget.js"></script><script src="/app.js"></script></body></html>`

// conteudoDoZipDeTeste tem SHA-256 conhecido: o teste confere o valor, não só o formato.
const (
	conteudoDoZipDeTeste = "pacote de teste"
	somaDoZipDeTeste     = "de090c621a8cb6a1cc17d3b07e9ff58c71a0609aef99c171854e51a8e40fd1bc"
)

const gateAprovado = `{"slug":"teste","checks":[{"id":"go-vet","status":"aprovado"},{"id":"go-test-race","status":"aprovado"}],"status":"aprovado"}`

func escrever(t *testing.T, base, rel, conteudo string) {
	t.Helper()
	p := filepath.Join(base, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
}

// appDeTeste cria um app mínimo: 6 rotas, tokens AAA, gate aprovado e logo próprio.
func appDeTeste(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	escrever(t, dir, "web/index.html", indexDeTeste)
	escrever(t, dir, "web/sobre.html", "<html><head><title>Sobre "+travessao+" Teste</title></head><body>sobre</body></html>")
	escrever(t, dir, "web/ajuda.html", "<html><body>ajuda</body></html>")
	escrever(t, dir, "web/tokens/tokens.css", tokensDeTeste)
	escrever(t, dir, "web/app.css", "body { margin: 0; }")
	escrever(t, dir, "web/app.js", "const a = '<a href=\"#/vendas\">v</a>';")
	escrever(t, dir, "web/widget.js", "const w = '<a href=\"#/fora\">x</a>';")
	escrever(t, dir, "web/favicon.svg", `<?xml version="1.0"?><svg viewBox="0 0 8 8"><circle cx="4" cy="4" r="3"/></svg>`)
	escrever(t, dir, "studio-app.json", `{"slug":"studio-teste","name":"Studio Teste"}`)
	escrever(t, dir, "gate.json", gateAprovado)
	escrever(t, dir, "studio-teste.zip", conteudoDoZipDeTeste)
	return dir
}

func pngDeTeste(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// servidorDeTeste serve web/ do app por httptest, no lugar de compilar e subir o binário.
func servidorDeTeste() Servidor {
	return func(_ context.Context, dest, _ string) (string, func(), error) {
		srv := httptest.NewServer(http.FileServer(http.Dir(filepath.Join(dest, "web"))))
		return srv.URL, srv.Close, nil
	}
}

// capturadorDeTeste grava um PNG válido e anota as URLs pedidas. falhar decide quais capturas quebram.
func capturadorDeTeste(t *testing.T, urls *[]string, falhar func(url string, largura int) bool) Capturador {
	t.Helper()
	img := pngDeTeste(t)
	return func(_ context.Context, url string, largura, _ int, destino string) error {
		*urls = append(*urls, url)
		if falhar != nil && falhar(url, largura) {
			return errors.New("falha simulada")
		}
		return os.WriteFile(destino, img, 0o600)
	}
}

func depsDeTeste(t *testing.T, urls *[]string, falhar func(string, int) bool) Deps {
	t.Helper()
	return Deps{
		Servir:   servidorDeTeste(),
		Capturar: capturadorDeTeste(t, urls, falhar),
		Agora:    func() time.Time { return time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC) },
	}
}

// cadernoGerado gera o caderno do app de teste e devolve a pasta e o HTML.
func cadernoGerado(t *testing.T, dest string) string {
	t.Helper()
	var urls []string
	if _, err := Gerar(context.Background(), Config{Dest: dest, Slug: "teste", Onda: "onda-x"}, depsDeTeste(t, &urls, nil)); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dest, filepath.FromSlash(ArquivoCaderno)))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func lookPathNode() (string, error) { return exec.LookPath("node") }

func runNode(node, arquivo string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, node, "--check", arquivo).CombinedOutput()
	return string(out), err
}

func contem(t *testing.T, texto string, trechos ...string) {
	t.Helper()
	for _, tr := range trechos {
		if !strings.Contains(texto, tr) {
			t.Fatalf("esperava %q em:\n%s", tr, texto)
		}
	}
}
