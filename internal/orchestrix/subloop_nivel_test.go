package orchestrix

import (
	"errors"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
)

// AC-E01.4: o nivel do Processo filho chega ao DAG filho.
func TestParseSubDAG_PropagaNivel(t *testing.T) {
	proc := fixtureProcessoV2()
	proc.Nivel = dag.NivelMicro
	parsed, err := parseSubDAG(proc)
	if err != nil {
		t.Fatalf("parseSubDAG falhou: %v", err)
	}
	if parsed.Nivel != dag.NivelMicro {
		t.Errorf("Nivel = %q, quero %q", parsed.Nivel, dag.NivelMicro)
	}
}

func TestParseSubDAG_SemNivelFicaVazio(t *testing.T) {
	parsed, err := parseSubDAG(fixtureProcessoV2())
	if err != nil {
		t.Fatalf("parseSubDAG falhou: %v", err)
	}
	if parsed.Nivel != "" {
		t.Errorf("Nivel = %q, quero vazio", parsed.Nivel)
	}
}

func TestParseSubDAG_RecusaNivelInvalido(t *testing.T) {
	proc := fixtureProcessoV2()
	proc.Nivel = dag.Nivel("GIGA")
	_, err := parseSubDAG(proc)
	if !errors.Is(err, dag.ErrNivelInvalido) {
		t.Fatalf("quero ErrNivelInvalido, obtive %v", err)
	}
}
