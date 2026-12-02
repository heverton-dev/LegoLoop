package studioaudit

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestTierDeUsaOPorteQuandoOTierNaoVem(t *testing.T) {
	dest := t.TempDir()
	escreverDest(t, dest, "porte.json", `{"tier": 2}`)
	if got, err := tierDe(ConfigEstresse{Dest: dest}); err != nil || got != 2 {
		t.Fatalf("porte: %d %v", got, err)
	}
	if got, err := tierDe(ConfigEstresse{Dest: dest, Tier: 1}); err != nil || got != 1 {
		t.Fatalf("tier explícito: %d %v", got, err)
	}
	if _, err := tierDe(ConfigEstresse{Dest: t.TempDir()}); err == nil {
		t.Fatal("sem porte.json deve falhar")
	}
}

func TestStatusDe200Erros(t *testing.T) {
	ctx := context.Background()
	if _, err := statusDe200(ctx, http.DefaultClient, "http://[::1"); err == nil {
		t.Fatal("URL inválida deve falhar")
	}
	if _, err := statusDe200(ctx, http.DefaultClient, "http://127.0.0.1:1/"); err == nil {
		t.Fatal("porta fechada deve falhar")
	}
}

func TestFotoDosDadosTier2(t *testing.T) {
	ctx := context.Background()
	dados := t.TempDir()
	if _, err := fotoDosDados(ctx, DepsEstresse{SQLite: sqliteFalso{}}, dados, "agenda", 2); err == nil {
		t.Fatal("sem banco deve falhar")
	}
	escreverDest(t, dados, "agenda.db", "itens\nitens\n")
	foto, err := fotoDosDados(ctx, DepsEstresse{SQLite: sqliteFalso{}}, dados, "agenda", 2)
	if err != nil || foto == nil {
		t.Fatalf("foto: %v %v", foto, err)
	}
	t.Setenv("PATH", t.TempDir())
	if _, err := fotoDosDados(ctx, DepsEstresse{}, dados, "agenda", 2); err == nil {
		t.Fatal("SQLiteCLI sem binário deve falhar")
	}
}

func TestReiniciarUmaVezReprovaDadosAlterados(t *testing.T) {
	f := novoServidorFalso(t, appSaudavel)
	cfg := projetoEstresse(t, 1)
	dados := t.TempDir()
	escreverDest(t, dados, "agenda_data.json", `{"a": 1}`)
	if err := reiniciarUmaVez(context.Background(), cfg, depsEstresse(f), dados, 1, map[string]any{"a": 2.0}); err == nil {
		t.Fatal("dados diferentes devem reprovar")
	}
	if _, err := os.Stat(filepath.Join(dados, "agenda_data.json")); err != nil {
		t.Fatal(err)
	}
}
