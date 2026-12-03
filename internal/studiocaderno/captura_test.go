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
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestMain deixa o binário de teste fazer o papel do navegador: ChromeHeadless roda o próprio teste com
// CADERNO_CHROME_FALSO e os argumentos de captura, e o modo escolhe o que acontece.
func TestMain(m *testing.M) {
	if modo := os.Getenv("CADERNO_CHROME_FALSO"); modo != "" {
		os.Exit(chromeFalso(modo, os.Args[1:]))
	}
	os.Exit(m.Run())
}

func chromeFalso(modo string, args []string) int {
	destino := ""
	for _, a := range args {
		if v, ok := strings.CutPrefix(a, "--screenshot="); ok {
			destino = v
		}
	}
	switch modo {
	case "ok", "ok-saida1":
		var b bytes.Buffer
		if png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2, 2))) != nil || os.WriteFile(destino, b.Bytes(), 0o600) != nil {
			return 3
		}
		if modo == "ok-saida1" {
			return 1
		}
		return 0
	case "png-ruim":
		if os.WriteFile(destino, []byte("lixo"), 0o600) != nil {
			return 3
		}
		return 0
	case "lento":
		time.Sleep(10 * time.Second)
	}
	return 1
}

func TestChromeHeadlessComNavegadorFalso(t *testing.T) {
	casos := []struct {
		modo, erro string
	}{
		{"ok", ""},
		{"ok-saida1", ""}, // saída diferente de zero com PNG válido: vale o arquivo
		{"falha", "falhou"},
		{"png-ruim", "PNG inválido"},
	}
	for _, c := range casos {
		t.Run(c.modo, func(t *testing.T) {
			t.Setenv("CADERNO_CHROME_FALSO", c.modo)
			destino := filepath.Join(t.TempDir(), "p.png")
			err := ChromeHeadless(os.Args[0])(context.Background(), "http://127.0.0.1:1/", 1280, 800, destino)
			switch {
			case c.erro == "" && err != nil:
				t.Fatalf("não deveria falhar: %v", err)
			case c.erro != "" && (err == nil || !strings.Contains(err.Error(), c.erro)):
				t.Fatalf("esperava erro com %q: %v", c.erro, err)
			}
		})
	}
}

func TestChromeHeadlessRespeitaOPrazo(t *testing.T) {
	t.Setenv("CADERNO_CHROME_FALSO", "lento")
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	ini := time.Now()
	err := ChromeHeadless(os.Args[0])(ctx, "http://127.0.0.1:1/", 390, 844, filepath.Join(t.TempDir(), "p.png"))
	if err == nil || !strings.Contains(err.Error(), "prazo") || time.Since(ini) > 5*time.Second {
		t.Fatalf("o prazo deve cortar a captura: %v em %v", err, time.Since(ini))
	}
}

func TestChromeHeadlessSemExecutavel(t *testing.T) {
	err := ChromeHeadless(filepath.Join(t.TempDir(), "nao-existe"))(context.Background(), "http://x/", 1, 1, filepath.Join(t.TempDir(), "p.png"))
	if err == nil {
		t.Fatal("executável ausente deve falhar")
	}
}

func TestArgsDoChromeNaoTocamNaSessaoDoUsuario(t *testing.T) {
	args := strings.Join(argsChrome("/tmp/perfil", 1280, 800, "/tmp/x.png", "http://127.0.0.1:9/"), " ")
	for _, quer := range []string{"--headless=new", "--user-data-dir=/tmp/perfil", "--window-size=1280,800", "--screenshot=/tmp/x.png"} {
		if !strings.Contains(args, quer) {
			t.Fatalf("faltou %s em %s", quer, args)
		}
	}
	if strings.Contains(args, "9222") || strings.Contains(args, "remote-debugging") {
		t.Fatalf("a captura nunca usa a porta 9222: %s", args)
	}
}

