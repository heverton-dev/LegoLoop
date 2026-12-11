package oraculo54

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag/v5/oraculo"
)

// TestOraculoReal confere os 4 arquivos reais da v5.4 contra os hashes fixados em Esperado.
func TestOraculoReal(t *testing.T) {
	if len(HashesV54()) != 4 {
		t.Fatalf("Esperado deve ter 4 arquivos, tem %d", len(HashesV54()))
	}
	if err := Verificar("."); err != nil {
		t.Fatalf("oraculo v5.4 divergente: %v", err)
	}
}

// TestOraculoByteAlterado prova que mudar 1 byte de uma cópia reprova a verificação.
func TestOraculoByteAlterado(t *testing.T) {
	dir := t.TempDir()
	for nome := range HashesV54() {
		b, err := os.ReadFile(nome)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, nome), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := Verificar(dir); err != nil {
		t.Fatalf("cópia fiel deve passar: %v", err)
	}
	alvo := filepath.Join(dir, "mandatory-rules.md")
	if err := os.WriteFile(alvo, []byte("alterado\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Verificar(dir); !errors.Is(err, oraculo.ErrHashDivergente) {
		t.Fatalf("esperava ErrHashDivergente, veio %v", err)
	}
}

// TestOraculo53Intacto prova que o oráculo v5.3 não mudou: o schema e o Python seguem com os hashes antigos.
func TestOraculo53Intacto(t *testing.T) {
	velho := oraculo.Esperado()
	if velho["dag-ir-v5.3.schema.json"] != "cdebd9c716b21cfbbe9f6b7da6a07b9abf509cda4308c4673d2fb88ac243ff5a" {
		t.Fatal("hash do schema v5.3 mudou")
	}
	if velho["validate_dag_ir_v5.3.py"] != "75bc64b9c641797b50fc56a0e787fedb75dab9cc67f4fee04509c7f65d63532f" {
		t.Fatal("hash do validador v5.3 mudou")
	}
	if err := oraculo.VerificarOraculo("../oraculo", velho); err != nil {
		t.Fatalf("oráculo v5.3 divergente: %v", err)
	}
}
