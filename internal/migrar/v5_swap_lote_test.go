package migrar

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// loteDeCopias devolve um diretório com uma cópia do piloto por slug, todas no estado legado (D8 do ciclo 7).
func loteDeCopias(t *testing.T, slugs ...string) string {
	t.Helper()
	dir, base := copiaDoPiloto(t)
	for _, s := range slugs {
		copiarArquivosDaPasta(t, filepath.Join(dir, base), filepath.Join(dir, s))
	}
	if err := os.RemoveAll(filepath.Join(dir, base)); err != nil {
		t.Fatal(err)
	}
	return dir
}

func copiarArquivosDaPasta(t *testing.T, origem, destino string) {
	t.Helper()
	if err := os.MkdirAll(destino, 0o755); err != nil {
		t.Fatal(err)
	}
	entradas, err := os.ReadDir(origem)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entradas {
		if e.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(origem, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(destino, e.Name()), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// fotoDoDir devolve o SHA-256 de todo arquivo sob dir, com o caminho relativo como chave.
func fotoDoDir(t *testing.T, dir string) map[string]string {
	t.Helper()
	foto := map[string]string{}
	err := filepath.WalkDir(dir, func(c string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, c)
		foto[filepath.ToSlash(rel)] = somaDe(t, c)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return foto
}

func TestSwapLoteTrocaTudo(t *testing.T) {
	slugs := []string{"lote-a", "lote-b", "lote-c"}
	dir := loteDeCopias(t, slugs...)
	res, err := SwapLoteV5(dir, slugs)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(res.Feitos, slugs) || len(res.JaFeitos) != 0 {
		t.Fatalf("feitos %v, já feitos %v", res.Feitos, res.JaFeitos)
	}
	for _, s := range slugs {
		c := caminhosDoSwap(dir, s)
		if existe(c.v5) || !existe(c.backup) {
			t.Errorf("%s não ficou trocado", s)
		}
	}
}

func TestSwapLoteRepetidoNaoFalha(t *testing.T) {
	slugs := []string{"lote-a", "lote-b"}
	dir := loteDeCopias(t, slugs...)
	if _, err := SwapLoteV5(dir, slugs); err != nil {
		t.Fatal(err)
	}
	antes := fotoDoDir(t, dir)
	res, err := SwapLoteV5(dir, slugs)
	if err != nil {
		t.Fatalf("a segunda chamada não devia falhar: %v", err)
	}
	if len(res.Feitos) != 0 || !reflect.DeepEqual(res.JaFeitos, slugs) {
		t.Errorf("feitos %v, já feitos %v", res.Feitos, res.JaFeitos)
	}
	if !reflect.DeepEqual(antes, fotoDoDir(t, dir)) {
		t.Error("a segunda chamada mudou arquivos")
	}
}

func TestSwapLoteFalhaNoMeioReverteTudo(t *testing.T) {
	slugs := []string{"lote-a", "lote-b", "lote-c"}
	dir := loteDeCopias(t, slugs...)
	if err := os.Remove(caminhosDoSwap(dir, "lote-b").v5); err != nil {
		t.Fatal(err)
	}
	antes := fotoDoDir(t, dir)
	res, err := SwapLoteV5(dir, slugs)
	if err == nil || !strings.Contains(err.Error(), "lote-b") {
		t.Fatalf("esperava erro com o slug lote-b, veio %v", err)
	}
	if !errors.Is(err, ErrSwapV5) {
		t.Errorf("o erro devia embrulhar ErrSwapV5: %v", err)
	}
	if !reflect.DeepEqual(res.Revertidos, []string{"lote-a"}) {
		t.Errorf("revertidos %v, esperado [lote-a]", res.Revertidos)
	}
	if !reflect.DeepEqual(antes, fotoDoDir(t, dir)) {
		t.Error("o lote com falha não devolveu o diretório como estava")
	}
}

func TestReverterLoteDevolveOsBytes(t *testing.T) {
	slugs := []string{"lote-a", "lote-b", "lote-c"}
	dir := loteDeCopias(t, slugs...)
	antes := fotoDoDir(t, dir)
	if _, err := SwapLoteV5(dir, slugs); err != nil {
		t.Fatal(err)
	}
	res, err := ReverterLoteV5(dir, slugs)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Feitos) != 3 {
		t.Errorf("feitos %v", res.Feitos)
	}
	if !reflect.DeepEqual(antes, fotoDoDir(t, dir)) {
		t.Error("a reversão não devolveu os bytes")
	}
}

func TestReverterLoteDeQuemJaEstaNoLegado(t *testing.T) {
	slugs := []string{"lote-a", "lote-b"}
	dir := loteDeCopias(t, slugs...)
	res, err := ReverterLoteV5(dir, slugs)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Feitos) != 0 || !reflect.DeepEqual(res.JaFeitos, slugs) {
		t.Errorf("feitos %v, já feitos %v", res.Feitos, res.JaFeitos)
	}
}
