package v5

import (
	"encoding/json"
	"errors"
	"fmt"
)

// Decodificar valida o documento e devolve a versão tipada. Reprovado devolve o primeiro erro
// (com os demais agregados por errors.Join), sempre compatível com errors.Is.
func Decodificar(dados []byte) (*Document, error) {
	r := Validar(dados, Opcoes{})
	if !r.Aprovado {
		return nil, agregar(r.Erros)
	}
	var d Document
	if err := json.Unmarshal(dados, &d); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrV5Estrutura, err)
	}
	return &d, nil
}

// agregar junta todos os erros num único erro.
func agregar(erros []Erro) error {
	lista := make([]error, len(erros))
	for i, e := range erros {
		lista[i] = e
	}
	return errors.Join(lista...)
}
