package studioapps

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/browser"
)

// roteiro responde as perguntas na ordem e registra o que foi perguntado.
type roteiro struct {
	respostas []string
	perguntas []Pergunta
	err       error
}

func (r *roteiro) Perguntar(_ context.Context, p Pergunta) (string, error) {
	r.perguntas = append(r.perguntas, p)
	if r.err != nil {
		return "", r.err
	}
	if len(r.respostas) == 0 {
		return "", errors.New("sem resposta no roteiro")
	}
	v := r.respostas[0]
	r.respostas = r.respostas[1:]
	return v, nil
}

func cardapioDeTeste() browser.Cardapio {
	return browser.Cardapio{SchemaVersion: browser.SchemaCardapio, Pares: []browser.Par{
		{ID: "Default@chatgpt", ContaDir: "Default", ContaNome: "Principal", ChatID: "chatgpt", Plano: "Plus", LoginEm: "2026-12-01T00:00:00Z"},
		{ID: "Profile 1@chatgpt", ContaDir: "Profile 1", ContaNome: "Claudia", ChatID: "chatgpt", Plano: "Pro", LoginEm: "2026-12-01T00:00:00Z"},
		{ID: "Default@claude", ContaDir: "Default", ContaNome: "Principal", ChatID: "claude", LoginEm: "2026-12-01T00:00:00Z"},
		{ID: "Profile 1@claude", ContaDir: "Profile 1", ContaNome: "Claudia", ChatID: "claude"},
	}}
}

func mestreDeTeste(t *testing.T) (string, string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "spec_v8.md")
	if err := os.WriteFile(p, []byte("# spec v8\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	soma := sha256.Sum256([]byte("# spec v8\n"))
	return p, hex.EncodeToString(soma[:])
}

func depsDeTeste(t *testing.T, p Perguntador) Deps {
	t.Helper()
	return Deps{
		Perguntador: p,
		Cardapio:    func() (browser.Cardapio, error) { return cardapioDeTeste(), nil },
		Agora:       func() time.Time { return time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC) },
	}
}

func configDeTeste(t *testing.T, modo, chat, conta string) Config {
	t.Helper()
	mestre, _ := mestreDeTeste(t)
	return Config{Origem: string(OrigemDescoberta), Modo: modo, Chat: chat, Conta: conta, Via: ViaCLI, Dest: t.TempDir(), Mestre: mestre}
}

func lerModo(t *testing.T, dest string) Escolha {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dest, ArquivoModo))
	if err != nil {
		t.Fatal(err)
	}
	var e Escolha
	if err := json.Unmarshal(raw, &e); err != nil {
		t.Fatal(err)
	}
	return e
}

func semModo(t *testing.T, dest string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(dest, ArquivoModo)); !os.IsNotExist(err) {
		t.Fatalf("MODO.json não deve existir: %v", err)
	}
}

// AC-E02.1: modo harness por flag, sem chat, sem conta e sem consultar o cardápio.
func TestIniciarModoHarnessPorFlagNaoConsultaOCardapio(t *testing.T) {
	cfg := configDeTeste(t, "harness", "", "")
	d := depsDeTeste(t, &roteiro{})
	d.Cardapio = func() (browser.Cardapio, error) {
		t.Fatal("o cardápio não pode ser consultado")
		return browser.Cardapio{}, nil
	}
	res, err := Iniciar(context.Background(), cfg, d)
	if err != nil || res.Escolha == nil || res.Pendente != nil {
		t.Fatalf("harness: %+v %v", res, err)
	}
	e := lerModo(t, cfg.Dest)
	_, soma := mestreDeTeste(t)
	if e.SchemaVersion != SchemaModo || e.Modo != ModoHarness || e.Via != ViaCLI || e.ChatID != "" || e.ContaDir != "" || e.ContaNome != "" || e.CriadoEm != "2026-12-02T10:00:00Z" || e.Mestre.Caminho != filepath.ToSlash(cfg.Mestre) || len(e.Mestre.SHA256) != len(soma) {
		t.Fatalf("MODO.json inesperado: %+v", e)
	}
}

