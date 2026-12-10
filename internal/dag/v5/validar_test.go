package v5

import (
	"errors"
	"testing"
)

// exigeCodigo confere que o resultado reprovou e que Erros contém o código.
func exigeCodigo(t *testing.T, nome string, r Resultado, codigo error) {
	t.Helper()
	if r.Aprovado {
		t.Errorf("%s: esperava reprovação", nome)
		return
	}
	for _, e := range r.Erros {
		if errors.Is(e, codigo) {
			return
		}
	}
	t.Errorf("%s: nenhum erro com o código %v em %v", nome, codigo, r.Erros)
}

func TestEntradaInvalida(t *testing.T) {
	casos := []struct {
		nome    string
		entrada []byte
		codigo  error
	}{
		{"nil", nil, ErrV5JSON},
		{"vazia", []byte(""), ErrV5JSON},
		{"null", []byte("null"), ErrV5JSON},
		{"lista", []byte("[]"), ErrV5JSON},
		{"texto", []byte(`"x"`), ErrV5JSON},
		{"truncada", []byte("{"), ErrV5JSON},
		{"objeto vazio", []byte("{}"), ErrV5Estrutura},
	}
	for _, c := range casos {
		exigeCodigo(t, c.nome, Validar(c.entrada, Opcoes{}), c.codigo)
	}
}

func TestRaizComConteudoExtra(t *testing.T) {
	exigeCodigo(t, "extra", Validar([]byte(`{} {}`), Opcoes{}), ErrV5JSON)
}