func TestLocalizarChrome(t *testing.T) {
	nada := func(string) string { return "" }
	naoAcha := func(string) (string, error) { return "", errors.New("não achou") }
	nunca := func(string) bool { return false }
	if _, err := LocalizarChrome(nada, nunca, naoAcha); !errors.Is(err, ErrSemNavegador) {
		t.Fatalf("sem navegador: %v", err)
	}
	amb := func(k string) string {
		return map[string]string{"CHROME_PATH": "/x/meu-chrome", "ProgramFiles": "/pf"}[k]
	}
	if p, err := LocalizarChrome(amb, func(p string) bool { return p == "/x/meu-chrome" }, naoAcha); err != nil || p != "/x/meu-chrome" {
		t.Fatalf("CHROME_PATH tem prioridade: %q %v", p, err)
	}
	chrome := filepath.Join("/pf", "Google", "Chrome", "Application", "chrome.exe")
	if p, err := LocalizarChrome(amb, func(p string) bool { return p == chrome }, naoAcha); err != nil || p != chrome {
		t.Fatalf("pasta padrão: %q %v", p, err)
	}
	edge := filepath.Join("/pf", "Microsoft", "Edge", "Application", "msedge.exe")
	if p, err := LocalizarChrome(amb, func(p string) bool { return p == edge }, naoAcha); err != nil || p != edge {
		t.Fatalf("Edge como último recurso: %q %v", p, err)
	}
	noPath := func(n string) (string, error) {
		if n == "chromium" {
			return "/usr/bin/chromium", nil
		}
		return "", errors.New("não achou")
	}
	if p, err := LocalizarChrome(nada, nunca, noPath); err != nil || p != "/usr/bin/chromium" {
		t.Fatalf("PATH: %q %v", p, err)
	}
}

func TestNavegadorRealNaoPanica(t *testing.T) {
	if p, err := NavegadorReal(); err == nil && p == "" {
		t.Fatal("navegador achado deve trazer o caminho")
	} else if err != nil && !errors.Is(err, ErrSemNavegador) {
		t.Fatalf("erro inesperado: %v", err)
	}
}

func TestAguardarApp(t *testing.T) {
	srv := httptest.NewServer(http.RedirectHandler("/outro", http.StatusFound))
	if err := aguardarApp(context.Background(), srv.URL, 3, time.Millisecond); err != nil {
		t.Fatalf("qualquer resposta HTTP basta, até redirecionamento: %v", err)
	}
	srv.Close()
	if err := aguardarApp(context.Background(), srv.URL, 2, time.Millisecond); err == nil || !strings.Contains(err.Error(), "não respondeu") {
		t.Fatalf("servidor fechado: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := aguardarApp(ctx, srv.URL, 5, time.Hour); !errors.Is(err, context.Canceled) {
		t.Fatalf("contexto cancelado: %v", err)
	}
	if err := aguardarApp(context.Background(), "http://a b", 1, time.Millisecond); err == nil {
		t.Fatal("URL inválida deve falhar")
	}
}

func TestPngValidoEComoURI(t *testing.T) {
	dir := t.TempDir()
	bom := filepath.Join(dir, "ok.png")
	if err := os.WriteFile(bom, pngDeTeste(t), 0o600); err != nil {
		t.Fatal(err)
	}
	uri, err := pngComoURI(bom)
	if err != nil || !strings.HasPrefix(uri, "data:image/png;base64,") {
		t.Fatalf("uri: %.30s %v", uri, err)
	}
	cortado := filepath.Join(dir, "cortado.png")
	if err := os.WriteFile(cortado, pngDeTeste(t)[:20], 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := pngComoURI(cortado); err == nil {
		t.Fatal("PNG cortado não entra no caderno")
	}
	if _, err := pngComoURI(filepath.Join(dir, "nao-existe.png")); err == nil {
		t.Fatal("arquivo ausente deve falhar")
	}
	if aparar(strings.Repeat("x", 400)) == strings.Repeat("x", 400) || aparar("  curto ") != "curto" {
		t.Fatal("aparar corta o texto longo e limpa o curto")
	}
}
