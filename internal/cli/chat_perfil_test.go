package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/browser"
	"github.com/heverton-dev/LegoLoop/internal/chatperfil"
	"github.com/heverton-dev/LegoLoop/internal/geminicreator"
)

// sessaoChatFalsa é um chat falso que responde cada script pela marca ou pelo início.
type sessaoChatFalsa struct {
	dom        string
	sessao     string // padrão LOGADO
	envio      string // padrão OK
	resposta   string // padrão ok
	destinos   []string
	expressoes []string
}

func (s *sessaoChatFalsa) Navegar(_ context.Context, d string) error {
	s.destinos = append(s.destinos, d)
	return nil
}
func (s *sessaoChatFalsa) AnexarArquivos(context.Context, string, []string) error { return nil }
func (s *sessaoChatFalsa) Fechar() error                                          { return nil }

func (s *sessaoChatFalsa) Avaliar(_ context.Context, expr string) (string, error) {
	s.expressoes = append(s.expressoes, expr)
	switch {
	case strings.HasPrefix(expr, "/*estado-sessao*/"):
		if s.sessao == "" {
			return "LOGADO", nil
		}
		return s.sessao, nil
	case strings.HasPrefix(expr, "/*enviar*/"):
		if s.envio == "" {
			return "OK", nil
		}
		return s.envio, nil
	case strings.HasPrefix(expr, "((sel) =>"):
		if s.resposta == "" {
			return "ok", nil
		}
		return s.resposta, nil
	}
	return s.dom, nil
}

const domCompleto = `[{"seletor":"#caixa","tag":"textarea","visivel":true},{"seletor":"#enviar","tag":"button","aria":"Send","visivel":true},` +
	`{"seletor":"input[type=\"file\"]","tag":"input","tipo":"file"},{"seletor":"[data-message-author-role=\"assistant\"]","tag":"div","autor":"assistant","visivel":true},` +
	`{"seletor":"#perfil","tag":"button","testid":"profile-button","visivel":true}`

func dom(extra string) string { return domCompleto + extra + "]" }

func depsChat(t *testing.T, home string, s *sessaoChatFalsa, stdin string) (Deps, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	var out, errBuf bytes.Buffer
	d := Deps{Home: home, Stdout: &out, Stderr: &errBuf, Stdin: strings.NewReader(stdin), ChatPerfil: &ChatPerfilDeps{
		Driver: geminicreator.DepsDriver{ConectarSessao: func(context.Context) (geminicreator.SessaoCDP, error) { return s, nil }},
		Fumaca: chatperfil.OpcoesFumaca{Intervalo: time.Millisecond, Prazo: 200 * time.Millisecond},
		Login:  chatperfil.OpcoesLogin{Intervalo: time.Millisecond, Tentativas: 2},
		Agora:  func() time.Time { return time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC) },
	}}
	return d, &out, &errBuf
}

func rodarChat(t *testing.T, d Deps, args ...string) int {
	t.Helper()
	return cmdChatPerfil(context.Background(), args, d)
}

