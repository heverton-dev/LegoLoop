package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/caminhos"
	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
	"github.com/heverton-dev/LegoLoop/internal/triagem"
)

// dagV5Real devolve os bytes do DAG v5 gravado em docs/dags e o documento decodificado.
func dagV5Real(t *testing.T) ([]byte, *v5.Document) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot(t), "docs", "dags", "2026-12-10_DAG_FABRICAR.v5.json"))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := v5.Decodificar(b)
	if err != nil {
		t.Fatal(err)
	}
	return b, doc
}

func rodarValidate(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := cmdValidate(context.Background(), args, Deps{Stdout: &out, Stderr: &errb})
	return code, out.String(), errb.String()
}

func gravarEm(t *testing.T, dir, nome string, dados []byte) string {
	t.Helper()
	p := filepath.Join(dir, nome)
	if err := os.WriteFile(p, dados, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestValidateV5(t *testing.T) {
	b, doc := dagV5Real(t)
	p := gravarEm(t, t.TempDir(), "x.v5.json", b)
	code, out, errs := rodarValidate(p)
	if code != 0 {
		t.Fatalf("validate v5 falhou: %d %s", code, errs)
	}
	prefixo := "✓ " + doc.DagID + " v" + doc.Version + " — "
	if !strings.HasPrefix(out, prefixo) || !strings.Contains(out, "ondas ") {
		t.Fatalf("resumo inesperado: %q", out)
	}
}

func TestValidateV5Invalido(t *testing.T) {
	p := gravarEm(t, t.TempDir(), "x.v5.json", []byte(`{"version":"5.3.0"}`))
	code, out, errs := rodarValidate(p)
	if code != 1 || out != "" || !strings.Contains(errs, "erro:") {
		t.Fatalf("esperava código 1 com erros em stderr: %d out=%q err=%q", code, out, errs)
	}
}

func TestValidateV5Triagem(t *testing.T) {
	b, doc := dagV5Real(t)
	dir := t.TempDir()
	p := gravarEm(t, dir, caminhos.ArquivoDAG, b)
	if code, _, errs := rodarValidate(p); code == 0 || !strings.Contains(errs, triagem.ArquivoTriagem) {
		t.Fatalf("sem triagem.json deveria falhar citando o arquivo: %d %s", code, errs)
	}
	etapas := make([]string, len(doc.Nodes))
	for i, n := range doc.Nodes {
		etapas[i] = n.ID
		if n.LegacyID != "" {
			etapas[i] = n.LegacyID
		}
	}
	tj, err := json.Marshal(triagem.GerarTriagemPadrao("proc", etapas))
	if err != nil {
		t.Fatal(err)
	}
	gravarEm(t, dir, triagem.ArquivoTriagem, tj)
	if code, _, errs := rodarValidate(p); code != 0 {
		t.Fatalf("triagem por legacy_id ou id deveria passar: %d %s", code, errs)
	}
}

func TestValidateV5VersaoMaior(t *testing.T) {
	casos := map[string]bool{
		`{"version":"5.3.0"}`: true, `{"version":"5"}`: true, `{"version":"1.0.0"}`: false,
		`{"version":"50.1"}`: false, `{"version":5}`: false, `{"name":"a"}`: false, `{invalido`: false,
	}
	for entrada, esperado := range casos {
		if got := versaoMaior5([]byte(entrada)); got != esperado {
			t.Errorf("versaoMaior5(%s) = %v, esperado %v", entrada, got, esperado)
		}
	}
}
