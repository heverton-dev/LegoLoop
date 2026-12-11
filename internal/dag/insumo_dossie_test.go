package dag

import (
	"os"
	"path/filepath"
	"testing"
)

// gravarArquivosDeDocsDags cria um acervo mínimo: pasta processos vazia e docs/dags com os nomes dados.
func gravarArquivosDeDocsDags(t *testing.T, nomes ...string) string {
	t.Helper()
	raiz := t.TempDir()
	docs := filepath.Join(raiz, "docs", "dags")
	if err := os.MkdirAll(docs, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(raiz, "processos"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, nome := range nomes {
		if err := os.WriteFile(filepath.Join(docs, nome), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return raiz
}

// Insumo de dossiê (PROPOSTA e PROSA) não é DAG executável: o coletor não o devolve.
// Um DAG de verdade com nome qualquer em docs/dags continua na lista.
func TestColetorIgnoraInsumoDeDossie(t *testing.T) {
	raiz := gravarArquivosDeDocsDags(t,
		"2026-12-11_DAG_invalido.json",
		"2026-12-11_PROPOSTA_DAG_x.json",
		"2026-12-11_PROSA_x.json",
	)
	achados := coletarDAGsDoRepositorio(t, raiz)
	if len(achados) != 1 || filepath.Base(achados[0]) != "2026-12-11_DAG_invalido.json" {
		t.Fatalf("o coletor devolveu %v, esperado só 2026-12-11_DAG_invalido.json", achados)
	}
}
