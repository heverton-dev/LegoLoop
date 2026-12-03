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
	ContextIn  []string       `json:"context_in,omitempty"`
	ContextOut []string       `json:"context_out,omitempty"`
	TimeoutSec int            `json:"timeout_sec,omitempty"`
	Output     map[string]any `json:"output"`
	Routing    map[string]any `json:"routing"`
}

func buildDynamicDAG(slug, name string, r *CurationReport, in bundleInsight) ([]byte, []dynamicNode, error) {
	nodes := buildDynamicNodes(slug, r, in)
	payload := dynamicDAG{Name: name, Version: "1.0.0", Nodes: nodes}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return nil, nil, err
	}
	return append(data, '\n'), nodes, nil
}

func buildDynamicNodes(slug string, r *CurationReport, in bundleInsight) []dynamicNode {
	var nodes []dynamicNode
	prev, prevArt := "", ""
	if len(r.ExternalLinks) > 0 || len(r.MatchedVaultPieces) > 0 {
		art := "scratch/curation.json"
		nodes = append(nodes, dynamicNode{
			ID: "n01_coleta_ativos", Name: "Curadoria de ativos e peças do Cofre",
			Type: "script", Command: []string{"legoloop", "video-rea", "curate", "--dossier", "dossier.json", "--out", art},
			ContextIn: []string{"dossier.json"}, ContextOut: []string{art}, TimeoutSec: 300,
			Output:  map[string]any{"artifact": art, "gate": "exit_code == 0"},
			Routing: map[string]any{"mode": "manual", "model": "native", "effort": "low"},
		})
		prev, prevArt = "n01_coleta_ativos", art
	}
	for i, step := range in.Steps {
		node := stepToDynamicNode(i+1, slug, step, prev, prevArt, r)
		nodes = append(nodes, node)
		prev = node.ID
		if art, ok := node.Output["artifact"].(string); ok {
			prevArt = art
		}
	}
	if len(in.Steps) == 0 {
		nodes = appendFallbackToolNodes(nodes, slug, prev, prevArt, r)
		last := nodes[len(nodes)-1]
		prev = last.ID
		if art, ok := last.Output["artifact"].(string); ok {
			prevArt = art
		}
	}
	if nodes[len(nodes)-1].Type != "stop_gate" {
		nodes = append(nodes, stopGateNode("gate_aprovacao", "Revisão e aprovação final das entregas", prev, prevArt))
	}
	return nodes
}

func stepToDynamicNode(num int, slug, step, prev, prevArt string, r *CurationReport) dynamicNode {
	id := fmt.Sprintf("n%02d_%s", num+1, safeStepSlug(step, num))
	lower := strings.ToLower(step)
	ctxIn := buildStepContextIn(prevArt)
	if isVideoMotionStep(lower) && hasVideoMotionContext(r) {
		art := fmt.Sprintf("scratch/%s.json", id)
		return dynamicNode{
			ID: id, Name: step, Type: "script", Command: []string{"legoloop", "video-motion", "run"},
			DependsOn: nonEmptySlice(prev), ContextIn: ctxIn, ContextOut: []string{art}, TimeoutSec: 600,
			Output:  map[string]any{"artifact": art, "gate": "exit_code == 0"},
			Routing: map[string]any{"mode": "manual", "model": "native", "effort": "low"},
		}
	}
	art := fmt.Sprintf("scratch/%s.md", id)
	peca := matchStepVaultRef(lower, r, slug)
	return dynamicNode{
		ID: id, Name: step, Peca: peca, Type: "skill", Ref: id,
		DependsOn: nonEmptySlice(prev), ContextIn: ctxIn, ContextOut: []string{art}, TimeoutSec: 300,
		Output: map[string]any{
			"artifact": art,
			"gate":     fmt.Sprintf("file_exists('%s') && word_count('%s') >= 60 && !has_pattern('%s', '\\{\\{')", art, art, art),
		},
		Routing: defaultSkillRouting(),
	}
}

func appendFallbackToolNodes(nodes []dynamicNode, slug, prev, prevArt string, r *CurationReport) []dynamicNode {
	ctxIn := buildStepContextIn(prevArt)
	if hasVideoMotionContext(r) {
		art := "scratch/n02_execucao_motion.json"
		return append(nodes, dynamicNode{
			ID: "n02_execucao_motion", Name: "Execução soberana de edição audiovisual",
			Type: "script", Command: []string{"legoloop", "video-motion", "run"},
			DependsOn: nonEmptySlice(prev), ContextIn: ctxIn, ContextOut: []string{art}, TimeoutSec: 600,
			Output:  map[string]any{"artifact": art, "gate": "exit_code == 0"},
			Routing: map[string]any{"mode": "manual", "model": "native", "effort": "low"},
		})
	}
	art := "scratch/n02_execucao_metodo.md"
	return append(nodes, dynamicNode{
		ID: "n02_execucao_metodo", Name: "Execução do método com peças soberanas",
		Peca: slug, Type: "skill", Ref: "n02_execucao_metodo",
		DependsOn: nonEmptySlice(prev), ContextIn: ctxIn, ContextOut: []string{art}, TimeoutSec: 300,
		Output: map[string]any{
			"artifact": art,
			"gate":     fmt.Sprintf("file_exists('%s') && word_count('%s') >= 60 && !has_pattern('%s', '\\{\\{')", art, art, art),
		},
		Routing: defaultSkillRouting(),
	})
}

func defaultSkillRouting() map[string]any {
	return map[string]any{
		"mode":     "suggested",
		"model":    "t-chat-128k",
		"fallback": "sonnet",
		"effort":   "high",
	}
}

func buildStepContextIn(prevArt string) []string {
	out := []string{"scratch/briefing_metodo.md", "curation.json"}
	if prevArt != "" && prevArt != "scratch/curation.json" {
		out = append(out, prevArt)
	}
	return out
}

func stopGateNode(id, name, prev, prevArt string) dynamicNode {
	art := fmt.Sprintf("scratch/%s.json", id)
	return dynamicNode{
		ID: id, Name: name, Type: "stop_gate",
		DependsOn: nonEmptySlice(prev), ContextIn: buildStepContextIn(prevArt), ContextOut: []string{art},
		Output:  map[string]any{"artifact": art, "gate": "exit_code == 0"},
		Routing: map[string]any{"mode": "manual", "model": "human", "effort": "low"},
	}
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

func writeProcessoAuxFiles(processoDir, slug string, nodes []dynamicNode) error {
	nodeIDs := make([]string, 0, len(nodes))
	for _, n := range nodes {
		nodeIDs = append(nodeIDs, n.ID)
	}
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
