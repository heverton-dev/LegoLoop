package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// arquivosDeDagEmDocs lista os .json de dir que são DAG. A PROPOSTA e a PROSA do skill
// legoloop-dossie-pdf moram na mesma pasta, mas não são DAG executável.
func arquivosDeDagEmDocs(dir string) ([]string, error) {
	todos, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	var dags []string
	for _, f := range todos {
		nome := filepath.Base(f)
		if !strings.Contains(nome, "_PROPOSTA_DAG_") && !strings.Contains(nome, "_PROSA_") {
			dags = append(dags, f)
		}
	}
	return dags, nil
}

// Insumo de dossiê (PROPOSTA e PROSA) não é DAG: arquivosDeDagEmDocs não o devolve.
// DAG v5 e DAG com qualquer outro nome continuam na lista.
func TestArquivosDeDagEmDocsIgnoraInsumoDeDossie(t *testing.T) {
	dir := t.TempDir()
	for _, nome := range []string{
		"2026-12-11_DAG_invalido.json",
		"2026-12-11_DAG_ok.v5.json",
		"2026-12-11_PROPOSTA_DAG_x.json",
		"2026-12-11_PROSA_x.json",
	} {
		if err := os.WriteFile(filepath.Join(dir, nome), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	achados, err := arquivosDeDagEmDocs(dir)
	if err != nil {
		t.Fatal(err)
	}
	var nomes []string
	for _, a := range achados {
		nomes = append(nomes, filepath.Base(a))
	}
	if len(nomes) != 2 || nomes[0] != "2026-12-11_DAG_invalido.json" || nomes[1] != "2026-12-11_DAG_ok.v5.json" {
		t.Fatalf("arquivosDeDagEmDocs devolveu %v", nomes)
	}
}
