package processo_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/processo"
)

const arquivoBaselineF5 = "testdata/baseline_f5.json"

// TestBaselineF5 prova que o gerador v5 não muda de byte durante a adequação do runtime. GRAVAR_BASELINE=1 regrava o arquivo.
func TestBaselineF5(t *testing.T) {
	obtido := map[string]string{}
	for nome, p := range casosGerarV5(t) {
		b, err := processo.GerarDAGV5(p)
		if err != nil {
			t.Fatalf("%s: %v", nome, err)
		}
		obtido[nome] = hashDe(b)
	}
	if os.Getenv("GRAVAR_BASELINE") == "1" {
		gravarBaselineF5(t, obtido)
		return
	}
	conferirBaselineF5(t, obtido)
}

func gravarBaselineF5(t *testing.T, obtido map[string]string) {
	t.Helper()
	b, err := json.MarshalIndent(obtido, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(arquivoBaselineF5, append(b, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func conferirBaselineF5(t *testing.T, obtido map[string]string) {
	t.Helper()
	b, err := os.ReadFile(arquivoBaselineF5)
	if err != nil {
		t.Fatalf("baseline ausente: %v", err)
	}
	var esperado map[string]string
	if err := json.Unmarshal(b, &esperado); err != nil {
		t.Fatal(err)
	}
	if len(esperado) != len(obtido) {
		t.Fatalf("o baseline tem %d casos e o gerador deu %d", len(esperado), len(obtido))
	}
	for nome, h := range obtido {
		if esperado[nome] != h {
			t.Errorf("%s: hash %s, esperado %s", nome, h, esperado[nome])
		}
	}
}
