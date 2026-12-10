package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

const dagMisto3 = `{"id":"b-misto","name":"b-misto","version":"1.0.0","nodes":[
 {"id":"a","type":"script","output":{"artifact":"a.txt","gate":"exit_code == 0"}},
 {"id":"b","type":"skill","depends_on":["a"],"output":{"artifact":"b.txt","gate":"exit_code == 0"}},
 {"id":"c","type":"stop_gate","depends_on":["b"],"output":{"artifact":"c.txt","gate":"exit_code == 0"}}]}`

const dagMisto4 = `{"id":"c-maior","name":"c-maior","version":"1.0.0","nodes":[
 {"id":"a","type":"script","output":{"artifact":"a.txt","gate":"exit_code == 0"}},
 {"id":"b","type":"skill","depends_on":["a"],"output":{"artifact":"b.txt","gate":"exit_code == 0"}},
 {"id":"c","type":"skill","depends_on":["b"],"output":{"artifact":"c.txt","gate":"exit_code == 0"}},
 {"id":"d","type":"stop_gate","depends_on":["c"],"output":{"artifact":"d.txt","gate":"exit_code == 0"}}]}`

func raizDeOndas(t *testing.T) (string, string) {
	t.Helper()
	raiz := t.TempDir()
	gravarArquivoMigrarV5(t, raiz, "processos/a-pequeno/"+nomeDagMigrarV5, dagDoisNos)
	gravarArquivoMigrarV5(t, raiz, "processos/b-misto/"+nomeDagMigrarV5, dagMisto3)
	gravarArquivoMigrarV5(t, raiz, "processos/c-maior/"+nomeDagMigrarV5, dagMisto4)
	return raiz, filepath.Join(raiz, "processos")
}

func existeV5(raiz, slug string) bool {
	_, err := os.Stat(filepath.Join(raiz, "processos", slug, "ids.v5.json"))
	return err == nil
}

func TestMigrarV5GravaUm(t *testing.T) {
	raiz, dir := raizDeOndas(t)
	var out, errOut bytes.Buffer
	if code := runMigrarV5([]string{"b-misto", "--gravar", "--dir", dir}, &out, &errOut); code != 0 {
		t.Fatalf("code %d: %s %s", code, out.String(), errOut.String())
	}
	if !existeV5(raiz, "b-misto") || existeV5(raiz, "c-maior") {
		t.Error("deveria gravar só b-misto")
	}
}

func TestMigrarV5GravaConflito(t *testing.T) {
	raiz, dir := raizDeOndas(t)
	gravarArquivoMigrarV5(t, raiz, "processos/b-misto/ids.v5.json", "alheio")
	var out, errOut bytes.Buffer
	if code := runMigrarV5([]string{"b-misto", "--gravar", "--dir", dir}, &out, &errOut); code != 1 {
		t.Errorf("conflito: code %d, esperado 1", code)
	}
}

func TestMigrarV5OndaZeroSoPropoe(t *testing.T) {
	raiz, dir := raizDeOndas(t)
	var out, errOut bytes.Buffer
	if code := runMigrarV5([]string{"onda", "0", "--dir", dir}, &out, &errOut); code != 0 {
		t.Fatalf("code %d: %s %s", code, out.String(), errOut.String())
	}
	var r struct {
		Total   int  `json:"total"`
		Aceitos int  `json:"aceitos"`
		Gravar  bool `json:"gravar"`
	}
	if err := json.Unmarshal(out.Bytes(), &r); err != nil || r.Total != 1 || r.Aceitos != 1 || r.Gravar {
		t.Errorf("resumo: %+v (%v)", r, err)
	}
	if existeV5(raiz, "b-misto") {
		t.Error("sem --gravar nada pode nascer")
	}
}

func TestMigrarV5OndaZeroGrava(t *testing.T) {
	raiz, dir := raizDeOndas(t)
	var out, errOut bytes.Buffer
	if code := runMigrarV5([]string{"onda", "0", "--gravar", "--dir", dir}, &out, &errOut); code != 0 {
		t.Fatalf("code %d: %s %s", code, out.String(), errOut.String())
	}
	if !existeV5(raiz, "b-misto") || existeV5(raiz, "c-maior") || existeV5(raiz, "a-pequeno") {
		t.Error("a onda 0 grava só o piloto")
	}
}

func TestMigrarV5OndaUmGrava(t *testing.T) {
	raiz, dir := raizDeOndas(t)
	var out, errOut bytes.Buffer
	if code := runMigrarV5([]string{"onda", "1", "--gravar", "--dir", dir}, &out, &errOut); code != 0 {
		t.Fatalf("code %d: %s %s", code, out.String(), errOut.String())
	}
	if !existeV5(raiz, "c-maior") || existeV5(raiz, "b-misto") {
		t.Error("a onda 1 grava c-maior e não o piloto")
	}
}

func TestMigrarV5OndaUsoErrado(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := runMigrarV5([]string{"onda"}, &out, &errOut); code != 2 {
		t.Errorf("sem número: code %d, esperado 2", code)
	}
	if code := runMigrarV5([]string{"onda", "9"}, &out, &errOut); code != 2 {
		t.Errorf("onda 9: code %d, esperado 2", code)
	}
}
