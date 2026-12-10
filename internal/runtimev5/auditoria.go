package runtimev5

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"sync"
	"time"
)

// Auditoria grava um evento JSONL por chamada, com trace_id fixo e span_id único por evento.
type Auditoria struct {
	mu      sync.Mutex
	w       io.Writer
	traceID string
	seq     int
}

// NovaAuditoria cria a auditoria que escreve em w com o trace_id dado.
func NovaAuditoria(w io.Writer, traceID string) *Auditoria {
	return &Auditoria{w: w, traceID: traceID}
}

// Registrar grava uma linha JSON com ts, trace_id, span_id, node_id, evento e status.
func (a *Auditoria) Registrar(noID, evento, status string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.seq++
	soma := sha256.Sum256([]byte(fmt.Sprintf("%s:%s:%d", a.traceID, noID, a.seq)))
	linha, err := json.Marshal(map[string]string{
		"ts": time.Now().UTC().Format(time.RFC3339Nano), "trace_id": a.traceID,
		"span_id": hex.EncodeToString(soma[:8]), "node_id": noID, "evento": evento, "status": status,
	})
	if err != nil {
		return fmt.Errorf("runtimev5: serializar evento: %w", err)
	}
	_, err = a.w.Write(append(linha, '\n'))
	return err
}
