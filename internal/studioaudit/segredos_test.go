package studioaudit

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Os valores falsos são montados em tempo de teste para não virar segredo no repositório.
func chavePrivadaFalsa() string {
	return "-----BEGIN RSA PRIVATE" + " KEY-----\nMIIBOgIBAAJBAKj34GkxFhD90vcNLYLInFEX6Ppy1tPf9Cnzj4p4WGeKLs1Pt8Qu\n-----END RSA PRIVATE" + " KEY-----\n"
}

func tokenFalso() string { return "ghp_" + strings.Repeat("a1B2", 9) }

func senhaFalsa() string { return "minhaSenhaSuperSecreta123" }

func TestChecarSegredosAchaOsPadroesSemVazarOValor(t *testing.T) {
	casos := []struct {
		nome, arq, conteudo, valor, tipo string
	}{
		{"chave privada", "internal/app/k.go", "package app\n\nconst k = `" + chavePrivadaFalsa() + "`\n", "MIIBOgIBAAJBAKj34", "chave-privada"},
		{"token github", "internal/app/t.go", "package app\n\nconst t = \"" + tokenFalso() + "\"\n", tokenFalso(), "token"},
		{"senha literal", "cmd/server/main.go", "package main\n\nvar db = map[string]string{\"password\": \"" + senhaFalsa() + "\"}\n", senhaFalsa(), "senha-literal"},
		{"chave aws", "web/app.js", "const k = 'AKIA" + "ABCDEFGHIJKLMNOP';\n", "AKIA" + "ABCDEFGHIJKLMNOP", "token"},
	}
	for _, c := range casos {
		dest := t.TempDir()
		escreverDest(t, dest, c.arq, c.conteudo)
		ch := checarSegredos(dest, "")
		if ch.ID != "segredos" || ch.Status != StatusReprovado || !strings.Contains(ch.Detalhe, c.arq+":") || !strings.Contains(ch.Detalhe, c.tipo) {
			t.Fatalf("%s: %+v", c.nome, ch)
		}
		if strings.Contains(ch.Detalhe, c.valor) {
			t.Fatalf("%s: o valor vazou no detalhe: %s", c.nome, ch.Detalhe)
		}
	}
}

func TestChecarSegredosAprovaCodigoLimpoEIgnoraExemploEBinarios(t *testing.T) {
	dest := t.TempDir()
	escreverDest(t, dest, "cmd/server/main.go", "package main\n\nfunc main() { _ = os.Getenv(\"ADMIN_PASS\") }\n")
	escreverDest(t, dest, ".env.example", "ADMIN_PASS=\"troque-esta-senha-123\"\n")
	escreverDest(t, dest, "web/logo.png", "\x00\x01PNG"+chavePrivadaFalsa())
	escreverDest(t, dest, "node_modules/x/k.js", "const k='"+tokenFalso()+"'\n")
	escreverDest(t, dest, "internal/app/a.go", "package app\n\nfunc senha(p string) bool { return p == \"\" }\n")
	if ch := checarSegredos(dest, ""); ch.Status != StatusAprovado {
		t.Fatalf("código limpo: %+v", ch)
	}
}

func zipTexto(t *testing.T, arquivos map[string]string) string {
	t.Helper()
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	for nome, c := range arquivos {
		w, err := zw.Create(nome)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(c))
	}
	_ = zw.Close()
	cam := filepath.Join(t.TempDir(), "studio-agenda.zip")
	if err := os.WriteFile(cam, b.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return cam
}

func TestChecarSegredosVarreOZip(t *testing.T) {
	zipRuim := zipTexto(t, map[string]string{"cmd/server/main.go": "package main\n\nconst t = \"" + tokenFalso() + "\"\n"})
	ch := checarSegredos(t.TempDir(), zipRuim)
	if ch.Status != StatusReprovado || !strings.Contains(ch.Detalhe, "studio-agenda.zip!cmd/server/main.go:3") || strings.Contains(ch.Detalhe, tokenFalso()) {
		t.Fatalf("segredo no zip: %+v", ch)
	}
	zipLimpo := zipTexto(t, map[string]string{"cmd/server/main.go": "package main\n"})
	if ch := checarSegredos(t.TempDir(), zipLimpo); ch.Status != StatusAprovado {
		t.Fatalf("zip limpo: %+v", ch)
	}
	if ch := checarSegredos(t.TempDir(), filepath.Join(t.TempDir(), "nao-existe.zip")); ch.Status != StatusReprovado {
		t.Fatalf("zip ausente reprova o check: %+v", ch)
	}
}

func TestChecarArquivosProibidosNoProjetoENoZip(t *testing.T) {
	dest := t.TempDir()
	escreverDest(t, dest, ".env", "X=1\n")
	escreverDest(t, dest, "certs/site.pem", "x")
	escreverDest(t, dest, "chaves/a.key", "x")
	escreverDest(t, dest, "dados/agenda_data.json", "{}")
	escreverDest(t, dest, ".env.example", "X=\n")
	ch := checarArquivosProibidos(dest, "")
	if ch.ID != "arquivos-proibidos" || ch.Status != StatusReprovado {
		t.Fatalf("proibidos: %+v", ch)
	}
	for _, quer := range []string{".env", "certs/site.pem", "chaves/a.key", "dados/agenda_data.json"} {
		if !strings.Contains(ch.Detalhe, quer) {
			t.Fatalf("detalhe sem %s: %s", quer, ch.Detalhe)
		}
	}
	if strings.Contains(ch.Detalhe, ".env.example") {
		t.Fatalf(".env.example é permitido: %s", ch.Detalhe)
	}
	zipRuim := zipTexto(t, map[string]string{"studio/.env": "X=1", "ok.txt": "x"})
	if ch := checarArquivosProibidos(t.TempDir(), zipRuim); ch.Status != StatusReprovado || !strings.Contains(ch.Detalhe, "studio-agenda.zip!studio/.env") {
		t.Fatalf("proibido no zip: %+v", ch)
	}
	if ch := checarArquivosProibidos(t.TempDir(), ""); ch.Status != StatusAprovado {
		t.Fatalf("projeto limpo: %+v", ch)
	}
	if ch := checarArquivosProibidos(t.TempDir(), filepath.Join(t.TempDir(), "nao-existe.zip")); ch.Status != StatusReprovado {
		t.Fatalf("zip ausente: %+v", ch)
	}
}
