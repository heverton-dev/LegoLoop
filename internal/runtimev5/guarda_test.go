package runtimev5_test

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/runtimev5"
)

func abertosOuFalha(t *testing.T, dir string) []string {
	t.Helper()
	ids, err := runtimev5.NosAbertos(dir)
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

// TestNosAbertosListaEOrdena prova que a lista junta várias execuções, em ordem, e esvazia ao concluir.
func TestNosAbertosListaEOrdena(t *testing.T) {
	p := novoPorteiro(t, cadeiaABC(), linterCodigo(0))
	outra := *p
	outra.RunID = "r0"
	for _, q := range []*runtimev5.Porteiro{p, &outra} {
		if err := q.Iniciar(); err != nil {
			t.Fatal(err)
		}
		if err := q.Abrir("a"); err != nil {
			t.Fatal(err)
		}
	}
	if got, quer := abertosOuFalha(t, p.Dir), []string{"r0:a", "r1:a"}; !reflect.DeepEqual(got, quer) {
		t.Fatalf("abertos = %v, esperado %v", got, quer)
	}
	if err := p.Concluir(context.Background(), "a"); err != nil {
		t.Fatal(err)
	}
	if got, quer := abertosOuFalha(t, p.Dir), []string{"r0:a"}; !reflect.DeepEqual(got, quer) {
		t.Fatalf("depois de concluir r1: %v, esperado %v", got, quer)
	}
}

// TestNosAbertosIgnoraPastaAusenteEArquivoIlegivel prova que lixo no disco não gera erro nem nó falso.
func TestNosAbertosIgnoraPastaAusenteEArquivoIlegivel(t *testing.T) {
	dir := t.TempDir()
	if ids := abertosOuFalha(t, dir); len(ids) != 0 {
		t.Fatalf("sem pasta .legoloop devia vir vazio: %v", ids)
	}
	pasta := filepath.Join(dir, ".legoloop")
	if err := os.MkdirAll(pasta, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pasta, "execucao-x.json"), []byte("{ lixo"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pasta, "outro.json"), []byte(`{"run_id":"z","nos":{"a":{"estado":"aberto"}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if ids := abertosOuFalha(t, dir); len(ids) != 0 {
		t.Fatalf("arquivo ilegível e arquivo fora do padrão não contam: %v", ids)
	}
}
