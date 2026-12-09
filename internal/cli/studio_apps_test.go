package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/browser"
	"github.com/heverton-dev/LegoLoop/internal/studioapps"
)

// homeComCardapio monta um home com 2 contas, cardápio com login em chatgpt (2 contas) e claude (1).
func homeComCardapio(t *testing.T) string {
	t.Helper()
	home := homeComContas(t)
	c := browser.Cardapio{SchemaVersion: browser.SchemaCardapio}
	perfis := browser.PerfilPadrao(home)
	t0 := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	for _, p := range []struct{ conta, chat, plano string }{{"Default", "chatgpt", "Plus"}, {"Profile 1", "chatgpt", "Pro"}, {"Default", "claude", ""}} {
		par, err := c.Registrar(perfis, p.conta, p.chat, p.plano, t0)
		if err != nil {
			t.Fatal(err)
		}
		if err := c.ConfirmarLogin(par.ID, t0); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := c.Registrar(perfis, "Profile 1", "claude", "", t0); err != nil {
		t.Fatal(err)
	}
	if err := c.Salvar(home); err != nil {
		t.Fatal(err)
	}
	return home
}

func rodarIniciar(t *testing.T, home, stdin string, args ...string) (int, string, string, string) {
	t.Helper()
	dest := t.TempDir()
	mestre := filepath.Join(t.TempDir(), "spec_v8.md")
	if err := os.WriteFile(mestre, []byte("# v8\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	completo := append([]string{"iniciar", "--dest", dest, "--mestre", mestre}, args...)
	code := cmdStudioApps(context.Background(), completo, Deps{Home: home, Stdin: strings.NewReader(stdin), Stdout: &out, Stderr: &errBuf})
	return code, out.String(), errBuf.String(), dest
}

func modoGravado(t *testing.T, dest string) (studioapps.Escolha, bool) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dest, studioapps.ArquivoModo))
	if err != nil {
		return studioapps.Escolha{}, false
	}
	var e studioapps.Escolha
	if err := json.Unmarshal(raw, &e); err != nil {
		t.Fatal(err)
	}
	return e, true
}

func TestStudioAppsIniciarModoHarnessPorFlag(t *testing.T) {
	code, out, errOut, dest := rodarIniciar(t, homeComCardapio(t), "", "--origem", "descoberta", "--modo", "harness")
	e, ok := modoGravado(t, dest)
	if code != 0 || !ok || e.Origem != studioapps.OrigemDescoberta || e.Modo != studioapps.ModoHarness || e.Via != studioapps.ViaCLI || !strings.Contains(out, "harness") {
		t.Fatalf("harness: code=%d out=%s err=%s %+v", code, out, errOut, e)
	}
}

func TestStudioAppsIniciarPerguntaNoTerminal(t *testing.T) {
	code, out, _, dest := rodarIniciar(t, homeComCardapio(t), "1\n1\n1\n2\n")
	e, ok := modoGravado(t, dest)
	if code != 0 || !ok || e.Origem != studioapps.OrigemDescoberta || e.Modo != studioapps.ModoAutomacao || e.ChatID != "chatgpt" || e.ContaDir != "Profile 1" {
		t.Fatalf("perguntas no terminal: code=%d %+v", code, e)
	}
	if !strings.Contains(out, "[1] automação externa (Chrome 9222) | [2] dentro do harness | [0] cancelar") || !strings.Contains(out, "Claudia (Pro)") {
		t.Fatalf("o terminal deve mostrar as opções e o plano: %s", out)
	}
}

func TestStudioAppsIniciarCancelarNaoGrava(t *testing.T) {
	code, out, _, dest := rodarIniciar(t, homeComCardapio(t), "0\n")
	if _, ok := modoGravado(t, dest); code != 0 || ok || !strings.Contains(out, "cancelado") {
		t.Fatalf("cancelar: code=%d out=%s gravou=%v", code, out, ok)
	}
}

