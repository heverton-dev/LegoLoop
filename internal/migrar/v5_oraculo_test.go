package migrar

import (
	"path/filepath"
	"strings"
	"testing"
)

var scriptOraculoTeste = filepath.Join("..", "dag", "v5", "oraculo54", "validate_dag_ir_v5.4.py")

func TestOraculoV5Aprova(t *testing.T) {
	doc, _, err := MontarDocumentoV5(dagMista())
	if err != nil {
		t.Fatal(err)
	}
	r, err := ValidarComPython(scriptOraculoTeste, doc)
	if err != nil {
		t.Fatalf("oráculo Python: %v", err)
	}
	if r.Status != "PASS" {
		t.Errorf("o oráculo deu %s: %v", r.Status, r.Erros)
	}
}

func TestOraculoV5Reprova(t *testing.T) {
	r, err := ValidarComPython(scriptOraculoTeste, []byte(`{}`))
	if err != nil {
		t.Fatalf("oráculo Python: %v", err)
	}
	if r.Status != "FAIL" || len(r.Erros) == 0 {
		t.Errorf("documento vazio deveria reprovar: %+v", r)
	}
}

func TestOraculoV5PythonAusente(t *testing.T) {
	_, err := validarComBinario("python-que-nao-existe-xyz", scriptOraculoTeste, []byte(`{}`))
	if err == nil || !strings.Contains(err.Error(), "python") {
		t.Errorf("python ausente deveria dar erro com mensagem: %v", err)
	}
}
