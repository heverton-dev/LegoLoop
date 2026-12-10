package v5

import (
	"errors"
	"testing"
)

func TestDecodificarTemplate(t *testing.T) {
	d, err := Decodificar(casoPorNome(t, "base_resolvido"))
	if err != nil {
		t.Fatalf("Decodificar: %v", err)
	}
	if d.Version != "5.3.0" || len(d.Nodes) != 3 || len(d.Clusters) != 2 || len(d.Registro.Contracts) != 3 {
		t.Fatalf("documento inesperado: versao=%q nos=%d clusters=%d contratos=%d",
			d.Version, len(d.Nodes), len(d.Clusters), len(d.Registro.Contracts))
	}
	n := d.Nodes[1]
	if n.ID != "n02_core_transform_a" || n.Wave != 1 || n.ContextBudget.MaxInputTokens != 8000 {
		t.Fatalf("nó 2 inesperado: %+v", n)
	}
	if d.Politica.Trigger == nil || d.Politica.Trigger.Type != "manual" {
		t.Fatalf("trigger inesperado: %+v", d.Politica.Trigger)
	}
}

func TestDecodificarReprovado(t *testing.T) {
	d, err := Decodificar([]byte(`{}`))
	if d != nil || !errors.Is(err, ErrV5Estrutura) {
		t.Fatalf("esperava ErrV5Estrutura sem documento, veio %v e %v", d, err)
	}
}
