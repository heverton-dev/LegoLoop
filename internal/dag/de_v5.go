package dag

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/heverton-dev/LegoLoop/internal/dag/v5"
)

// Chaves onde o v5 guarda o que o DAG legado tem e o montador do v5 não representa.
// A migração grava com elas e DeV5 lê com elas.
const (
	// ChaveProcessoLegado fica em metadata: campos do Processo legado, sem os nós, mais node_order.
	ChaveProcessoLegado = "legacy"
	// ChaveNoLegado fica em runtime_binding de cada nó: o nó legado inteiro.
	ChaveNoLegado = "legacy_node"
	// ChaveOrdemLegada guarda a ordem original dos nós, porque o v5 usa a ordem topológica.
	ChaveOrdemLegada = "node_order"
)

// ErrV5SemDado indica um v5 que não traz os dados do Processo legado. Regrave com migrar-v5 --regravar.
var ErrV5SemDado = errors.New("dag: v5 sem os dados do Processo legado; regrave com migrar-v5 --regravar")

// Ler lê um DAG pelo mesmo ponto, seja legado ou v5. Major 5 passa por ParseV5 e DeV5.
// O resto vai a Parse, que não muda e continua recusando o major 5.
func Ler(data []byte) (*DAG, error) {
	if !ehMajor5(data) {
		return Parse(data)
	}
	doc, err := ParseV5(data)
	if err != nil {
		return nil, err
	}
	return DeV5(doc)
}

// DeV5 reconstrói o DAG legado a partir do v5 e chama Parse. A paridade com o legado vem da construção.
func DeV5(doc *v5.Document) (*DAG, error) {
	b, err := JSONLegadoDeV5(doc)
	if err != nil {
		return nil, err
	}
	return Parse(b)
}

// JSONLegadoDeV5 devolve o JSON legado reconstruído, antes do Parse. Os campos vazios ficam como estavam.
// Quem confere o JSON bruto do legado (a espinha) usa este ponto.
func JSONLegadoDeV5(doc *v5.Document) ([]byte, error) {
	if doc == nil {
		return nil, fmt.Errorf("%w: documento nulo", ErrV5SemDado)
	}
	processo, ordem, err := processoLegado(doc)
	if err != nil {
		return nil, err
	}
	nos, err := nosLegados(doc, ordem)
	if err != nil {
		return nil, err
	}
	processo["nodes"] = nos
	return json.Marshal(processo)
}

// processoLegado copia metadata.legacy sem node_order e devolve a ordem dos nós.
func processoLegado(doc *v5.Document) (map[string]any, []string, error) {
	origem, ok := doc.Metadata[ChaveProcessoLegado].(map[string]any)
	if !ok {
		return nil, nil, fmt.Errorf("%w: metadata.%s ausente", ErrV5SemDado, ChaveProcessoLegado)
	}
	lista, ok := origem[ChaveOrdemLegada].([]any)
	if !ok {
		return nil, nil, fmt.Errorf("%w: metadata.%s.%s ausente", ErrV5SemDado, ChaveProcessoLegado, ChaveOrdemLegada)
	}
	ordem := make([]string, 0, len(lista))
	for _, item := range lista {
		id, ok := item.(string)
		if !ok {
			return nil, nil, fmt.Errorf("%w: %s com item que não é texto", ErrV5SemDado, ChaveOrdemLegada)
		}
		ordem = append(ordem, id)
	}
	copia := make(map[string]any, len(origem))
	for k, v := range origem {
		if k != ChaveOrdemLegada {
			copia[k] = v
		}
	}
	return copia, ordem, nil
}

// nosLegados devolve os nós legados guardados em runtime_binding, na ordem original.
func nosLegados(doc *v5.Document, ordem []string) ([]any, error) {
	porID := make(map[string]map[string]any, len(doc.Nodes))
	for _, n := range doc.Nodes {
		legado, ok := n.RuntimeBinding[ChaveNoLegado].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%w: nó %s sem runtime_binding.%s", ErrV5SemDado, n.ID, ChaveNoLegado)
		}
		id, _ := legado["id"].(string)
		porID[id] = legado
	}
	if len(ordem) != len(doc.Nodes) || len(porID) != len(doc.Nodes) {
		return nil, fmt.Errorf("%w: %d nós na ordem, %d no v5", ErrV5SemDado, len(ordem), len(doc.Nodes))
	}
	nos := make([]any, 0, len(ordem))
	for _, id := range ordem {
		legado, ok := porID[id]
		if !ok {
			return nil, fmt.Errorf("%w: nó legado %q fora do v5", ErrV5SemDado, id)
		}
		nos = append(nos, legado)
	}
	return nos, nil
}
