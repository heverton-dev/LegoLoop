package fechar_test

import (
	"path/filepath"
	"strings"
	"testing"
)

// semearEspelho grava um DAG em docs/dags com bytes diferentes dos da pasta de Processos.
func semearEspelho(t *testing.T, repo, slug string) {
	t.Helper()
	semearDocs(t, repo, slug)
	semearDAG(t, repo, slug)
	escrever(t, filepath.Join(repo, "docs", "dags", "2026-11-10_DAG_"+strings.ToUpper(slug)+".json"), `{"outro":"gerador"}`)
}

// TestParidadeIgnoraEspelhoDeRoute prova que o espelho gerado de uma ROUTE não entra na paridade por hash.
func TestParidadeIgnoraEspelhoDeRoute(t *testing.T) {
	repo := t.TempDir()
	semearEspelho(t, repo, "citado")
	escrever(t, filepath.Join(repo, "docs", "routes", "2026-11-10_ROUTE_CITADO.json"), `{}`)
	res := fecharSlug(t, repo, "citado")
	for _, e := range res.Etapas {
		if e.Etapa == 4 && strings.Contains(e.Detalhe, "divergente") {
			t.Fatalf("o espelho de ROUTE não deveria reprovar a paridade: %+v", e)
		}
	}
}

// TestParidadeReprovaEspelhoSemRoute prova que o espelho sem ROUTE continua exigindo o mesmo hash.
func TestParidadeReprovaEspelhoSemRoute(t *testing.T) {
	repo := t.TempDir()
	semearEspelho(t, repo, "citado")
	res := fecharSlug(t, repo, "citado")
	exigirEtapaComErro(t, res, 4, "divergente")
}
