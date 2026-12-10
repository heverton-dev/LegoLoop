package runtimev5_test

import (
	"errors"
	"testing"

	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
	"github.com/heverton-dev/LegoLoop/internal/runtimev5"
)

func noHumano(id string) v5.Node {
	return v5.Node{ID: id, Name: "revisão", HashPinned: true}
}

// TestAprovacaoExige prova que nó hash_pinned sem aprovação é recusado e nó comum passa.
func TestAprovacaoExige(t *testing.T) {
	dir := t.TempDir()
	if err := runtimev5.ConferirAprovacao(dir, noHumano("h1")); !errors.Is(err, runtimev5.ErrSemAprovacao) {
		t.Errorf("sem aprovação: esperava ErrSemAprovacao, veio %v", err)
	}
	comum := v5.Node{ID: "c1", ExecutionType: "deterministic"}
	if err := runtimev5.ConferirAprovacao(dir, comum); err != nil {
		t.Errorf("nó sem hash_pinned recusado: %v", err)
	}
	n := noHumano("h1")
	if err := runtimev5.Aprovar(dir, n); err != nil {
		t.Fatal(err)
	}
	if err := runtimev5.ConferirAprovacao(dir, n); err != nil {
		t.Errorf("nó aprovado recusado: %v", err)
	}
}

// TestAprovacaoHash prova que alterar o nó depois da aprovação invalida a aprovação.
func TestAprovacaoHash(t *testing.T) {
	dir := t.TempDir()
	original := noHumano("h1")
	if err := runtimev5.Aprovar(dir, original); err != nil {
		t.Fatal(err)
	}
	alterado := original
	alterado.Name = "revisão alterada"
	if err := runtimev5.ConferirAprovacao(dir, alterado); !errors.Is(err, runtimev5.ErrSemAprovacao) {
		t.Errorf("nó alterado: esperava ErrSemAprovacao, veio %v", err)
	}
	if err := runtimev5.ConferirAprovacao(dir, original); err != nil {
		t.Errorf("nó original recusado: %v", err)
	}
	outro := noHumano("h2")
	if err := runtimev5.Aprovar(dir, outro); err != nil {
		t.Fatal(err)
	}
	if err := runtimev5.ConferirAprovacao(dir, original); err != nil {
		t.Errorf("aprovar outro nó apagou a aprovação de h1: %v", err)
	}
}
