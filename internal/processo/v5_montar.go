package processo

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/dag"
)

// NoEntradaV5 é um nó da entrada do montador do DAG v5.3. ID, Onda e ContratoOut são os valores declarados:
// o montador os recalcula do grafo e recusa a entrada se algum diverge.
type NoEntradaV5 struct {
	ID          string   // nNN_slug
	LegacyID    string   // id da etapa no processo
	Nome        string   // título da etapa (o montador aplica limpo)
	Execucao    string   // execution_type do nó
	Gate        string   // expressão da DSL de internal/gate
	ScriptRef   string   // skills/<peça>, nome@versão ou lacuna_declarada
	Esquema     string   // caminho do schema do artefato; vazio vale contrato provisório
	Depende     []string // LegacyID das dependências; cada uma aparece antes na lista
	Onda        int
	ContratoOut string // N<NN><Pascal>IR@<versão>
}

// EntradaV5 reúne tudo o que o DAG v5.3 precisa. É a única fonte do montador: o gerador a partir do Processo
// e o conversor a partir da ROUTE v3 montam a mesma entrada, e por isso o DAG sai igual.
type EntradaV5 struct {
	Nome     string // nome do processo
	Versao   string // versão do processo
	Objetivo string
	Dominio  string // natureza do processo
	Nivel    string
	CriadoEm time.Time
	Nos      []NoEntradaV5 // na ordem topológica
	// VersaoDag é a versão do DAG gravada. Vazio vale 5.3.0 (conversor da ROUTE e migração do acervo).
	// A geração a partir do Processo grava 5.4.0, que exige linter nos nós agênticos.
	VersaoDag string
}

// EntradaDe calcula a entrada do montador a partir do Processo. Não usa relógio nem E/S.
func EntradaDe(p Processo) (EntradaV5, error) {
	if len(p.Etapas) < minimoEtapasV5 {
		return EntradaV5{}, fmt.Errorf("%w: %w: %d etapas", ErrInvalido, ErrV5Pequeno, len(p.Etapas))
	}
	ord, err := p.Ordem()
	if err != nil {
		return EntradaV5{}, err
	}
	if len(ord) > maximoEtapasV5 {
		return EntradaV5{}, invalido("o DAG v5 comporta até %d etapas, o processo tem %d", maximoEtapasV5, len(ord))
	}
	ids := nosV5(ord)
	saida := saidasV5(ord, ids, p.Versao)
	ondas, _ := ondasV5(ord)
	nos := make([]NoEntradaV5, 0, len(ord))
	for _, e := range ord {
		nos = append(nos, NoEntradaV5{
			ID: ids[e.ID], LegacyID: e.ID, Nome: e.Titulo, Execucao: ClassificarEtapa(e), Gate: e.Gate,
			ScriptRef: scriptRefV5(e), Esquema: e.Produz.Esquema, Depende: e.Depende, Onda: ondas[e.ID], ContratoOut: saida[e.ID],
		})
	}
	return EntradaV5{
		Nome: p.Nome, Versao: p.Versao, Objetivo: p.Objetivo, Dominio: p.Natureza, Nivel: string(p.Nivel),
		CriadoEm: p.CriadoEm, Nos: nos, VersaoDag: versaoDagV5,
	}, nil
}

// MontarDAGV5 monta o DAG IR-First v5.3 (JSON com 2 espaços e \n final), valida em v5.Validar e devolve os bytes.
// Não usa relógio nem E/S. Entrada fora de ordem, com id repetido, com valor declarado errado ou pequena demais falha sem bytes.
func MontarDAGV5(e EntradaV5) ([]byte, error) {
	if len(e.Nos) < minimoEtapasV5 {
		return nil, fmt.Errorf("%w: %w: %d etapas", ErrInvalido, ErrV5Pequeno, len(e.Nos))
	}
	if len(e.Nos) > maximoEtapasV5 {
		return nil, invalido("o DAG v5 comporta até %d etapas, o processo tem %d", maximoEtapasV5, len(e.Nos))
	}
	es, err := etapasDeEntradaV5(e.Nos)
	if err != nil {
		return nil, err
	}
	if err := conferirDeclaradosV5(e, es); err != nil {
		return nil, err
	}
	b, err := json.MarshalIndent(documentoV5(e, es), "", "  ")
	if err != nil {
		return nil, err
	}
	b = append(b, '\n')
	if err := validarSaidaV5(b); err != nil {
		return nil, err
	}
	return b, nil
}

