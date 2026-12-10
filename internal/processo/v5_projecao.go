package processo

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"
)

// ProjetarV5 faz o mesmo que Projetar e acrescenta o DAG v5 (DAGV5 e DAGV5Nome). Os campos legados não mudam.
// Processo com menos de 3 etapas devolve ErrV5Pequeno.
func ProjetarV5(p Processo, now time.Time) (*Projecoes, error) {
	pr, err := Projetar(p, now)
	if err != nil {
		return nil, err
	}
	v5, err := GerarDAGV5(p)
	if err != nil {
		return nil, err
	}
	pr.DAGV5 = v5
	pr.DAGV5Nome = strings.TrimSuffix(pr.DAGNome, ".json") + ".v5.json"
	if err := pr.VerificarV5(p); err != nil {
		return nil, err
	}
	return pr, nil
}

// VerificarV5 prova que os legacy_id do DAG v5 são os ids das etapas, na mesma ordem. Divergência devolve ErrIncoerente.
func (pr *Projecoes) VerificarV5(p Processo) error {
	ord, err := p.Ordem()
	if err != nil {
		return err
	}
	quero := make([]string, len(ord))
	for i, e := range ord {
		quero[i] = e.ID
	}
	vistos, err := legadosV5(pr.DAGV5)
	if err != nil {
		return err
	}
	if !slices.Equal(vistos, quero) {
		return fmt.Errorf("%w: dag v5 lista %v, mas o processo tem %v", ErrIncoerente, vistos, quero)
	}
	return nil
}

func legadosV5(dados []byte) ([]string, error) {
	var d struct {
		Nodes []struct {
			LegacyID string `json:"legacy_id"`
		} `json:"nodes"`
	}
	if err := json.Unmarshal(dados, &d); err != nil {
		return nil, fmt.Errorf("%w: dag v5 ilegível: %v", ErrIncoerente, err)
	}
	out := make([]string, len(d.Nodes))
	for i, n := range d.Nodes {
		out[i] = n.LegacyID
	}
	return out, nil
}
