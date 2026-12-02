package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/browser"
)

func homeComContas(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	dir := browser.PerfilPadrao(home)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	ls := `{"profile":{"info_cache":{"Default":{"name":"Principal","user_name":"p@x.org"},"Profile 1":{"name":"Claudia","user_name":"c@x.org"}}}}`
	if err := os.WriteFile(filepath.Join(dir, "Local State"), []byte(ls), 0o600); err != nil {
		t.Fatal(err)
	}
	return home
}

func rodarCardapio(t *testing.T, home string, args ...string) (int, string, string) {
	t.Helper()
	var out, errBuf bytes.Buffer
	code := cmdStudioApps(context.Background(), append([]string{"cardapio"}, args...), Deps{Home: home, Stdout: &out, Stderr: &errBuf})
	return code, out.String(), errBuf.String()
}

func TestStudioAppsCardapioRegistrarGravaEMantemEstadoDoNavegador(t *testing.T) {
	home := homeComContas(t)
	if err := browser.SalvarEstado(home, browser.EstadoNavegador{PerfilDiretorio: "Default", PerfilNome: "Principal", Porta: 9222, AtualizadoEm: "2026-01-01T00:00:00Z"}); err != nil {
		t.Fatal(err)
	}
	antes, _ := os.ReadFile(browser.CaminhoEstado(home))
	code, out, errOut := rodarCardapio(t, home, "registrar", "--conta", "Claudia", "--chat", "chatgpt", "--plano", "Plus")
	if code != 0 || !strings.Contains(out, "Profile 1@chatgpt") {
		t.Fatalf("registrar: code=%d out=%s err=%s", code, out, errOut)
	}
	c, err := browser.CarregarCardapio(home)
	if err != nil || len(c.Pares) != 1 || c.Pares[0].Plano != "Plus" || c.Pares[0].ContaNome != "Claudia" {
		t.Fatalf("cardápio gravado: %+v %v", c, err)
	}
	if depois, _ := os.ReadFile(browser.CaminhoEstado(home)); string(depois) != string(antes) {
		t.Fatal("browser_state.json deve ficar byte a byte igual")
	}
}

func TestStudioAppsCardapioRegistrarContaForaDaListaNaoGrava(t *testing.T) {
	home := homeComContas(t)
	code, _, errOut := rodarCardapio(t, home, "registrar", "--conta", "Fantasma", "--chat", "chatgpt")
	if code != 1 || !strings.Contains(errOut, "perfil nao encontrado") {
		t.Fatalf("conta ausente: code=%d err=%s", code, errOut)
	}
	if _, err := os.Stat(browser.CaminhoCardapio(home)); !os.IsNotExist(err) {
		t.Fatalf("nada deve ser gravado: %v", err)
	}
}

func TestStudioAppsCardapioListarEmTextoEJSON(t *testing.T) {
	home := homeComContas(t)
	if code, _, _ := rodarCardapio(t, home, "listar"); code != 0 {
		t.Fatal("listar vazio deve sair com 0")
	}
	_, vazio, _ := rodarCardapio(t, home, "listar")
	if !strings.Contains(vazio, "vazio") {
		t.Fatalf("cardápio vazio deve avisar: %s", vazio)
	}
	rodarCardapio(t, home, "registrar", "--conta", "Claudia", "--chat", "chatgpt", "--plano", "Plus")
	rodarCardapio(t, home, "registrar", "--conta", "Default", "--chat", "claude")
	_, txt, _ := rodarCardapio(t, home, "listar")
	if !strings.Contains(txt, "Claudia") || !strings.Contains(txt, "Plus") || !strings.Contains(txt, "claude") {
		t.Fatalf("lista em texto: %s", txt)
	}
	code, js, _ := rodarCardapio(t, home, "listar", "--json")
	var c browser.Cardapio
	if err := json.Unmarshal([]byte(js), &c); code != 0 || err != nil || len(c.Pares) != 2 || c.SchemaVersion != browser.SchemaCardapio {
		t.Fatalf("lista em JSON: %v %+v", err, c)
	}
}

func TestStudioAppsCardapioRemover(t *testing.T) {
	home := homeComContas(t)
	rodarCardapio(t, home, "registrar", "--conta", "Claudia", "--chat", "chatgpt")
	if code, _, errOut := rodarCardapio(t, home, "remover", "--conta", "Claudia", "--chat", "chatgpt"); code != 0 {
		t.Fatalf("remover: %d %s", code, errOut)
	}
	if code, _, _ := rodarCardapio(t, home, "remover", "--conta", "Claudia", "--chat", "chatgpt"); code != 1 {
		t.Fatalf("remover ausente deve sair com 1, obteve %d", code)
	}
	if code, _, _ := rodarCardapio(t, home, "remover", "--conta", "Fantasma", "--chat", "chatgpt"); code != 1 {
		t.Fatalf("remover conta fora da lista deve sair com 1, obteve %d", code)
	}
}

func TestStudioAppsCardapioUsoIncorreto(t *testing.T) {
	home := homeComContas(t)
	casos := [][]string{
		{}, {"xyz"}, {"registrar"}, {"registrar", "--conta", "Claudia"}, {"registrar", "--chat", "chatgpt"},
		{"remover"}, {"listar", "--flag-inexistente"}, {"registrar", "--flag-inexistente"}, {"remover", "--flag-inexistente"},
	}
	for _, a := range casos {
		if code, _, _ := rodarCardapio(t, home, a...); code != 2 {
			t.Fatalf("%v: esperava exit 2, obteve %d", a, code)
		}
	}
	var out, errBuf bytes.Buffer
	for _, args := range [][]string{nil, {"xyz"}} {
		if code := cmdStudioApps(context.Background(), args, Deps{Home: home, Stdout: &out, Stderr: &errBuf}); code != 2 {
			t.Fatalf("studio-apps %v: esperava exit 2, obteve %d", args, code)
		}
	}
}

func TestStudioAppsCardapioCorrompidoCitaOCaminhoESaiCom1(t *testing.T) {
	home := homeComContas(t)
	cam := browser.CaminhoCardapio(home)
	if err := os.MkdirAll(filepath.Dir(cam), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cam, []byte("{nao json"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, a := range [][]string{{"listar"}, {"registrar", "--conta", "Claudia", "--chat", "chatgpt"}, {"remover", "--conta", "Claudia", "--chat", "chatgpt"}} {
		code, _, errOut := rodarCardapio(t, home, a...)
		if code != 1 || !strings.Contains(errOut, cam) {
			t.Fatalf("%v: code=%d err=%s", a, code, errOut)
		}
	}
	if raw, _ := os.ReadFile(cam); string(raw) != "{nao json" {
		t.Fatal("o arquivo corrompido não pode ser sobrescrito")
	}
}
