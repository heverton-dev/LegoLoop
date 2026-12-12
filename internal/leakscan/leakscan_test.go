package leakscan

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEscanearAchaSegredosSemVazarOValor(t *testing.T) {
	dir := t.TempDir()
	chave := "AQ." + strings.Repeat("aB3_", 10)
	conteudo := "{\"t\":\"-----BEGIN OPENSSH PRIVATE" + " KEY-----\"}\n{\"k\":\"" + chave + "\"}\n{\"k\":\"" + chave + "\"}\nCONTABO_SECRET_USER=abcdefghijklmnop1234\n"
	if err := os.WriteFile(filepath.Join(dir, "s.jsonl"), []byte(conteudo), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "limpo.jsonl"), []byte("{\"a\":\"oi\"}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ignorado.bin"), []byte(chave), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := Escanear([]string{dir})
	if err != nil || len(res) != 1 || filepath.Base(res[0].Caminho) != "s.jsonl" {
		t.Fatalf("err=%v res=%+v", err, res)
	}
	mapa := map[string]Achado{}
	for _, a := range res[0].Achados {
		mapa[a.Tipo] = a
	}
	if mapa["chave-privada"].Ocorrencias != 1 || mapa["variavel-secreta"].Ocorrencias != 1 {
		t.Fatalf("achados: %+v", mapa)
	}
	if g := mapa["chave-google"]; g.Ocorrencias != 2 || g.Distintos != 1 {
		t.Fatalf("repetição deve virar 2 ocorrências e 1 distinto: %+v", g)
	}
	for _, a := range res[0].Achados {
		for _, h := range a.Hashes {
			if strings.Contains(chave, h) || len(h) != 8 {
				t.Fatalf("o hash não pode ser o valor: %q", h)
			}
		}
	}
}
