package routedag_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/processo"
	"github.com/heverton-dev/LegoLoop/internal/routedag"
)

// rodarPythonV5 executa python -I com limite de 60 s e sem entrada padrão (padrão de internal/processo/v5_externo_test.go).
func rodarPythonV5(args ...string) (string, int, error) {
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

func exigePythonV5(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("python"); err != nil {
		t.Skip("python não encontrado no PATH")
	}
}

// dagsConvertidosV5 grava em disco o DAG que ConverterV5 produz para cada ROUTE v3 do corpus e devolve os caminhos.
func dagsConvertidosV5(t *testing.T) []string {
	t.Helper()
	casos := corpusV5()
	misto := processoV5(6)
	misto.Etapas[1].Execucao = processo.ExecDeterministico
	misto.Etapas[2].Execucao = processo.ExecBarreira
	misto.Etapas[3].Execucao = processo.ExecHumano
	misto.Etapas[5].Produz.Esquema = "schemas/saida.json"
	casos["misto"] = misto
	dir := t.TempDir()
	var caminhos []string
	for nome, p := range casos {
		c, err := processo.GerarCadeiaV5(p, agoraV5)
		if err != nil {
			t.Fatalf("%s: %v", nome, err)
		}
		b, _, err := routedag.ConverterV5(c.RouteV3)
		if err != nil {
			t.Fatalf("%s: %v", nome, err)
		}
		caminho := filepath.Join(dir, filepath.Base(nome)+".json")
		if err := os.WriteFile(caminho, b, 0o644); err != nil {
			t.Fatal(err)
		}
		caminhos = append(caminhos, caminho)
	}
	return caminhos
}

// TestConverterV5ParidadePython: o validador Python do oráculo aprova todo DAG convertido.
func TestConverterV5ParidadePython(t *testing.T) {
	exigePythonV5(t)
	script := filepath.Join("..", "dag", "v5", "oraculo", "validate_dag_ir_v5.3.py")
	for _, c := range dagsConvertidosV5(t) {
		saida, _, err := rodarPythonV5(script, c)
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

// TestConverterV5Schema: o JSON Schema do oráculo não acha erro em nenhum DAG convertido.
func TestConverterV5Schema(t *testing.T) {
	exigePythonV5(t)
	if _, cod, err := rodarPythonV5("-c", "import jsonschema"); err != nil || cod != 0 {
		t.Skip("pacote jsonschema ausente")
	}
	args := []string{filepath.Join("..", "dag", "v5", "testdata", "oraculo_schema.py"), filepath.Join("..", "..", "schemas", "dag.v5.3.schema.json")}
	caminhos := dagsConvertidosV5(t)
	saida, cod, err := rodarPythonV5(append(args, caminhos...)...)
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
