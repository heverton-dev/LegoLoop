package studioaudit

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// Achado do SX-26: sem Servir injetado, RodarEstresse usa o servidor real e não derruba o processo.
func TestRodarEstresseSemServirUsaOReal(t *testing.T) {
	cfg := ConfigEstresse{Dest: t.TempDir(), DirRecibos: t.TempDir(), Slug: "agenda", SHA256Pacote: strings.Repeat("a", 64), Tier: 1, Timeout: 30 * time.Second}
	r, err := RodarEstresse(context.Background(), cfg, DepsEstresse{})
	if !errors.Is(err, ErrAuditoriaReprovada) || r.Status != StatusReprovado {
		t.Fatalf("projeto sem go.mod deve reprovar sem pânico: %+v %v", r, err)
	}
}
