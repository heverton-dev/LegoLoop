package orchestrix

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
)

// TestPromptHermetico prova que o prompt só leva o que o nó declara e ignora o histórico pai plantado.
func TestPromptHermetico(t *testing.T) {
	o, root := setupPromptTestEnv(t)
	marca := "SEGREDO-DO-HISTORICO-PAI"
	if err := os.WriteFile(filepath.Join(root.Name(), "historico-pai.jsonl"), []byte(marca), 0o644); err != nil {
		t.Fatal(err)
	}
	n := dag.Node{
		ID: "n1", Ref: "peca-principal", ContextIn: []string{"spec.md"},
		Inputs: map[string]string{"tema": "literal-do-no"},
		Output: dag.HandoffContract{Artifact: "out.md", Gate: "exit_code == 0"},
	}
	got, err := o.PromptHermetico(n, root)
	if err != nil {
		t.Fatalf("PromptHermetico falhou: %v", err)
	}
	for _, esperado := range []string{"Conteudo da spec de entrada.", "literal-do-no", "Instrucao da peca principal.", "sem histórico"} {
		if !strings.Contains(got, esperado) {
			t.Errorf("o prompt não contém %q", esperado)
		}
	}
	if strings.Contains(got, marca) {
		t.Errorf("o histórico pai plantado entrou no prompt")
	}
}

// TestPromptHermeticoIgualAoConstrutor prova que a função exportada só delega a buildPrompt.
func TestPromptHermeticoIgualAoConstrutor(t *testing.T) {
	o, root := setupPromptTestEnv(t)
	n := dag.Node{ID: "n1", Ref: "peca-principal", Output: dag.HandoffContract{Artifact: "out.md", Gate: "g"}}
	a, errA := o.PromptHermetico(n, root)
	b, errB := o.buildPrompt(n, root)
	if errA != nil || errB != nil || a != b {
		t.Fatalf("os prompts divergem: %v %v", errA, errB)
	}
}
