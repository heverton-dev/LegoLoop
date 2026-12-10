package v5

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// rodarPython executa python -I com limite de tempo e sem entrada padrão.
// Devolve a saída, o código de saída e o erro de execução (nil se o processo terminou).
func rodarPython(t *testing.T, args ...string) (string, int, error) {
	t.Helper()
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

// exigePython pula o teste quando o Python não existe.
func exigePython(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("python"); err != nil {
		t.Skip("python não encontrado no PATH")
	}
}

func TestOraculoSchema(t *testing.T) {
	exigePython(t)
	if _, _, err := rodarPython(t, "-c", "import jsonschema"); err != nil {
		t.Skipf("python não executou: %v", err)
	}
	if _, cod, _ := rodarPython(t, "-c", "import jsonschema"); cod != 0 {
		t.Skip("pacote jsonschema ausente")
	}
	exp := carregarExpectativas(t)
	args := []string{filepath.Join("testdata", "oraculo_schema.py"), filepath.Join("..", "..", "..", "schemas", "dag.v5.3.schema.json")}
	for _, e := range exp {
		args = append(args, filepath.Join("testdata", "casos", e.Arquivo))
	}
	saida, cod, err := rodarPython(t, args...)
	if err != nil || cod != 0 {
		t.Fatalf("oraculo_schema.py falhou (código %d, erro %v): %s", cod, err, saida)
	}
	var achados map[string][]string
	if err := json.Unmarshal([]byte(saida), &achados); err != nil {
		t.Fatalf("saída inválida: %v", err)
	}
	for _, e := range exp {
		msgs := achados[filepath.Join("testdata", "casos", e.Arquivo)]
		if len(msgs) > 0 && Validar(lerCaso(t, e.Arquivo), Opcoes{}).Aprovado {
			t.Errorf("%s: o schema reprova (%s) e o Go aprova", e.Caso, msgs[0])
		}
	}
}

func TestParidadePython(t *testing.T) {
	exigePython(t)
	script := filepath.Join("oraculo", "validate_dag_ir_v5.3.py")
	n := 0
	for _, e := range carregarExpectativas(t) {
		if e.Suite != "base-v5.3" {
			continue
		}
		n++
		saida, _, err := rodarPython(t, script, filepath.Join("testdata", "casos", e.Arquivo))
		if err != nil {
			t.Fatalf("%s: python falhou: %v", e.Caso, err)
		}
		var r struct {
			Status string `json:"status"`
		}
		if err := json.Unmarshal([]byte(saida), &r); err != nil {
			t.Fatalf("%s: saída do python inválida: %v", e.Caso, err)
		}
		go5 := "FAIL"
		if Validar(lerCaso(t, e.Arquivo), Opcoes{}).Aprovado {
			go5 = "PASS"
		}
		if r.Status != go5 || r.Status != e.Python {
			t.Errorf("%s: python=%s go=%s esperado_python=%s", e.Caso, r.Status, go5, e.Python)
		}
	}
	if n != 38 {
		t.Fatalf("suíte base tem %d casos, esperava 38", n)
	}
}
