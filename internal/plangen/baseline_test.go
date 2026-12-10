package plangen_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/plangen"
)

const arquivoRenderBaseline = "testdata/render_baseline.json"

func hashTexto(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// TestRenderBaseline prova que Render sem opção mantém PLAN e ROUTE v2 byte a byte.
// GRAVAR_BASELINE=1 regrava o arquivo.
func TestRenderBaseline(t *testing.T) {
	tickets := generated(t).Tickets
	obtido := map[string]string{}
	for nome, nivel := range map[string]plangen.SupervisionLevel{"micro": plangen.SupervisionMicro, "epic": plangen.SupervisionEpic} {
		base, spec := writeSpec(t)
		res, err := plangen.Render(base, spec, tickets, nivel, fixedNow)
		if err != nil {
			t.Fatalf("%s: %v", nome, err)
		}
		plan, route := readBoth(t, res)
		obtido[nome+"_plan"], obtido[nome+"_route"] = hashTexto(plan), hashTexto(route)
	}
	if os.Getenv("GRAVAR_BASELINE") == "1" {
		b, err := json.MarshalIndent(obtido, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(arquivoRenderBaseline, append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	b, err := os.ReadFile(arquivoRenderBaseline)
	if err != nil {
		t.Fatalf("baseline ausente: %v", err)
	}
	var esperado map[string]string
	if err := json.Unmarshal(b, &esperado); err != nil {
		t.Fatal(err)
	}
	for nome, h := range obtido {
		if esperado[nome] != h {
			t.Errorf("%s mudou: esperado %s, obtido %s", nome, esperado[nome], h)
		}
	}
}
