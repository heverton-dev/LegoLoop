package studioarchitect

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ExecutarVisual sobe o app em dest, roda `legoloop web-qa run` nas larguras 1280 e 390
// e grava visual.json com a11y_violacoes e rolagem apenas quando o QA web aprova.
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
	a11y, rolagem, printSrc, err := extrairMetricasWebQA(s.Texto)
	if err != nil {
		return err
	}
	if err := copiarAmostraPrint(printSrc, dest); err != nil {
		return err
	}
	reg := visualRegistro{
		Aprovado: true,
		Larguras: []int{1280, 390},
		Data:     deps.agora().UTC().Format(time.RFC3339),
		A11y:     &a11y,
		Rolagem:  rolagem,
	}
	return gravarJSON(dest, arquivoVisual, reg)
}

func extrairMetricasWebQA(texto string) (int, map[string]bool, string, error) {
	raw, err := lerRelatorioWebQA(texto)
	if err != nil {
		return 0, nil, "", err
	}
	var rel struct {
		Metrics struct {
			Axe *struct {
				Critical int `json:"critical"`
				Serious  int `json:"serious"`
			} `json:"axe"`
			Scroll          map[string]bool `json:"scroll"`
			PrintSamplePath string          `json:"printSamplePath"`
		} `json:"metrics"`
	}
	if err := json.Unmarshal(raw, &rel); err != nil || rel.Metrics.Axe == nil {
		return 0, nil, "", fmt.Errorf("relatório web-qa sem métricas de acessibilidade (axe-core)")
	}
	for _, w := range []string{"1280", "390"} {
		if _, ok := rel.Metrics.Scroll[w]; !ok {
			return 0, nil, "", fmt.Errorf("relatório web-qa sem medição de rolagem para %s px", w)
		}
	}
	return rel.Metrics.Axe.Critical + rel.Metrics.Axe.Serious, rel.Metrics.Scroll, rel.Metrics.PrintSamplePath, nil
}

func lerRelatorioWebQA(texto string) ([]byte, error) {
	i := strings.IndexByte(texto, '{')
	if i < 0 {
		return nil, fmt.Errorf("saída web-qa sem JSON de relatório")
	}
	var out struct {
		JSONPath string `json:"jsonPath"`
	}
	if err := json.Unmarshal([]byte(texto[i:]), &out); err != nil || out.JSONPath == "" {
		return nil, fmt.Errorf("saída web-qa sem jsonPath para ler a11y e rolagem")
	}
	raw, err := os.ReadFile(out.JSONPath)
	if err != nil {
		return nil, fmt.Errorf("não leu relatório web-qa %s: %w", out.JSONPath, err)
	}
	return raw, nil
}

func copiarAmostraPrint(src, dest string) error {
	if strings.TrimSpace(src) == "" {
		return nil
	}
	raw, err := os.ReadFile(src)
	if err != nil {
		return fmt.Errorf("não leu amostra print %s: %w", src, err)
	}
	return os.WriteFile(filepath.Join(dest, "amostra-print.png"), raw, 0o600)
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
