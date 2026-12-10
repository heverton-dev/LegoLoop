package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// nomeDagV5MigrarV5 é o nome do v5 gravado ao lado do legado.
const nomeDagV5MigrarV5 = "pipe" + "line.dag.v5.json"

func lerV5Teste(t *testing.T, caminho string) string {
	t.Helper()
	b, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestMigrarV5RegravarUm(t *testing.T) {
	raiz, dir := raizDeOndas(t)
	gravarArquivoMigrarV5(t, raiz, "processos/b-misto/"+nomeDagV5MigrarV5, "v5 antigo")
	gravarArquivoMigrarV5(t, raiz, "processos/b-misto/ids.v5.json", "ids antigo")
	var out, errOut bytes.Buffer
	if code := runMigrarV5([]string{"b-misto", "--gravar", "--regravar", "--dir", dir}, &out, &errOut); code != 0 {
		t.Fatalf("code %d: %s %s", code, out.String(), errOut.String())
	}
	pasta := filepath.Join(dir, "b-misto")
	if lerV5Teste(t, filepath.Join(pasta, nomeDagV5MigrarV5+".legoloop-bak")) != "v5 antigo" {
		t.Error("o backup do v5 antigo não existe")
	}
	if lerV5Teste(t, filepath.Join(pasta, nomeDagV5MigrarV5)) == "v5 antigo" {
		t.Error("o v5 não foi regravado")
	}
}

func TestMigrarV5SemRegravarMantemConflito(t *testing.T) {
	raiz, dir := raizDeOndas(t)
	gravarArquivoMigrarV5(t, raiz, "processos/b-misto/"+nomeDagV5MigrarV5, "v5 antigo")
	var out, errOut bytes.Buffer
	if code := runMigrarV5([]string{"b-misto", "--gravar", "--dir", dir}, &out, &errOut); code != 1 {
		t.Errorf("conflito: code %d, esperado 1", code)
	}
}

func TestMigrarV5RegravarSemGravarEhUsoErrado(t *testing.T) {
	_, dir := raizDeOndas(t)
	var out, errOut bytes.Buffer
	if code := runMigrarV5([]string{"b-misto", "--regravar", "--dir", dir}, &out, &errOut); code != 2 {
		t.Errorf("code %d, esperado 2", code)
	}
}

func TestMigrarV5RegravarOnda(t *testing.T) {
	raiz, dir := raizDeOndas(t)
	gravarArquivoMigrarV5(t, raiz, "processos/b-misto/"+nomeDagV5MigrarV5, "v5 antigo")
	var out, errOut bytes.Buffer
	code := runMigrarV5([]string{"onda", "0", "--gravar", "--regravar", "--dir", dir}, &out, &errOut)
	if code != 0 {
		t.Fatalf("code %d: %s %s", code, out.String(), errOut.String())
	}
	if lerV5Teste(t, filepath.Join(dir, "b-misto", nomeDagV5MigrarV5+".legoloop-bak")) != "v5 antigo" {
		t.Error("a onda não guardou o backup")
	}
}