// AC-E02.2: pergunta de terminal com as opções do modo; [0] cancela sem gravar.
func TestIniciarPerguntaOModoEPermiteCancelar(t *testing.T) {
	r := &roteiro{respostas: []string{"harness"}}
	cfg := configDeTeste(t, "", "", "")
	if _, err := Iniciar(context.Background(), cfg, depsDeTeste(t, r)); err != nil {
		t.Fatal(err)
	}
	if len(r.perguntas) != 1 || r.perguntas[0].ID != "modo" || len(r.perguntas[0].Opcoes) != 2 || r.perguntas[0].Opcoes[0].Valor != "automacao" || r.perguntas[0].Opcoes[1].Valor != "harness" {
		t.Fatalf("pergunta do modo: %+v", r.perguntas)
	}
	if lerModo(t, cfg.Dest).Modo != ModoHarness {
		t.Fatal("a resposta deve virar o modo")
	}
	cancela := &roteiro{err: ErrCancelado}
	cfg2 := configDeTeste(t, "", "", "")
	res, err := Iniciar(context.Background(), cfg2, depsDeTeste(t, cancela))
	if err != nil || !res.Cancelado || res.Escolha != nil {
		t.Fatalf("cancelar retorna sem erro: %+v %v", res, err)
	}
	semModo(t, cfg2.Dest)
}

// AC-E02.3: via agente devolve a próxima pergunta pendente e não grava nada.
func TestIniciarViaAgenteDevolvePerguntaPendenteAteCompletar(t *testing.T) {
	passos := []struct {
		modo, chat, conta, pendente string
	}{
		{"", "", "", "modo"}, {"automacao", "", "", "chat"}, {"automacao", "chatgpt", "", "conta"},
	}
	for _, p := range passos {
		cfg := configDeTeste(t, p.modo, p.chat, p.conta)
		cfg.Via = ViaAgente
		res, err := Iniciar(context.Background(), cfg, depsDeTeste(t, PerguntadorPendente{}))
		if err != nil || res.Pendente == nil || res.Escolha != nil || res.Pendente.ID != p.pendente {
			t.Fatalf("%+v: esperava pendente %s: %+v %v", p, p.pendente, res, err)
		}
		semModo(t, cfg.Dest)
	}
	cfg := configDeTeste(t, "automacao", "chatgpt", "Claudia")
	cfg.Via = ViaAgente
	res, err := Iniciar(context.Background(), cfg, depsDeTeste(t, PerguntadorPendente{}))
	if err != nil || res.Pendente != nil || res.Escolha == nil || res.Escolha.Via != ViaAgente {
		t.Fatalf("com todas as flags não há pendência: %+v %v", res, err)
	}
}

// AC-E02.5: chat do cardápio e depois só as contas com login naquele chat, com o plano.
func TestIniciarAutomacaoMostraOCardapioFiltradoPorLogin(t *testing.T) {
	r := &roteiro{respostas: []string{"chatgpt", "Profile 1"}}
	cfg := configDeTeste(t, "automacao", "", "")
	res, err := Iniciar(context.Background(), cfg, depsDeTeste(t, r))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.perguntas) != 2 || r.perguntas[0].ID != "chat" || len(r.perguntas[0].Opcoes) != 2 {
		t.Fatalf("primeiro, o chat com os 2 chats do cardápio: %+v", r.perguntas)
	}
	conta := r.perguntas[1]
	if conta.ID != "conta" || len(conta.Opcoes) != 2 || !strings.Contains(conta.Opcoes[0].Rotulo+conta.Opcoes[1].Rotulo, "Plus") || !strings.Contains(conta.Opcoes[0].Rotulo+conta.Opcoes[1].Rotulo, "Pro") {
		t.Fatalf("depois, as contas com login e o plano: %+v", conta)
	}
	if res.Escolha.ChatID != "chatgpt" || res.Escolha.ContaDir != "Profile 1" || res.Escolha.ContaNome != "Claudia" {
		t.Fatalf("escolha: %+v", res.Escolha)
	}
	r2 := &roteiro{respostas: []string{"claude", "Default"}}
	if _, err := Iniciar(context.Background(), configDeTeste(t, "automacao", "", ""), depsDeTeste(t, r2)); err != nil || len(r2.perguntas[1].Opcoes) != 1 {
		t.Fatalf("conta sem login no chat não é oferecida: %+v %v", r2.perguntas, err)
	}
}

