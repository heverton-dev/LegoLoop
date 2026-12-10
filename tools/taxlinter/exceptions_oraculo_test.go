package main

import "testing"

// TestOraculoSemViolacao prova que o oraculo v5.3 (contrato externo) passa no linter por excecao por arquivo e termo.
func TestOraculoSemViolacao(t *testing.T) {
	vs, err := runLinter([]string{"../../internal/dag/v5/oraculo"})
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range vs {
		t.Errorf("%s:%d termo proibido %q", v.FilePath, v.Violation.Line, v.Violation.ForbiddenTerm)
	}
}
