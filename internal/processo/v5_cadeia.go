package processo

import (
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/plangen"
)

// CadeiaV5 é a cadeia SPEC, PLAN, ROUTE v3 e DAG v5.3 de um mesmo Processo. Os campos v5 de ticket, ROUTE e DAG
// saem da mesma EntradaV5. Os nomes seguem <data>_<TIPO>_<TEMA>; o do DAG termina em .v5.json.
type CadeiaV5 struct {
	Spec, Plan string
	RouteV3    []byte
	DAGV5      []byte
	// Tickets são os mesmos da ROUTE v3 (com o campo V5); o progresso do plano nasce deles.
	Tickets []plangen.Ticket
	// Raiz é a opção da ROUTE v3: quem renderiza o plano de novo passa plangen.ComV5(Raiz).
	Raiz plangen.RaizV5

	SpecNome, PlanNome, RouteNome, DAGNome string
}

// GerarCadeiaV5 gera a cadeia v5 do processo: SPEC com a subseção 3.1, PLAN, ROUTE v3 (pelo plangen) e DAG v5.3.
// PLAN e ROUTE passam por uma pasta temporária que some ao fim; nada é escrito no projeto nem no cofre.
// Processo com menos de 3 etapas devolve ErrV5Pequeno, sem criar pasta nem arquivo.
func GerarCadeiaV5(p Processo, now time.Time) (*CadeiaV5, error) {
	e, err := EntradaDe(p)
	if err != nil {
		return nil, err
	}
	ord, err := validarProjecao(p)
	if err != nil {
		return nil, err
	}
	spec, err := projetarSpecV5(p, ord)
	if err != nil {
		return nil, err
	}
	dag, err := MontarDAGV5(e)
	if err != nil {
		return nil, err
	}
	tickets, raiz := ticketsV5De(ord, e, "legoloop validate "+dagNoCofre(p.Nome)), raizV5De(e)
	pl, err := projetarPlanoCom(p, spec, tickets, now, plangen.ComV5(raiz))
	if err != nil {
		return nil, err
	}
	dagNome := strings.Replace(strings.Replace(pl.specNome, "SPEC", "DAG", 1), ".md", ".v5.json", 1)
	return &CadeiaV5{
		Spec: spec, Plan: pl.plan, RouteV3: pl.route, DAGV5: dag, Tickets: tickets, Raiz: raiz,
		SpecNome: pl.specNome, PlanNome: pl.planNome, RouteNome: pl.routeNome, DAGNome: dagNome,
	}, nil
}

// raizV5De copia os dados do processo para a raiz v5 da ROUTE (texto livre já limpo, data em RFC 3339 UTC).
func raizV5De(e EntradaV5) plangen.RaizV5 {
	return plangen.RaizV5{
		ProcessoNome: e.Nome, ProcessoVersao: e.Versao, Objetivo: limpo(e.Objetivo), Dominio: limpo(e.Dominio),
		Nivel: e.Nivel, CriadoEm: e.CriadoEm.UTC().Format(time.RFC3339),
	}
}

// ticketsV5De cria os tickets de ticketsDe e acrescenta o campo V5 de cada nó da entrada (mesma ordem das etapas).
func ticketsV5De(ord []Etapa, e EntradaV5, validateCmd string) []plangen.Ticket {
	tickets := ticketsDe(ord, validateCmd)
	saida := make(map[string]string, len(e.Nos))
	for _, n := range e.Nos {
		saida[n.LegacyID] = n.ContratoOut
	}
	for i, n := range e.Nos {
		entrada := make([]string, 0, len(n.Depende))
		for _, d := range n.Depende {
			entrada = append(entrada, saida[d])
		}
		tickets[i].V5 = &plangen.TicketV5{
			NoID: n.ID, LegacyID: n.LegacyID, Nome: n.Nome, ExecutionType: n.Execucao, Wave: n.Onda,
			ContratoIn: entrada, ContratoOut: n.ContratoOut, SchemaRef: n.Esquema, ScriptRef: n.ScriptRef, Gate: n.Gate,
		}
	}
	return tickets
}
