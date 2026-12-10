package routedag_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/routedag"
)

const arquivoConverterBaseline = "testdata/converter_baseline.json"

var routesBaseline = []string{
	"2026-11-07_ROUTE_CANAL_REDC.json",
	"2026-11-14_ROUTE_DESIGN_UI.json",
	"2026-11-10_ROUTE_DISSECAR.json",
}

// TestConverterBaseline prova que routedag.Converter não muda: o hash do DAG e do nome fica gravado.
// GRAVAR_BASELINE=1 regrava o arquivo.
func TestConverterBaseline(t *testing.T) {
	obtido := map[string]string{}
	for _, nome := range routesBaseline {
		raw, err := os.ReadFile(filepath.Join("..", "..", "docs", "routes", nome))
		if err != nil {
			t.Fatal(err)
		}
		dag, arquivo, err := routedag.Converter(raw)
		if err != nil {
			t.Fatalf("%s: %v", nome, err)
		}
		h := sha256.Sum256(append(dag, []byte(arquivo)...))
		obtido[nome] = hex.EncodeToString(h[:])
	}
	if os.Getenv("GRAVAR_BASELINE") == "1" {
		b, err := json.MarshalIndent(obtido, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(arquivoConverterBaseline, append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	b, err := os.ReadFile(arquivoConverterBaseline)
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