// AC-E02.6: flags completas pulam as perguntas.
func TestIniciarComFlagsPulaOCardapio(t *testing.T) {
	r := &roteiro{}
	cfg := configDeTeste(t, "automacao", "chatgpt", "claudia")
	res, err := Iniciar(context.Background(), cfg, depsDeTeste(t, r))
	if err != nil || len(r.perguntas) != 0 {
		t.Fatalf("nenhuma pergunta: %v %v", r.perguntas, err)
	}
	e := lerModo(t, cfg.Dest)
	if res.Escolha.ChatID != "chatgpt" || e.ChatID != "chatgpt" || e.ContaNome != "Claudia" || e.ContaDir != "Profile 1" {
		t.Fatalf("MODO.json: %+v", e)
	}
}

// AC-E02.7: entradas inválidas, na ordem, sem gravar MODO.json.
func TestIniciarEntradasInvalidas(t *testing.T) {
	casos := []struct {
		nome            string
		modo, chat, cnt string
		quer            error
		msg             string
	}{
		{"modo", "xyz", "", "", ErrModoInvalido, ""},
		{"chat", "automacao", "inexistente", "", ErrChatDesconhecido, "chat-perfil mapear"},
		{"conta sem login", "automacao", "claude", "Claudia", ErrContaSemLogin, ""},
		{"conta fora do chat", "automacao", "chatgpt", "Fantasma", ErrContaSemLogin, ""},
	}
	for _, c := range casos {
		cfg := configDeTeste(t, c.modo, c.chat, c.cnt)
		_, err := Iniciar(context.Background(), cfg, depsDeTeste(t, &roteiro{}))
		if !errors.Is(err, c.quer) || !strings.Contains(err.Error(), c.msg) {
			t.Fatalf("%s: esperava %v com %q, obteve %v", c.nome, c.quer, c.msg, err)
		}
		semModo(t, cfg.Dest)
	}
}

func TestIniciarCardapioSemChatEContasSemLogin(t *testing.T) {
	vazio := depsDeTeste(t, &roteiro{})
	vazio.Cardapio = func() (browser.Cardapio, error) { return browser.Cardapio{SchemaVersion: browser.SchemaCardapio}, nil }
	if _, err := Iniciar(context.Background(), configDeTeste(t, "automacao", "", ""), vazio); !errors.Is(err, ErrChatDesconhecido) {
		t.Fatalf("cardápio vazio: %v", err)
	}
	semLogin := depsDeTeste(t, &roteiro{respostas: []string{"x"}})
	semLogin.Cardapio = func() (browser.Cardapio, error) {
		return browser.Cardapio{SchemaVersion: browser.SchemaCardapio, Pares: []browser.Par{{ID: "D@chatgpt", ContaDir: "D", ContaNome: "D", ChatID: "chatgpt"}}}, nil
	}
	if _, err := Iniciar(context.Background(), configDeTeste(t, "automacao", "chatgpt", ""), semLogin); !errors.Is(err, ErrContaSemLogin) {
		t.Fatalf("nenhuma conta com login: %v", err)
	}
}

func TestIniciarFalhasDeInfraestrutura(t *testing.T) {
	cfg := configDeTeste(t, "harness", "", "")
	cfg.Mestre = filepath.Join(t.TempDir(), "nao-existe.md")
	if _, err := Iniciar(context.Background(), cfg, depsDeTeste(t, &roteiro{})); err == nil || !strings.Contains(err.Error(), "nao-existe.md") {
		t.Fatalf("mestre ausente: %v", err)
	}
	auto := configDeTeste(t, "automacao", "chatgpt", "Claudia")
	corrompido := depsDeTeste(t, &roteiro{})
	corrompido.Cardapio = func() (browser.Cardapio, error) { return browser.Cardapio{}, errors.New("cardapio corrompido em /x") }
	if _, err := Iniciar(context.Background(), auto, corrompido); err == nil || !strings.Contains(err.Error(), "/x") {
		t.Fatalf("cardápio corrompido: %v", err)
	}
	arq := filepath.Join(t.TempDir(), "arquivo")
	_ = os.WriteFile(arq, []byte("x"), 0o600)
	sob := configDeTeste(t, "harness", "", "")
	sob.Dest = filepath.Join(arq, "dest")
	if _, err := Iniciar(context.Background(), sob, depsDeTeste(t, &roteiro{})); err == nil {
		t.Fatal("gravar sob um arquivo deve falhar")
	}
	erroPerg := &roteiro{err: errors.New("terminal fechou")}
	if _, err := Iniciar(context.Background(), configDeTeste(t, "", "", ""), depsDeTeste(t, erroPerg)); err == nil || !strings.Contains(err.Error(), "terminal fechou") {
		t.Fatalf("erro do perguntador: %v", err)
	}
}