// AC-E02.3: via agente sai com 3 e imprime a pergunta pendente.
func TestStudioAppsIniciarJSONDevolvePendenteComExit3(t *testing.T) {
	casos := []struct {
		args     []string
		pendente string
	}{
		{[]string{"--json"}, "origem"},
		{[]string{"--json", "--origem", "descoberta"}, "modo"},
		{[]string{"--json", "--origem", "descoberta", "--modo", "automacao"}, "chat"},
		{[]string{"--json", "--origem", "descoberta", "--modo", "automacao", "--chat", "chatgpt"}, "conta"},
	}
	for _, c := range casos {
		code, out, _, dest := rodarIniciar(t, homeComCardapio(t), "", c.args...)
		var r studioapps.Resultado
		if err := json.Unmarshal([]byte(out), &r); err != nil || code != 3 || r.Pendente == nil || r.Pendente.ID != c.pendente || len(r.Pendente.Opcoes) == 0 {
			t.Fatalf("%v: code=%d out=%s err=%v", c.args, code, out, err)
		}
		if _, ok := modoGravado(t, dest); ok {
			t.Fatal("pendente não grava MODO.json")
		}
	}
	code, out, _, dest := rodarIniciar(t, homeComCardapio(t), "", "--json", "--origem", "descoberta", "--modo", "automacao", "--chat", "chatgpt", "--conta", "Claudia")
	e, ok := modoGravado(t, dest)
	if code != 0 || !ok || e.Via != studioapps.ViaAgente || !strings.Contains(out, "escolha") {
		t.Fatalf("flags completas via agente: code=%d out=%s %+v", code, out, e)
	}
}

// AC-E02.7: exit 2 para as três entradas inválidas, sem MODO.json.
func TestStudioAppsIniciarEntradasInvalidasSaemCom2(t *testing.T) {
	casos := []struct {
		args []string
		msg  string
	}{
		{[]string{"--origem", "invalida"}, "descoberta, processo ou reversa"},
		{[]string{"--origem", "descoberta", "--modo", "xyz"}, "automacao ou harness"},
		{[]string{"--origem", "descoberta", "--modo", "automacao", "--chat", "inexistente"}, "chat-perfil mapear"},
		{[]string{"--origem", "descoberta", "--modo", "automacao", "--chat", "claude", "--conta", "Claudia"}, "sem login"},
	}
	for _, c := range casos {
		code, _, errOut, dest := rodarIniciar(t, homeComCardapio(t), "", c.args...)
		if _, ok := modoGravado(t, dest); code != 2 || ok || !strings.Contains(errOut, c.msg) {
			t.Fatalf("%v: code=%d err=%s gravou=%v", c.args, code, errOut, ok)
		}
	}
}

