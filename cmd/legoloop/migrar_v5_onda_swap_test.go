package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// saidaOndaSwap espelha o JSON do subcomando onda com --swap ou --reverter.
type saidaOndaSwap struct {
	Onda     string   `json:"onda"`
	Total    int      `json:"total"`
	Feitos   []string `json:"feitos"`
	JaFeitos []string `json:"ja_feitos"`
	Falhas   []string `json:"falhas"`
}

// raizDeOndaSwap monta 3 Processos válidos. Pela regra R4, x-dois é o piloto e a onda 1 tem x-tres e x-um.
func raizDeOndaSwap(t *testing.T) string {
	t.Helper()
	raiz := t.TempDir()
	for _, id := range []string{"x-dois", "x-tres", "x-um"} {
		gravarArquivoMigrarV5(t, raiz, "processos/"+id+"/"+nomeDagLegadoMigrarV5, strings.ReplaceAll(dagValidoParaSwap, "b-misto", id))
	}
	dir := filepath.Join(raiz, "processos")
	for _, onda := range []string{"0", "1"} {
		if code, saida := rodarMigrarV5(t, "onda", onda, "--gravar", "--dir", dir); code != 0 {
			t.Fatalf("gravar onda %s: code %d: %s", onda, code, saida)
		}
	}
	return dir
}

func decodificarOndaSwap(t *testing.T, saida string) saidaOndaSwap {
	t.Helper()
	var s saidaOndaSwap
	if err := json.Unmarshal([]byte(saida), &s); err != nil {
		t.Fatalf("saída não é JSON: %v: %s", err, saida)
	}
	return s
}

func TestMigrarV5OndaSwapEReverter(t *testing.T) {
	dir := raizDeOndaSwap(t)
	slugs := []string{"x-tres", "x-um"}
	legado := map[string]string{}
	v5 := map[string]string{}
	for _, s := range slugs {
		legado[s] = lerV5Teste(t, filepath.Join(dir, s, nomeDagLegadoMigrarV5))
		v5[s] = lerV5Teste(t, filepath.Join(dir, s, nomeDagV5MigrarV5))
	}
	code, saida := rodarMigrarV5(t, "onda", "1", "--swap", "--dir", dir)
	if code != 0 {
		t.Fatalf("swap: code %d: %s", code, saida)
	}
	if s := decodificarOndaSwap(t, saida); s.Total != 2 || len(s.Feitos) != 2 || len(s.Falhas) != 0 {
		t.Errorf("resumo do swap: %+v", s)
	}
	for _, s := range slugs {
		if lerV5Teste(t, filepath.Join(dir, s, nomeDagLegadoMigrarV5)) != v5[s] ||
			lerV5Teste(t, filepath.Join(dir, s, ".legoloop-bak", nomeDagLegadoMigrarV5)) != legado[s] {
			t.Errorf("%s não ficou trocado", s)
		}
	}
	code, saida = rodarMigrarV5(t, "onda", "1", "--swap", "--dir", dir)
	if s := decodificarOndaSwap(t, saida); code != 0 || len(s.JaFeitos) != 2 || len(s.Feitos) != 0 {
		t.Errorf("segunda chamada: code %d, %+v", code, s)
	}
	if code, saida = rodarMigrarV5(t, "onda", "1", "--reverter", "--dir", dir); code != 0 {
		t.Fatalf("reverter: code %d: %s", code, saida)
	}
	for _, s := range slugs {
		if lerV5Teste(t, filepath.Join(dir, s, nomeDagLegadoMigrarV5)) != legado[s] || lerV5Teste(t, filepath.Join(dir, s, nomeDagV5MigrarV5)) != v5[s] {
			t.Errorf("%s não voltou aos bytes originais", s)
		}
	}
}

func TestMigrarV5OndaSwapFalhaNaoTrocaNada(t *testing.T) {
	dir := raizDeOndaSwap(t)
	if err := os.Remove(filepath.Join(dir, "x-um", nomeDagV5MigrarV5)); err != nil {
		t.Fatal(err)
	}
	code, saida := rodarMigrarV5(t, "onda", "1", "--swap", "--dir", dir)
	if code != 1 {
		t.Fatalf("code %d, esperado 1: %s", code, saida)
	}
	if s := decodificarOndaSwap(t, saida); len(s.Falhas) == 0 || !strings.Contains(s.Falhas[0], "x-um") {
		t.Errorf("falhas %v devia citar x-um", s.Falhas)
	}
	if _, err := os.Stat(filepath.Join(dir, "x-tres", nomeDagV5MigrarV5)); err != nil {
		t.Error("x-tres foi trocado apesar da falha no lote")
	}
}

func TestMigrarV5OndaSwapModosExclusivos(t *testing.T) {
	dir := raizDeOndaSwap(t)
	for _, args := range [][]string{
		{"onda", "1", "--swap", "--reverter", "--dir", dir},
		{"onda", "1", "--swap", "--gravar", "--dir", dir},
		{"onda", "1", "--reverter", "--regravar", "--dir", dir},
	} {
		if code, _ := rodarMigrarV5(t, args...); code != 2 {
			t.Errorf("%v: code %d, esperado 2", args, code)
		}
	}
}
