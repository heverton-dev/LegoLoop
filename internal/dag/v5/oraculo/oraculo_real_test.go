package oraculo

import "testing"

// TestOraculoReal confere os 4 arquivos reais copiados da v5.3 contra os hashes fixados em Esperado.
func TestOraculoReal(t *testing.T) {
	if len(Esperado()) != 4 {
		t.Fatalf("Esperado deve ter 4 arquivos, tem %d", len(Esperado()))
	}
	if err := VerificarOraculo(".", Esperado()); err != nil {
		t.Fatalf("oraculo real divergente: %v", err)
	}
}
