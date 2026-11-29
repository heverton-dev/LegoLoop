package mcp

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/graduacao"
)

func graduacaoToolDef() map[string]any {
	return map[string]any{
		"name":        "graduacao",
		"description": "Avalia, gradua, reverte ou consulta a graduacao de Stop-Gates de um Processo.",
		"inputSchema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"acao":            map[string]any{"type": "string", "description": "avaliar | graduar | reverter | status"},
				"slug":            map[string]any{"type": "string", "description": "Slug do Processo"},
				"gate_id":         map[string]any{"type": "string", "description": "Identificador do Stop-Gate"},
				"categoria":       map[string]any{"type": "string", "description": "comum | instalacao_dependencias | publicacao_externa"},
				"contrato_hash":   map[string]any{"type": "string"},
				"aprovado_humano": map[string]any{"type": "boolean"},
				"corrigiu":        map[string]any{"type": "boolean"},
				"sombra_concorda": map[string]any{"type": "boolean"},
				"falha_mecanica":  map[string]any{"type": "boolean"},
				"raiz":            map[string]any{"type": "string"},
			},
			"required": []string{"acao", "slug"},
		},
	}
}

func (r *Router) handleGraduacaoTool(id any, nome string, args map[string]any) (JSONRPCResponse, bool) {
	if nome != "graduacao" {
		return JSONRPCResponse{}, false
	}
	raiz := stringArg(args, "raiz")
	if raiz == "" {
		raiz = r.projectDir
	}
	if raiz == "" {
		raiz = "."
	}
	slug := stringArg(args, "slug")
	caminho, err := graduacao.CaminhoRegistro(raiz, slug)
	if err != nil {
		return r.toolCallError(id, err.Error()), true
	}
	return r.executarAcaoGraduacaoMCP(id, filepath.Dir(caminho), args), true
}

func (r *Router) executarAcaoGraduacaoMCP(id any, dir string, args map[string]any) JSONRPCResponse {
	acao := strings.TrimSpace(stringArg(args, "acao"))
	if acao == "status" {
		reg, existe, err := graduacao.CarregarRegistro(nil, dir)
		if err != nil {
			return r.toolCallError(id, err.Error())
		}
		return r.responderGraduacaoJSON(id, map[string]any{
			"existe": existe, "schema_version": reg.Schema, "processo": reg.Processo, "gates": reg.Gates, "recibos": reg.Recibos,
		})
	}
	gateID := stringArg(args, "gate_id")
	if gateID == "" {
		gateID = stringArg(args, "gate")
	}
	switch acao {
	case "avaliar":
		return r.mcpGraduacaoAvaliar(id, dir, gateID, args)
	case string(graduacao.AcaoGraduar), string(graduacao.AcaoReverter):
		est, err := graduacao.PedirComCategoria(context.Background(), dir, gateID, stringArg(args, "categoria"), graduacao.Acao(acao), graduacao.OrigemAgente)
		if err != nil {
			return r.toolCallError(id, err.Error())
		}
		return r.responderGraduacaoJSON(id, est)
	default:
		return r.toolCallError(id, "acao invalida: use avaliar, graduar, reverter ou status")
	}
}

func (r *Router) mcpGraduacaoAvaliar(id any, dir, gateID string, args map[string]any) JSONRPCResponse {
	est, err := graduacao.Avaliar(context.Background(), dir, graduacao.Execucao{
		GateID:         gateID,
		Categoria:      stringArg(args, "categoria"),
		AprovadoHumano: boolArg(args, "aprovado_humano"),
		Corrigiu:       boolArg(args, "corrigiu"),
		SombraConcorda: boolArg(args, "sombra_concorda"),
		FalhaMecanica:  boolArg(args, "falha_mecanica"),
		ContratoHash:   stringArg(args, "contrato_hash"),
	})
	if err != nil {
		return r.toolCallError(id, err.Error())
	}
	return r.responderGraduacaoJSON(id, est)
}

func (r *Router) responderGraduacaoJSON(id any, payload any) JSONRPCResponse {
	b, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return r.toolCallError(id, err.Error())
	}
	return r.toolCallText(id, string(b))
}

func stringArg(args map[string]any, chave string) string {
	v, _ := args[chave].(string)
	return v
}

func boolArg(args map[string]any, chave string) bool {
	v, _ := args[chave].(bool)
	return v
}
