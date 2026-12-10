package processo

import (
	"encoding/json"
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
func GerarDAGV5(p Processo) ([]byte, error) {
	if len(p.Etapas) < minimoEtapasV5 {
		return nil, fmt.Errorf("%w: %w: %d etapas", ErrInvalido, ErrV5Pequeno, len(p.Etapas))
	}
	ord, err := p.Ordem()
	if err != nil {
		return nil, err
	}
	if len(ord) > maximoEtapasV5 {
		return nil, invalido("o DAG v5 comporta até %d etapas, o processo tem %d", maximoEtapasV5, len(ord))
	}
	b, err := json.MarshalIndent(documentoV5(p, ord), "", "  ")
	if err != nil {
		return nil, err
	}
	b = append(b, '\n')
	if err := validarSaidaV5(b); err != nil {
		return nil, err
	}
	return b, nil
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

func documentoV5(p Processo, ord []Etapa) map[string]any {
	nos := nosV5(ord)
	contratos, saida := registroV5(ord, nos, p.Versao)
	ondas, nOndas := ondasV5(ord)
	lista, tipos := listaNosV5(ord, nos, saida, ondas)
	return map[string]any{
		"dag_id": p.Nome + "-ir-v5", "version": "5.3.0", "architecture_pattern": padraoV5, "status": "generated_from_process",
		"process_conformation_analysis": analiseV5(p, len(ord), nOndas, tipos[ExecHumano]),
		"metadata":                      metadadosV5(p),
		"runtime_execution_policy":      politicaExecV5([]string{ultimoNoV5(lista)}),
		"observability":                 observabilidadeV5(),
		"dynamic_routing_engine":        roteamentoV5(),
		"ir_contract_registry": map[string]any{
			"registry_version": "5.3.0", "enforcement_mode": "strict_executable_boundary", "hash_algorithm": "sha256",
			"contracts": contratos,
		},
		"clusters": clustersV5(tipos),
		"nodes":    lista,
	}
}

// ultimoNoV5 devolve o id do último nó da lista (o nó final na ordem topológica).
func ultimoNoV5(lista []any) string {
	return lista[len(lista)-1].(map[string]any)["id"].(string)
}

// listaNosV5 monta os nós na ordem topológica e devolve o conjunto de execution_type usados.
func listaNosV5(ord []Etapa, nos, saida map[string]string, ondas map[string]int) ([]any, map[string]bool) {
	lista := make([]any, 0, len(ord))
	tipos := map[string]bool{}
	for _, e := range ord {
		tipo := ClassificarEtapa(e)
		tipos[tipo] = true
		lista = append(lista, noV5(e, tipo, nos, saida, ondas[e.ID]))
	}
	return lista, tipos
}

func noV5(e Etapa, tipo string, nos, saida map[string]string, onda int) map[string]any {
	deps := make([]string, 0, len(e.Depende))
	for _, d := range e.Depende {
		deps = append(deps, nos[d])
	}
	n := map[string]any{
		"id": nos[e.ID], "legacy_id": e.ID, "name": limpo(e.Titulo), "wave": onda, "cluster_id": clusterDeV5(tipo),
		"execution_type": tipo, "depends_on": deps, "input_contracts": entradasV5(e, saida),
		"output_contracts": []string{saida[e.ID]}, "context_budget": orcamentoNoV5(tipo),
		"quality_gate":    map[string]any{"type": "gate_expression", "min_score": 1.0, "expression": e.Gate},
		"runtime_binding": map[string]any{"status": "requires_runtime_adapter", "script_ref": scriptRefV5(e)},
	}
	if tipo == ExecHumano {
		n["hash_pinned"] = true
	}
	return n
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
