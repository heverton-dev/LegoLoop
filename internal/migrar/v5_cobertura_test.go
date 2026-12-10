package migrar

import (
	"strings"
	"testing"
)

func docMisto(t *testing.T) []byte {
	t.Helper()
	b, _, err := MontarDocumentoV5(dagMista())
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestCoberturaV5Completa(t *testing.T) {
	cob, err := ConferirCobertura(dagMista(), docMisto(t))
	if err != nil {
		t.Fatal(err)
	}
	if !cob.Completa() || cob.Artefatos != 5 || cob.Gates != 5 {
		t.Errorf("cobertura: %+v", cob)
	}
}

func TestCoberturaV5ArtefatoSemNoV5(t *testing.T) {
	doc := strings.Replace(string(docMisto(t)), `"artifact_path": "c.txt"`, `"artifact_path": "outro.txt"`, 1)
	cob, err := ConferirCobertura(dagMista(), []byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	if cob.Completa() || len(cob.Faltando) != 1 || !strings.Contains(cob.Faltando[0], "c.txt") {
		t.Errorf("deveria listar c.txt: %+v", cob)
	}
}

func TestCoberturaV5GateDiferente(t *testing.T) {
	doc := strings.Replace(string(docMisto(t)), `"expression": "exit_code == 0"`, `"expression": "exit_code == 1"`, 1)
	cob, err := ConferirCobertura(dagMista(), []byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	if cob.Completa() || !strings.HasPrefix(cob.Faltando[0], "gate ") {
		t.Errorf("deveria listar o gate: %+v", cob)
	}
}

func TestCoberturaV5DocumentoInvalido(t *testing.T) {
	if _, err := ConferirCobertura(dagMista(), []byte(`{}`)); err == nil {
		t.Error("documento invalido deveria falhar")
	}
}
