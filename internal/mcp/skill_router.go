package mcp

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const skillTopKPadrao = 5

func (r *Router) SetSkills(engine *SkillEngine, root string) {
	r.skills = engine
	r.skillRoot = root
}

func (r *Router) SetProcessoRoots(roots []string) {
	r.processoRoots = append([]string(nil), roots...)
}

func (r *Router) callSkillSearch(id any, args map[string]any) JSONRPCResponse {
	if r.skills == nil {
		return r.toolCallError(id, "Cofre de skills nao configurado.")
	}
	query, _ := args["query"].(string)
	topK := skillTopKPadrao
	if v, ok := args["top_k"].(float64); ok && v >= 1 {
		topK = int(v)
	}
	modo, _ := args["modo"].(string)
	matches := r.skills.SearchModo(query, topK, modo)
	if matches == nil {
		matches = []SkillMatch{}
	}
	data, err := json.Marshal(matches)
	if err != nil {
		return r.toolCallError(id, fmt.Sprintf("falha ao serializar: %v", err))
	}
	return r.toolCallText(id, string(data))
}

func (r *Router) callSkill(id any, args map[string]any) JSONRPCResponse {
	if r.skills == nil {
		return r.toolCallError(id, "Cofre de skills nao configurado.")
	}
	skillID, _ := args["skill_id"].(string)
	item, ok := r.skills.Get(skillID)
	if !ok {
		return r.toolCallError(id, fmt.Sprintf("skill nao encontrada: %s", skillID))
	}
	if item.CorpoPath != "" {
		if !dentroDoCofre(r.skillRoot, item.CorpoPath) {
			return r.toolCallError(id, "caminho da skill fora do cofre")
		}
		body, err := os.ReadFile(item.CorpoPath)
		if err != nil {
			return r.toolCallError(id, fmt.Sprintf("falha ao ler skill %s: %v", skillID, err))
		}
		return r.toolCallText(id, string(body))
	}
	if item.DAGPath != "" && dentroDasRaizes(r.raizesProcessos(), item.DAGPath) {
		return r.toolCallText(id, renderizarResumoProcesso(item))
	}
	return r.toolCallError(id, "caminho da skill fora do cofre")
}

func (r *Router) raizesProcessos() []string {
	raizes := make([]string, 0, 1+len(r.processoRoots))
	if r.skillRoot != "" {
		raizes = append(raizes, r.skillRoot)
	}
	return append(raizes, r.processoRoots...)
}

func dentroDasRaizes(raizes []string, path string) bool {
	for _, root := range raizes {
		if root != "" && dentroDoCofre(root, path) {
			return true
		}
	}
	return false
}

func dentroDoCofre(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func skillToolDefs() []map[string]any {
	return []map[string]any{
		{
			"name":        "skill_search",
			"description": "Busca skills e Processos no cofre por busca hibrida (FTS5/BM25 + cosseno vetorial L2 + telemetria).",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{"type": "string", "description": "Termos de busca"},
					"top_k": map[string]any{"type": "integer", "description": "Maximo de resultados"},
					"modo":  map[string]any{"type": "string", "enum": []string{"hibrido", "bm25", "vetorial"}, "description": "Estrategia de ranqueamento (padrao: hibrido)"},
				},
				"required": []string{"query"},
			},
		},
		{
			"name":        "call_skill",
			"description": "Devolve o texto do SKILL.md de uma skill do cofre.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"skill_id": map[string]any{"type": "string", "description": "Identificador da skill"},
				},
				"required": []string{"skill_id"},
			},
		},
	}
}
