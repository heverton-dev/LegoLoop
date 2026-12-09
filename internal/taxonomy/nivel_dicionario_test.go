package taxonomy_test

import (
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/taxonomy"
)

// AC-E05.1: o dicionário tem o termo "Nível" com os cinco valores.
func TestDicionarioTemTermoNivel(t *testing.T) {
	dict, err := taxonomy.ObterDicionario()
	if err != nil {
		t.Fatalf("ObterDicionario falhou: %v", err)
	}
	var def string
	for _, term := range dict.Terms {
		if term.ApprovedTerm == "Nível" {
			def = term.StrictDefinition
		}
	}
	if def == "" {
		t.Fatal("termo \"Nível\" ausente do dicionário")
	}
	for _, v := range []string{"NANO", "MICRO", "MACRO", "HIPER", "MEGA"} {
		if !strings.Contains(def, v) {
			t.Errorf("definição de Nível sem o valor %s: %q", v, def)
		}
	}
}

// AC-E05.1: "macro" sai da lista proibida de Skill.
func TestMacroNaoEhMaisProibido(t *testing.T) {
	if canon, proibido := taxonomy.CheckForbidden("macro"); proibido {
		t.Errorf("\"macro\" ainda é proibido (canônico %q)", canon)
	}
}

// AC-E05.2: o texto "processo macro" não gera violação.
func TestValidateTextAceitaProcessoMacro(t *testing.T) {
	violations, err := taxonomy.ValidateText("processo macro")
	if err != nil {
		t.Fatalf("ValidateText falhou: %v", err)
	}
	if len(violations) != 0 {
		t.Errorf("esperava zero violações, obteve %d: %+v", len(violations), violations)
	}
}
