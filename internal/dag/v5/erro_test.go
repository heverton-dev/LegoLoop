package v5

import (
	"errors"
	"testing"
)

func todosOsCodigos() []error {
	return []error{
		ErrV5A1, ErrV5A2, ErrV5A3, ErrV5A4, ErrV5A5, ErrV5A6,
		ErrV5Estrutura, ErrV5Contexto, ErrV5Onda, ErrV5Ciclo,
		ErrV5Referencia, ErrV5Duplicado, ErrV5Marcador, ErrV5Chamada, ErrV5JSON,
	}
}

func TestSentinelas(t *testing.T) {
	todos := todosOsCodigos()
	if len(todos) != 15 {
		t.Fatalf("esperava 15 sentinelas, achei %d", len(todos))
	}
	for i, a := range todos {
		for j, b := range todos {
			if i != j && errors.Is(a, b) {
				t.Errorf("sentinelas %d e %d são iguais", i, j)
			}
		}
		envolvido := Erro{Codigo: a, Caminho: "x", Mensagem: "m"}
		if !errors.Is(envolvido, a) {
			t.Errorf("errors.Is falhou para o sentinela %d", i)
		}
		if envolvido.Error() == "" {
			t.Errorf("Error vazio para o sentinela %d", i)
		}
	}
}
