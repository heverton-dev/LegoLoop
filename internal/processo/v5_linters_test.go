package processo_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/processo"
)

// TestGerarDAGV5Linters prova o achado A7 no gerador: version 5.4.0 e linter em todo nó agêntico, nenhum nos demais.
func TestGerarDAGV5Linters(t *testing.T) {
	agenticos := 0
	for nome, p := range casosGerarV5(t) {
		b, err := processo.GerarDAGV5(p)
		if err != nil {
			t.Fatalf("%s: %v", nome, err)
		}
		var doc struct {
			Version  string `json:"version"`
			Registry struct {
				Version string `json:"registry_version"`
			} `json:"ir_contract_registry"`
			Nodes []struct {
				ID      string   `json:"id"`
				Tipo    string   `json:"execution_type"`
				Linters []string `json:"deterministic_linters"`
			} `json:"nodes"`
		}
		if err := json.Unmarshal(b, &doc); err != nil {
			t.Fatalf("%s: %v", nome, err)
		}
		if doc.Version != "5.4.0" || doc.Registry.Version != "5.4.0" {
			t.Errorf("%s: version %q e registry_version %q, esperava 5.4.0", nome, doc.Version, doc.Registry.Version)
		}
		for _, n := range doc.Nodes {
			if n.Tipo == processo.ExecAgentico {
				agenticos++
				esperado := "taxlinter"
				if strings.HasSuffix(n.ID, "_dossie_pdf") {
					esperado = "verificar_dossie"
				}
				if len(n.Linters) != 1 || n.Linters[0] != esperado {
					t.Errorf("%s: nó %s agêntico com linters %v", nome, n.ID, n.Linters)
				}
			} else if n.Linters != nil {
				t.Errorf("%s: nó %s (%s) não deveria ter linters", nome, n.ID, n.Tipo)
			}
		}
	}
	if agenticos == 0 {
		t.Fatal("o corpus não tem nó agêntico; o teste não provaria nada")
	}
}
