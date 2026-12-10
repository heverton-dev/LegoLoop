package migrar

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/dag/v5"
)

// Chaves onde o v5 guarda o que o legado tem e o montador do v5 não representa (AC-E02.1).
// Os valores vêm de internal/dag, que lê o v5 com as mesmas chaves (dag.DeV5).
const (
	ChaveProcessoLegado = dag.ChaveProcessoLegado
	ChaveNoLegado       = dag.ChaveNoLegado
	ChaveOrdemLegada    = dag.ChaveOrdemLegada
)

// enriquecerFidelidade grava no v5 o Processo legado, cada nó legado e o argv dos nós script.
// Com isso dag.DeV5 reconstrói o DAG legado sem perda. O resultado passa de novo por v5.Decodificar.
func enriquecerFidelidade(b []byte, d dag.DAG) ([]byte, error) {
	var doc map[string]any
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, err
	}
	if err := guardarProcessoLegado(doc, d); err != nil {
		return nil, err
	}
	if err := guardarNosLegados(doc, d); err != nil {
		return nil, err
	}
	saida, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	saida = append(saida, '\n')
	if _, err := v5.Decodificar(saida); err != nil {
		return nil, fmt.Errorf("v5 com fidelidade reprova: %w", err)
	}
	return saida, nil
}

// paraMapa converte um valor em mapa JSON, sem depender de campos não exportados.
func paraMapa(v any) (map[string]any, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	restaurarVazios(reflect.ValueOf(v), m)
	return m, nil
}

// restaurarVazios devolve ao mapa os slices e mapas vazios porque não nulos que o omitempty derrubou.
// O schema_version 2 trata nil como campo ausente, então [] e {} precisam sobreviver ao v5.
func restaurarVazios(v reflect.Value, m map[string]any) {
	if v.Kind() != reflect.Struct {
		return
	}
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		nome := nomeJSON(t.Field(i))
		if _, tem := m[nome]; nome == "" || tem {
			continue
		}
		switch f := v.Field(i); {
		case f.Kind() == reflect.Slice && !f.IsNil():
			m[nome] = []any{}
		case f.Kind() == reflect.Map && !f.IsNil():
			m[nome] = map[string]any{}
		}
	}
}

// nomeJSON devolve o nome do campo no JSON, ou vazio para campo não exportado ou ignorado.
func nomeJSON(f reflect.StructField) string {
	if f.PkgPath != "" {
		return ""
	}
	nome, _, _ := strings.Cut(f.Tag.Get("json"), ",")
	if nome == "-" {
		return ""
	}
	return nome
}

func guardarProcessoLegado(doc map[string]any, d dag.DAG) error {
	copia := d
	copia.Nodes = nil
	mapa, err := paraMapa(copia)
	if err != nil {
		return err
	}
	delete(mapa, "nodes")
	ordem := make([]string, 0, len(d.Nodes))
	for _, n := range d.Nodes {
		ordem = append(ordem, n.ID)
	}
	mapa[ChaveOrdemLegada] = ordem
	meta, _ := doc["metadata"].(map[string]any)
	if meta == nil {
		meta = map[string]any{}
		doc["metadata"] = meta
	}
	meta[ChaveProcessoLegado] = mapa
	return nil
}

func guardarNosLegados(doc map[string]any, d dag.DAG) error {
	porLegado := map[string]dag.Node{}
	for _, n := range d.Nodes {
		porLegado[n.ID] = n
	}
	nos, _ := doc["nodes"].([]any)
	for _, item := range nos {
		no, _ := item.(map[string]any)
		legadoID, _ := no["legacy_id"].(string)
		legado, ok := porLegado[legadoID]
		if !ok {
			return fmt.Errorf("nó v5 %q sem nó legado de mesmo legacy_id", legadoID)
		}
		mapa, err := paraMapa(legado)
		if err != nil {
			return err
		}
		vinculo, _ := no["runtime_binding"].(map[string]any)
		if vinculo == nil {
			vinculo = map[string]any{}
			no["runtime_binding"] = vinculo
		}
		vinculo[ChaveNoLegado] = mapa
		if len(legado.Command) > 0 {
			no["command"] = legado.Command
		}
	}
	return nil
}