func TestIniciarRecusaRespostaForaDasOpcoes(t *testing.T) {
	for _, r := range []*roteiro{{respostas: []string{"qualquer"}}} {
		if _, err := Iniciar(context.Background(), configDeTeste(t, "", "", ""), depsDeTeste(t, r)); !errors.Is(err, ErrRespostaInvalida) {
			t.Fatalf("modo fora das opções: %v", err)
		}
	}
	r := &roteiro{respostas: []string{"chatgpt", "Fantasma"}}
	if _, err := Iniciar(context.Background(), configDeTeste(t, "automacao", "", ""), depsDeTeste(t, r)); !errors.Is(err, ErrRespostaInvalida) {
		t.Fatalf("conta fora das opções: %v", err)
	}
}

func TestIniciarSemPerguntadorOuRelogioUsaPadroes(t *testing.T) {
	cfg := configDeTeste(t, "harness", "", "")
	res, err := Iniciar(context.Background(), cfg, Deps{})
	if err != nil || res.Escolha == nil || res.Escolha.CriadoEm == "" {
		t.Fatalf("harness sem deps: %+v %v", res, err)
	}
	if res, err := Iniciar(context.Background(), configDeTeste(t, "", "", ""), Deps{}); err != nil || res.Pendente == nil || res.Pendente.ID != "modo" {
		t.Fatalf("sem perguntador a pergunta fica pendente: %+v %v", res, err)
	}
}

// AC-E05.5: chat sem perfil entra pelo mapa: pergunta a URL, mapeia, testa e só então registra o par.
func depsComNovoChat(t *testing.T, r Perguntador, chamadas *[]string) Deps {
	t.Helper()
	menu := cardapioDeTeste()
	d := depsDeTeste(t, r)
	d.Cardapio = func() (browser.Cardapio, error) { return menu, nil }
	d.Contas = func() ([]browser.PerfilConta, error) {
		return []browser.PerfilConta{{Diretorio: "Default", Nome: "Principal"}, {Diretorio: "Profile 1", Nome: "Claudia"}}, nil
	}
	d.NovoChat = func(_ context.Context, chat, url string, conta browser.PerfilConta) error {
		*chamadas = append(*chamadas, chat+"|"+url+"|"+conta.Diretorio)
		menu.Pares = append(menu.Pares, browser.Par{ID: conta.Diretorio + "@" + chat, ContaDir: conta.Diretorio, ContaNome: conta.Nome, ChatID: chat, LoginEm: "2026-12-02T10:00:00Z"})
		return nil
	}
	return d
}

func TestIniciarChatNovoPerguntaAUrlMapeiaERegistraOPar(t *testing.T) {
	var chamadas []string
	r := &roteiro{respostas: []string{"https://chat.novo.org/", "Profile 1"}}
	cfg := configDeTeste(t, "automacao", "meu-chat", "")
	res, err := Iniciar(context.Background(), cfg, depsComNovoChat(t, r, &chamadas))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.perguntas) != 2 || r.perguntas[0].ID != "url" || len(r.perguntas[0].Opcoes) != 0 || r.perguntas[1].ID != "conta" || len(r.perguntas[1].Opcoes) != 2 {
		t.Fatalf("perguntas: %+v", r.perguntas)
	}
	if len(chamadas) != 1 || chamadas[0] != "meu-chat|https://chat.novo.org/|Profile 1" {
		t.Fatalf("o mapa roda com a url e a conta escolhidas: %v", chamadas)
	}
	if res.Escolha.ChatID != "meu-chat" || res.Escolha.ContaDir != "Profile 1" {
		t.Fatalf("escolha: %+v", res.Escolha)
	}
}

