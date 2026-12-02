package studioarchitect

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/jail"
)

func TestGravarJSONRecusaEscapeDaRaiz(t *testing.T) {
	err := gravarJSON(t.TempDir(), "../fora.json", map[string]int{"a": 1})
	if !errors.Is(err, jail.ErrEscapeRaiz) {
		t.Fatalf("esperava ErrEscapeRaiz, obteve %v", err)
	}
}

func TestGravarJSONFalhaNoMarshal(t *testing.T) {
	if err := gravarJSON(t.TempDir(), "x.json", make(chan int)); err == nil {
		t.Fatal("valor sem representação JSON deve falhar")
	}
}

func TestGravarJSONFalhaNaEscritaDoTemporario(t *testing.T) {
	dest := t.TempDir()
	if err := os.Mkdir(filepath.Join(dest, "x.json.tmp"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := gravarJSON(dest, "x.json", map[string]int{"a": 1}); err == nil {
		t.Fatal("temp bloqueado deve falhar")
	}
}

func TestGravarJSONFalhaNoRenameLimpaTemporario(t *testing.T) {
	dest := t.TempDir()
	if err := os.Mkdir(filepath.Join(dest, "x.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := gravarJSON(dest, "x.json", map[string]int{"a": 1}); err == nil {
		t.Fatal("alvo que é pasta deve falhar no rename")
	}
	if _, err := os.Stat(filepath.Join(dest, "x.json.tmp")); !os.IsNotExist(err) {
		t.Fatalf("temp deve ser removido, obteve %v", err)
	}
}
