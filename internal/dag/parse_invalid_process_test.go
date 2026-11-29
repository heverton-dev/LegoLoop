package dag_test

import (
	"errors"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
)

func TestParse_ErrInvalidProcessQuandoNomeVazio(t *testing.T) {
	raw := []byte(`{
		"name": "   ",
		"nodes": [
			{
				"id": "n1",
				"type": "skill",
				"ref": "minha-skill",
				"routing": {"mode": "manual", "model": "sonnet"},
				"output": {"artifact": "a.txt", "gate": "true"}
			}
		]
	}`)

	_, err := dag.Parse(raw)
	if err == nil {
		t.Fatal("esperava erro ao parsear DAG com name vazio")
	}
	if !errors.Is(err, dag.ErrInvalidProcess) {
		t.Fatalf("esperava ErrInvalidProcess, obteve: %v", err)
	}
}
