package studioapps

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/browser"
)

// modoGravadoPara cria MODO.json de verdade pelo Iniciar e devolve a pasta e a config.
func modoGravadoPara(t *testing.T, modo, chat, conta string) (string, Config) {
	t.Helper()
	cfg := configDeTeste(t, modo, chat, conta)
	if _, err := Iniciar(context.Background(), cfg, depsDeTeste(t, &roteiro{})); err != nil {
		t.Fatal(err)
	}
	return cfg.Dest, cfg
}

func reescreverModo(t *testing.T, dest, de, para string) {
	t.Helper()
	cam := filepath.Join(dest, ArquivoModo)
	raw, err := os.ReadFile(cam)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), de) {
		t.Fatalf("MODO.json sem %q: %s", de, raw)
	}
	if err := os.WriteFile(cam, []byte(strings.Replace(string(raw), de, para, 1)), 0o600); err != nil {
		t.Fatal(err)
	}
}

// AC-E02.8: cada n00 aceita só o modo dele e só um MODO.json íntegro.
func TestConfirmarModoAceitaSoOModoDoProcesso(t *testing.T) {
	destH, _ := modoGravadoPara(t, "harness", "", "")
	destA, _ := modoGravadoPara(t, "automacao", "chatgpt", "Claudia")
	if e, err := ConfirmarModo(destH, ModoHarness, ""); err != nil || e.Modo != ModoHarness {
		t.Fatalf("harness no n00 harness: %+v %v", e, err)
	}
	if e, err := ConfirmarModo(destA, ModoAutomacao, ""); err != nil || e.ChatID != "chatgpt" {
		t.Fatalf("automação no n00 automação: %+v %v", e, err)
	}
	if _, err := ConfirmarModo(destH, ModoAutomacao, ""); !errors.Is(err, ErrModoAusente) {
		t.Fatalf("harness no n00 de automação: %v", err)
	}
	if _, err := ConfirmarModo(destA, ModoHarness, ""); !errors.Is(err, ErrModoAusente) {
		t.Fatalf("automação no n00 harness: %v", err)
	}
	if e, err := ConfirmarModo(destA, "", ""); err != nil || e.Modo != ModoAutomacao {
		t.Fatalf("modo vazio aceita qualquer modo válido: %+v %v", e, err)
	}
}

func TestConfirmarModoRecusaMODOJsonDefeituoso(t *testing.T) {
	casos := []struct {
		nome string
		muda func(t *testing.T, dest string)
	}{
		{"ausente", func(t *testing.T, dest string) { _ = os.Remove(filepath.Join(dest, ArquivoModo)) }},
		{"json inválido", func(t *testing.T, dest string) {
			_ = os.WriteFile(filepath.Join(dest, ArquivoModo), []byte("{nao json"), 0o600)
		}},
		{"campo desconhecido", func(t *testing.T, dest string) { reescreverModo(t, dest, `"modo"`, `"extra": 1, "modo"`) }},
		{"schema errado", func(t *testing.T, dest string) { reescreverModo(t, dest, SchemaModo, "studio_modo.v0") }},
		{"modo desconhecido", func(t *testing.T, dest string) { reescreverModo(t, dest, `"harness"`, `"outro"`) }},
		{"harness com chat", func(t *testing.T, dest string) { reescreverModo(t, dest, `"via"`, `"chat_id": "x", "via"`) }},
	}
	for _, c := range casos {
		dest, _ := modoGravadoPara(t, "harness", "", "")
		c.muda(t, dest)
		if _, err := ConfirmarModo(dest, ModoHarness, ""); !errors.Is(err, ErrModoAusente) {
			t.Fatalf("%s: esperava ErrModoAusente, obteve %v", c.nome, err)
		}
	}
	dest, _ := modoGravadoPara(t, "automacao", "chatgpt", "Claudia")
	reescreverSemChat := func() { reescreverModo(t, dest, `"chat_id": "chatgpt",`, "") }
	reescreverSemChat()
	if _, err := ConfirmarModo(dest, ModoAutomacao, ""); !errors.Is(err, ErrModoAusente) {
		t.Fatalf("automação sem chat: %v", err)
	}
}

func TestConfirmarModoConfereOSHA256DaSpec(t *testing.T) {
	dest, cfg := modoGravadoPara(t, "harness", "", "")
	if err := os.WriteFile(cfg.Mestre, []byte("# spec alterada\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ConfirmarModo(dest, ModoHarness, ""); !errors.Is(err, ErrModoAusente) || !strings.Contains(err.Error(), "sha256") {
		t.Fatalf("sha256 que não confere: %v", err)
	}
	if err := os.Remove(cfg.Mestre); err != nil {
		t.Fatal(err)
	}
	if _, err := ConfirmarModo(dest, ModoHarness, ""); !errors.Is(err, ErrModoAusente) {
		t.Fatalf("spec ausente: %v", err)
	}
}

func TestConfirmarModoResolveCaminhoRelativoPelaRaiz(t *testing.T) {
	raiz := t.TempDir()
	rel := "docs/spec_v8.md"
	if err := os.MkdirAll(filepath.Join(raiz, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(raiz, filepath.FromSlash(rel)), []byte("# spec v8\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := Config{Origem: string(OrigemDescoberta), Modo: "harness", Via: ViaCLI, Dest: t.TempDir(), Mestre: filepath.Join(raiz, filepath.FromSlash(rel))}
	if _, err := Iniciar(context.Background(), cfg, depsDeTeste(t, &roteiro{})); err != nil {
		t.Fatal(err)
	}
	reescreverModo(t, cfg.Dest, filepath.ToSlash(cfg.Mestre), rel)
	if _, err := ConfirmarModo(cfg.Dest, ModoHarness, raiz); err != nil {
		t.Fatalf("relativo à raiz: %v", err)
	}
}

// AC-E05.7: o fechamento marca o uso do par e o cardápio ordena pelo uso mais recente.
func TestRegistrarUsoMarcaOParEOrdenaOCardapio(t *testing.T) {
	c := cardapioDeTeste()
	agora := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	e := Escolha{Modo: ModoAutomacao, ChatID: "chatgpt", ContaDir: "Profile 1"}
	if err := RegistrarUso(&c, e, agora); err != nil {
		t.Fatal(err)
	}
	if err := RegistrarUso(&c, Escolha{Modo: ModoAutomacao, ChatID: "claude", ContaDir: "Default"}, agora.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	ord := c.Ordenados()
	if ord[0].ID != "Default@claude" || ord[1].ID != "Profile 1@chatgpt" || ord[1].UltimoUsoEm != "2026-12-02T12:00:00Z" {
		t.Fatalf("ordem por uso: %+v", ord)
	}
}

func TestRegistrarUsoHarnessNaoMexeNoCardapioEParAusenteFalha(t *testing.T) {
	c := cardapioDeTeste()
	antes := len(c.Ordenados())
	if err := RegistrarUso(&c, Escolha{Modo: ModoHarness}, time.Now()); err != nil {
		t.Fatalf("harness não usa conta: %v", err)
	}
	for _, p := range c.Pares {
		if p.UltimoUsoEm != "" {
			t.Fatalf("harness não marca uso: %+v", p)
		}
	}
	if err := RegistrarUso(&c, Escolha{Modo: ModoAutomacao, ChatID: "nenhum", ContaDir: "X"}, time.Now()); !errors.Is(err, browser.ErrParNaoEncontrado) {
		t.Fatalf("par ausente: %v", err)
	}
	if len(c.Ordenados()) != antes {
		t.Fatal("o cardápio não muda")
	}
}
