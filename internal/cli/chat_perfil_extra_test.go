package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/browser"
	"github.com/heverton-dev/LegoLoop/internal/chatperfil"
	"github.com/heverton-dev/LegoLoop/internal/geminicreator"
)

func TestChatPerfilMapearUsaONomeInformadoESemEntradaNaoEscolhe(t *testing.T) {
	home := homeComContas(t)
	d, _, _ := depsChat(t, home, &sessaoChatFalsa{dom: dom("")}, "")
	if code := rodarChat(t, d, "mapear", "--url", "https://chat.site.org/", "--id", "chatgpt", "--nome", "Meu ChatGPT"); code != 0 {
		t.Fatalf("mapear com nome: %d", code)
	}
	if p, _ := armazemDoHome(d).Carregar("chatgpt"); p.Nome != "Meu ChatGPT" {
		t.Fatalf("nome informado: %q", p.Nome)
	}
	ambiguo := dom(`,{"seletor":"#enviar2","tag":"button","aria":"Enviar","visivel":true}`)
	d2, _, errOut := depsChat(t, homeComContas(t), &sessaoChatFalsa{dom: ambiguo}, "")
	d2.Stdin = nil
	if code := rodarChat(t, d2, "mapear", "--url", "https://chat.site.org/", "--id", "chatgpt"); code != 1 || !strings.Contains(errOut.String(), "candidatos") {
		t.Fatalf("sem entrada: %d %s", code, errOut)
	}
}

func TestChatPerfilListarVazioEmJSONEArmazemCorrompido(t *testing.T) {
	home := homeComContas(t)
	d, out, _ := depsChat(t, home, &sessaoChatFalsa{}, "")
	if code := rodarChat(t, d, "listar", "--json"); code != 0 || strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("lista vazia em JSON deve ser []: %d %q", code, out)
	}
	dir := chatperfil.DirDoHome(home)
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(filepath.Join(dir, "ruim.json"), []byte("{nao json"), 0o600)
	if code := rodarChat(t, d, "listar"); code != 1 {
		t.Fatalf("armazém corrompido: %d", code)
	}
}

func TestChatPerfilLocalStateCorrompidoFalha(t *testing.T) {
	home := homeComContas(t)
	salvarPerfilNoHome(t, home)
	_ = os.WriteFile(filepath.Join(browser.PerfilPadrao(home), "Local State"), []byte("{nao json"), 0o600)
	d, _, _ := depsChat(t, home, &sessaoChatFalsa{}, "")
	if code := rodarChat(t, d, "testar", "--id", "chatgpt", "--conta", "Claudia"); code != 1 {
		t.Fatalf("testar: %d", code)
	}
	if code := rodarChat(t, d, "mapear", "--url", "https://a.org/", "--id", "abc", "--conta", "Claudia"); code != 1 {
		t.Fatalf("mapear: %d", code)
	}
	var errBuf, out bytes.Buffer
	dc := Deps{Home: home, Stdout: &out, Stderr: &errBuf}
	if code := cmdStudioApps(context.Background(), []string{"cardapio", "remover", "--conta", "Claudia", "--chat", "chatgpt"}, dc); code != 1 {
		t.Fatalf("cardapio remover: %d", code)
	}
}

func TestChatPerfilCardapioCorrompidoDerrubaTestarERemover(t *testing.T) {
	home := homeComContas(t)
	salvarPerfilNoHome(t, home)
	cam := browser.CaminhoCardapio(home)
	_ = os.MkdirAll(filepath.Dir(cam), 0o755)
	_ = os.WriteFile(cam, []byte("{nao json"), 0o600)
	d, _, _ := depsChat(t, home, &sessaoChatFalsa{}, "")
	if code := rodarChat(t, d, "testar", "--id", "chatgpt", "--conta", "Claudia"); code != 1 {
		t.Fatalf("testar com cardápio corrompido: %d", code)
	}
	d2, _, _ := depsChat(t, home, &sessaoChatFalsa{envio: "SEM_CAIXA"}, "")
	if code := rodarChat(t, d2, "testar", "--id", "chatgpt", "--conta", "Claudia"); code != 1 {
		t.Fatalf("seletor ausente com cardápio corrompido: %d", code)
	}
	if code := rodarChat(t, d, "remover", "--id", "chatgpt"); code != 1 {
		t.Fatalf("remover com cardápio corrompido: %d", code)
	}
}

// Com um arquivo no lugar da pasta de perfis nada é gravado e cada comando sai com 1.
func TestMapearFalhaAoGravarSobArquivo(t *testing.T) {
	home := homeComContas(t)
	if err := os.WriteFile(chatperfil.DirDoHome(home), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	d, _, _ := depsChat(t, home, &sessaoChatFalsa{dom: dom("")}, "")
	if code := rodarChat(t, d, "mapear", "--url", "https://chat.site.org/", "--id", "chatgpt"); code != 1 {
		t.Fatalf("mapear: %d", code)
	}
}

// sessaoComEfeito roda efeito no primeiro envio, para simular mudança de disco durante a fumaça.
type sessaoComEfeito struct {
	sessaoChatFalsa
	efeito func()
}

func (s *sessaoComEfeito) Avaliar(ctx context.Context, expr string) (string, error) {
	if strings.HasPrefix(expr, "/*enviar*/") && s.efeito != nil {
		s.efeito()
		s.efeito = nil
	}
	return s.sessaoChatFalsa.Avaliar(ctx, expr)
}

func TestChatPerfilTestarFalhaAoGravarOResultado(t *testing.T) {
	home := homeComContas(t)
	salvarPerfilNoHome(t, home)
	arq := filepath.Join(chatperfil.DirDoHome(home), "chatgpt.json")
	s := &sessaoComEfeito{efeito: func() {
		_ = os.Remove(arq)
		_ = os.MkdirAll(filepath.Join(arq, "filho"), 0o755)
	}}
	d, _, _ := depsChat(t, home, &s.sessaoChatFalsa, "")
	d.ChatPerfil.Driver.ConectarSessao = func(context.Context) (geminicreator.SessaoCDP, error) { return s, nil }
	if code := rodarChat(t, d, "testar", "--id", "chatgpt", "--conta", "Claudia"); code != 1 {
		t.Fatalf("gravar o perfil falho: %d", code)
	}
}

func TestChatPerfilTestarFalhaAoRegistrarOPar(t *testing.T) {
	home := homeComContas(t)
	salvarPerfilNoHome(t, home)
	ls := filepath.Join(browser.PerfilPadrao(home), "Local State")
	s := &sessaoComEfeito{efeito: func() { _ = os.WriteFile(ls, []byte("{nao json"), 0o600) }}
	d, _, _ := depsChat(t, home, &s.sessaoChatFalsa, "")
	d.ChatPerfil.Driver.ConectarSessao = func(context.Context) (geminicreator.SessaoCDP, error) { return s, nil }
	if code := rodarChat(t, d, "testar", "--id", "chatgpt", "--conta", "Claudia"); code != 1 {
		t.Fatalf("registrar o par falho: %d", code)
	}
}
