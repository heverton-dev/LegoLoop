package runtimev5

import (
	"context"
	"strings"
	"testing"
)

// TestExecutorEmAcrescentaArgumentosDoNo prova que os extras vão ao fim do comando: `go env GOOS` imprime o sistema.
func TestExecutorEmAcrescentaArgumentosDoNo(t *testing.T) {
	saida, codigo, err := ExecutorEm("", []string{"GOOS"})(context.Background(), []string{"go", "env"})
	if err != nil || codigo != 0 {
		t.Fatalf("código %d, erro %v, saída %q", codigo, err, saida)
	}
	if strings.TrimSpace(saida) == "" || strings.Contains(saida, "=") {
		t.Errorf("esperava só o valor de GOOS, veio %q", saida)
	}
}

// TestExecutorEmRodaNaPasta prova que a pasta vale: numa pasta vazia `go env GOMOD` não acha go.mod.
func TestExecutorEmRodaNaPasta(t *testing.T) {
	dentro, _, err := ExecutorEm("", []string{"GOMOD"})(context.Background(), []string{"go", "env"})
	if err != nil || !strings.HasSuffix(strings.TrimSpace(dentro), "go.mod") {
		t.Fatalf("na pasta do pacote devia achar go.mod: %q (%v)", dentro, err)
	}
	fora, _, err := ExecutorEm(t.TempDir(), []string{"GOMOD"})(context.Background(), []string{"go", "env"})
	if err != nil || strings.HasSuffix(strings.TrimSpace(fora), "go.mod") {
		t.Errorf("numa pasta vazia não devia achar go.mod: %q (%v)", fora, err)
	}
}

// TestExecutorEmNaoAlteraOComando prova que o executor não muda a lista de comando do cadastro.
func TestExecutorEmNaoAlteraOComando(t *testing.T) {
	argv := make([]string, 2, 8)
	argv[0], argv[1] = "go", "env"
	if _, _, err := ExecutorEm("", []string{"GOOS"})(context.Background(), argv); err != nil {
		t.Fatal(err)
	}
	if len(argv) != 2 || argv[:3][2] != "" {
		t.Errorf("a lista original mudou: %v", argv[:3])
	}
}
