package templates_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

const arquivoBaselineF6 = "testdata/baseline_f6.json"

// arquivosSemMudanca lista os arquivos que o plano de adequação 6 não pode alterar.
var arquivosSemMudanca = []string{
	"TEMPLATE_DAG.json", "TEMPLATE_ROUTE.json", "TEMPLATE_PIECE_PROCESSO.json", "TEMPLATE_PIECE_UNIT.json",
	"TEMPLATE_PIECE_GATE.json", "TEMPLATE_PIECE_MCP.json", "../../internal/studio/templates.json",
}

// TestBaselineF6 prova que os templates que não mudam seguem com o mesmo hash. GRAVAR_BASELINE=1 regrava o arquivo.
func TestBaselineF6(t *testing.T) {
	obtido := map[string]string{}
	for _, nome := range arquivosSemMudanca {
		b, err := os.ReadFile(nome)
		if err != nil {
			t.Fatal(err)
		}
		h := sha256.Sum256(b)
		obtido[nome] = hex.EncodeToString(h[:])
	}
	if os.Getenv("GRAVAR_BASELINE") == "1" {
		gravarBaselineF6(t, obtido)
		return
	}
	conferirBaselineF6(t, obtido)
}

func gravarBaselineF6(t *testing.T, obtido map[string]string) {
	t.Helper()
	if err := os.MkdirAll("testdata", 0o755); err != nil {
		t.Fatal(err)
	}
	b, err := json.MarshalIndent(obtido, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(arquivoBaselineF6, append(b, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func conferirBaselineF6(t *testing.T, obtido map[string]string) {
	t.Helper()
	b, err := os.ReadFile(arquivoBaselineF6)
	if err != nil {
		t.Fatalf("baseline ausente: %v", err)
	}
	var esperado map[string]string
	if err := json.Unmarshal(b, &esperado); err != nil {
		t.Fatal(err)
	}
	if len(esperado) != len(obtido) {
		t.Fatalf("o baseline tem %d arquivos e a lista tem %d", len(esperado), len(obtido))
	}
	for nome, h := range obtido {
		if esperado[nome] != h {
			t.Errorf("%s: hash %s, esperado %s", nome, h, esperado[nome])
		}
	}
}
