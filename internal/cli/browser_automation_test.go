package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/browser"
)

func prepararLocalStateTeste(t *testing.T, home string) {
	t.Helper()
	perfilDir := filepath.Join(home, ".legoloop", "chrome-profile")
	if err := os.MkdirAll(perfilDir, 0o755); err != nil {
		t.Fatalf("mkdir perfil: %v", err)
	}
	localState := `{
  "profile": {
    "info_cache": {
      "Profile 4": {"name": "Claudia", "user_name": "claudia@exemplo.com"},
      "Default": {"name": "Ana", "user_name": "ana@exemplo.com"}
    }
  }
}`
	if err := os.WriteFile(filepath.Join(perfilDir, "Local State"), []byte(localState), 0o600); err != nil {
		t.Fatalf("gravar Local State: %v", err)
	}
}

func TestBrowserAutomationVerboRegistrado(t *testing.T) {
	if !slices.Contains(Verbos(), "browser-automation") {
		t.Fatalf("esperava 'browser-automation' em Verbos()")
	}
}

func TestBrowserAutomationListarESelecionarEAtual(t *testing.T) {
	home := t.TempDir()
	prepararLocalStateTeste(t, home)

	var out, errBuf bytes.Buffer
	code := Run(context.Background(), []string{"browser-automation", "atual"}, Deps{Home: home, Stdout: &out, Stderr: &errBuf})
	if code != 0 || !strings.Contains(out.String(), "Default") {
		t.Fatalf("atual inicial: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	code = Run(context.Background(), []string{"browser-automation", "selecionar", "--perfil", "claudia", "--json"}, Deps{Home: home, Stdout: &out, Stderr: &errBuf})
	if code != 0 {
		t.Fatalf("selecionar: code=%d err=%q", code, errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	code = Run(context.Background(), []string{"browser-automation", "listar", "--json"}, Deps{Home: home, Stdout: &out, Stderr: &errBuf})
	if code != 0 {
		t.Fatalf("listar json: code=%d err=%q", code, errBuf.String())
	}
	var payload struct {
		PerfilAtivo string                `json:"perfil_ativo"`
		Perfis      []browser.PerfilConta `json:"perfis"`
	}
	if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
		t.Fatalf("json listar invalido: %v", err)
	}
	if payload.PerfilAtivo != "Profile 4" || len(payload.Perfis) != 2 || payload.Perfis[0].Nome != "Ana" || !payload.Perfis[1].Ativo {
		t.Fatalf("payload inesperado: %+v", payload)
	}

	out.Reset()
	code = Run(context.Background(), []string{"browser-automation", "atual", "--json"}, Deps{Home: home, Stdout: &out, Stderr: &errBuf})
	if code != 0 || !strings.Contains(out.String(), "Profile 4") {
		t.Fatalf("atual json: code=%d out=%q", code, out.String())
	}
}

func TestBrowserAutomationListarSemLocalState(t *testing.T) {
	home := t.TempDir()
	var out, errBuf bytes.Buffer
	code := Run(context.Background(), []string{"browser-automation", "listar"}, Deps{Home: home, Stdout: &out, Stderr: &errBuf})
	if code != 0 || !strings.Contains(out.String(), "Nenhuma conta encontrada") {
		t.Fatalf("esperava orientacao sem erro fatal: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}
}

func TestBrowserAutomationAbrirEVerificar(t *testing.T) {
	home := t.TempDir()
	prepararLocalStateTeste(t, home)

	var aberto browser.OpcoesAbertura
	var out, errBuf bytes.Buffer
	deps := Deps{
		Home:   home,
		Stdout: &out,
		Stderr: &errBuf,
		BrowserAutomation: &BrowserAutomationDeps{
			AbrirPersistente: func(_ context.Context, opts browser.OpcoesAbertura) error {
				aberto = opts
				return nil
			},
			VerificarSessao: func(_ context.Context, opts browser.OpcoesVerificacao) (browser.ReciboSessao, error) {
				return browser.ReciboSessao{
					SchemaVersion:   browser.SchemaReciboSessao,
					PerfilDiretorio: opts.PerfilDiretorio,
					PerfilNome:      opts.PerfilNome,
					Porta:           opts.Porta,
					URLVerificada:   opts.URLAlvo,
					Autenticado:     true,
					Status:          "pronto",
				}, nil
			},
		},
	}

	code := Run(context.Background(), []string{"browser-automation", "abrir", "--perfil", "Claudia", "--porta", "9333", "--url", "https://gemini.google.com/app", "--json"}, deps)
	if code != 0 || aberto.PerfilDiretorio != "Profile 4" || aberto.Porta != 9333 {
		t.Fatalf("abrir: code=%d opts=%+v err=%q", code, aberto, errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	code = Run(context.Background(), []string{"browser-automation", "verificar", "--perfil", "Claudia", "--saida", t.TempDir(), "--json"}, deps)
	if code != 0 {
		t.Fatalf("verificar: code=%d err=%q", code, errBuf.String())
	}
	var rec browser.ReciboSessao
	if err := json.Unmarshal(out.Bytes(), &rec); err != nil || !rec.Autenticado || rec.Status != "pronto" {
		t.Fatalf("recibo verificar invalido: err=%v rec=%+v", err, rec)
	}
}

func TestBrowserAutomationVerificarBloqueadoEErrosUso(t *testing.T) {
	home := t.TempDir()
	prepararLocalStateTeste(t, home)

	var out, errBuf bytes.Buffer
	deps := Deps{
		Home:   home,
		Stdout: &out,
		Stderr: &errBuf,
		BrowserAutomation: &BrowserAutomationDeps{
			VerificarSessao: func(_ context.Context, opts browser.OpcoesVerificacao) (browser.ReciboSessao, error) {
				return browser.ReciboSessao{
					SchemaVersion: browser.SchemaReciboSessao,
					Porta:         opts.Porta,
					Autenticado:   false,
					Status:        "login_necessario",
				}, browser.ErrSessaoBloqueada
			},
		},
	}
	code := Run(context.Background(), []string{"browser-automation", "verificar", "--json"}, deps)
	if code != 1 || !strings.Contains(out.String(), "login_necessario") || !strings.Contains(errBuf.String(), "login humano") {
		t.Fatalf("verificar bloqueado: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	if c := Run(context.Background(), []string{"browser-automation", "selecionar", "--perfil", "inexistente"}, Deps{Home: home, Stdout: &out, Stderr: &errBuf}); c != 1 {
		t.Fatalf("esperava exit 1 para perfil inexistente, obteve %d", c)
	}
	if c := Run(context.Background(), []string{"browser-automation", "selecionar"}, Deps{Home: home, Stdout: &out, Stderr: &errBuf}); c != 2 {
		t.Fatalf("esperava exit 2 sem --perfil, obteve %d", c)
	}
	if c := Run(context.Background(), []string{"browser-automation", "desconhecido"}, Deps{Home: home, Stdout: &out, Stderr: &errBuf}); c != 2 {
		t.Fatalf("esperava exit 2 para subacao invalida, obteve %d", c)
	}
	if c := Run(context.Background(), []string{"browser-automation"}, Deps{Home: home, Stdout: &out, Stderr: &errBuf}); c != 2 {
		t.Fatalf("esperava exit 2 sem subacao, obteve %d", c)
	}
}
