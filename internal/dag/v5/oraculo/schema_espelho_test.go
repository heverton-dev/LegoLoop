package oraculo

import (
	"os"
	"testing"
)

const hashSchemaV53 = `cdebd9c716b21cfbbe9f6b7da6a07b9abf509cda4308c4673d2fb88ac243ff5a`

// TestSchemaEspelho prova que schemas/dag.v5.3.schema.json é idêntico ao schema do oráculo.
func TestSchemaEspelho(t *testing.T) {
	espelho, err := os.ReadFile("../../../../schemas/dag.v5.3.schema.json")
	if err != nil {
		t.Fatalf("espelho ausente: %v", err)
	}
	original, err := os.ReadFile("dag-ir-v5.3.schema.json")
	if err != nil {
		t.Fatalf("schema do oraculo ausente: %v", err)
	}
	if Soma(espelho) != hashSchemaV53 || Soma(original) != hashSchemaV53 {
		t.Fatalf("hash divergente: espelho=%s oraculo=%s", Soma(espelho), Soma(original))
	}
	if Esperado()["dag-ir-v5.3.schema.json"] != hashSchemaV53 {
		t.Fatal("Esperado nao fixa o hash do schema")
	}
}