func TestStudioAppsIniciarFalhasEUso(t *testing.T) {
	home := homeComCardapio(t)
	cam := browser.CaminhoCardapio(home)
	if err := os.WriteFile(cam, []byte("{nao json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut, _ := rodarIniciar(t, home, "", "--origem", "descoberta", "--modo", "automacao"); code != 1 || !strings.Contains(errOut, cam) {
		t.Fatalf("cardápio corrompido: code=%d err=%s", code, errOut)
	}
	var out, errBuf bytes.Buffer
	d := Deps{Home: homeComCardapio(t), Stdout: &out, Stderr: &errBuf}
	if code := cmdStudioApps(context.Background(), []string{"iniciar", "--flag-x"}, d); code != 2 {
		t.Fatalf("flag desconhecida: %d", code)
	}
	if code := cmdStudioApps(context.Background(), []string{"iniciar", "--origem", "descoberta", "--modo", "harness", "--mestre", filepath.Join(t.TempDir(), "nao-existe.md"), "--dest", t.TempDir()}, d); code != 1 {
		t.Fatalf("mestre ausente: %d", code)
	}
	if code := cmdStudioApps(context.Background(), []string{"iniciar", "--origem", "descoberta", "--modo", "automacao", "--dest", t.TempDir()}, Deps{Home: homeComCardapio(t), Stdin: strings.NewReader("x\n"), Stdout: &out, Stderr: &errBuf}); code != 1 {
		t.Fatalf("resposta inválida do terminal: %d", code)
	}
}

// AC-E05.5: chat sem perfil entra pelo mapa (mapear, testar e registrar o par) antes de seguir.
func TestStudioAppsIniciarChatNovoPassaPeloMapaViaAgente(t *testing.T) {
	home := homeComCardapio(t)
	dest := t.TempDir()
	mestre := filepath.Join(t.TempDir(), "spec_v8.md")
	_ = os.WriteFile(mestre, []byte("# v8\n"), 0o600)
	d, out, errOut := depsChat(t, home, &sessaoChatFalsa{dom: dom("")}, "")
	args := []string{"iniciar", "--json", "--dest", dest, "--mestre", mestre, "--origem", "descoberta", "--modo", "automacao", "--chat", "meu-chat", "--url", "https://chat.site.org/", "--conta", "Claudia"}
	if code := cmdStudioApps(context.Background(), args, d); code != 0 {
		t.Fatalf("chat novo: code=%d out=%s err=%s", code, out, errErr(errOut))
	}
	e, ok := modoGravado(t, dest)
	if !ok || e.ChatID != "meu-chat" || e.ContaNome != "Claudia" {
		t.Fatalf("MODO.json: %+v", e)
	}
	p, err := armazemDoHome(d).Carregar("meu-chat")
	if err != nil || p.Fumaca == nil || p.Fumaca.Status != "aprovado" {
		t.Fatalf("perfil mapeado e testado: %+v %v", p, err)
	}
	c, _ := browser.CarregarCardapio(home)
	achou := false
	for _, par := range c.ParesComLogin("meu-chat") {
		achou = achou || par.ContaNome == "Claudia"
	}
	if !achou {
		t.Fatalf("o par entra no cardápio só depois do teste: %+v", c.Pares)
	}
}

func errErr(b *bytes.Buffer) string { return b.String() }

func TestStudioAppsIniciarChatNovoSemUrlDevolvePendenteDaUrl(t *testing.T) {
	home := homeComCardapio(t)
	dest := t.TempDir()
	mestre := filepath.Join(t.TempDir(), "spec_v8.md")
	_ = os.WriteFile(mestre, []byte("# v8\n"), 0o600)
	d, out, _ := depsChat(t, home, &sessaoChatFalsa{dom: dom("")}, "")
	code := cmdStudioApps(context.Background(), []string{"iniciar", "--json", "--dest", dest, "--mestre", mestre, "--origem", "descoberta", "--modo", "automacao", "--chat", "meu-chat"}, d)
	var r studioapps.Resultado
	if err := json.Unmarshal(out.Bytes(), &r); err != nil || code != 3 || r.Pendente == nil || r.Pendente.ID != "url" {
		t.Fatalf("pendente da URL: code=%d out=%s", code, out)
	}
}

func TestStudioAppsIniciarChatNovoComMapaReprovadoFalha(t *testing.T) {
	home := homeComCardapio(t)
	dest := t.TempDir()
	mestre := filepath.Join(t.TempDir(), "spec_v8.md")
	_ = os.WriteFile(mestre, []byte("# v8\n"), 0o600)
	semLogado := `[{"seletor":"#caixa","tag":"textarea","visivel":true},{"seletor":"#enviar","tag":"button","aria":"Send","visivel":true}]`
	d, _, _ := depsChat(t, home, &sessaoChatFalsa{dom: semLogado}, "")
	args := []string{"iniciar", "--json", "--dest", dest, "--mestre", mestre, "--origem", "descoberta", "--modo", "automacao", "--chat", "meu-chat", "--url", "https://chat.site.org/", "--conta", "Claudia"}
	if code := cmdStudioApps(context.Background(), args, d); code != 1 {
		t.Fatalf("mapa reprovado deve sair com 1, obteve %d", code)
	}
	if _, ok := modoGravado(t, dest); ok {
		t.Fatal("nada é gravado quando o mapa falha")
	}
	d2, _, _ := depsChat(t, home, &sessaoChatFalsa{dom: dom("")}, "")
	args2 := []string{"iniciar", "--json", "--dest", dest, "--mestre", mestre, "--origem", "descoberta", "--modo", "automacao", "--chat", "ChatInvalido", "--url", "https://chat.site.org/", "--conta", "Claudia"}
	if code := cmdStudioApps(context.Background(), args2, d2); code == 0 {
		t.Fatal("id de chat inválido não pode passar")
	}
}

func TestStdinInterativoSoParaTerminal(t *testing.T) {
	if stdinInterativo(strings.NewReader("x")) || stdinInterativo(nil) {
		t.Fatal("leitor comum não é terminal")
	}
	nulo, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer nulo.Close()
	if stdinInterativo(nulo) {
		t.Fatal("o dispositivo nulo não é terminal")
	}
	arq, err := os.Open(filepath.Join(t.TempDir(), ".."))
	if err == nil {
		defer arq.Close()
		if stdinInterativo(arq) {
			t.Fatal("pasta não é terminal")
		}
	}
}

func iniciarModo(t *testing.T, home string, args ...string) string {
	t.Helper()
	completo := append([]string{"--origem", "descoberta"}, args...)
	code, _, errOut, dest := rodarIniciar(t, home, "", completo...)
	if code != 0 {
		t.Fatalf("iniciar %v: %d %s", args, code, errOut)
	}
	return dest
}

func rodarSubcomando(t *testing.T, home string, args ...string) (int, string, string) {
	t.Helper()
	var out, errBuf bytes.Buffer
	code := cmdStudioApps(context.Background(), args, Deps{Home: home, Stdout: &out, Stderr: &errBuf})
	return code, out.String(), errBuf.String()
}

// AC-E02.8: o n00 de cada Processo sai com 0 só para o modo dele.
func TestStudioAppsConfirmarConfereOModoDoProcesso(t *testing.T) {
	home := homeComCardapio(t)
	destH := iniciarModo(t, home, "--modo", "harness")
	destA := iniciarModo(t, home, "--modo", "automacao", "--chat", "chatgpt", "--conta", "Claudia")
	casos := []struct {
		dest, modo string
		code       int
	}{{destH, "harness", 0}, {destA, "automacao", 0}, {destH, "automacao", 1}, {destA, "harness", 1}, {t.TempDir(), "harness", 1}}
	for _, c := range casos {
		code, _, errOut := rodarSubcomando(t, home, "confirmar", "--modo", c.modo, "--dest", c.dest)
		if code != c.code || (c.code == 1 && !strings.Contains(errOut, "MODO.json")) {
			t.Fatalf("%s em %s: code=%d err=%s", c.modo, c.dest, code, errOut)
		}
	}
	if code, _, _ := rodarSubcomando(t, home, "confirmar", "--dest", destH); code != 2 {
		t.Fatalf("sem --modo é uso incorreto: %d", code)
	}
	if code, _, _ := rodarSubcomando(t, home, "confirmar", "--modo", "xyz", "--dest", destH); code != 2 {
		t.Fatalf("modo desconhecido é uso incorreto: %d", code)
	}
	if code, _, _ := rodarSubcomando(t, home, "confirmar", "--flag-x"); code != 2 {
		t.Fatalf("flag desconhecida: %d", code)
	}
}

// AC-E05.7: fechar registra o uso do par e o cardápio passa a ordenar por ele.
func TestStudioAppsFecharRegistraOUsoDoPar(t *testing.T) {
	home := homeComCardapio(t)
	dest := iniciarModo(t, home, "--modo", "automacao", "--chat", "chatgpt", "--conta", "Claudia")
	code, out, errOut := rodarSubcomando(t, home, "fechar", "--dest", dest)
	if code != 0 || !strings.Contains(out, "Profile 1@chatgpt") {
		t.Fatalf("fechar: %d %s %s", code, out, errOut)
	}
	c, _ := browser.CarregarCardapio(home)
	if ord := c.Ordenados(); ord[0].ID != "Profile 1@chatgpt" || ord[0].UltimoUsoEm == "" {
		t.Fatalf("o par usado vem primeiro: %+v", ord)
	}
}

func TestStudioAppsFecharHarnessEFalhas(t *testing.T) {
	home := homeComCardapio(t)
	antes, _ := os.ReadFile(browser.CaminhoCardapio(home))
	destH := iniciarModo(t, home, "--modo", "harness")
	if code, out, _ := rodarSubcomando(t, home, "fechar", "--dest", destH); code != 0 || !strings.Contains(out, "harness") {
		t.Fatalf("fechar harness: %d %s", code, out)
	}
	if depois, _ := os.ReadFile(browser.CaminhoCardapio(home)); string(depois) != string(antes) {
		t.Fatal("harness não muda o cardápio")
	}
	if code, _, _ := rodarSubcomando(t, home, "fechar", "--dest", t.TempDir()); code != 1 {
		t.Fatalf("sem MODO.json: %d", code)
	}
	if code, _, _ := rodarSubcomando(t, home, "fechar", "--flag-x"); code != 2 {
		t.Fatalf("flag desconhecida: %d", code)
	}
	destA := iniciarModo(t, home, "--modo", "automacao", "--chat", "chatgpt", "--conta", "Claudia")
	if err := os.WriteFile(browser.CaminhoCardapio(home), []byte("{nao json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := rodarSubcomando(t, home, "fechar", "--dest", destA); code != 1 || !strings.Contains(errOut, browser.CaminhoCardapio(home)) {
		t.Fatalf("cardápio corrompido: %d %s", code, errOut)
	}
}

func TestStudioAppsFecharParQueSumiuDoCardapio(t *testing.T) {
	home := homeComCardapio(t)
	dest := iniciarModo(t, home, "--modo", "automacao", "--chat", "chatgpt", "--conta", "Claudia")
	c, _ := browser.CarregarCardapio(home)
	_ = c.Remover("Profile 1@chatgpt")
	_ = c.Salvar(home)
	if code, _, errOut := rodarSubcomando(t, home, "fechar", "--dest", dest); code != 1 || !strings.Contains(errOut, "nao encontrado") {
		t.Fatalf("par ausente: %d %s", code, errOut)
	}
}
