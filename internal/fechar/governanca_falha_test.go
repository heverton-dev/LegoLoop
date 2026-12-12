package fechar_test

import (
	"os"
	"path/filepath"
	"testing"
)

// TestGovernancaNaoRegistraComFalha prova que a etapa 6 não registra a canonização
// quando uma das etapas 1 a 4 falha.
func TestGovernancaNaoRegistraComFalha(t *testing.T) {
	repo := t.TempDir()
	res := fecharSlug(t, repo, "ausente")
	if res.Sucesso {
		t.Fatalf("esperava falha sem dossiê, skill e DAG: %+v", res.Etapas)
	}
	gov := res.Etapas[5]
	if gov.Etapa != 6 || gov.Status != "skipped" {
		t.Fatalf("etapa 6 deveria ser skipped, obteve %+v", gov)
	}
	if _, err := os.Stat(filepath.Join(repo, "docs", "PROCESSOS_CANONIZADOS.md")); !os.IsNotExist(err) {
		t.Fatalf("o registro de canonização não deveria existir: %v", err)
	}
}
