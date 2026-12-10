package runtimev5_test

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/runtimev5"
)

// TestChave prova que a chave segue a fórmula sha256(run_id:node_id:contract_version:input_ir_digest) e muda com cada campo.
func TestChave(t *testing.T) {
	soma := sha256.Sum256([]byte("run1:n1:1.0.0:abc"))
	base := runtimev5.Chave("run1", "n1", "1.0.0", "abc")
	if base != hex.EncodeToString(soma[:]) {
		t.Fatalf("a chave não segue a fórmula: %s", base)
	}
	if runtimev5.Chave("run1", "n1", "1.0.0", "abc") != base {
		t.Error("a mesma entrada deu chave diferente")
	}
	variacoes := [][4]string{
		{"run2", "n1", "1.0.0", "abc"}, {"run1", "n2", "1.0.0", "abc"},
		{"run1", "n1", "2.0.0", "abc"}, {"run1", "n1", "1.0.0", "abd"},
	}
	for _, v := range variacoes {
		if runtimev5.Chave(v[0], v[1], v[2], v[3]) == base {
			t.Errorf("mudar %v não mudou a chave", v)
		}
	}
}
