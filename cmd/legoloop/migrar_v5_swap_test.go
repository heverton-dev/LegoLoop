package main

import (
	"bytes"
	"path/filepath"
	"testing"
)

// nomeDagLegadoMigrarV5 é o nome do DAG legado.
const nomeDagLegadoMigrarV5 = "pipe" + "line.dag.json"

func rodarMigrarV5(t *testing.T, args ...string) (int, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := runMigrarV5(args, &out, &errOut)
	return code, out.String() + errOut.String()
}

// dagValidoParaSwap tem o command que Parse exige no nó script. Os fixtures das ondas não têm.
const dagValidoParaSwap = `{"id":"b-misto","name":"b-misto","version":"1.0.0","nodes":[
 {"id":"a","type":"script","command":["echo","oi"],"routing":{"mode":"auto","combo":"c1"},"output":{"artifact":"a.txt","gate":"exit_code == 0"}},
 {"id":"b","type":"skill","ref":"minha-skill","depends_on":["a"],"routing":{"mode":"auto","combo":"c1"},"output":{"artifact":"b.txt","gate":"exit_code == 0"}},
 {"id":"c","type":"stop_gate","depends_on":["b"],"routing":{"mode":"auto","combo":"c1"},"output":{"artifact":"c.txt","gate":"exit_code == 0"}}]}`

func TestMigrarV5SwapEReverter(t *testing.T) {
	raiz, dir := raizDeOndas(t)
	gravarArquivoMigrarV5(t, raiz, "processos/b-misto/"+nomeDagLegadoMigrarV5, dagValidoParaSwap)
	pasta := filepath.Join(dir, "b-misto")
	legado := lerV5Teste(t, filepath.Join(pasta, nomeDagLegadoMigrarV5))
	if code, saida := rodarMigrarV5(t, "b-misto", "--gravar", "--dir", dir); code != 0 {
		t.Fatalf("gravar: code %d: %s", code, saida)
	}
	v5 := lerV5Teste(t, filepath.Join(pasta, nomeDagV5MigrarV5))
	if code, saida := rodarMigrarV5(t, "b-misto", "--swap", "--dir", dir); code != 0 {
		t.Fatalf("swap: code %d: %s", code, saida)
	}
	if lerV5Teste(t, filepath.Join(pasta, nomeDagLegadoMigrarV5)) != v5 {
		t.Error("depois do swap, o nome do legado deve conter o v5")
	}
	if lerV5Teste(t, filepath.Join(pasta, ".legoloop-bak", nomeDagLegadoMigrarV5)) != legado {
		t.Error("o backup deve conter o legado")
	}
	if code, saida := rodarMigrarV5(t, "b-misto", "--reverter", "--dir", dir); code != 0 {
		t.Fatalf("reverter: code %d: %s", code, saida)
	}
	if lerV5Teste(t, filepath.Join(pasta, nomeDagLegadoMigrarV5)) != legado || lerV5Teste(t, filepath.Join(pasta, nomeDagV5MigrarV5)) != v5 {
		t.Error("reverter não devolveu os dois arquivos originais")
	}
}

func TestMigrarV5SwapSemV5Recusa(t *testing.T) {
	_, dir := raizDeOndas(t)
	if code, _ := rodarMigrarV5(t, "b-misto", "--swap", "--dir", dir); code != 1 {
		t.Errorf("code %d, esperado 1", code)
	}
}

func TestMigrarV5ReverterSemSwapRecusa(t *testing.T) {
	_, dir := raizDeOndas(t)
	if code, _ := rodarMigrarV5(t, "b-misto", "--reverter", "--dir", dir); code != 1 {
		t.Errorf("code %d, esperado 1", code)
	}
}

func TestMigrarV5ModosExcludentesSaoUsoErrado(t *testing.T) {
	_, dir := raizDeOndas(t)
	casos := [][]string{
		{"b-misto", "--swap", "--gravar"},
		{"b-misto", "--swap", "--reverter"},
		{"b-misto", "--reverter", "--regravar"},
	}
	for _, args := range casos {
		if code, _ := rodarMigrarV5(t, append(args, "--dir", dir)...); code != 2 {
			t.Errorf("%v: code %d, esperado 2", args, code)
		}
	}
}
