package v5

import (
	"reflect"
	"testing"
)

// FuzzValidar garante: sem pânico, resultado determinístico e Aprovado coerente com Erros.
func FuzzValidar(f *testing.F) {
	for _, e := range carregarExpectativas(f) {
		f.Add(lerCaso(f, e.Arquivo), false)
	}
	f.Add([]byte(""), false)
	f.Add([]byte("null"), true)
	f.Add([]byte(`{"nodes":[1,null,{"depends_on":"x"}]}`), false)
	f.Add([]byte(`[]`), false)
	f.Fuzz(func(t *testing.T, dados []byte, permitir bool) {
		op := Opcoes{PermitirMarcadores: permitir}
		a := Validar(dados, op)
		b := Validar(dados, op)
		if !reflect.DeepEqual(a.Erros, b.Erros) || a.Aprovado != b.Aprovado {
			t.Fatalf("resultado não determinístico")
		}
		if a.Aprovado != (len(a.Erros) == 0) {
			t.Fatalf("Aprovado=%v com %d erros", a.Aprovado, len(a.Erros))
		}
		for _, e := range a.Erros {
			if e.Codigo == nil {
				t.Fatalf("erro sem código: %v", e)
			}
		}
		_, _ = Decodificar(dados)
	})
}
