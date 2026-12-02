package browser

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// localStateDeTeste cria <perfilDir>/Local State com 3 contas.
func localStateDeTeste(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	conteudo := `{"profile":{"info_cache":{"Default":{"name":"Principal","user_name":"p@x.org"},"Profile 1":{"name":"Claudia","user_name":"c@x.org"},"Profile 2":{"name":"Marcos","user_name":"m@x.org"}}}}`
	if err := os.WriteFile(filepath.Join(dir, "Local State"), []byte(conteudo), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

var t0 = time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)

func TestCardapioRegistraParGravaAtomicoEMantemEstadoDoNavegador(t *testing.T) {
	home, perfis := t.TempDir(), localStateDeTeste(t)
	if err := SalvarEstado(home, EstadoNavegador{PerfilDiretorio: "Default", PerfilNome: "Principal", Porta: 9222, AtualizadoEm: "2026-01-01T00:00:00Z"}); err != nil {
		t.Fatal(err)
	}
	antes, _ := os.ReadFile(CaminhoEstado(home))
	c, err := CarregarCardapio(home)
	if err != nil || len(c.Pares) != 0 || c.SchemaVersion != SchemaCardapio {
		t.Fatalf("cardápio ausente deve vir vazio: %+v %v", c, err)
	}
	par, err := c.Registrar(perfis, "Claudia", "chatgpt", "Plus", t0)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Salvar(home); err != nil {
		t.Fatal(err)
	}
	if par.ID != "Profile 1@chatgpt" || par.ContaNome != "Claudia" || par.Plano != "Plus" || par.LoginEm != "" {
		t.Fatalf("par inesperado: %+v", par)
	}
	relido, err := CarregarCardapio(home)
	if err != nil || len(relido.Pares) != 1 || relido.Pares[0] != par {
		t.Fatalf("releitura divergente: %+v %v", relido, err)
	}
	depois, _ := os.ReadFile(CaminhoEstado(home))
	if string(antes) != string(depois) {
		t.Fatal("browser_state.json deve ficar byte a byte igual")
	}
	entradas, _ := os.ReadDir(filepath.Dir(CaminhoCardapio(home)))
	for _, e := range entradas {
		if strings.Contains(e.Name(), ".tmp") {
			t.Fatalf("sobrou temporário: %s", e.Name())
		}
	}
}

func TestCardapioRegistrarRecusaContaForaDaPastaDeAutomacao(t *testing.T) {
	home, perfis := t.TempDir(), localStateDeTeste(t)
	c, _ := CarregarCardapio(home)
	if _, err := c.Registrar(perfis, "Fantasma", "chatgpt", "", t0); !errors.Is(err, ErrPerfilNaoEncontrado) || len(c.Pares) != 0 {
		t.Fatalf("esperava ErrPerfilNaoEncontrado sem par: %v %+v", err, c.Pares)
	}
	if _, err := os.Stat(CaminhoCardapio(home)); !os.IsNotExist(err) {
		t.Fatalf("nenhum arquivo deve ser gravado: %v", err)
	}
	for _, chat := range []string{"", "A", "a/b", "..", strings.Repeat("a", 33)} {
		if _, err := c.Registrar(perfis, "Claudia", chat, "", t0); !errors.Is(err, ErrCardapioInvalido) {
			t.Fatalf("chat %q: esperava ErrCardapioInvalido, obteve %v", chat, err)
		}
	}
}

func TestCardapioRegistrarDeNovoAtualizaOPlanoEMantemLoginEUso(t *testing.T) {
	perfis := localStateDeTeste(t)
	c := Cardapio{SchemaVersion: SchemaCardapio}
	par, _ := c.Registrar(perfis, "c@x.org", "chatgpt", "Free", t0)
	if err := c.ConfirmarLogin(par.ID, t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := c.RegistrarUso(par.ID, t0.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	novo, err := c.Registrar(perfis, "Profile 1", "chatgpt", "Plus", t0.Add(3*time.Hour))
	if err != nil || len(c.Pares) != 1 || novo.Plano != "Plus" || novo.LoginEm != "2026-12-02T11:00:00Z" || novo.UltimoUsoEm != "2026-12-02T12:00:00Z" {
		t.Fatalf("upsert deve manter login e uso: %+v %v", novo, err)
	}
}

func TestCardapioLoginEUsoExigemParExistente(t *testing.T) {
	c := Cardapio{SchemaVersion: SchemaCardapio}
	if err := c.ConfirmarLogin("x@y", t0); !errors.Is(err, ErrParNaoEncontrado) {
		t.Fatalf("confirmar: %v", err)
	}
	if err := c.RegistrarUso("x@y", t0); !errors.Is(err, ErrParNaoEncontrado) {
		t.Fatalf("uso: %v", err)
	}
	if err := c.Remover("x@y"); !errors.Is(err, ErrParNaoEncontrado) {
		t.Fatalf("remover: %v", err)
	}
}

func TestCardapioParesComLoginFiltraPorChatEOrdenaPorUso(t *testing.T) {
	perfis := localStateDeTeste(t)
	c := Cardapio{SchemaVersion: SchemaCardapio}
	for _, conta := range []string{"Default", "Profile 1", "Profile 2"} {
		if _, err := c.Registrar(perfis, conta, "chatgpt", "", t0); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := c.Registrar(perfis, "Default", "claude", "", t0); err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"Default@chatgpt", "Profile 1@chatgpt", "Default@claude"} {
		if err := c.ConfirmarLogin(id, t0); err != nil {
			t.Fatal(err)
		}
		if i < 2 {
			_ = c.RegistrarUso(id, t0.Add(time.Duration(i+1)*time.Hour))
		}
	}
	got := c.ParesComLogin("chatgpt")
	if len(got) != 2 || got[0].ID != "Profile 1@chatgpt" || got[1].ID != "Default@chatgpt" {
		t.Fatalf("2 pares com login, o de uso mais recente primeiro: %+v", got)
	}
	if len(c.ParesComLogin("nenhum")) != 0 {
		t.Fatal("chat sem par não devolve nada")
	}
	chats := c.Chats()
	if len(chats) != 2 || chats[0] != "chatgpt" || chats[1] != "claude" {
		t.Fatalf("chats do cardápio: %v", chats)
	}
	if todos := c.Ordenados(); todos[0].ID != "Profile 1@chatgpt" || todos[len(todos)-1].UltimoUsoEm != "" {
		t.Fatalf("ordenação por uso: %+v", todos)
	}
}

func TestCardapioRemovePar(t *testing.T) {
	perfis := localStateDeTeste(t)
	c := Cardapio{SchemaVersion: SchemaCardapio}
	par, _ := c.Registrar(perfis, "Default", "chatgpt", "", t0)
	if err := c.Remover(par.ID); err != nil || len(c.Pares) != 0 {
		t.Fatalf("remover: %v %+v", err, c.Pares)
	}
}

func TestCardapioCorrompidoNaoEApagadoNemSobrescrito(t *testing.T) {
	casos := map[string]string{
		"json inválido":      "{nao json",
		"campo desconhecido": `{"schema_version":"studio_cardapio.v1","pares":[],"extra":1}`,
		"schema errado":      `{"schema_version":"v0","pares":[]}`,
		"par sem id":         `{"schema_version":"studio_cardapio.v1","pares":[{"conta_diretorio":"a"}]}`,
	}
	for nome, conteudo := range casos {
		home := t.TempDir()
		cam := CaminhoCardapio(home)
		if err := os.MkdirAll(filepath.Dir(cam), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(cam, []byte(conteudo), 0o600); err != nil {
			t.Fatal(err)
		}
		_, err := CarregarCardapio(home)
		if !errors.Is(err, ErrCardapioInvalido) || !strings.Contains(err.Error(), cam) {
			t.Fatalf("%s: esperava ErrCardapioInvalido citando o caminho: %v", nome, err)
		}
		if depois, _ := os.ReadFile(cam); string(depois) != conteudo {
			t.Fatalf("%s: o arquivo não pode mudar", nome)
		}
	}
}

func TestCardapioSalvarFalhaSobArquivo(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "arquivo")
	if err := os.WriteFile(arq, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	c := Cardapio{SchemaVersion: SchemaCardapio}
	if err := c.Salvar(arq); err == nil {
		t.Fatal("salvar sob um arquivo deve falhar")
	}
}

func cardapioGrande(n int) Cardapio {
	c := Cardapio{SchemaVersion: SchemaCardapio}
	for i := 0; i < n; i++ {
		c.Pares = append(c.Pares, Par{ID: fmt.Sprintf("Profile %d@chat%d", i, i%5), ContaDir: fmt.Sprintf("Profile %d", i), ContaNome: "c", ChatID: fmt.Sprintf("chat%d", i%5), Plano: "Plus",
			LoginEm: t0.Format(time.RFC3339), UltimoUsoEm: t0.Add(time.Duration(i) * time.Minute).Format(time.RFC3339)})
	}
	return c
}

// AC-NF.5: 500 pares carregam e filtram em menos de 100 ms.
func TestCardapioCom500ParesNaoPassaDe100ms(t *testing.T) {
	home := t.TempDir()
	c := cardapioGrande(500)
	if err := c.Salvar(home); err != nil {
		t.Fatal(err)
	}
	inicio := time.Now()
	car, err := CarregarCardapio(home)
	com := car.ParesComLogin("chat3")
	if dur := time.Since(inicio); err != nil || len(com) != 100 || dur > 100*time.Millisecond {
		t.Fatalf("500 pares: %v %d em %s", err, len(com), dur)
	}
}

func BenchmarkCardapioCom500Pares(b *testing.B) {
	home := b.TempDir()
	c := cardapioGrande(500)
	if err := c.Salvar(home); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		car, err := CarregarCardapio(home)
		if err != nil || len(car.ParesComLogin("chat3")) != 100 {
			b.Fatal(err)
		}
	}
}

func TestCardapioRemoverChatTiraTodosOsParesDoChat(t *testing.T) {
	perfis := localStateDeTeste(t)
	c := Cardapio{SchemaVersion: SchemaCardapio}
	for _, conta := range []string{"Default", "Profile 1"} {
		_, _ = c.Registrar(perfis, conta, "chatgpt", "", t0)
	}
	_, _ = c.Registrar(perfis, "Default", "claude", "", t0)
	if n := c.RemoverChat("chatgpt"); n != 2 || len(c.Pares) != 1 || c.Pares[0].ChatID != "claude" {
		t.Fatalf("deve remover os 2 pares do chat: %d %+v", n, c.Pares)
	}
	if n := c.RemoverChat("nenhum"); n != 0 {
		t.Fatalf("chat ausente remove 0: %d", n)
	}
}