func TestIniciarChatNovoComUrlEContaPorFlagNaoPergunta(t *testing.T) {
	var chamadas []string
	r := &roteiro{}
	cfg := configDeTeste(t, "automacao", "meu-chat", "claudia")
	cfg.URL = "https://chat.novo.org/"
	if _, err := Iniciar(context.Background(), cfg, depsComNovoChat(t, r, &chamadas)); err != nil || len(r.perguntas) != 0 || len(chamadas) != 1 {
		t.Fatalf("flags completas: %v %v %v", err, r.perguntas, chamadas)
	}
}

func TestIniciarChatNovoViaAgenteDevolvePendenteDaUrl(t *testing.T) {
	var chamadas []string
	cfg := configDeTeste(t, "automacao", "meu-chat", "")
	cfg.Via = ViaAgente
	res, err := Iniciar(context.Background(), cfg, depsComNovoChat(t, PerguntadorPendente{}, &chamadas))
	if err != nil || res.Pendente == nil || res.Pendente.ID != "url" || len(chamadas) != 0 {
		t.Fatalf("pendente da URL: %+v %v %v", res, err, chamadas)
	}
	semModo(t, cfg.Dest)
}

func TestIniciarChatNovoFalhasEntradasInvalidas(t *testing.T) {
	var chamadas []string
	cfg := configDeTeste(t, "automacao", "meu-chat", "")
	if _, err := Iniciar(context.Background(), cfg, depsComNovoChat(t, &roteiro{respostas: []string{"   "}}, &chamadas)); !errors.Is(err, ErrRespostaInvalida) {
		t.Fatalf("url vazia: %v", err)
	}
	d := depsComNovoChat(t, &roteiro{respostas: []string{"https://x.org/"}}, &chamadas)
	d.NovoChat = func(context.Context, string, string, browser.PerfilConta) error {
		return errors.New("fumaça reprovou")
	}
	cfg2 := configDeTeste(t, "automacao", "meu-chat", "Claudia")
	if _, err := Iniciar(context.Background(), cfg2, d); err == nil || !strings.Contains(err.Error(), "fumaça reprovou") {
		t.Fatalf("falha do mapa: %v", err)
	}
	semMapa := depsComNovoChat(t, &roteiro{respostas: []string{"https://x.org/"}}, &chamadas)
	cfg3 := configDeTeste(t, "automacao", "meu-chat", "Fantasma")
	if _, err := Iniciar(context.Background(), cfg3, semMapa); err == nil {
		t.Fatal("conta fora da pasta de automação deve falhar")
	}
	errContas := depsComNovoChat(t, &roteiro{respostas: []string{"https://x.org/"}}, &chamadas)
	errContas.Contas = func() ([]browser.PerfilConta, error) { return nil, errors.New("Local State ilegível") }
	if _, err := Iniciar(context.Background(), configDeTeste(t, "automacao", "meu-chat", ""), errContas); err == nil || !strings.Contains(err.Error(), "Local State") {
		t.Fatalf("contas ilegíveis: %v", err)
	}
	semContas := depsComNovoChat(t, &roteiro{respostas: []string{"https://x.org/"}}, &chamadas)
	semContas.Contas = nil
	if _, err := Iniciar(context.Background(), configDeTeste(t, "automacao", "meu-chat", ""), semContas); err == nil {
		t.Fatal("sem fonte de contas deve falhar")
	}
}

func TestIniciarSemFonteDeCardapioTrataComoVazio(t *testing.T) {
	d := Deps{Perguntador: &roteiro{}}
	if _, err := Iniciar(context.Background(), configDeTeste(t, "automacao", "", ""), d); !errors.Is(err, ErrChatDesconhecido) {
		t.Fatalf("sem cardápio: %v", err)
	}
}

func TestIniciarChatNovoRecusaContaForaDasOpcoes(t *testing.T) {
	var chamadas []string
	r := &roteiro{respostas: []string{"https://x.org/", "Fantasma"}}
	if _, err := Iniciar(context.Background(), configDeTeste(t, "automacao", "meu-chat", ""), depsComNovoChat(t, r, &chamadas)); !errors.Is(err, ErrRespostaInvalida) || len(chamadas) != 0 {
		t.Fatalf("conta fora das opções: %v %v", err, chamadas)
	}
}
