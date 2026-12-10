package triagem

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func gravarTriagemAlias(t *testing.T, dir string, etapas ...string) {
	t.Helper()
	b, err := json.Marshal(GerarTriagemPadrao("proc", etapas))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ArquivoTriagem), b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestConferirAlias(t *testing.T) {
	nos := []NoAlias{{ID: "e01-novo", LegacyID: "01-antigo"}, {ID: "e02-novo", LegacyID: "02-antigo"}}

	t.Run("cobre por legacy_id", func(t *testing.T) {
		dir := t.TempDir()
		gravarTriagemAlias(t, dir, "01-antigo", "02-antigo")
		if err := ConferirAlias(dir, nos); err != nil {
			t.Fatalf("esperava sucesso, obtive %v", err)
		}
	})
	t.Run("cobre por id", func(t *testing.T) {
		dir := t.TempDir()
		gravarTriagemAlias(t, dir, "e01-novo", "e02-novo")
		if err := ConferirAlias(dir, nos); err != nil {
			t.Fatalf("esperava sucesso, obtive %v", err)
		}
	})
	t.Run("mistura id e legacy_id", func(t *testing.T) {
		dir := t.TempDir()
		gravarTriagemAlias(t, dir, "e01-novo", "02-antigo")
		if err := ConferirAlias(dir, nos); err != nil {
			t.Fatalf("esperava sucesso, obtive %v", err)
		}
	})
	t.Run("nó sem regra falha e cita o id", func(t *testing.T) {
		dir := t.TempDir()
		gravarTriagemAlias(t, dir, "01-antigo")
		err := ConferirAlias(dir, nos)
		if err == nil || !strings.Contains(err.Error(), "não cobre") || !strings.Contains(err.Error(), "e02-novo") {
			t.Fatalf("esperava falha citando e02-novo, obtive %v", err)
		}
	})
	t.Run("legacy_id vazio não casa regra vazia", func(t *testing.T) {
		dir := t.TempDir()
		gravarTriagemAlias(t, dir, "")
		if err := ConferirAlias(dir, []NoAlias{{ID: "e01-novo"}}); err == nil {
			t.Fatal("esperava falha: legacy_id vazio não pode casar")
		}
	})
}

func TestConferirAliasErrosDeArquivo(t *testing.T) {
	nos := []NoAlias{{ID: "a"}, {ID: "b"}}
	dir := t.TempDir()
	if err := ConferirAlias(dir, nos); err == nil || !strings.Contains(err.Error(), ArquivoTriagem) {
		t.Fatalf("esperava erro de arquivo ausente, obtive %v", err)
	}
	arq := filepath.Join(dir, ArquivoTriagem)
	if err := os.WriteFile(arq, []byte("{invalido"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ConferirAlias(dir, nos); err == nil || !strings.Contains(err.Error(), "ilegível") {
		t.Fatalf("esperava erro de JSON ilegível, obtive %v", err)
	}
	invalida, _ := json.Marshal(TriagemSpec{SchemaVersion: "errada"})
	if err := os.WriteFile(arq, invalida, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ConferirAlias(dir, nos); err == nil || !strings.Contains(err.Error(), "inválida") {
		t.Fatalf("esperava erro de triagem inválida, obtive %v", err)
	}
}
