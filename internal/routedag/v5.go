package routedag

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/processo"
)

// ErrRouteV3: a ROUTE não é v3, falta a raiz ou o campo v5 de um nó de Ticket, ou algum campo declarado
// não bate com o que o grafo calcula. A mensagem traz o nó e o campo.
var ErrRouteV3 = errors.New("routedag: ROUTE v3 inválida")

type routeV3 struct {
	SchemaVersion int         `json:"schema_version"`
	Name          string      `json:"name"`
	Date          string      `json:"date"`
	V5            *raizV3     `json:"v5"`
	Nodes         []noRouteV3 `json:"nodes"`
}

type raizV3 struct {
	ProcessoNome   string `json:"processo_nome"`
	ProcessoVersao string `json:"processo_versao"`
	Objetivo       string `json:"objetivo"`
	Dominio        string `json:"dominio"`
	Nivel          string `json:"nivel"`
	CriadoEm       string `json:"criado_em"`
}

type noRouteV3 struct {
	ID        string   `json:"id"`
	Type      string   `json:"type"`
	DependsOn []string `json:"depends_on"`
	V5        *struct {
		NoID          string   `json:"no_id"`
		LegacyID      string   `json:"legacy_id"`
		Nome          string   `json:"nome"`
		ExecutionType string   `json:"execution_type"`
		Wave          int      `json:"wave"`
		ContratoIn    []string `json:"contrato_in"`
		ContratoOut   string   `json:"contrato_out"`
		SchemaRef     string   `json:"schema_ref"`
		ScriptRef     string   `json:"script_ref"`
		Gate          string   `json:"gate"`
	} `json:"v5"`
}

// ConverterV5 projeta o JSON de uma ROUTE v3 em DAG IR-First v5.3. Devolve também o nome de arquivo
// (<data>_DAG_<NOME>.v5.json). Os campos v5 viram a entrada do mesmo montador que processo.GerarDAGV5 usa;
// o que a ROUTE declara (onda, id do nó, contratos) é conferido contra o que o grafo calcula.
// Não lê disco e não verifica a cadeia de assinaturas (VerificarCadeia segue separada).
func ConverterV5(raw []byte) ([]byte, string, error) {
	r, err := lerRouteV3(raw)
	if err != nil {
		return nil, "", err
	}
	entrada, err := entradaDeRouteV3(r)
	if err != nil {
		return nil, "", err
	}
	dag, err := processo.MontarDAGV5(entrada)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %w", ErrRouteV3, err)
	}
	return dag, fmt.Sprintf("%s_DAG_%s.v5.json", r.Date, nomeLimpo(r.Name)), nil
}

func lerRouteV3(raw []byte) (routeV3, error) {
	var r routeV3
	if err := json.NewDecoder(bytes.NewReader(raw)).Decode(&r); err != nil {
		return r, fmt.Errorf("%w: %w", ErrRouteV3, err)
	}
	switch {
	case r.SchemaVersion != 3:
		return r, fmt.Errorf("%w: schema_version %d, esperado 3", ErrRouteV3, r.SchemaVersion)
	case r.V5 == nil:
		return r, fmt.Errorf("%w: falta a raiz v5", ErrRouteV3)
	case r.Name == "":
		return r, fmt.Errorf("%w: falta o name", ErrRouteV3)
	}
	return r, nil
}

// entradaDeRouteV3 monta a entrada do montador. Dependência em nó que não é de Ticket (Stop-Gate) não entra: o grafo v5
// só tem nós de Ticket, e o contrato_in declarado revela se a ROUTE dependia de um gate.
func entradaDeRouteV3(r routeV3) (processo.EntradaV5, error) {
	criado, err := time.Parse(time.RFC3339, r.V5.CriadoEm)
	if err != nil {
		return processo.EntradaV5{}, fmt.Errorf("%w: v5.criado_em: %w", ErrRouteV3, err)
	}
	legado, saida, err := mapasRouteV3(r)
	if err != nil {
		return processo.EntradaV5{}, err
	}
	e := processo.EntradaV5{
		Nome: r.V5.ProcessoNome, Versao: r.V5.ProcessoVersao, Objetivo: r.V5.Objetivo, Dominio: r.V5.Dominio, Nivel: r.V5.Nivel, CriadoEm: criado,
		VersaoDag: processo.VersaoDagGeradaV5,
	}
	for _, n := range r.Nodes {
		if n.V5 == nil {
			continue
		}
		no, err := noEntradaRouteV3(n, legado, saida)
		if err != nil {
			return processo.EntradaV5{}, err
		}
		e.Nos = append(e.Nos, no)
	}
	return e, nil
}

// mapasRouteV3 liga o id do ticket ao legacy_id e o legacy_id ao contrato de saída. Exige o campo v5 em todo nó unit_no.
func mapasRouteV3(r routeV3) (legado, saida map[string]string, err error) {
	legado, saida = map[string]string{}, map[string]string{}
	for _, n := range r.Nodes {
		if n.V5 == nil {
			if n.Type == "unit_no" {
				return nil, nil, fmt.Errorf("%w: nó %s: falta o campo v5", ErrRouteV3, n.ID)
			}
			continue
		}
		if _, dup := saida[n.V5.LegacyID]; dup {
			return nil, nil, fmt.Errorf("%w: nó %s: legacy_id %q repetido", ErrRouteV3, n.ID, n.V5.LegacyID)
		}
		legado[n.ID], saida[n.V5.LegacyID] = n.V5.LegacyID, n.V5.ContratoOut
	}
	return legado, saida, nil
}

func noEntradaRouteV3(n noRouteV3, legado, saida map[string]string) (processo.NoEntradaV5, error) {
	var deps, entrada []string
	for _, d := range n.DependsOn {
		l, ok := legado[d]
		if !ok {
			continue
		}
		deps = append(deps, l)
		entrada = append(entrada, saida[l])
	}
	if !slices.Equal(entrada, n.V5.ContratoIn) {
		return processo.NoEntradaV5{}, fmt.Errorf("%w: nó %s: contrato_in declarado %v, calculado %v", ErrRouteV3, n.ID, n.V5.ContratoIn, entrada)
	}
	return processo.NoEntradaV5{
		ID: n.V5.NoID, LegacyID: n.V5.LegacyID, Nome: n.V5.Nome, Execucao: n.V5.ExecutionType, Gate: n.V5.Gate,
		ScriptRef: n.V5.ScriptRef, Esquema: n.V5.SchemaRef, Depende: deps, Onda: n.V5.Wave, ContratoOut: n.V5.ContratoOut,
	}, nil
}
