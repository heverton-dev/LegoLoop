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

// versaoDagV5 é a versão do DAG que o gerador grava. A 5.4 acrescenta o achado A7 (linter determinístico no nó agêntico).
const versaoDagV5 = "5.4.0"

// VersaoDagGeradaV5 expõe a versão para o conversor da ROUTE, que precisa gravar o mesmo DAG que o gerador.
const VersaoDagGeradaV5 = versaoDagV5

// versaoAntigaV5 é a versão do DAG que o conversor da ROUTE e a migração do acervo seguem gravando até o ciclo 12.
const versaoAntigaV5 = "5.3.0"

// versaoDocV5 devolve a versão do DAG da entrada; vazio vale 5.3.0.
func versaoDocV5(e EntradaV5) string {
	if e.VersaoDag == "" {
		return versaoAntigaV5
	}
	return e.VersaoDag
}

// declararLintersV5: na versão 5.4.0, todo nó agêntico declara ao menos 1 linter determinístico do cadastro
// de internal/dag/v5. Os demais nós não gastam token e ficam sem o campo.
// A lista e os nós de entrada seguem a mesma ordem. O linter vem de LintersDoNoV5.
func declararLintersV5(lista []any, versao string, nos []NoEntradaV5) {
	if versao != versaoDagV5 {
		return
	}
	for i, item := range lista {
		n := item.(map[string]any)
		if n["execution_type"] == ExecAgentico {
			n["deterministic_linters"] = LintersDoNoV5(nos[i].Gate)
		}
	}
}

// linterPadraoV5 é o linter de todo nó agêntico que não entrega um PDF.
const linterPadraoV5 = "taxlinter"

// LintersDoNoV5 escolhe o linter pelo artefato que o nó entrega: o gate que cita um arquivo .pdf indica o dossiê,
// e o linter dele é verificar_dossie (existe em v5.Linters()). Os demais nós ficam com o linter padrão.
// O ref da peça não serve: o nó que escreve a prosa usa a mesma skill e ainda não tem PDF.
func LintersDoNoV5(gate string) []string {
	if strings.Contains(gate, ".pdf") {
		return []string{"verificar_dossie"}
	}
	return []string{linterPadraoV5}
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
