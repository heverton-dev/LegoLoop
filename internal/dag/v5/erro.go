// Pacote v5 valida o documento DAG IR-First v5.3 sem biblioteca de schema.
package v5

import (
	"errors"
	"fmt"
)

// Códigos estáveis de erro. Cada um nomeia a regra violada.
var (
	ErrV5A1         = errors.New("v5 A1: governança de aprovação humana")
	ErrV5A2         = errors.New("v5 A2: QA independente e remediação")
	ErrV5A3         = errors.New("v5 A3: tier contra contagem de nós")
	ErrV5A4         = errors.New("v5 A4: orçamento de tokens")
	ErrV5A5         = errors.New("v5 A5: contrato de entrada sem ancestral emissor")
	ErrV5A6         = errors.New("v5 A6: rota ou etapa inexistente")
	ErrV5A7         = errors.New("v5 A7: linter determinístico do nó agêntico")
	ErrV5Estrutura  = errors.New("v5: estrutura do documento")
	ErrV5Contexto   = errors.New("v5: contexto hermético")
	ErrV5Onda       = errors.New("v5: matemática de ondas")
	ErrV5Ciclo      = errors.New("v5: ciclo no grafo")
	ErrV5Referencia = errors.New("v5: referência inexistente")
	ErrV5Duplicado  = errors.New("v5: identificador duplicado")
	ErrV5Marcador   = errors.New("v5: marcador de modelo não resolvido")
	ErrV5Chamada    = errors.New("v5: chamada externa incompleta")
	ErrV5JSON       = errors.New("v5: JSON inválido")
)

// Erro liga um código estável a um caminho no documento e a uma mensagem.
type Erro struct {
	Codigo   error
	Caminho  string
	Mensagem string
}

// Error devolve o texto com código, caminho e mensagem.
func (e Erro) Error() string {
	return fmt.Sprintf("%v [%s]: %s", e.Codigo, e.Caminho, e.Mensagem)
}

// Unwrap expõe o código para errors.Is.
func (e Erro) Unwrap() error { return e.Codigo }
