package oraculo

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func somaTeste(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// preparar grava arquivos de teste em um diretório temporário e devolve o mapa de hashes esperado.
func preparar(t *testing.T, conteudos map[string]string) (string, map[string]string) {
	t.Helper()
	dir := t.TempDir()
	esperado := map[string]string{}
	for nome, c := range conteudos {
		if err := os.WriteFile(filepath.Join(dir, nome), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
		esperado[nome] = somaTeste([]byte(c))
	}
	return dir, esperado
}

func quatro() map[string]string {
	return map[string]string{"a.py": "print(1)\n", "b.json": "{}\n", "c.md": "# c\n", "d.json": "[]\n"}
}

func TestVerificarOraculoCaminhoFeliz(t *testing.T) {
	dir, esperado := preparar(t, quatro())
	if err := VerificarOraculo(dir, esperado); err != nil {
		t.Fatalf("esperava nil, veio %v", err)
	}
}

func TestVerificarOraculoByteAlterado(t *testing.T) {
	dir, esperado := preparar(t, quatro())
	if err := os.WriteFile(filepath.Join(dir, "b.json"), []byte("{ }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := VerificarOraculo(dir, esperado)
	if !errors.Is(err, ErrHashDivergente) {
		t.Fatalf("esperava ErrHashDivergente, veio %v", err)
	}
	if !strings.Contains(err.Error(), "b.json") {
		t.Fatalf("a mensagem deve citar b.json: %v", err)
	}
}

func TestVerificarOraculoArquivoAusente(t *testing.T) {
	dir, esperado := preparar(t, quatro())
	if err := os.Remove(filepath.Join(dir, "a.py")); err != nil {
		t.Fatal(err)
	}
	err := VerificarOraculo(dir, esperado)
	if !errors.Is(err, ErrArquivoAusente) {
		t.Fatalf("esperava ErrArquivoAusente, veio %v", err)
	}
	if _, e := os.Stat(filepath.Join(dir, "a.py")); !os.IsNotExist(e) {
		t.Fatal("o arquivo ausente não pode ser criado")
	}
}

func TestVerificarOraculoNormalizaCRLF(t *testing.T) {
	dir, esperado := preparar(t, map[string]string{"x.md": "linha1\nlinha2\n"})
	if err := os.WriteFile(filepath.Join(dir, "x.md"), []byte("linha1\r\nlinha2\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := VerificarOraculo(dir, esperado); err != nil {
		t.Fatalf("CRLF deve equivaler a LF: %v", err)
	}
}

func TestVerificarOraculoRejeitaCaminhoFora(t *testing.T) {
	dir := t.TempDir()
	for _, nome := range []string{"../x", "/abs", "sub/x"} {
		err := VerificarOraculo(dir, map[string]string{nome: "00"})
		if err == nil || errors.Is(err, ErrHashDivergente) {
			t.Fatalf("%q deve ser recusado como nome inválido, veio %v", nome, err)
		}
	}
}
