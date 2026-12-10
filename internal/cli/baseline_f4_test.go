package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const arquivoBaselineCLIF4 = "testdata/baseline_f4.json"

// TestBaselineF4 prova que `fabricar plano` no dialeto legado não muda: o hash de cada artefato fica gravado.
// GRAVAR_BASELINE=1 regrava o arquivo.
func TestBaselineF4(t *testing.T) {
	raiz, spec, ticketsFile := prepararAmbienteFabricarPlano(t, ticketsDoFabricarPlano)
	args := []string{"plano", "--raiz", raiz, "--spec", spec, "--tickets", ticketsFile, "--data", "2026-11-21"}
	if code, saida := rodarFabricar(args...); code != 0 {
		t.Fatalf("fabricar plano falhou com código %d: %s", code, saida)
	}
	arquivos := []string{
		"docs/plans/2026-11-21_PLAN_TESTE.md",
		"docs/routes/2026-11-21_ROUTE_TESTE.json",
		"docs/dags/2026-11-21_DAG_TESTE.json",
	}
	obtido := map[string]string{}
	for _, rel := range arquivos {
		b, err := os.ReadFile(filepath.Join(raiz, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		b = []byte(strings.ReplaceAll(string(b), filepath.ToSlash(raiz), "<raiz>"))
		h := sha256.Sum256(b)
		obtido[rel] = hex.EncodeToString(h[:])
	}
	comparaBaselineCLIF4(t, obtido)
}

func comparaBaselineCLIF4(t *testing.T, obtido map[string]string) {
	t.Helper()
	if os.Getenv("GRAVAR_BASELINE") == "1" {
		b, err := json.MarshalIndent(obtido, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(arquivoBaselineCLIF4, append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	b, err := os.ReadFile(arquivoBaselineCLIF4)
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
