package migrar

import (
	"encoding/json"
	"fmt"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/dag/v5"
	"github.com/heverton-dev/LegoLoop/internal/processo"
)

// MontarDocumentoV5 monta o DAG v5.4 proposto para o DAG legado. Devolve os bytes (validados por
// processo.MontarDAGV5 e de novo por v5.Decodificar) e a tabela legacy_id para id. Nada é gravado.
// O caminho de cada output.artifact legado vai para runtime_binding.artifact_path do nó v5, porque o
// montador do v5 não o guarda. DAG com menos de 3 nós devolve processo.ErrV5Pequeno.
// Nó sem mapa devolve ErrSemMapa.
func MontarDocumentoV5(d dag.DAG) ([]byte, []ParID, error) {
	entrada, err := MontarEntradaV5(d)
	if err != nil {
		return nil, nil, err
	}
	b, err := processo.MontarDAGV5(entrada)
	if err != nil {
		return nil, nil, err
	}
	if b, err = ancorarArtefatos(b, d); err != nil {
		return nil, nil, err
	}
	if b, err = enriquecerFidelidade(b, d); err != nil {
		return nil, nil, err
	}
	pares := make([]ParID, 0, len(entrada.Nos))
	for _, n := range entrada.Nos {
		pares = append(pares, ParID{LegacyID: n.LegacyID, ID: n.ID})
	}
	return b, pares, nil
}

// ancorarArtefatos grava output.artifact de cada nó legado em runtime_binding.artifact_path do nó v5
// de mesmo legacy_id e confere o resultado com v5.Decodificar.
func ancorarArtefatos(b []byte, d dag.DAG) ([]byte, error) {
	artefatos := map[string]string{}
	for _, n := range d.Nodes {
		artefatos[n.ID] = n.Output.Artifact
	}
	var doc map[string]any
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, err
	}
	nos, _ := doc["nodes"].([]any)
	for _, item := range nos {
		no, _ := item.(map[string]any)
		vinculo, _ := no["runtime_binding"].(map[string]any)
		legado, _ := no["legacy_id"].(string)
		if vinculo == nil || artefatos[legado] == "" {
			continue
		}
		vinculo["artifact_path"] = artefatos[legado]
	}
	saida, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	saida = append(saida, '\n')
	if _, err := v5.Decodificar(saida); err != nil {
		return nil, fmt.Errorf("v5 com artefatos ancorados reprova: %w", err)
	}
	return saida, nil
}
