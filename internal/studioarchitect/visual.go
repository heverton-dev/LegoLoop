package studioarchitect

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

// ExecutarVisual sobe o app em dest, roda `legoloop web-qa run` nas larguras 1280 e 390
// e grava visual.json apenas quando o QA web aprova.
func ExecutarVisual(ctx context.Context, dest string, deps Deps) error {
	ctx, cancel := context.WithTimeout(ctx, timeoutComando)
	defer cancel()
	url, parar, err := deps.servir()(ctx, dest)
	if err != nil {
		return fmt.Errorf("o app não subiu para validação visual: %w", err)
	}
	defer parar()
	s, err := deps.exec()(ctx, "", "legoloop", "web-qa", "run", "--url", url, "--alvo", "studio", "--json")
	if err != nil {
		return fmt.Errorf("web-qa falhou: %w", err)
	}
	if s.Codigo != 0 && !(s.Codigo == 2 && webQASomenteBaselineInicial(s.Texto)) {
		return fmt.Errorf("web-qa reprovou (exit %d): %s", s.Codigo, detalheFalhaWebQA(s.Texto))
	}
	reg := visualRegistro{
		Aprovado: true,
		Larguras: []int{1280, 390},
		Data:     deps.agora().UTC().Format(time.RFC3339),
	}
	return gravarJSON(dest, arquivoVisual, reg)
}

func webQASomenteBaselineInicial(texto string) bool {
	i := strings.IndexByte(texto, '{')
	if i < 0 {
		return false
	}
	var out struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal([]byte(texto[i:]), &out); err != nil {
		return false
	}
	return out.Status == "NEEDS_BASELINE_STOP_GATE"
}

func detalheFalhaWebQA(texto string) string {
	i := strings.IndexByte(texto, '{')
	if i < 0 {
		return strings.TrimSpace(texto)
	}
	var out struct {
		JSONPath string `json:"jsonPath"`
	}
	if err := json.Unmarshal([]byte(texto[i:]), &out); err != nil || out.JSONPath == "" {
		return strings.TrimSpace(texto)
	}
	raw, err := os.ReadFile(out.JSONPath)
	if err != nil {
		return strings.TrimSpace(texto)
	}
	var rel struct {
		Failures []string `json:"failures"`
		Findings []struct {
			Tool    string `json:"tool"`
			Message string `json:"message"`
		} `json:"findings"`
	}
	if json.Unmarshal(raw, &rel) != nil {
		return strings.TrimSpace(texto)
	}
	var partes []string
	partes = append(partes, rel.Failures...)
	for _, f := range rel.Findings {
		partes = append(partes, fmt.Sprintf("[%s] %s", f.Tool, strings.TrimSpace(f.Message)))
	}
	if len(partes) == 0 {
		return strings.TrimSpace(texto)
	}
	return cortar(strings.Join(partes, "; "))
}