// etapasDeEntradaV5 refaz as etapas dos nós e exige id único e dependência já vista (ordem topológica, sem ciclo).
func etapasDeEntradaV5(nos []NoEntradaV5) ([]Etapa, error) {
	vistos := make(map[string]bool, len(nos))
	es := make([]Etapa, 0, len(nos))
	for _, n := range nos {
		if vistos[n.LegacyID] {
			return nil, invalido("nó %q repetido na entrada do DAG v5", n.LegacyID)
		}
		for _, d := range n.Depende {
			if !vistos[d] {
				return nil, invalido("nó %q depende de %q, que não aparece antes dele", n.LegacyID, d)
			}
		}
		vistos[n.LegacyID] = true
		es = append(es, Etapa{ID: n.LegacyID, Titulo: n.Nome, Gate: n.Gate, Depende: n.Depende, Produz: Artefato{Esquema: n.Esquema}})
	}
	return es, nil
}

// conferirDeclaradosV5 compara ID, onda e contrato de saída declarados com os recalculados do grafo.
func conferirDeclaradosV5(e EntradaV5, es []Etapa) error {
	ids := nosV5(es)
	saida := saidasV5(es, ids, e.Versao)
	ondas, _ := ondasV5(es)
	for _, n := range e.Nos {
		switch {
		case n.ID != ids[n.LegacyID]:
			return fmt.Errorf("%w: nó %s: id declarado %q, calculado %q", ErrV5Invalido, n.LegacyID, n.ID, ids[n.LegacyID])
		case n.Onda != ondas[n.LegacyID]:
			return fmt.Errorf("%w: nó %s: onda declarada %d, calculada %d", ErrV5Invalido, n.LegacyID, n.Onda, ondas[n.LegacyID])
		case n.ContratoOut != saida[n.LegacyID]:
			return fmt.Errorf("%w: nó %s: contrato de saída declarado %q, calculado %q", ErrV5Invalido, n.LegacyID, n.ContratoOut, saida[n.LegacyID])
		}
	}
	return nil
}

func documentoV5(e EntradaV5, es []Etapa) map[string]any {
	p := Processo{Nome: e.Nome, Versao: e.Versao, Objetivo: e.Objetivo, Natureza: e.Dominio, Nivel: dag.Nivel(e.Nivel), CriadoEm: e.CriadoEm}
	ids := nosV5(es)
	contratos, saida := registroV5(es, ids, e.Versao)
	ondas, nOndas := ondasV5(es)
	lista, tipos := listaNosV5(es, e.Nos, ids, saida, ondas)
	versao := versaoDocV5(e)
	declararLintersV5(lista, versao, e.Nos)
	return map[string]any{
		"dag_id": p.Nome + "-ir-v5", "version": versao, "architecture_pattern": padraoV5, "status": "generated_from_process",
		"process_conformation_analysis": analiseV5(p, len(es), nOndas, tipos[ExecHumano]),
		"metadata":                      metadadosV5(p),
		"runtime_execution_policy":      politicaExecV5([]string{ultimoNoV5(lista)}),
		"observability":                 observabilidadeV5(),
		"dynamic_routing_engine":        roteamentoV5(),
		"ir_contract_registry": map[string]any{
			"registry_version": versao, "enforcement_mode": "strict_executable_boundary", "hash_algorithm": "sha256",
			"contracts": contratos,
		},
		"clusters": clustersV5(tipos),
		"nodes":    lista,
	}
}

// listaNosV5 monta os nós na ordem topológica e devolve o conjunto de execution_type usados.
func listaNosV5(es []Etapa, nosE []NoEntradaV5, ids, saida map[string]string, ondas map[string]int) ([]any, map[string]bool) {
	lista := make([]any, 0, len(es))
	tipos := map[string]bool{}
	for i, e := range es {
		tipos[nosE[i].Execucao] = true
		lista = append(lista, noV5(e, nosE[i], ids, saida, ondas[e.ID]))
	}
	return lista, tipos
}

func noV5(e Etapa, ne NoEntradaV5, ids, saida map[string]string, onda int) map[string]any {
	deps := make([]string, 0, len(e.Depende))
	for _, d := range e.Depende {
		deps = append(deps, ids[d])
	}
	n := map[string]any{
		"id": ids[e.ID], "legacy_id": e.ID, "name": limpo(e.Titulo), "wave": onda, "cluster_id": clusterDeV5(ne.Execucao),
		"execution_type": ne.Execucao, "depends_on": deps, "input_contracts": entradasV5(e, saida),
		"output_contracts": []string{saida[e.ID]}, "context_budget": orcamentoNoV5(ne.Execucao),
		"quality_gate":    map[string]any{"type": "gate_expression", "min_score": 1.0, "expression": e.Gate},
		"runtime_binding": map[string]any{"status": "requires_runtime_adapter", "script_ref": ne.ScriptRef},
	}
	if ne.Execucao == ExecHumano {
		n["hash_pinned"] = true
	}
	return n
}
