package dag

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag/v5"
)

func lerFixtureV5(t *testing.T, arquivo string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("v5", "testdata", "casos", arquivo))
	if err != nil {
		t.Fatalf("lendo fixture %s: %v", arquivo, err)
	}
	return b
}

func TestParseMajor5(t *testing.T) {
	resolvido := lerFixtureV5(t, "01_base_resolvido.json")
	d, err := Parse(resolvido)
	if d != nil || !errors.Is(err, ErrMajor5) {
		t.Fatalf("Parse(v5 válido): dag=%v err=%v; esperava nil e ErrMajor5", d, err)
	}
	doc, err := ParseV5(resolvido)
	if err != nil || doc == nil || doc.Version != "5.3.0" {
		t.Fatalf("ParseV5(v5 válido): doc=%v err=%v", doc, err)
	}
}

func TestParseMajor5Invalido(t *testing.T) {
	ruim := lerFixtureV5(t, "07_A5_contrato_de_descendente.json")
	d, err := Parse(ruim)
	if d != nil || !errors.Is(err, ErrMajor5) || !errors.Is(err, v5.ErrV5A5) {
		t.Fatalf("Parse(A5): dag=%v err=%v", d, err)
	}
	doc, err := ParseV5(ruim)
	if doc != nil || !errors.Is(err, v5.ErrV5A5) {
		t.Fatalf("ParseV5(A5): doc=%v err=%v", doc, err)
	}
}

func TestParseV5Limite(t *testing.T) {
	grande := bytes.Repeat([]byte(" "), MaxDAGBytes+1)
	if _, err := ParseV5(grande); err == nil {
		t.Fatal("ParseV5 deveria recusar contrato acima do limite")
	}
}

func TestEhMajor5(t *testing.T) {
	casos := map[string]bool{
		`{"version":"5.3.0"}`: true, `{"version":"5.0"}`: true, `{"version":"15.0"}`: false,
		`{"version":"1.0.0"}`: false, `{"version":"2.2.0"}`: false, `{"version":5}`: false,
		`{}`: false, `[]`: false, `nao json`: false, ``: false, `{"version":"5"}`: false,
	}
	for entrada, quer := range casos {
		if got := ehMajor5([]byte(entrada)); got != quer {
			t.Errorf("%q: obtive %v, queria %v", entrada, got, quer)
		}
	}
}
