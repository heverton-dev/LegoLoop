package migrar

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/dag"
)

// ParID liga o id legado de um nó ao id novo do DAG v5.
type ParID struct {
	LegacyID string `json:"legacy_id"`
	ID       string `json:"id"`
}

// prefixoNN casa o prefixo nNN_ que o ID legado já traz. Ele sai antes do slug, igual a idV5 em
// internal/processo (D1 do ciclo 4).
var prefixoNN = regexp.MustCompile(`(?i)^n[0-9]{2,3}_`)

// TabelaIDs gera a tabela legacy_id para id, em ordem topológica. A regra é a do gerador de DAG v5
// (internal/processo): nNN_<slug do id legado>, com NN pela posição a partir de 1. O montador do v5 recusa
// qualquer id diferente desta regra.
func TabelaIDs(d dag.DAG) ([]ParID, error) {
	ordem, err := ordemTopologica(d.Nodes)
	if err != nil {
		return nil, err
	}
	largura := 2
	if len(ordem) > 99 {
		largura = 3
	}
	pares := make([]ParID, 0, len(ordem))
	for pos, idx := range ordem {
		legado := d.Nodes[idx].ID
		pares = append(pares, ParID{LegacyID: legado, ID: fmt.Sprintf("n%0*d_%s", largura, pos+1, slugDe(prefixoNN.ReplaceAllString(legado, "")))})
	}
	return pares, nil
}

// slugDe deixa o texto em minúsculas ASCII com sublinhado simples. Vazio vira "etapa".
func slugDe(texto string) string {
	dobra := strings.NewReplacer(
		"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a", "é", "e", "è", "e", "ê", "e", "ë", "e",
		"í", "i", "ì", "i", "î", "i", "ï", "i", "ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
		"ú", "u", "ù", "u", "û", "u", "ü", "u", "ç", "c", "ñ", "n",
	)
	var b strings.Builder
	sep := false
	for _, r := range dobra.Replace(strings.ToLower(texto)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			if sep && b.Len() > 0 {
				b.WriteByte('_')
			}
			sep = false
			b.WriteRune(r)
		} else {
			sep = true
		}
	}
	if b.Len() == 0 {
		return "etapa"
	}
	return b.String()
}

// ordemTopologica devolve os índices dos nós por camada, mantendo a ordem do arquivo em cada camada.
func ordemTopologica(nos []dag.Node) ([]int, error) {
	posicao := map[string]int{}
	for i, n := range nos {
		if _, ok := posicao[n.ID]; ok {
			return nil, fmt.Errorf("id legado %q repetido", n.ID)
		}
		posicao[n.ID] = i
	}
	colocado := make([]bool, len(nos))
	var ordem []int
	for len(ordem) < len(nos) {
		camada := camadaPronta(nos, posicao, colocado)
		if len(camada) == 0 {
			return nil, fmt.Errorf("dependências com ciclo entre os nós")
		}
		for _, i := range camada {
			colocado[i] = true
		}
		ordem = append(ordem, camada...)
	}
	return ordem, nil
}

// camadaPronta lista os nós ainda não colocados cujas dependências conhecidas já estão colocadas.
func camadaPronta(nos []dag.Node, posicao map[string]int, colocado []bool) []int {
	var camada []int
	for i, n := range nos {
		if colocado[i] {
			continue
		}
		pronto := true
		for _, dep := range depsDe(n) {
			if j, ok := posicao[dep]; ok && !colocado[j] {
				pronto = false
			}
		}
		if pronto {
			camada = append(camada, i)
		}
	}
	return camada
}

// depsDe junta depends_on e dependencies sem repetir, na ordem declarada.
func depsDe(n dag.Node) []string {
	visto := map[string]bool{}
	var deps []string
	for _, d := range append(append([]string{}, n.DependsOn...), n.Dependencies...) {
		if !visto[d] {
			visto[d] = true
			deps = append(deps, d)
		}
	}
	return deps
}
