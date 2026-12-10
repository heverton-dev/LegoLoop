package runtimev5_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
	"github.com/heverton-dev/LegoLoop/internal/orchestrix"
	"github.com/heverton-dev/LegoLoop/internal/runtimev5"
)

// ambientePrompt cria cofre de skills e diretório de trabalho com spec e histórico pai plantado.
func ambientePrompt(t *testing.T) (*orchestrix.Orchestrix, *os.Root, string) {
	t.Helper()
	skills, work := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(skills, "peca"), 0o755); err != nil {
		t.Fatal(err)
	}
	escrever(t, filepath.Join(skills, "peca", "SKILL.md"), "Instrucao da peca.")
	escrever(t, filepath.Join(work, "spec.md"), "Conteudo da spec.")
	marca := "SEGREDO-DO-HISTORICO-PAI"
	escrever(t, filepath.Join(work, "historico-pai.jsonl"), marca)
	root, err := os.OpenRoot(work)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	return &orchestrix.Orchestrix{SkillsDir: skills, Vars: map[string]string{}}, root, marca
}

func escrever(t *testing.T, caminho, conteudo string) {
	t.Helper()
	if err := os.WriteFile(caminho, []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
}

func entradaPadrao() runtimev5.Entrada {
	return runtimev5.Entrada{
		Ref: "peca", Artefato: "out.md", Gate: "exit_code == 0",
		ContextIn: []string{"spec.md"}, Inputs: map[string]string{"tema": "literal"},
	}
}

func documentoHermetico() v5.Document {
	return v5.Document{Politica: v5.Politica{Contexto: v5.ContextoHerm{Mode: "hermetic"}}}
}

// TestPromptHermetico prova que MontarPrompt só leva o que o nó declara.
func TestPromptHermetico(t *testing.T) {
	o, root, marca := ambientePrompt(t)
	n := noOrcamento("agentic_cluster", 3000, 10000)
	got, err := runtimev5.MontarPrompt(o, n, documentoHermetico(), entradaPadrao(), root)
	if err != nil {
		t.Fatalf("MontarPrompt falhou: %v", err)
	}
	for _, esperado := range []string{"Conteudo da spec.", "literal", "Instrucao da peca."} {
		if !strings.Contains(got, esperado) {
			t.Errorf("o prompt não contém %q", esperado)
		}
	}
	if strings.Contains(got, marca) {
		t.Error("o histórico pai plantado entrou no prompt")
	}
}

// TestPromptRecusa prova que política aberta e entrada acima do limite são recusadas.
func TestPromptRecusa(t *testing.T) {
	o, root, _ := ambientePrompt(t)
	n := noOrcamento("agentic_cluster", 3000, 10000)
	historico := documentoHermetico()
	historico.Politica.Contexto.InheritParentHistory = true
	if _, err := runtimev5.MontarPrompt(o, n, historico, entradaPadrao(), root); !errors.Is(err, runtimev5.ErrContextoAberto) {
		t.Errorf("histórico pai: esperava ErrContextoAberto, veio %v", err)
	}
	varredura := documentoHermetico()
	varredura.Politica.Contexto.AllowFullRepoScan = true
	if _, err := runtimev5.MontarPrompt(o, n, varredura, entradaPadrao(), root); !errors.Is(err, runtimev5.ErrContextoAberto) {
		t.Errorf("varredura total: esperava ErrContextoAberto, veio %v", err)
	}
	pequeno := noOrcamento("agentic_cluster", 3000, 5)
	if _, err := runtimev5.MontarPrompt(o, pequeno, documentoHermetico(), entradaPadrao(), root); !errors.Is(err, runtimev5.ErrAndon) {
		t.Errorf("limite 5: esperava ErrAndon, veio %v", err)
	}
}
