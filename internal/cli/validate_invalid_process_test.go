package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidate_ErrInvalidProcessQuandoIdOuNomeVazio(t *testing.T) {
	dir := t.TempDir()

	// Caso 1: sem nome
	dagSemNome := filepath.Join(dir, "sem_nome.dag.json")
	if err := os.WriteFile(dagSemNome, []byte(`{"id":"p1","name":"","nodes":[{"id":"n1","type":"skill","ref":"s","routing":{"mode":"manual","model":"m"},"output":{"artifact":"a.txt","gate":"true"}}]}`), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	d := Deps{Stdout: &stdout, Stderr: &stderr}
	code := cmdValidate(context.Background(), []string{dagSemNome}, d)
	if code != 1 {
		t.Errorf("esperava exit code 1 para DAG sem nome, obteve %d", code)
	}
	if !strings.Contains(stderr.String(), "ErrInvalidProcess") {
		t.Errorf("stderr deve conter ErrInvalidProcess, obteve: %s", stderr.String())
	}

	// Caso 2: sem id
	stdout.Reset()
	stderr.Reset()
	dagSemID := filepath.Join(dir, "sem_id.dag.json")
	if err := os.WriteFile(dagSemID, []byte(`{"id":"","name":"proc","nodes":[{"id":"n1","type":"skill","ref":"s","routing":{"mode":"manual","model":"m"},"output":{"artifact":"a.txt","gate":"true"}}]}`), 0o644); err != nil {
		t.Fatal(err)
	}

	code2 := cmdValidate(context.Background(), []string{dagSemID}, d)
	if code2 != 1 {
		t.Errorf("esperava exit code 1 para DAG sem id, obteve %d", code2)
	}
	if !strings.Contains(stderr.String(), "ErrInvalidProcess") {
		t.Errorf("stderr deve conter ErrInvalidProcess, obteve: %s", stderr.String())
	}
}
