package migrar

import (
	"fmt"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/dag/v5"
)

// Cobertura é a prova de equivalência mínima entre o DAG legado e o v5 proposto (D12).
type Cobertura struct {
	Artefatos int      `json:"artefatos"`
	Gates     int      `json:"gates"`
	Faltando  []string `json:"faltando"`
}

// Completa indica cobertura de 100%.
func (c Cobertura) Completa() bool { return len(c.Faltando) == 0 }

// ConferirCobertura compara cada output.artifact e output.gate do legado com o nó v5 de mesmo legacy_id.
// Artefato coberto: o nó v5 tem output_contracts e runtime_binding.artifact_path igual ao caminho legado.
// Gate coberto: quality_gate.expression igual à expressão legada. Documento reprovado devolve erro.
func ConferirCobertura(d dag.DAG, doc []byte) (Cobertura, error) {
	v5doc, err := v5.Decodificar(doc)
	if err != nil {
		return Cobertura{}, fmt.Errorf("o v5 proposto reprova: %w", err)
	}
	porLegado := map[string]v5.Node{}
	for _, n := range v5doc.Nodes {
		porLegado[n.LegacyID] = n
	}
	cob := Cobertura{Faltando: []string{}}
	for _, n := range d.Nodes {
		no, ok := porLegado[n.ID]
		if !ok {
			cob.Faltando = append(cob.Faltando, "nó "+n.ID+": sem nó v5 com o mesmo legacy_id")
			continue
		}
		conferirArtefato(&cob, n, no)
		conferirGate(&cob, n, no)
	}
	return cob, nil
}

func conferirArtefato(cob *Cobertura, n dag.Node, no v5.Node) {
	if strings.TrimSpace(n.Output.Artifact) == "" {
		return
	}
	cob.Artefatos++
	caminho, _ := no.RuntimeBinding["artifact_path"].(string)
	if len(no.OutputContracts) == 0 || caminho != n.Output.Artifact {
		cob.Faltando = append(cob.Faltando, "artefato "+n.ID+": "+n.Output.Artifact)
	}
}

func conferirGate(cob *Cobertura, n dag.Node, no v5.Node) {
	if strings.TrimSpace(n.Output.Gate) == "" {
		return
	}
	cob.Gates++
	expressao, _ := no.QualityGate["expression"].(string)
	if expressao != n.Output.Gate {
		cob.Faltando = append(cob.Faltando, "gate "+n.ID+": "+n.Output.Gate)
	}
}
