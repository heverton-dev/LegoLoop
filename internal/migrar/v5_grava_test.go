package migrar

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag/v5"
)

func raizComUm(t *testing.T, slug string, tipos ...string) (string, string) {
	t.Helper()
	raiz := t.TempDir()
	conteudo := dagTeste(slug, tipos...)
	gravarDagTeste(t, raiz, slug, conteudo)
	return raiz, conteudo
}

func lerArquivo(t *testing.T, caminho string) string {
	t.Helper()
	b, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestGravaV5CriaArquivosAoLado(t *testing.T) {
	raiz, legado := raizComUm(t, "x-misto", "script", "skill", "stop_gate")
	dir := filepath.Join(raiz, "processos")
	if _, err := GravarV5(dir, "x-misto"); err != nil {
		t.Fatal(err)
	}
	pasta := filepath.Join(dir, "x-misto")
	if lerArquivo(t, filepath.Join(pasta, nomeDagProcesso)) != legado {
		t.Error("o DAG legado mudou")
	}
	doc := lerArquivo(t, filepath.Join(pasta, nomeDagV5))
	if _, err := v5.Decodificar([]byte(doc)); err != nil {
		t.Errorf("o v5 gravado não decodifica: %v", err)
	}
	var ids []ParID
	if err := json.Unmarshal([]byte(lerArquivo(t, filepath.Join(pasta, nomeIDsV5))), &ids); err != nil || len(ids) != 3 {
		t.Errorf("ids.v5.json: %v, %d pares", err, len(ids))
	}
}

func TestGravaV5Idempotente(t *testing.T) {
	raiz, _ := raizComUm(t, "x-misto", "script", "skill", "stop_gate")
	dir := filepath.Join(raiz, "processos")
	for i := 0; i < 2; i++ {
		if _, err := GravarV5(dir, "x-misto"); err != nil {
			t.Fatalf("gravação %d: %v", i+1, err)
		}
	}
}

func TestGravaV5NaoSobrescreve(t *testing.T) {
	raiz, _ := raizComUm(t, "x-misto", "script", "skill", "stop_gate")
	dir := filepath.Join(raiz, "processos")
	alvo := filepath.Join(dir, "x-misto", nomeDagV5)
	if err := os.WriteFile(alvo, []byte("conteúdo alheio"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := GravarV5(dir, "x-misto")
	if !errors.Is(err, ErrConflitoV5) {
		t.Fatalf("esperava ErrConflitoV5, veio %v", err)
	}
	if lerArquivo(t, alvo) != "conteúdo alheio" {
		t.Error("o arquivo existente foi sobrescrito")
	}
	if _, err := os.Stat(filepath.Join(dir, "x-misto", nomeIDsV5)); err == nil {
		t.Error("ids.v5.json não deveria nascer quando há conflito")
	}
}

func TestGravaV5NaoAceitoNaoGrava(t *testing.T) {
	raiz, _ := raizComUm(t, "pequeno", "script", "skill")
	dir := filepath.Join(raiz, "processos")
	_, err := GravarV5(dir, "pequeno")
	if !errors.Is(err, ErrNaoAceitoV5) {
		t.Fatalf("esperava ErrNaoAceitoV5, veio %v", err)
	}
	achados, _ := filepath.Glob(filepath.Join(dir, "pequeno", "*.v5.json"))
	if len(achados) != 0 {
		t.Errorf("não deveria gravar nada: %v", achados)
	}
}
