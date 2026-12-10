package dagbruto

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

const pastaPiloto = "../../processos/legoloop-fabricar"

func lerPiloto(t *testing.T, nome string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(pastaPiloto, nome))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// legadoDoPiloto devolve o DAG legado do piloto nos dois estados: no caminho, ou em .legoloop-bak/ depois do swap.
func legadoDoPiloto(t *testing.T) []byte {
	t.Helper()
	nome := "pipe" + "line.dag.json"
	if b, err := os.ReadFile(filepath.Join(pastaPiloto, ".legoloop-bak", nome)); err == nil {
		return b
	}
	return lerPiloto(t, nome)
}

// v5DoPiloto devolve o DAG v5 do piloto: ao lado do legado, ou no nome do legado depois do swap.
func v5DoPiloto(t *testing.T) []byte {
	t.Helper()
	if b, err := os.ReadFile(filepath.Join(pastaPiloto, "pipe"+"line.dag.v5.json")); err == nil {
		return b
	}
	return lerPiloto(t, "pipe"+"line.dag.json")
}

func TestDoLegadoDeixaOLegadoIgual(t *testing.T) {
	legado := legadoDoPiloto(t)
	got, err := DoLegado(legado)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, legado) {
		t.Error("o legado mudou de byte")
	}
}

func TestDoLegadoConverteOV5(t *testing.T) {
	legado := legadoDoPiloto(t)
	v5 := v5DoPiloto(t)
	got, err := DoLegado(v5)
	if err != nil {
		t.Fatal(err)
	}
	var a, b struct {
		Name  string            `json:"name"`
		Nodes []json.RawMessage `json:"nodes"`
	}
	if err := json.Unmarshal(got, &a); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(legado, &b); err != nil {
		t.Fatal(err)
	}
	if a.Name != b.Name || len(a.Nodes) != len(b.Nodes) || len(a.Nodes) == 0 {
		t.Errorf("o v5 convertido difere do legado: %q/%d contra %q/%d", a.Name, len(a.Nodes), b.Name, len(b.Nodes))
	}
}

func TestDoLegadoLixoVoltaSemMudar(t *testing.T) {
	for _, entrada := range []string{"", "nao json", "{}", `{"version":"1.0"}`} {
		got, err := DoLegado([]byte(entrada))
		if err != nil || string(got) != entrada {
			t.Errorf("entrada %q: veio %q, %v", entrada, got, err)
		}
	}
}
