package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/migrar"
)

const dagCincoNos = `{"id":"legoloop-mista","name":"legoloop-mista","version":"1.0.0","nodes":[
 {"id":"a","name":"A","type":"script","command":["echo"],"output":{"artifact":"a.txt","gate":"exit_code == 0"}},
 {"id":"b","name":"B","type":"skill","ref":"x","depends_on":["a"],"output":{"artifact":"b.txt","gate":"exit_code == 0"}},
 {"id":"c","name":"C","type":"unit_no","ref":"x","depends_on":["a"],"output":{"artifact":"c.txt","gate":"exit_code == 0"}},
 {"id":"d","name":"D","type":"stop_gate","depends_on":["b","c"],"output":{"artifact":"d.txt","gate":"exit_code == 0"}},
 {"id":"e","name":"E","type":"subprocesso","ref":"legoloop-x","depends_on":["d"],"output":{"artifact":"e.txt","gate":"exit_code == 0"}}]}`

const dagDoisNos = `{"id":"legoloop-p","name":"legoloop-p","nodes":[
 {"id":"a","type":"script","output":{"artifact":"a.txt","gate":"exit_code == 0"}},
 {"id":"b","type":"skill","depends_on":["a"],"output":{"artifact":"b.txt","gate":"exit_code == 0"}}]}`

func listaArquivos(t *testing.T, raiz string) map[string]string {
	t.Helper()
	m := map[string]string{}
	err := filepath.WalkDir(raiz, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		m[p] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestMigrarV5DryRunNaoGrava(t *testing.T) {
	raiz := t.TempDir()
	gravarArquivoMigrarV5(t, raiz, "processos/mista/"+nomeDagMigrarV5, dagCincoNos)
	antes := listaArquivos(t, raiz)
	var out, errOut bytes.Buffer
	code := runMigrarV5([]string{"mista", "--dry-run", "--dir", filepath.Join(raiz, "processos")}, &out, &errOut)
	if code != 0 {
		t.Fatalf("code %d: %s %s", code, out.String(), errOut.String())
	}
	depois := listaArquivos(t, raiz)
	if len(antes) != len(depois) {
		t.Fatalf("arquivos antes %d, depois %d", len(antes), len(depois))
	}
	for c, conteudo := range antes {
		if depois[c] != conteudo {
			t.Errorf("%s mudou", c)
		}
	}
}

func TestMigrarV5DryRunRelatorio(t *testing.T) {
	raiz := t.TempDir()
	gravarArquivoMigrarV5(t, raiz, "processos/mista/"+nomeDagMigrarV5, dagCincoNos)
	var out, errOut bytes.Buffer
	if code := runMigrarV5([]string{"mista", "--dir", filepath.Join(raiz, "processos")}, &out, &errOut); code != 0 {
		t.Fatalf("code %d: %s", code, errOut.String())
	}
	var rel migrar.RelatorioV5
	if err := json.Unmarshal(out.Bytes(), &rel); err != nil {
		t.Fatalf("saida nao e JSON: %v", err)
	}
	if rel.Slug != "mista" || !rel.Aceito || !rel.ValidoGo || len(rel.IDs) != 5 || !rel.Cobertura.Completa() {
		t.Errorf("relatorio: %+v", rel)
	}
	if rel.IDs[0].LegacyID != "a" || rel.IDs[0].ID != "n01_a" {
		t.Errorf("tabela de ids: %+v", rel.IDs)
	}
}

func TestMigrarV5DryRunBloqueio(t *testing.T) {
	raiz := t.TempDir()
	gravarArquivoMigrarV5(t, raiz, "processos/pequeno/"+nomeDagMigrarV5, dagDoisNos)
	var out, errOut bytes.Buffer
	code := runMigrarV5([]string{"pequeno", "--dir", filepath.Join(raiz, "processos")}, &out, &errOut)
	if code != 1 {
		t.Fatalf("code %d, esperado 1", code)
	}
	var rel migrar.RelatorioV5
	if err := json.Unmarshal(out.Bytes(), &rel); err != nil || rel.Aceito || rel.Motivo == "" {
		t.Errorf("relatorio: %+v (%v)", rel, err)
	}
}

func TestMigrarV5DryRunSaidaGravaProposta(t *testing.T) {
	raiz := t.TempDir()
	gravarArquivoMigrarV5(t, raiz, "processos/mista/"+nomeDagMigrarV5, dagCincoNos)
	saida := filepath.Join(raiz, "proposta")
	var out, errOut bytes.Buffer
	if code := runMigrarV5([]string{"mista", "--dir", filepath.Join(raiz, "processos"), "--saida", saida}, &out, &errOut); code != 0 {
		t.Fatalf("code %d: %s", code, errOut.String())
	}
	if _, err := os.Stat(filepath.Join(saida, "mista.v5.json")); err != nil {
		t.Errorf("proposta ausente: %v", err)
	}
}

func TestMigrarV5DryRunUsoErrado(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := runMigrarV5([]string{"x", "--dry-run=false"}, &out, &errOut); code != 2 {
		t.Errorf("dry-run desligado: code %d, esperado 2", code)
	}
	if code := runMigrarV5([]string{"inexistente", "--dir", t.TempDir()}, &out, &errOut); code != 1 {
		t.Errorf("slug inexistente: code %d, esperado 1", code)
	}
}
