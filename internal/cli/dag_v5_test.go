package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag/v5"
)

const processoReal = "../../processos/legoloop-fabricar.processo.json"

func rodarDagV5(args ...string) (int, string, string) {
	var out, errBuf bytes.Buffer
	code := cmdDagV5(context.Background(), args, Deps{Stdout: &out, Stderr: &errBuf})
	return code, out.String(), errBuf.String()
}

// TestDagV5Grava: o comando grava um DAG v5 que o validador aceita e não sobrescreve.
func TestDagV5Grava(t *testing.T) {
	dir := t.TempDir()
	code, out, errS := rodarDagV5(processoReal, "--saida", dir)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errS)
	}
	arqs, _ := filepath.Glob(filepath.Join(dir, "*.v5.json"))
	if len(arqs) != 1 || !strings.Contains(out, arqs[0]) {
		t.Fatalf("esperava 1 arquivo .v5.json citado na saída, achei %v (%q)", arqs, out)
	}
	b, err := os.ReadFile(arqs[0])
	if err != nil {
		t.Fatal(err)
	}
	if r := v5.Validar(b, v5.Opcoes{}); !r.Aprovado {
		t.Fatalf("DAG gravado não valida: %v", r.Erros)
	}
	if code, _, _ := rodarDagV5(processoReal, "--saida", dir); code != 1 {
		t.Errorf("segunda gravação devia recusar (exit 1), deu %d", code)
	}
}

func TestDagV5Recusas(t *testing.T) {
	dir := t.TempDir()
	if code, _, _ := rodarDagV5(); code != 2 {
		t.Errorf("sem argumento: esperava 2, deu %d", code)
	}
	if code, _, _ := rodarDagV5(filepath.Join(dir, "nao-existe.json"), "--saida", dir); code != 1 {
		t.Errorf("arquivo ausente: esperava 1, deu %d", code)
	}
	pequeno := "../../processos/legoloop-canonizar.processo.json"
	if code, _, errS := rodarDagV5(pequeno, "--saida", dir); code != 1 || !strings.Contains(errS, "erro:") {
		t.Errorf("processo pequeno: esperava 1 com erro, deu %d (%q)", code, errS)
	}
	if arqs, _ := filepath.Glob(filepath.Join(dir, "*")); len(arqs) != 0 {
		t.Errorf("recusa não pode gravar arquivo: %v", arqs)
	}
}

func TestDagV5JSON(t *testing.T) {
	code, out, errS := rodarDagV5(processoReal, "--saida", t.TempDir(), "--json")
	if code != 0 || !strings.Contains(out, `"arquivo"`) {
		t.Fatalf("exit %d, saída %q, erro %q", code, out, errS)
	}
}
