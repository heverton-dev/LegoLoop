package orchestrix

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
)

// Nó script que sai com código diferente de zero deixa o stderr no Result, para o operador ver o motivo real.
func TestScriptComFalhaDevolveOStderrNasNotas(t *testing.T) {
	o := &Orchestrix{ExtraEnv: []string{"LEGOLOOP_HELPER=script-stderr"}, AllowScripts: true}
	n := dag.Node{ID: "s", Type: dag.TypeScript, Command: []string{os.Args[0]},
		Output: dag.HandoffContract{Artifact: "log.txt", Gate: "true"}}
	res, err := o.Execute(context.Background(), n, t.TempDir())
	if err != nil || res.ExitCode != 2 {
		t.Fatalf("exit=%d err=%v", res.ExitCode, err)
	}
	if len(res.Notes) != 1 || !strings.Contains(res.Notes[0], "motivo-real-da-falha") {
		t.Fatalf("o stderr deve ir nas notas: %v", res.Notes)
	}
}

// A verificacao do no unit_no devolve o stderr ao modelo: sem ele a nova tentativa nao sabe o que corrigir.
func TestUnitCommandDevolveOStderrDaVerificacao(t *testing.T) {
	o := &Orchestrix{ExtraEnv: []string{"LEGOLOOP_HELPER=script-stderr"}}
	n := dag.Node{ID: "u", Command: []string{os.Args[0]}}
	saida, code, err := o.unitCommand(context.Background(), n, t.TempDir())
	if err != nil || code != 2 {
		t.Fatalf("code=%d err=%v", code, err)
	}
	if !strings.Contains(string(saida), "motivo-real-da-falha") {
		t.Fatalf("o stderr deve voltar na saida da verificacao: %q", saida)
	}
}
