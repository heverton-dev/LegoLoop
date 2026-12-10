package plangen

import (
	"errors"
	"fmt"
)

const (
	routeSchemaURLV3  = "https://legoloop.dev/schemas/route.v3.json"
	contractVersionV3 = 3
)

// ErrV5Misto: a opção ComV5 exige o campo V5 em todo Ticket, e o campo V5 exige a opção. Mistura não gera ROUTE v3 pela metade.
var ErrV5Misto = errors.New("plangen: ComV5 exige V5 em todo ticket, e V5 exige ComV5")

// TicketV5 são os dados do nó do DAG IR-First v5.3 que o Ticket carrega para a ROUTE v3.
// Todos os campos vêm da mesma entrada que gera o DAG; a ROUTE não inventa nenhum.
type TicketV5 struct {
	NoID          string   `json:"no_id"`          // nNN_slug
	LegacyID      string   `json:"legacy_id"`      // id da etapa no processo
	Nome          string   `json:"nome"`           // título da etapa
	ExecutionType string   `json:"execution_type"` // execution_type do nó
	Wave          int      `json:"wave"`           // 0 é a onda da raiz e vale como dado
	ContratoIn    []string `json:"contrato_in"`    // saídas das dependências diretas
	ContratoOut   string   `json:"contrato_out"`
	SchemaRef     string   `json:"schema_ref,omitempty"`
	ScriptRef     string   `json:"script_ref"`
	Gate          string   `json:"gate"` // expressão de gate da etapa
}

// RaizV5 são os dados do processo que a ROUTE v3 guarda na raiz. O tier, a justificativa e as ondas o montador recalcula dos nós.
type RaizV5 struct {
	ProcessoNome   string `json:"processo_nome"`
	ProcessoVersao string `json:"processo_versao"`
	Objetivo       string `json:"objetivo"`
	Dominio        string `json:"dominio"`
	Nivel          string `json:"nivel"`
	CriadoEm       string `json:"criado_em"` // RFC 3339, UTC
}

// RenderOpcao muda o que Render grava. Sem opção, a saída é a ROUTE v2.
type RenderOpcao func(*renderConfig)

type renderConfig struct{ raiz *RaizV5 }

// ComV5 faz Render gravar a ROUTE v3, com a raiz v5 e o campo v5 em cada nó de Ticket.
func ComV5(raiz RaizV5) RenderOpcao {
	return func(c *renderConfig) { c.raiz = &raiz }
}

func configRender(opcoes []RenderOpcao) renderConfig {
	var c renderConfig
	for _, o := range opcoes {
		o(&c)
	}
	return c
}

// conferirV5 exige que a opção e o campo V5 dos Tickets andem juntos.
func conferirV5(tickets []Ticket, c renderConfig) error {
	com := 0
	for _, t := range tickets {
		if t.V5 != nil {
			com++
		}
	}
	switch {
	case c.raiz != nil && (com != len(tickets) || com == 0):
		return fmt.Errorf("%w: %d de %d tickets têm V5", ErrV5Misto, com, len(tickets))
	case c.raiz == nil && com > 0:
		return fmt.Errorf("%w: %d tickets têm V5 e falta a opção ComV5", ErrV5Misto, com)
	}
	return nil
}

// copiaV5 devolve uma cópia do campo, com contrato_in sempre lista (nunca null).
func copiaV5(v *TicketV5) *TicketV5 {
	if v == nil {
		return nil
	}
	c := *v
	c.ContratoIn = append([]string{}, v.ContratoIn...)
	return &c
}
