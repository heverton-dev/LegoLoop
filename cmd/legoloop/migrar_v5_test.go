package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/migrar"
)

const nomeDagMigrarV5 = "pipe" + "line.dag.json"

func gravarArquivoMigrarV5(t *testing.T, raiz, rel, conteudo string) {
	t.Helper()
	caminho := filepath.Join(raiz, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(caminho, []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestMigrarV5InventarioGravaArquivo(t *testing.T) {
	raiz := t.TempDir()
	dag := `{"id":"a","name":"a","nodes":[{"id":"x","type":"script"},{"id":"y","type":"skill"}]}`
	gravarArquivoMigrarV5(t, raiz, "processos/a/"+nomeDagMigrarV5, dag)
	saida := filepath.Join(raiz, "inventario.json")
	var out, errOut bytes.Buffer
	code := runMigrarV5([]string{"inventario", "--raiz", raiz, "--saida", saida}, &out, &errOut)
	if code != 0 {
		t.Fatalf("code %d: %s", code, errOut.String())
	}
	b, err := os.ReadFile(saida)
	if err != nil {
		t.Fatal(err)
	}
	var inv migrar.Inventario
	if err := json.Unmarshal(b, &inv); err != nil {
		t.Fatal(err)
	}
	if inv.Totais.Total != 1 || inv.Totais.PorClasse[migrar.ClasseVivo] != 1 {
		t.Errorf("totais: %+v", inv.Totais)
	}
}

func TestMigrarV5InventarioUsoErrado(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := runMigrarV5(nil, &out, &errOut); code != 2 {
		t.Errorf("sem argumentos: code %d, esperado 2", code)
	}
	if code := runMigrarV5([]string{"inventario", "--nao-existe"}, &out, &errOut); code != 2 {
		t.Errorf("flag invalida: code %d, esperado 2", code)
	}
}

// TestMigrarV5InventarioAcervoReal prova que o inventario cobre 100% dos DAGs achados no repositorio.
func TestMigrarV5InventarioAcervoReal(t *testing.T) {
	raiz := filepath.Join("..", "..")
	inv, err := migrar.GerarInventario(raiz)
	if err != nil {
		t.Fatal(err)
	}
	esperado := 0
	for _, p := range []string{
		filepath.Join(raiz, "processos", "*", nomeDagMigrarV5),
		filepath.Join(raiz, "docs", "dags", "*.json"),
		filepath.Join(raiz, "docs", "examples", "*", nomeDagMigrarV5),
	} {
		achados, _ := filepath.Glob(p)
		esperado += len(achados)
	}
	soma := 0
	for _, n := range inv.Totais.PorClasse {
		soma += n
	}
	if inv.Totais.Total != esperado || soma != esperado || esperado < 100 {
		t.Errorf("total %d, soma %d, achados %d", inv.Totais.Total, soma, esperado)
	}
}
