package v5

import (
	"encoding/json"
	"testing"
)

// mutar aplica f sobre uma cópia do fixture base_resolvido e devolve os bytes novos.
func mutar(t testing.TB, f func(raiz map[string]any)) []byte {
	t.Helper()
	var raiz map[string]any
	if err := json.Unmarshal(casoPorNome(t, "base_resolvido"), &raiz); err != nil {
		t.Fatalf("base inválida: %v", err)
	}
	f(raiz)
	b, err := json.Marshal(raiz)
	if err != nil {
		t.Fatalf("serializando mutação: %v", err)
	}
	return b
}

// sub devolve o objeto filho k de m.
func sub(m map[string]any, k string) map[string]any {
	return m[k].(map[string]any)
}

// no devolve o nó i como objeto.
func no(raiz map[string]any, i int) map[string]any {
	return raiz["nodes"].([]any)[i].(map[string]any)
}

// exigeAprovado confere que o resultado aprovou.
func exigeAprovado(t *testing.T, nome string, r Resultado) {
	t.Helper()
	if !r.Aprovado {
		t.Errorf("%s: esperava aprovação, erros: %v", nome, r.Erros)
	}
}
