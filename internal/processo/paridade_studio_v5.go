package processo

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/dag/v5"
	"github.com/heverton-dev/LegoLoop/internal/studiodoc"
)

// versaoMaiorDoDAG devolve o número maior do campo version do DAG; ilegível ou ausente devolve 0.
func versaoMaiorDoDAG(dagJSON []byte) int {
	var v struct {
		Version string `json:"version"`
	}
	if json.Unmarshal(dagJSON, &v) != nil {
		return 0
	}
	maior, _, _ := strings.Cut(v.Version, ".")
	n, err := strconv.Atoi(maior)
	if err != nil {
		return 0
	}
	return n
}

// tipoStudioV5 mapeia o execution_type do DAG v5 para o tipo de nó que o Studio conhece.
func tipoStudioV5(execucao string) (dag.NodeType, error) {
	switch execucao {
	case ExecAgentico:
		return dag.TypeSkill, nil
	case ExecDeterministico, ExecBarreira:
		return dag.TypeScript, nil
	case ExecHumano:
		return dag.TypeStopGate, nil
	case ExecSubprocesso:
		return dag.TypeSubprocesso, nil
	}
	return "", invalido("execution_type %q sem mapeamento no Studio", execucao)
}

// idStudioV5 é o id do nó no Studio: o legacy_id quando existe, senão o id do v5.
func idStudioV5(n v5.Node) string {
	if n.LegacyID != "" {
		return n.LegacyID
	}
	return n.ID
}

// noStudioV5 projeta um nó v5 no nó do Studio. As dependências passam de id do v5 para id do Studio.
func noStudioV5(n v5.Node, tipo dag.NodeType, ids map[string]string) dag.Node {
	no := dag.Node{ID: idStudioV5(n), Name: n.Name, Type: tipo, Routing: dag.RoutingConfig{Mode: "manual", Model: "none"}}
	for _, d := range n.DependsOn {
		no.DependsOn = append(no.DependsOn, ids[d])
	}
	if ref, ok := n.RuntimeBinding["script_ref"].(string); ok {
		no.Ref = ref
	}
	if expr, ok := n.QualityGate["expression"].(string); ok {
		no.Output.Gate = expr
	}
	return no
}

// nosStudioV5 devolve os nós do Studio na ordem do DAG v5. O DAG inválido ou o tipo sem mapa devolve ErrInvalido.
func nosStudioV5(dagJSON []byte) (*v5.Document, []dag.Node, error) {
	d, err := v5.Decodificar(dagJSON)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: DAG v5 inválido: %v", ErrInvalido, err)
	}
	ids := make(map[string]string, len(d.Nodes))
	for _, n := range d.Nodes {
		ids[n.ID] = idStudioV5(n)
	}
	nos := make([]dag.Node, 0, len(d.Nodes))
	for _, n := range d.Nodes {
		tipo, err := tipoStudioV5(n.ExecutionType)
		if err != nil {
			return nil, nil, err
		}
		nos = append(nos, noStudioV5(n, tipo, ids))
	}
	return d, nos, nil
}

// derivarStudioV5 projeta o documento do Studio a partir dos bytes de um DAG v5.
func derivarStudioV5(dagJSON []byte, agora time.Time) ([]byte, error) {
	d, nos, err := nosStudioV5(dagJSON)
	if err != nil {
		return nil, err
	}
	lp := studiodoc.Processo{ID: d.DagID, Name: d.DagID, Version: d.Version, Nodes: nos,
		CreatedAt: agora.UTC(), UpdatedAt: agora.UTC()}
	data, err := json.MarshalIndent(lp, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// paridadeStudioV5 compara, na ordem, os nós do Studio com os nós v5 projetados. Diferença devolve ErrDriftStudio.
func paridadeStudioV5(dagJSON, studioJSON []byte) error {
	_, esperados, err := nosStudioV5(dagJSON)
	if err != nil {
		return err
	}
	var s studiodoc.Processo
	if err := json.Unmarshal(studioJSON, &s); err != nil {
		return fmt.Errorf("%w: documento do Studio ilegível: %v", ErrDriftStudio, err)
	}
	if len(esperados) != len(s.Nodes) {
		return fmt.Errorf("%w: o DAG tem %d nós e o documento do Studio tem %d", ErrDriftStudio, len(esperados), len(s.Nodes))
	}
	for i := range esperados {
		if !bytes.Equal(canonico(esperados[i]), canonico(s.Nodes[i])) {
			return fmt.Errorf("%w: o nó %q do documento do Studio diverge do DAG", ErrDriftStudio, esperados[i].ID)
		}
	}
	return nil
}
