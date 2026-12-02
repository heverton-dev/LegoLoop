package runner

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	GatilhoExecutorError = "executor_error"
	GatilhoHTTP429       = "http_429"
	GatilhoTimeout       = "timeout"
	GatilhoGateRepeated  = "gate_repeated"
)

// EventoTelemetria registra ocorrências estruturadas de execução e fallback pelos 4 gatilhos reais.
type EventoTelemetria struct {
	Timestamp string   `json:"timestamp"`
	NodeID    string   `json:"node_id"`
	Harness   string   `json:"harness"`
	Via       string   `json:"via"`
	Model     string   `json:"model"`
	Gatilho   string   `json:"gatilho,omitempty"`
	Sucesso   bool     `json:"sucesso"`
	Notes     []string `json:"notes,omitempty"`
}

// GatilhoValido informa se g pertence aos 4 gatilhos homologados de calibração.
func GatilhoValido(g string) bool {
	switch g {
	case GatilhoExecutorError, GatilhoHTTP429, GatilhoTimeout, GatilhoGateRepeated:
		return true
	default:
		return false
	}
}

// ClassificarGatilho mapeia erro, status e repetição de gate para um dos 4 gatilhos reais.
func ClassificarGatilho(err error, status Status, gateRepetido bool) string {
	if gateRepetido || status == StatusGateFailed {
		return GatilhoGateRepeated
	}
	if status == StatusTimeout || errors.Is(err, context.DeadlineExceeded) {
		return GatilhoTimeout
	}
	if err != nil {
		msg := strings.ToLower(err.Error())
		if strings.Contains(msg, "429") || strings.Contains(msg, "quota") || strings.Contains(msg, "rate limit") {
			return GatilhoHTTP429
		}
		return GatilhoExecutorError
	}
	if status == StatusError {
		return GatilhoExecutorError
	}
	return ""
}

// NovoEventoTelemetria cria um evento estruturado validando o gatilho quando informado.
func NovoEventoTelemetria(nodeID, harness, via, model, gatilho string, sucesso bool, notes ...string) (EventoTelemetria, error) {
	if gatilho != "" && !GatilhoValido(gatilho) {
		return EventoTelemetria{}, fmt.Errorf("telemetria: gatilho inválido %q", gatilho)
	}
	return EventoTelemetria{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		NodeID:    nodeID,
		Harness:   harness,
		Via:       via,
		Model:     model,
		Gatilho:   gatilho,
		Sucesso:   sucesso,
		Notes:     notes,
	}, nil
}

func validarCaminhoTelemetria(path string) error {
	if strings.TrimSpace(path) == "" {
		return errors.New("telemetria: caminho vazio")
	}
	for _, parte := range strings.Split(filepath.ToSlash(path), "/") {
		if parte == ".." {
			return fmt.Errorf("telemetria: caminho fora da fronteira %q", path)
		}
	}
	return nil
}

// GravarEventoTelemetria anexa um EventoTelemetria em formato JSONL no caminho informado.
func GravarEventoTelemetria(path string, ev EventoTelemetria) error {
	if err := validarCaminhoTelemetria(path); err != nil {
		return err
	}
	data, err := json.Marshal(ev)
	if err != nil {
		return fmt.Errorf("telemetria: serializar evento: %w", err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return fmt.Errorf("telemetria: abrir %q: %w", path, err)
	}
	defer f.Close()
	if _, err := f.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("telemetria: gravar %q: %w", path, err)
	}
	return nil
}

// LerEventosTelemetria lê eventos gravados em formato JSONL.
func LerEventosTelemetria(path string) ([]EventoTelemetria, error) {
	if err := validarCaminhoTelemetria(path); err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var eventos []EventoTelemetria
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var ev EventoTelemetria
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			return nil, fmt.Errorf("telemetria: decodificar linha: %w", err)
		}
		eventos = append(eventos, ev)
	}
	return eventos, sc.Err()
}

// FlightRecord consolida a telemetria unificada no padrão OpenTelemetry GenAI (Motor V).
type FlightRecord struct {
	Timestamp          string     `json:"timestamp"`
	PipelineName       string     `json:"pipeline_name"`
	TotalTokens        TokenUsage `json:"total_tokens"`
	NodesPassed        int        `json:"nodes_passed"`
	NodesFailed        int        `json:"nodes_failed"`
	FirstPassYield     float64    `json:"first_pass_yield"`
	ContextUtilization float64    `json:"context_utilization,omitempty"`
}

// SaveFlightRecord grava o relatório de voo em formato JSON indentado no caminho informado.
func (f FlightRecord) SaveFlightRecord(path string) error {
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return fmt.Errorf("flight_record: erro ao serializar json: %w", err)
	}

	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("flight_record: erro ao gravar arquivo %q: %w", path, err)
	}

	return nil
}
