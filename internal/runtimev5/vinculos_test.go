package runtimev5_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/processo"
	"github.com/heverton-dev/LegoLoop/internal/runtimev5"
)

// TestVinculos prova que todo vínculo implemented cita um Test* que existe e que o gerador segue honesto.
func TestVinculos(t *testing.T) {
	codigo := lerTestes(t)
	vinculos := runtimev5.Vinculos()
	if len(vinculos) == 0 {
		t.Fatal("Vinculos vazio")
	}
	for _, v := range vinculos {
		switch v.Status {
		case "implemented":
			if v.Teste == "" || !strings.Contains(codigo, "func "+v.Teste+"(") {
				t.Errorf("%s: implemented sem teste existente (%q)", v.Nome, v.Teste)
			}
		case "deferred":
			if v.Teste != "" {
				t.Errorf("%s: deferred não pode citar teste", v.Nome)
			}
		default:
			t.Errorf("%s: status %q inválido", v.Nome, v.Status)
		}
	}
}

// TestVinculosGeradorHonesto prova que o gerador ainda emite requires_runtime_adapter em todo nó.
func TestVinculosGeradorHonesto(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "processos", "legoloop-fabricar.processo.json"))
	if err != nil {
		t.Fatal(err)
	}
	var p processo.Processo
	if err := json.Unmarshal(b, &p); err != nil {
		t.Fatal(err)
	}
	dag, err := processo.GerarDAGV5(p)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Nodes []struct {
			RuntimeBinding map[string]any `json:"runtime_binding"`
		} `json:"nodes"`
	}
	if err := json.Unmarshal(dag, &doc); err != nil {
		t.Fatal(err)
	}
	for i, n := range doc.Nodes {
		if n.RuntimeBinding["status"] != "requires_runtime_adapter" {
			t.Errorf("nó %d com status %v", i, n.RuntimeBinding["status"])
		}
	}
}

func lerTestes(t *testing.T) string {
	t.Helper()
	arquivos, err := filepath.Glob("*_test.go")
	if err != nil || len(arquivos) == 0 {
		t.Fatalf("sem arquivos de teste: %v", err)
	}
	var b strings.Builder
	for _, a := range arquivos {
		dados, err := os.ReadFile(a)
		if err != nil {
			t.Fatal(err)
		}
		b.Write(dados)
	}
	return b.String()
}
