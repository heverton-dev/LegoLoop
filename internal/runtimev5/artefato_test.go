package runtimev5_test

import (
	"errors"
	"strings"
	"testing"

	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
	"github.com/heverton-dev/LegoLoop/internal/runtimev5"
)

func noComArtefato(caminho any) v5.Node {
	n := v5.Node{ID: "n01_x"}
	if caminho != nil {
		n.RuntimeBinding = map[string]any{"artifact_path": caminho}
	}
	return n
}

// TestArtefatoDoNoResolveVariaveis prova AC-1: a troca de variáveis, o nó sem artefato e o caminho sem variável.
func TestArtefatoDoNoResolveVariaveis(t *testing.T) {
	vars := map[string]string{"DATA": "2026-12-11", "TEMA": "ciclo-15", "PROSA": "out/prosa.json"}
	casos := []struct {
		nome string
		no   v5.Node
		quer string
	}{
		{"duas variáveis", noComArtefato("docs/specs/${DATA}_SPEC_${TEMA}.md"), "docs/specs/2026-12-11_SPEC_ciclo-15.md"},
		{"variável única", noComArtefato("${PROSA}"), "out/prosa.json"},
		{"sem variável", noComArtefato("docs/reports/TDD_REPORT.md"), "docs/reports/TDD_REPORT.md"},
		{"sem artifact_path", noComArtefato(nil), ""},
		{"artifact_path vazio", noComArtefato(""), ""},
		{"artifact_path não é texto", noComArtefato(42), ""},
	}
	for _, c := range casos {
		got, err := runtimev5.ArtefatoDoNo(c.no, vars)
		if err != nil || got != c.quer {
			t.Errorf("%s: veio %q (erro %v), esperado %q", c.nome, got, err, c.quer)
		}
	}
}

// TestArtefatoDoNoRecusaVariavelSemValor prova que o nome que falta aparece no erro.
func TestArtefatoDoNoRecusaVariavelSemValor(t *testing.T) {
	_, err := runtimev5.ArtefatoDoNo(noComArtefato("docs/${DATA}_${TEMA}.md"), map[string]string{"DATA": "x"})
	if !errors.Is(err, runtimev5.ErrVariavelSemValor) {
		t.Fatalf("esperava ErrVariavelSemValor, veio %v", err)
	}
	if msg := err.Error(); !strings.Contains(msg, "TEMA") || strings.Contains(msg, "DATA") {
		t.Errorf("o erro devia citar só TEMA: %q", msg)
	}
}

// TestArtefatoDoNoRecusaCaminhoForaDaRaiz prova que caminho absoluto ou com .. não passa, mesmo vindo de variável.
func TestArtefatoDoNoRecusaCaminhoForaDaRaiz(t *testing.T) {
	casos := []struct {
		nome    string
		caminho string
		valorX  string
	}{
		{"com ..", "../fora.md", ""},
		{"absoluto unix", "/etc/passwd", ""},
		{"absoluto windows", "C:\\Windows\\win.ini", ""},
		{"variável com ..", "docs/${X}", "../../segredo.md"},
		{"variável absoluta", "${X}", "/etc/passwd"},
	}
	for _, c := range casos {
		_, err := runtimev5.ArtefatoDoNo(noComArtefato(c.caminho), map[string]string{"X": c.valorX})
		if !errors.Is(err, runtimev5.ErrArtefatoFora) {
			t.Errorf("%s: esperava ErrArtefatoFora, veio %v", c.nome, err)
		}
	}
}

// TestArtefatoDoNoNaoRepeteATroca prova que um valor com ${...} não vira nova troca.
func TestArtefatoDoNoNaoRepeteATroca(t *testing.T) {
	got, err := runtimev5.ArtefatoDoNo(noComArtefato("docs/${A}.md"), map[string]string{"A": "${B}", "B": "errado"})
	if err != nil || got != "docs/${B}.md" {
		t.Errorf("veio %q (erro %v), esperado docs/${B}.md", got, err)
	}
}
