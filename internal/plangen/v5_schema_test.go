package plangen_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/gate"
	"github.com/heverton-dev/LegoLoop/internal/plangen"
)

// TestRouteV3Schema: a ROUTE v3 gerada cumpre schemas/route.v3.json; ROUTE com v5 incompleto não cumpre.
func TestRouteV3Schema(t *testing.T) {
	schema, err := os.ReadFile(filepath.Join("..", "..", "schemas", "route.v3.json"))
	if err != nil {
		t.Fatal(err)
	}
	base, spec := writeSpec(t)
	res, err := plangen.Render(base, spec, ticketsComV5(t), plangen.SupervisionEpic, fixedNow, plangen.ComV5(raizTeste()))
	if err != nil {
		t.Fatal(err)
	}
	bruta, err := os.ReadFile(res.RouteJSONPath)
	if err != nil {
		t.Fatal(err)
	}
	if !gate.ValidateJSONSchema(schema, bruta) {
		t.Fatal("a ROUTE v3 gerada não cumpre route.v3.json")
	}
	var rota map[string]any
	if err := json.Unmarshal(bruta, &rota); err != nil {
		t.Fatal(err)
	}
	var s struct {
		Props struct {
			V3 struct {
				Const float64 `json:"const"`
			} `json:"schema_version"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(schema, &s); err != nil || s.Props.V3.Const != 3 || rota["schema_version"] != float64(3) {
		t.Errorf("const do schema_version: %v (%v)", s.Props.V3.Const, err)
	}
	semV5 := func(muda func(m map[string]any)) bool {
		var c map[string]any
		b, _ := json.Marshal(rota)
		if err := json.Unmarshal(b, &c); err != nil {
			t.Fatal(err)
		}
		muda(c)
		out, _ := json.Marshal(c)
		return gate.ValidateJSONSchema(schema, out)
	}
	primeiro := func(m map[string]any) map[string]any {
		for _, n := range m["nodes"].([]any) {
			if v, ok := n.(map[string]any)["v5"].(map[string]any); ok {
				return v
			}
		}
		t.Fatal("nenhum nó com v5")
		return nil
	}
	if semV5(func(m map[string]any) { delete(primeiro(m), "legacy_id") }) {
		t.Error("v5 sem legacy_id passou no schema")
	}
	if semV5(func(m map[string]any) { delete(m, "v5") }) {
		t.Error("ROUTE sem a raiz v5 passou no schema")
	}
	if semV5(func(m map[string]any) { m["schema_version"] = 2 }) {
		t.Error("schema_version 2 passou no schema v3")
	}
	// O validador do gate ignora enum; o conjunto de execution_type do schema é conferido aqui.
	var e struct {
		Props struct {
			Nodes struct {
				Items struct {
					Props struct {
						V5 struct {
							Props struct {
								Exec struct {
									Enum []string `json:"enum"`
								} `json:"execution_type"`
							} `json:"properties"`
						} `json:"v5"`
					} `json:"properties"`
				} `json:"items"`
			} `json:"nodes"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(schema, &e); err != nil {
		t.Fatal(err)
	}
	quer := []string{"agentic_cluster", "deterministic", "deterministic_barrier", "human_in_the_" + "lo" + "op", "subprocess_call"}
	got := slices.Clone(e.Props.Nodes.Items.Props.V5.Props.Exec.Enum)
	slices.Sort(got)
	if !slices.Equal(got, quer) {
		t.Errorf("enum de execution_type: %v", got)
	}
}
