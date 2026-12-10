package templates_test

import (
	"encoding/json"
	"testing"
)

// versaoDeEsquema devolve o schema_version do template JSON; ausente devolve 0.
func versaoDeEsquema(t *testing.T, nome string) int {
	t.Helper()
	var doc struct {
		SchemaVersion int `json:"schema_version"`
	}
	if err := json.Unmarshal(read(t, nome), &doc); err != nil {
		t.Fatalf("%s: %v", nome, err)
	}
	return doc.SchemaVersion
}

// TestTemplateRouteLegopressDeclaraSchemaVersion cobre o AC-E03.1 na parte que cabe sem reescrever conteúdo.
func TestTemplateRouteLegopressDeclaraSchemaVersion(t *testing.T) {
	if v := versaoDeEsquema(t, "TEMPLATE_ROUTE_LEGOPRESS.json"); v != 2 {
		t.Errorf("schema_version %d, esperado 2", v)
	}
}

// TestTemplatesDagLegadosSeguemSemSchemaVersion registra o desvio do AC-E03.1: o schema_version 2 exige date, execution_strategy,
// upstream_signatures e 16 campos por nó (internal/dag/schema_v2.go:44). Os três templates ficam no modo legado até o Plano B.
func TestTemplatesDagLegadosSeguemSemSchemaVersion(t *testing.T) {
	for _, nome := range []string{"TEMPLATE_DAG_LEGOPRESS.json", "TEMPLATE_DAG_VIDEOREA.json"} {
		if v := versaoDeEsquema(t, nome); v != 0 {
			t.Errorf("%s: schema_version %d; a migração é do Plano B", nome, v)
		}
	}
}
