package artefato_test

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
)

// semData casa um artefato do ciclo citado sem data: docs/specs/SPEC.md, docs/plans/PLAN_APROVADO.md etc.
// Nome datado (2026-11-28_SPEC_X.md) e nome com variavel (${DATA}_SPEC_${TEMA}.md) nao casam.
var semData = regexp.MustCompile(`docs/(intents|specs|plans|routes|dags)/(INTENT|SPEC|PLAN|ROUTE|DAG|INTERVIEW|ESPELHO_CANONICO)[A-Z_]*\.(md|json)`)

func arquivosDoPadrao(t *testing.T, padrao string) []string {
	t.Helper()
	fs, err := filepath.Glob(padrao)
	if err != nil || len(fs) == 0 {
		t.Fatalf("nenhum arquivo em %s (%v)", padrao, err)
	}
	return fs
}

// Todo Processo e toda skill que cita INTENT, SPEC, PLAN, ROUTE ou DAG cita o nome datado.
func TestSkillsEProcessosCitamSoNomeDatado(t *testing.T) {
	var todos []string
	todos = append(todos, arquivosDoPadrao(t, "../../processos/*/pipeline.dag.json")...)
	todos = append(todos, arquivosDoPadrao(t, "../../skills/legoloop-*/SKILL.md")...)
	for _, f := range todos {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if m := semData.FindString(string(b)); m != "" {
			t.Errorf("%s cita artefato sem data: %s", filepath.ToSlash(f), m)
		}
	}
}

// Os DAGs com nome de artefato por variavel continuam validos para o parser.
func TestDAGsDoCicloContinuamValidos(t *testing.T) {
	for _, nome := range []string{"addy-osmani", "ciclo", "concepcao", "especificacao", "fabricar", "lauren-tan", "matt-pocock", "mega-pipeline", "planejamento"} {
		f := filepath.Join("..", "..", "processos", "legoloop-"+nome, "pipeline.dag.json")
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := dag.Parse(b); err != nil {
			t.Errorf("%s: %v", nome, err)
		}
	}
}
