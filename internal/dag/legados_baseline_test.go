package dag

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

const arquivoBaseline = "testdata/legados_baseline.json"

// arquivosLegados lista os DAG legados do repositório, com caminho relativo à raiz e barras normais.
func arquivosLegados(t *testing.T) []string {
	t.Helper()
	var todos []string
	for _, padrao := range []string{"docs/dags/*.json", "processos/*/pipeline.dag.json"} {
		achados, err := filepath.Glob(filepath.Join("..", "..", filepath.FromSlash(padrao)))
		if err != nil {
			t.Fatalf("glob %s: %v", padrao, err)
		}
		for _, a := range achados {
			rel, _ := filepath.Rel(filepath.Join("..", ".."), a)
			todos = append(todos, filepath.ToSlash(rel))
		}
	}
	sort.Strings(todos)
	return todos
}

// desfechoLegado devolve "ok" ou o texto do erro que Parse produz para o arquivo.
func desfechoLegado(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("lendo %s: %v", rel, err)
	}
	if _, err := Parse(b); err != nil {
		return err.Error()
	}
	return "ok"
}

// TestLegadosBaseline prova que Parse mantém o desfecho de cada DAG legado gravado no baseline.
// Para regravar: GRAVAR_BASELINE=1 go test -run TestLegadosBaseline ./internal/dag/.
func TestLegadosBaseline(t *testing.T) {
	arquivos := arquivosLegados(t)
	if len(arquivos) == 0 {
		t.Fatal("nenhum DAG legado encontrado")
	}
	if os.Getenv("GRAVAR_BASELINE") == "1" {
		gravarBaseline(t, arquivos)
	}
	bruto, err := os.ReadFile(arquivoBaseline)
	if err != nil {
		t.Fatalf("baseline ausente (%v); grave com GRAVAR_BASELINE=1", err)
	}
	var baseline map[string]string
	if err := json.Unmarshal(bruto, &baseline); err != nil {
		t.Fatalf("baseline inválido: %v", err)
	}
	if len(baseline) < 100 {
		t.Fatalf("baseline tem %d arquivos, esperava ao menos 100", len(baseline))
	}
	for rel, esperado := range baseline {
		if got := desfechoLegado(t, rel); got != esperado {
			t.Errorf("%s: desfecho mudou\n  baseline: %s\n  agora:    %s", rel, esperado, got)
		}
	}
}

func gravarBaseline(t *testing.T, arquivos []string) {
	t.Helper()
	saida := make(map[string]string, len(arquivos))
	for _, rel := range arquivos {
		saida[rel] = desfechoLegado(t, rel)
	}
	b, err := json.MarshalIndent(saida, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll("testdata", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(arquivoBaseline, append(b, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}
