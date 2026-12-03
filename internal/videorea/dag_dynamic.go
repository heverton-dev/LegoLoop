package videorea

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/triagem"
)

type dynamicDAG struct {
	Name    string        `json:"name"`
	Version string        `json:"version"`
	Nodes   []dynamicNode `json:"nodes"`
}

type dynamicNode struct {
	ID         string         `json:"id"`
	Name       string         `json:"name,omitempty"`
	Peca       string         `json:"peca,omitempty"`
	Type       string         `json:"type"`
	Ref        string         `json:"ref,omitempty"`
	Command    []string       `json:"command,omitempty"`
	DependsOn  []string       `json:"depends_on,omitempty"`
	TimeoutSec int            `json:"timeout_sec,omitempty"`
	Output     map[string]any `json:"output"`
	Routing    map[string]any `json:"routing"`
}

func buildDynamicDAG(slug, name string, r *CurationReport, in bundleInsight) ([]byte, []string, error) {
	nodes := buildDynamicNodes(slug, r, in)
	ids := make([]string, 0, len(nodes))
	for _, n := range nodes {
		ids = append(ids, n.ID)
	}
	payload := dynamicDAG{Name: name, Version: "1.0.0", Nodes: nodes}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return nil, nil, err
	}
	return append(data, '\n'), ids, nil
}

func buildDynamicNodes(slug string, r *CurationReport, in bundleInsight) []dynamicNode {
	var nodes []dynamicNode
	prev := ""
	if len(r.ExternalLinks) > 0 || len(r.MatchedVaultPieces) > 0 {
		nodes = append(nodes, dynamicNode{
			ID: "n01_coleta_ativos", Name: "Coleta de materiais gratuitos e peças do Cofre",
			Type: "script", Command: []string{"legoloop", "video-rea", "curate", "--dossier", "scratch/dossier.json", "--out", "scratch/curation.json"},
			TimeoutSec: 300,
			Output:     map[string]any{"artifact": "scratch/curation.json", "gate": "exit_code == 0"},
			Routing:    map[string]any{"mode": "manual", "model": "native", "effort": "low"},
		})
		prev = "n01_coleta_ativos"
	}
	for i, step := range in.Steps {
		node := stepToDynamicNode(i+1, slug, step, prev, r)
		nodes = append(nodes, node)
		prev = node.ID
	}
	if len(in.Steps) == 0 {
		nodes = appendFallbackToolNodes(nodes, slug, prev, r)
		prev = nodes[len(nodes)-1].ID
	}
	if nodes[len(nodes)-1].Type != "stop_gate" {
		nodes = append(nodes, stopGateNode("gate_aprovacao", "Aprovação final do operador", prev))
	}
	return nodes
}

func stepToDynamicNode(num int, slug, step, prev string, r *CurationReport) dynamicNode {
	id := fmt.Sprintf("n%02d_%s", num+1, safeStepSlug(step, num))
	lower := strings.ToLower(step)
	deps := nonEmptySlice(prev)
	if isHumanPlatformStep(lower) {
		return stopGateNode(id, step, prev)
	}
	if isVideoMotionStep(lower) && hasVideoMotionContext(r) {
		return dynamicNode{
			ID: id, Name: step, Type: "script", Command: []string{"legoloop", "video-motion", "run"},
			DependsOn: deps, TimeoutSec: 600,
			Output:  map[string]any{"artifact": fmt.Sprintf("scratch/%s.json", id), "gate": "exit_code == 0"},
			Routing: map[string]any{"mode": "manual", "model": "native", "effort": "low"},
		}
	}
	ref := matchStepVaultRef(lower, r, slug)
	return dynamicNode{
		ID: id, Name: step, Peca: ref, Type: "skill", Ref: ref, DependsOn: deps, TimeoutSec: 300,
		Output:  map[string]any{"artifact": fmt.Sprintf("scratch/%s.md", id), "gate": "exit_code == 0"},
		Routing: map[string]any{"mode": "suggested", "model": "claude-3-5-sonnet", "effort": "medium"},
	}
}

