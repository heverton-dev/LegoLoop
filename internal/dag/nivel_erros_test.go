package dag_test

import (
	"errors"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
)

// AC-E02.5: ref que o resolvedor não acha dá ErrRefNaoResolvida, sem pânico.
func TestCalcularNivelRefNaoResolvida(t *testing.T) {
	_, err := dag.CalcularNivel([]dag.Node{filho("s", "legoloop-fantasma")}, acervo(map[string][]dag.Node{}))
	if !errors.Is(err, dag.ErrRefNaoResolvida) {
		t.Fatalf("quero ErrRefNaoResolvida, obtive %v", err)
	}
}

func TestCalcularNivelResolvedorNuloComSubprocesso(t *testing.T) {
	_, err := dag.CalcularNivel([]dag.Node{filho("s", "legoloop-a")}, nil)
	if !errors.Is(err, dag.ErrRefNaoResolvida) {
		t.Fatalf("quero ErrRefNaoResolvida com resolvedor nulo, obtive %v", err)
	}
}

// AC-E02.6: ciclo entre processos dá ErrCicloComposicao, sem laço infinito.
func TestCalcularNivelCicloEntreProcessos(t *testing.T) {
	r := acervo(map[string][]dag.Node{
		"a": {filho("x", "b")},
		"b": {filho("y", "a")},
	})
	_, err := dag.CalcularNivel([]dag.Node{filho("s", "a")}, r)
	if !errors.Is(err, dag.ErrCicloComposicao) {
		t.Fatalf("quero ErrCicloComposicao, obtive %v", err)
	}
}

func TestCalcularNivelAutoReferencia(t *testing.T) {
	r := acervo(map[string][]dag.Node{"a": {filho("x", "a")}})
	_, err := dag.CalcularNivel([]dag.Node{filho("s", "a")}, r)
	if !errors.Is(err, dag.ErrCicloComposicao) {
		t.Fatalf("quero ErrCicloComposicao na auto-referência, obtive %v", err)
	}
}

func TestContarEtapasCicloEntreProcessos(t *testing.T) {
	r := acervo(map[string][]dag.Node{
		"a": {filho("x", "b")},
		"b": {filho("y", "a")},
	})
	_, err := dag.ContarEtapas([]dag.Node{filho("s", "a")}, r)
	if !errors.Is(err, dag.ErrCicloComposicao) {
		t.Fatalf("quero ErrCicloComposicao, obtive %v", err)
	}
}
