package processo_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/processo"
)

var agoraCadeiaV5 = time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)

type noRouteV5 struct {
	ID string `json:"id"`
	V5 *struct {
		LegacyID      string   `json:"legacy_id"`
		ExecutionType string   `json:"execution_type"`
		Wave          int      `json:"wave"`
		ContratoIn    []string `json:"contrato_in"`
		ContratoOut   string   `json:"contrato_out"`
	} `json:"v5"`
}

type noDagV5 struct {
	LegacyID      string   `json:"legacy_id"`
	ExecutionType string   `json:"execution_type"`
	Wave          int      `json:"wave"`
	Inputs        []string `json:"input_contracts"`
	Outputs       []string `json:"output_contracts"`
}

func TestCadeiaV5(t *testing.T) {
	for nome, p := range casosGerarV5(t) {
		c, err := processo.GerarCadeiaV5(p, agoraCadeiaV5)
		if err != nil {
			t.Fatalf("%s: %v", nome, err)
		}
		var route struct {
			SchemaVersion int         `json:"schema_version"`
			Nodes         []noRouteV5 `json:"nodes"`
		}
		var dag struct {
			Nodes []noDagV5 `json:"nodes"`
		}
		if err := json.Unmarshal(c.RouteV3, &route); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(c.DAGV5, &dag); err != nil {
			t.Fatal(err)
		}
		porID := map[string]noDagV5{}
		for _, n := range dag.Nodes {
			porID[n.LegacyID] = n
		}
		vistos := 0
		for _, n := range route.Nodes {
			if n.V5 == nil {
				continue
			}
			vistos++
			d := porID[n.V5.LegacyID]
			if d.ExecutionType != n.V5.ExecutionType || d.Wave != n.V5.Wave || !slices.Equal(d.Inputs, n.V5.ContratoIn) || !slices.Equal(d.Outputs, []string{n.V5.ContratoOut}) {
				t.Errorf("%s, nó %s: ROUTE %+v difere do DAG %+v", nome, n.V5.LegacyID, *n.V5, d)
			}
		}
		if route.SchemaVersion != 3 || vistos != len(dag.Nodes) {
			t.Errorf("%s: schema_version %d, %d nós v5 para %d nós do DAG", nome, route.SchemaVersion, vistos, len(dag.Nodes))
		}
		quer, err := processo.GerarDAGV5(p)
		if err != nil || !bytes.Equal(c.DAGV5, quer) {
			t.Errorf("%s: o DAG da cadeia difere de GerarDAGV5 (%v)", nome, err)
		}
		if !strings.Contains(c.Spec, "### 3.1 Análise de conformação do processo (DAG v5.3)") {
			t.Errorf("%s: a SPEC não tem a subseção 3.1", nome)
		}
		if !strings.HasSuffix(c.DAGNome, ".v5.json") || !strings.Contains(c.DAGNome, "_DAG_") || !strings.Contains(c.RouteNome, "_ROUTE_") || !strings.Contains(c.PlanNome, "_PLAN_") {
			t.Errorf("%s: nomes %s %s %s", nome, c.PlanNome, c.RouteNome, c.DAGNome)
		}
	}
}

func pastasTemporarias(t *testing.T) []string {
	t.Helper()
	dirs, err := filepath.Glob(filepath.Join(os.TempDir(), "legoloop-processo-*"))
	if err != nil {
		t.Fatal(err)
	}
	return dirs
}

func TestCadeiaV5Pequeno(t *testing.T) {
	// Pasta temporária própria: outros pacotes rodam em paralelo e criam legoloop-processo-* no temp global.
	propria := t.TempDir()
	for _, v := range []string{"TMP", "TEMP", "TMPDIR"} {
		t.Setenv(v, propria)
	}
	antes := pastasTemporarias(t)
	for _, n := range []int{0, 1, 2} {
		p := cadeiaV5(3)
		p.Etapas = p.Etapas[:n]
		c, err := processo.GerarCadeiaV5(p, agoraCadeiaV5)
		if !errors.Is(err, processo.ErrV5Pequeno) || c != nil {
			t.Errorf("%d etapas: erro %v, cadeia %v", n, err, c)
		}
	}
	if depois := pastasTemporarias(t); len(depois) != len(antes) {
		t.Errorf("a cadeia deixou pasta temporária: %d antes, %d depois", len(antes), len(depois))
	}
}

func TestCadeiaV5Determinismo(t *testing.T) {
	p := cadeiaV5(8)
	primeira, err := processo.GerarCadeiaV5(p, agoraCadeiaV5)
	if err != nil {
		t.Fatal(err)
	}
	quer := [4]string{hashDe([]byte(primeira.Spec)), hashDe([]byte(primeira.Plan)), hashDe(primeira.RouteV3), hashDe(primeira.DAGV5)}
	for i := 0; i < 20; i++ {
		c, err := processo.GerarCadeiaV5(p, agoraCadeiaV5)
		if err != nil {
			t.Fatal(err)
		}
		if got := [4]string{hashDe([]byte(c.Spec)), hashDe([]byte(c.Plan)), hashDe(c.RouteV3), hashDe(c.DAGV5)}; got != quer {
			t.Fatalf("repetição %d divergiu", i)
		}
	}
}
