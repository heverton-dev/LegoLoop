package studiocaderno

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Prova o caderno num navegador real: alternador Desktop e Mobile, lightbox com Esc, painel de auditoria, prompt,
// localStorage por rodada, cópia com fallback de file://, grade 1fr 1fr com gap de 20px e página sem rolagem.
// Sem Node, sem o Playwright de tools/webqa ou sem Chrome, o teste é ignorado.
func TestCadernoInterativoNoNavegadorReal(t *testing.T) {
	raiz, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(raiz, "tools", "webqa", "node_modules", "playwright", "index.mjs")); err != nil {
		t.Skip("playwright de tools/webqa ausente")
	}
	node, err := lookPathNode()
	if err != nil {
		t.Skip("node ausente")
	}
	chrome, err := NavegadorReal()
	if err != nil {
		t.Skip("Chrome ausente")
	}
	dest := appDeTeste(t)
	cadernoGerado(t, dest)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	caderno := filepath.Join(dest, filepath.FromSlash(ArquivoCaderno))
	out, err := exec.CommandContext(ctx, node, filepath.Join("testdata", "interacao.mjs"), caderno, raiz, chrome).CombinedOutput()
	if err != nil {
		t.Fatalf("o caderno falhou no navegador: %v\n%s", err, out)
	}
	contem(t, string(out), "interacao ok")
}
