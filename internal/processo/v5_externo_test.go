package processo_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/processo"
)

// rodarPython executa python -I com limite de 60 s e sem entrada padrão (padrão de internal/dag/v5/externo_test.go).
func rodarPython(args ...string) (string, int, error) {
	ctx, cancela := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancela()
	cmd := exec.CommandContext(ctx, "python", append([]string{"-I"}, args...)...)
	var saida bytes.Buffer
	cmd.Stdout = &saida
	err := cmd.Run()
	var saiu *exec.ExitError
	if errors.As(err, &saiu) {
		return saida.String(), saiu.ExitCode(), nil
	}
	return saida.String(), 0, err
}

func exigePython(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("python"); err != nil {
		t.Skip("python não encontrado no PATH")
	}
}

// corpusV5 grava em disco o DAG gerado para cada caso e devolve os caminhos.
func corpusV5(t *testing.T) []string {
	t.Helper()
	casos := map[string]processo.Processo{}
	for _, n := range []int{3, 7, 8, 18, 19, 120} {
		casos[fmt.Sprintf("cadeia_%03d", n)] = cadeiaV5(n)
	}
	misto := cadeiaV5(6)
	misto.Etapas[1].Execucao = processo.ExecDeterministico
	misto.Etapas[2].Execucao = processo.ExecBarreira
	misto.Etapas[3].Execucao = processo.ExecHumano
	misto.Etapas[4].Natureza, misto.Etapas[4].Compoe, misto.Etapas[4].Peca = processo.NaturezaProcesso, "legoloop-outro@1.0.0", ""
	misto.Etapas[5].Produz.Esquema = "schemas/saida.json"
	casos["misto"] = misto
	dir := t.TempDir()
	var caminhos []string
	for nome, p := range casos {
		b, err := processo.GerarDAGV5(p)
		if err != nil {
			t.Fatalf("%s: %v", nome, err)
		}
		caminho := filepath.Join(dir, nome+".json")
		if err := os.WriteFile(caminho, b, 0o644); err != nil {
			t.Fatal(err)
		}
		caminhos = append(caminhos, caminho)
	}
	return caminhos
}

// TestGeradorParidadePython: o validador Python do oráculo aprova todo DAG gerado.
func TestGeradorParidadePython(t *testing.T) {
	exigePython(t)
	script := filepath.Join("..", "dag", "v5", "oraculo", "validate_dag_ir_v5.3.py")
	for _, c := range corpusV5(t) {
		saida, _, err := rodarPython(script, c)
		if err != nil {
			t.Fatalf("%s: python falhou: %v", filepath.Base(c), err)
		}
		var r struct {
			Status string `json:"status"`
		}
		if err := json.Unmarshal([]byte(saida), &r); err != nil {
			t.Fatalf("%s: saída inválida: %v (%s)", filepath.Base(c), err, saida)
		}
		if r.Status != "PASS" {
			t.Errorf("%s: o validador Python deu %s: %s", filepath.Base(c), r.Status, saida)
		}
	}
}

// TestGeradorSchema: o JSON Schema do oráculo não acha erro em nenhum DAG gerado.
func TestGeradorSchema(t *testing.T) {
	exigePython(t)
	if _, cod, err := rodarPython("-c", "import jsonschema"); err != nil || cod != 0 {
		t.Skip("pacote jsonschema ausente")
	}
	args := []string{filepath.Join("..", "dag", "v5", "testdata", "oraculo_schema.py"), filepath.Join("..", "..", "schemas", "dag.v5.3.schema.json")}
	caminhos := corpusV5(t)
	saida, cod, err := rodarPython(append(args, caminhos...)...)
	if err != nil || cod != 0 {
		t.Fatalf("oraculo_schema.py falhou (código %d, erro %v): %s", cod, err, saida)
	}
	var achados map[string][]string
	if err := json.Unmarshal([]byte(saida), &achados); err != nil {
		t.Fatalf("saída inválida: %v", err)
	}
	if len(achados) != len(caminhos) {
		t.Fatalf("o schema olhou %d arquivos, esperava %d", len(achados), len(caminhos))
	}
	for _, c := range caminhos {
		if msgs := achados[c]; len(msgs) > 0 {
			t.Errorf("%s: o schema reprova: %v", filepath.Base(c), msgs)
		}
	}
}
