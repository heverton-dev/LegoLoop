package processo

import (
	"errors"
	"fmt"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/dag/v5"
)

var (
	// ErrV5Pequeno: o processo tem menos de 3 etapas e o DAG v5 exige ao menos 3 nós.
	ErrV5Pequeno = errors.New("processo: pequeno demais para o DAG v5 (mínimo 3 etapas)")
	// ErrV5Invalido: o documento gerado reprovou em v5.Validar.
	ErrV5Invalido = errors.New("processo: o DAG v5 gerado reprovou na validação")
)

const (
	maximoEtapasV5 = 999
	padraoV5       = "IR-First Dynamic Multi-Cluster Orchestration (Hermetic Sterile Context + Transitive IR Flow + Process-Adaptive Topology)"
)

// GerarDAGV5 projeta o processo num DAG IR-First v5.3 (JSON com 2 espaços e \n final). Não usa relógio nem E/S.
// Calcula a entrada com EntradaDe e monta com MontarDAGV5, o mesmo montador que routedag.ConverterV5 usa.
func GerarDAGV5(p Processo) ([]byte, error) {
	e, err := EntradaDe(p)
	if err != nil {
		return nil, err
	}
	return MontarDAGV5(e)
}

func validarSaidaV5(b []byte) error {
	r := v5.Validar(b, v5.Opcoes{})
	if r.Aprovado {
		return nil
	}
	var msgs []string
	for i, e := range r.Erros {
		if i == 3 {
			break
		}
		msgs = append(msgs, fmt.Sprintf("%s: %s", e.Caminho, e.Mensagem))
	}
	return fmt.Errorf("%w: %d erros (%s)", ErrV5Invalido, len(r.Erros), strings.Join(msgs, "; "))
}

// ultimoNoV5 devolve o id do último nó da lista (o nó final na ordem topológica).
func ultimoNoV5(lista []any) string {
	return lista[len(lista)-1].(map[string]any)["id"].(string)
}

// orcamentoNoV5: só o nó agêntico gasta token (D16).
func orcamentoNoV5(tipo string) map[string]any {
	if tipo == ExecAgentico {
		return map[string]any{"llm_tokens_budget": 3000, "max_input_tokens": 10000}
	}
	return map[string]any{"llm_tokens_budget": 0, "max_input_tokens": 0}
}

// scriptRefV5 aponta para a peça (skills/<peca>) ou para o processo composto; sem peça vale a lacuna declarada.
func scriptRefV5(e Etapa) string {
	switch {
	case e.Compoe != "":
		return e.Compoe
	case strings.TrimSpace(e.Peca) == "":
		return "lacuna_declarada"
	}
	return "skills/" + limpo(e.Peca)
}
