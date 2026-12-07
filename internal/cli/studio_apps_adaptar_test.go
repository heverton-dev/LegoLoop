package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/studioapps"
)

func TestCLIStudioAppsAdaptarSpec(t *testing.T) {
	raiz := t.TempDir()
	specPath := filepath.Join(raiz, "2026-12-07_SPEC_TRIAGEM.md")
	dagPath := filepath.Join(raiz, "2026-12-07_DAG_TRIAGEM.json")
	dest := filepath.Join(raiz, "saida_studio")

	specMD := "# SPEC — Triagem\n\n## 5. Critérios\n\n* [ ] `AC-E01.1`: **Triagem** — valida entrada.\n"
	dagJSON := `{"id":"legoloop-triagem","name":"legoloop-triagem","description":"Triagem de demandas","version":"1.0.0","nodes":[{"id":"e01","name":"classificar","type":"script","command":["legoloop","triagem"],"routing":{"mode":"suggested","model":"sonnet"},"output":{"artifact":"out/triagem.json","gate":"file_exists('out/triagem.json')"}}]}`

	if err := os.WriteFile(specPath, []byte(specMD), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dagPath, []byte(dagJSON), 0o600); err != nil {
		t.Fatal(err)
	}

	var out, errBuf bytes.Buffer
	d := Deps{Stdout: &out, Stderr: &errBuf, Home: raiz}
	code := cmdStudioApps(context.Background(), []string{
		"adaptar-spec",
		"--spec", specPath,
		"--dag", dagPath,
		"--categoria", "Operacoes",
		"--dest", dest,
		"--json",
	}, d)
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %s", code, errBuf.String())
	}

	var res studioapps.ResultadoAdaptarSpec
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		t.Fatalf("decodificar json: %v\nsaida=%s", err, out.String())
	}
	if res.App.Slug != "studio-triagem" || !res.Recibo.Aprovado {
		t.Fatalf("resultado inesperado: %+v", res)
	}
	if _, err := os.Stat(res.ArquivoManifesto); err != nil {
		t.Fatalf("wave_manifest.json ausente: %v", err)
	}
	if _, err := os.Stat(res.ArquivoSpec); err != nil {
		t.Fatalf("spec studio ausente: %v", err)
	}
}

func TestCLIStudioAppsAdaptarSpecFlagsObrigatorias(t *testing.T) {
	var out, errBuf bytes.Buffer
	d := Deps{Stdout: &out, Stderr: &errBuf, Home: t.TempDir()}
	code := cmdStudioApps(context.Background(), []string{"adaptar-spec", "--dest", t.TempDir()}, d)
	if code != 2 {
		t.Fatalf("exit = %d, esperado 2", code)
	}
	if !strings.Contains(errBuf.String(), "--spec") {
		t.Fatalf("esperava orientação sobre --spec em stderr, obtido: %s", errBuf.String())
	}
}