func appendFallbackToolNodes(nodes []dynamicNode, slug, prev string, r *CurationReport) []dynamicNode {
	if hasVideoMotionContext(r) {
		n := dynamicNode{
			ID: "n02_execucao_motion", Name: "Execução soberana de edição audiovisual",
			Type: "script", Command: []string{"legoloop", "video-motion", "run"},
			DependsOn: nonEmptySlice(prev), TimeoutSec: 600,
			Output:  map[string]any{"artifact": "scratch/motion.json", "gate": "exit_code == 0"},
			Routing: map[string]any{"mode": "manual", "model": "native", "effort": "low"},
		}
		return append(nodes, n)
	}
	n := dynamicNode{
		ID: "n02_execucao_metodo", Name: "Execução do método com peças soberanas",
		Type: "skill", Ref: slug, DependsOn: nonEmptySlice(prev), TimeoutSec: 300,
		Output:  map[string]any{"artifact": "scratch/execucao.md", "gate": "exit_code == 0"},
		Routing: map[string]any{"mode": "suggested", "model": "claude-3-5-sonnet", "effort": "medium"},
	}
	return append(nodes, n)
}

func stopGateNode(id, name, prev string) dynamicNode {
	return dynamicNode{
		ID: id, Name: name, Type: "stop_gate", DependsOn: nonEmptySlice(prev),
		Output:  map[string]any{"artifact": fmt.Sprintf("scratch/%s.json", id), "gate": "exit_code == 0"},
		Routing: map[string]any{"mode": "manual", "model": "human", "effort": "low"},
	}
}

func isHumanPlatformStep(lower string) bool {
	for _, kw := range []string{"youtube studio", "test & compare", "a-b test", "ab test", "publicar", "upload"} {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

func isVideoMotionStep(lower string) bool {
	for _, kw := range []string{"premiere", "after effects", "capcut", "ffmpeg", "timeline", "motion"} {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

func hasVideoMotionContext(r *CurationReport) bool {
	if r == nil || r.Dossier == nil {
		return false
	}
	for _, tool := range r.Dossier.ToolsIdentified {
		switch strings.ToLower(tool) {
		case "premiere", "after effects", "capcut", "hyperframes", "remotion":
			return true
		}
	}
	return false
}

func matchStepVaultRef(lower string, r *CurationReport, fallback string) string {
	for _, p := range r.MatchedVaultPieces {
		if strings.Contains(lower, "roteir") && strings.Contains(p.Ref, "roteiro") {
			return p.Ref
		}
		if (strings.Contains(lower, "thumbnail") || strings.Contains(lower, "capa")) && strings.Contains(p.Ref, "distribuicao") {
			return p.Ref
		}
	}
	return fallback
}

func safeStepSlug(step string, idx int) string {
	s := sanitizeToSlug(step)
	if len(s) > 22 {
		s = strings.Trim(s[:22], "-")
	}
	if s == "" {
		return fmt.Sprintf("etapa_%d", idx)
	}
	return s
}

func nonEmptySlice(v string) []string {
	if v == "" {
		return nil
	}
	return []string{v}
}

func writeProcessoAuxFiles(processoDir, slug string, nodeIDs []string) error {
	spec := triagem.GerarTriagemPadrao(slug, nodeIDs)
	triagemData, err := json.MarshalIndent(spec, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(processoDir, "triagem.json"), append(triagemData, '\n'), 0o644); err != nil {
		return err
	}
	anti := map[string]any{
		"schema_version": "anticorpos.v1",
		"processo":       slug,
		"globais":        []any{},
		"dominio":        []any{},
	}
	antiData, err := json.MarshalIndent(anti, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(processoDir, "anticorpos.json"), append(antiData, '\n'), 0o644)
}

func buildDynamicRouteJSON(slug string, r *CurationReport, in bundleInsight) string {
	nodes := buildDynamicNodes(slug, r, in)
	routeNodes := make([]map[string]any, 0, len(nodes))
	for _, n := range nodes {
		routeNodes = append(routeNodes, map[string]any{
			"id": n.ID, "type": n.Type, "status": "PENDING", "routing": n.Routing,
		})
	}
	payload := map[string]any{
		"name": slug, "version": "1.0.0", "route_version": "2.2.0", "status": "PENDING", "nodes": routeNodes,
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "{}"
	}
	return string(append(data, '\n'))
}
