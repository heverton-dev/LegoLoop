// Package runtimev5 aplica em tempo de execução as garantias do DAG v5.3 que o validador não confere.
package runtimev5

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
)

// ErrOnda indica que a wave declarada difere da camada real do grafo, ou que o grafo não fecha.
var ErrOnda = errors.New("runtimev5: wave diferente da camada real")

// ConferirOndas recalcula a camada de cada nó pelo caminho mais longo e compara com a wave declarada.
func ConferirOndas(d v5.Document) error {
	real, err := camadas(d.Nodes)
	if err != nil {
		return err
	}
	var difs []string
	for _, n := range d.Nodes {
		if n.Wave != real[n.ID] {
			difs = append(difs, fmt.Sprintf("%s: declarada %d, real %d", n.ID, n.Wave, real[n.ID]))
		}
	}
	if len(difs) > 0 {
		sort.Strings(difs)
		return fmt.Errorf("%w: %s", ErrOnda, strings.Join(difs, "; "))
	}
	return nil
}

// camadas aplica Kahn sobre depends_on e devolve a camada de cada nó.
func camadas(nos []v5.Node) (map[string]int, error) {
	grau := make(map[string]int, len(nos))
	filhos := make(map[string][]string, len(nos))
	for _, n := range nos {
		grau[n.ID] = len(n.DependsOn)
	}
	for _, n := range nos {
		for _, dep := range n.DependsOn {
			if _, ok := grau[dep]; !ok {
				return nil, fmt.Errorf("%w: %s depende de %q, que não existe", ErrOnda, n.ID, dep)
			}
			filhos[dep] = append(filhos[dep], n.ID)
		}
	}
	return percorrer(grau, filhos, len(nos))
}

// percorrer consome os nós sem dependência pendente e propaga a camada aos filhos.
func percorrer(grau map[string]int, filhos map[string][]string, total int) (map[string]int, error) {
	camada := make(map[string]int, total)
	var fila []string
	for id, g := range grau {
		if g == 0 {
			fila = append(fila, id)
		}
	}
	feitos := 0
	for len(fila) > 0 {
		id := fila[0]
		fila = fila[1:]
		feitos++
		for _, f := range filhos[id] {
			camada[f] = max(camada[f], camada[id]+1)
			grau[f]--
			if grau[f] == 0 {
				fila = append(fila, f)
			}
		}
	}
	if feitos != total {
		return nil, fmt.Errorf("%w: o grafo de depends_on tem ciclo", ErrOnda)
	}
	return camada, nil
}
