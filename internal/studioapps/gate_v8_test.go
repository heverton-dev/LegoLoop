package studioapps

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidarContratoV8_AprovaAppConformeEReprovaViolacoes(t *testing.T) {
	t.Parallel()
	raiz := t.TempDir()
	criarAppV8Valido(t, raiz)

	if errs := ValidarContratoV8(raiz); len(errs) != 0 {
		t.Fatalf("esperava zero violacoes em app v8 valido, obteve: %v", errs)
	}

	// Introduz violacoes: input no header, falta HMAC e build sem windowsgui.
	htmlRuim := `<!doctype html><html><body><header><input type="search"><span class="badge-dot"></span></header></body></html>`
	if err := os.WriteFile(filepath.Join(raiz, "web", "index.html"), []byte(htmlRuim), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(raiz, "build.bat"), []byte("go build -o app.exe ./cmd/server\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	errs := ValidarContratoV8(raiz)
	if len(errs) < 4 {
		t.Fatalf("esperava ao menos 4 violacoes v8, obteve %d: %v", len(errs), errs)
	}
}

func criarAppV8Valido(t *testing.T, raiz string) {
	t.Helper()
	dirs := []string{
		filepath.Join(raiz, "web", "tokens"),
		filepath.Join(raiz, "internal", "platform", "auth"),
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	arquivos := map[string]string{
		filepath.Join(raiz, "web", "tokens", "tokens.css"): `:root {
  --kf-app-brand: #F0ABFC;
  --kf-scroll-thumb: rgba(17,24,39,0.30);
  --kf-surface-canvas: #F8F9FA;
  --kf-text-primary: #111827;
}`,
		filepath.Join(raiz, "web", "index.html"): `<!doctype html><html><body>
<header class="app-header"><button class="icon-btn"></button></header>
<footer class="app-credits"><span>Licenca MIT</span></footer>
<nav class="app-botnav"><button><svg></svg><span>Painel</span></button></nav>
</body></html>`,
		filepath.Join(raiz, "web", "styles.css"): `.app-shell { height: 100dvh; overflow: hidden; }
.drawer-body > * { flex-shrink: 0; }
::-webkit-scrollbar { width: 3px; height: 3px; }
::-webkit-scrollbar-thumb { background: var(--kf-scroll-thumb); }`,
		filepath.Join(raiz, "internal", "platform", "auth", "auth.go"): `package auth
import "crypto/hmac"
var _ = hmac.New`,
		filepath.Join(raiz, "build.bat"):       `go build -ldflags="-s -w -H=windowsgui" -o "App.exe" ./cmd/server`,
		filepath.Join(raiz, "web", "icon.ico"): "ico",
	}
	for p, c := range arquivos {
		if err := os.WriteFile(p, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