func salvarPerfilNoHome(t *testing.T, home string) chatperfil.Perfil {
	t.Helper()
	p := chatperfil.Perfil{SchemaVersion: chatperfil.SchemaPerfil, ID: "chatgpt", Nome: "ChatGPT", URL: "https://chat.site.org/",
		Seletores:     chatperfil.Seletores{CaixaTexto: "#caixa", Enviar: "#enviar", Resposta: ".r", Logado: "#perfil"},
		EsperaRespSeg: 60}
	if err := chatperfil.NovoArmazem(chatperfil.DirDoHome(home)).Salvar(p); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestChatPerfilMapearGravaOPerfil(t *testing.T) {
	home := homeComContas(t)
	d, out, errOut := depsChat(t, home, &sessaoChatFalsa{dom: dom("")}, "")
	if code := rodarChat(t, d, "mapear", "--url", "https://chat.site.org/", "--id", "chatgpt", "--conta", "Claudia"); code != 0 {
		t.Fatalf("mapear: code=%d out=%s err=%s", code, out, errOut)
	}
	p, err := chatperfil.NovoArmazem(chatperfil.DirDoHome(home)).Carregar("chatgpt")
	if err != nil || p.Seletores.CaixaTexto != "#caixa" || p.Seletores.Enviar != "#enviar" || !p.Recursos.AnexarArquivo || p.Fumaca != nil {
		t.Fatalf("perfil gravado: %+v %v", p, err)
	}
	if !strings.Contains(out.String(), "chat-perfil testar") {
		t.Fatalf("deve orientar o teste de fumaça: %s", out)
	}
}

func TestChatPerfilMapearComSeletoresFaltandoNaoGrava(t *testing.T) {
	home := homeComContas(t)
	semLogado := `[{"seletor":"#caixa","tag":"textarea","visivel":true},{"seletor":"#enviar","tag":"button","aria":"Send","visivel":true}]`
	d, _, errOut := depsChat(t, home, &sessaoChatFalsa{dom: semLogado}, "")
	if code := rodarChat(t, d, "mapear", "--url", "https://chat.site.org/", "--id", "chatgpt"); code != 1 || !strings.Contains(errOut.String(), "resposta") || !strings.Contains(errOut.String(), "logado") {
		t.Fatalf("seletores faltando: code=%d err=%s", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(chatperfil.DirDoHome(home), "chatgpt.json")); !os.IsNotExist(err) {
		t.Fatalf("nenhum perfil deve ser gravado: %v", err)
	}
}

func TestChatPerfilMapearAmbiguidadeViraPergunta(t *testing.T) {
	home := homeComContas(t)
	ambiguo := dom(`,{"seletor":"#enviar2","tag":"button","aria":"Enviar","visivel":true}`)
	d, out, _ := depsChat(t, home, &sessaoChatFalsa{dom: ambiguo}, "2\n")
	if code := rodarChat(t, d, "mapear", "--url", "https://chat.site.org/", "--id", "chatgpt"); code != 0 {
		t.Fatalf("escolha 2: code=%d", code)
	}
	if !strings.Contains(out.String(), "[1] #enviar") || !strings.Contains(out.String(), "[2] #enviar2") || !strings.Contains(out.String(), "[0] cancelar") {
		t.Fatalf("pergunta com as opções: %s", out)
	}
	p, err := chatperfil.NovoArmazem(chatperfil.DirDoHome(home)).Carregar("chatgpt")
	if err != nil || p.Seletores.Enviar != "#enviar2" {
		t.Fatalf("deve usar a escolha: %+v %v", p.Seletores, err)
	}
}

func TestChatPerfilMapearSemEscolhaNaoGrava(t *testing.T) {
	ambiguo := dom(`,{"seletor":"#enviar2","tag":"button","aria":"Enviar","visivel":true}`)
	for _, entrada := range []string{"0\n", "", "x\n", "9\n"} {
		home := homeComContas(t)
		d, _, errOut := depsChat(t, home, &sessaoChatFalsa{dom: ambiguo}, entrada)
		if code := rodarChat(t, d, "mapear", "--url", "https://chat.site.org/", "--id", "chatgpt"); code != 1 || !strings.Contains(errOut.String(), "candidatos") {
			t.Fatalf("entrada %q: code=%d err=%s", entrada, code, errOut)
		}
		if _, err := os.Stat(filepath.Join(chatperfil.DirDoHome(home), "chatgpt.json")); !os.IsNotExist(err) {
			t.Fatalf("entrada %q: sem escolha não grava perfil", entrada)
		}
	}
}

func TestChatPerfilTestarAprovaEConfirmaOLogin(t *testing.T) {
	home := homeComContas(t)
	salvarPerfilNoHome(t, home)
	antes := browser.SalvarEstado(home, browser.EstadoNavegador{PerfilDiretorio: "Default", Porta: 9222, AtualizadoEm: "2026-01-01T00:00:00Z"})
	if antes != nil {
		t.Fatal(antes)
	}
	raw0, _ := os.ReadFile(browser.CaminhoEstado(home))
	d, out, errOut := depsChat(t, home, &sessaoChatFalsa{}, "")
	if code := rodarChat(t, d, "testar", "--id", "chatgpt", "--conta", "Claudia"); code != 0 {
		t.Fatalf("testar: code=%d out=%s err=%s", code, out, errOut)
	}
	p, _ := chatperfil.NovoArmazem(chatperfil.DirDoHome(home)).Carregar("chatgpt")
	if p.Fumaca == nil || p.Fumaca.Status != "aprovado" || p.Fumaca.Conta != "Claudia" {
		t.Fatalf("fumaça no perfil: %+v", p.Fumaca)
	}
	c, _ := browser.CarregarCardapio(home)
	if len(c.Pares) != 1 || c.Pares[0].LoginEm != "2026-12-02T10:00:00Z" || c.Pares[0].ID != "Profile 1@chatgpt" {
		t.Fatalf("login deve ser confirmado pela prova: %+v", c.Pares)
	}
	if raw1, _ := os.ReadFile(browser.CaminhoEstado(home)); string(raw1) != string(raw0) {
		t.Fatal("browser_state.json deve ficar igual")
	}
}

func TestChatPerfilTestarReprovadoNaoAlteraOLogin(t *testing.T) {
	home := homeComContas(t)
	salvarPerfilNoHome(t, home)
	c := browser.Cardapio{SchemaVersion: browser.SchemaCardapio}
	par, _ := c.Registrar(browser.PerfilPadrao(home), "Claudia", "chatgpt", "Plus", time.Now())
	_ = c.ConfirmarLogin(par.ID, time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC))
	if err := c.Salvar(home); err != nil {
		t.Fatal(err)
	}
	d, _, errOut := depsChat(t, home, &sessaoChatFalsa{resposta: "-"}, "")
	// resposta que muda a cada leitura não existe aqui; resposta vazia reprova
	d.ChatPerfil.Driver.ConectarSessao = func(context.Context) (geminicreator.SessaoCDP, error) {
		return &sessaoVazia{}, nil
	}
	if code := rodarChat(t, d, "testar", "--id", "chatgpt", "--conta", "Claudia"); code != 1 || !strings.Contains(errOut.String(), "fumaça") && !strings.Contains(errOut.String(), "fumaca") {
		t.Fatalf("resposta vazia deve reprovar: code=%d err=%s", code, errOut)
	}
	p, _ := chatperfil.NovoArmazem(chatperfil.DirDoHome(home)).Carregar("chatgpt")
	if p.Fumaca == nil || p.Fumaca.Status != "reprovado" {
		t.Fatalf("fumaça reprovada fica no perfil: %+v", p.Fumaca)
	}
	got, _ := browser.CarregarCardapio(home)
	if len(got.Pares) != 1 || got.Pares[0].LoginEm != "2026-11-01T00:00:00Z" {
		t.Fatalf("login não muda em teste reprovado: %+v", got.Pares)
	}
}

// sessaoVazia nunca devolve resposta do chat.
type sessaoVazia struct{ sessaoChatFalsa }

func (s *sessaoVazia) Avaliar(_ context.Context, expr string) (string, error) {
	if strings.HasPrefix(expr, "((sel) =>") {
		return "", nil
	}
	return s.sessaoChatFalsa.Avaliar(context.Background(), expr)
}

// AC-E04.12: seletor ausente nomeia o seletor, nada é enviado e o perfil sai do cardápio.
func TestChatPerfilTestarSeletorAusenteTiraOPerfilDoCardapio(t *testing.T) {
	home := homeComContas(t)
	salvarPerfilNoHome(t, home)
	c := browser.Cardapio{SchemaVersion: browser.SchemaCardapio}
	par, _ := c.Registrar(browser.PerfilPadrao(home), "Claudia", "chatgpt", "", time.Now())
	_ = c.ConfirmarLogin(par.ID, time.Now())
	_ = c.Salvar(home)
	d, _, errOut := depsChat(t, home, &sessaoChatFalsa{envio: "SEM_BOTAO"}, "")
	if code := rodarChat(t, d, "testar", "--id", "chatgpt", "--conta", "Claudia"); code != 1 || !strings.Contains(errOut.String(), "SEM_BOTAO") {
		t.Fatalf("seletor ausente: code=%d err=%s", code, errOut)
	}
	got, _ := browser.CarregarCardapio(home)
	if len(got.Pares) != 0 {
		t.Fatalf("o perfil sai do cardápio até novo mapear: %+v", got.Pares)
	}
	if !strings.Contains(errOut.String(), "chat-perfil mapear") {
		t.Fatalf("deve orientar o novo mapear: %s", errOut)
	}
}

func TestChatPerfilTestarSemLoginNaoEnviaNada(t *testing.T) {
	home := homeComContas(t)
	salvarPerfilNoHome(t, home)
	s := &sessaoChatFalsa{sessao: "BLOQUEADO"}
	d, _, errOut := depsChat(t, home, s, "")
	if code := rodarChat(t, d, "testar", "--id", "chatgpt", "--conta", "Claudia"); code != 1 || !strings.Contains(errOut.String(), "browser-automation abrir --perfil Claudia") {
		t.Fatalf("sem login: code=%d err=%s", code, errOut)
	}
	for _, e := range s.expressoes {
		if strings.HasPrefix(e, "/*enviar*/") {
			t.Fatal("nada pode ser enviado sem login")
		}
	}
	if _, err := os.Stat(browser.CaminhoCardapio(home)); !os.IsNotExist(err) {
		t.Fatal("o cardápio não muda sem prova")
	}
}

func TestChatPerfilTestarEntradasInvalidas(t *testing.T) {
	home := homeComContas(t)
	salvarPerfilNoHome(t, home)
	d, _, _ := depsChat(t, home, &sessaoChatFalsa{}, "")
	casos := map[string]int{
		"--id nao-existe --conta Claudia": 1, "--id chatgpt --conta Fantasma": 1, "--id chatgpt": 2, "--conta Claudia": 2, "--flag-x": 2,
	}
	for args, quer := range casos {
		if code := rodarChat(t, d, append([]string{"testar"}, strings.Fields(args)...)...); code != quer {
			t.Fatalf("%s: esperava %d, obteve %d", args, quer, code)
		}
	}
}

func TestChatPerfilListarERemover(t *testing.T) {
	home := homeComContas(t)
	d, out, _ := depsChat(t, home, &sessaoChatFalsa{}, "")
	if code := rodarChat(t, d, "listar"); code != 0 || !strings.Contains(out.String(), "nenhum") {
		t.Fatalf("lista vazia: %d %s", code, out)
	}
	salvarPerfilNoHome(t, home)
	c := browser.Cardapio{SchemaVersion: browser.SchemaCardapio}
	_, _ = c.Registrar(browser.PerfilPadrao(home), "Claudia", "chatgpt", "", time.Now())
	_ = c.Salvar(home)
	out.Reset()
	if code := rodarChat(t, d, "listar"); code != 0 || !strings.Contains(out.String(), "chatgpt") || !strings.Contains(out.String(), "https://chat.site.org/") {
		t.Fatalf("lista: %d %s", code, out)
	}
	out.Reset()
	var perfis []chatperfil.Perfil
	if code := rodarChat(t, d, "listar", "--json"); code != 0 || json.Unmarshal(out.Bytes(), &perfis) != nil || len(perfis) != 1 {
		t.Fatalf("lista JSON: %d %s", code, out)
	}
	if code := rodarChat(t, d, "remover", "--id", "chatgpt"); code != 0 {
		t.Fatalf("remover: %d", code)
	}
	if got, _ := browser.CarregarCardapio(home); len(got.Pares) != 0 {
		t.Fatalf("remover tira os pares do chat: %+v", got.Pares)
	}
	if code := rodarChat(t, d, "remover", "--id", "chatgpt"); code != 1 {
		t.Fatalf("remover ausente: %d", code)
	}
}

func TestChatPerfilUsoIncorretoEErros(t *testing.T) {
	home := homeComContas(t)
	d, _, errOut := depsChat(t, home, &sessaoChatFalsa{dom: dom("")}, "")
	casos := map[string]int{
		"": 2, "xyz": 2, "mapear": 2, "mapear --url https://a.org/": 2, "mapear --id abc": 2, "remover": 2, "listar --flag-x": 2, "mapear --flag-x": 2, "remover --flag-x": 2,
		"mapear --url http://a.org/ --id abc": 2, "mapear --url https://a.org/ --id ABC": 2, "mapear --url https://a.org/ --id abc --conta Fantasma": 1,
	}
	for args, quer := range casos {
		if code := rodarChat(t, d, strings.Fields(args)...); code != quer {
			t.Fatalf("%q: esperava %d, obteve %d (%s)", args, quer, code, errOut)
		}
	}
}

func TestChatPerfilFalhaAoAbrirASessao(t *testing.T) {
	home := homeComContas(t)
	salvarPerfilNoHome(t, home)
	d, _, errOut := depsChat(t, home, &sessaoChatFalsa{}, "")
	d.ChatPerfil.Driver.ConectarSessao = func(context.Context) (geminicreator.SessaoCDP, error) { return nil, errors.New("sem chrome") }
	for _, args := range [][]string{{"testar", "--id", "chatgpt", "--conta", "Claudia"}, {"mapear", "--url", "https://a.org/", "--id", "abc"}} {
		if code := rodarChat(t, d, args...); code != 1 || !strings.Contains(errOut.String(), "sem chrome") {
			t.Fatalf("%v: code=%d err=%s", args, code, errOut)
		}
	}
}

func TestChatPerfilSemDepsUsaOAmbientePadrao(t *testing.T) {
	var d Deps
	if got := d.chatPerfilDeps(); got.Agora == nil || got.Driver.ConectarSessao != nil {
		t.Fatalf("padrão: %+v", got)
	}
}
