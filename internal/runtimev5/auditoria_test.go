package runtimev5_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/runtimev5"
)

// TestAuditoria prova que a auditoria grava uma linha JSON por nó, com trace_id igual e span_id distinto.
func TestAuditoria(t *testing.T) {
	var saida bytes.Buffer
	a := runtimev5.NovaAuditoria(&saida, "trace-abc")
	for _, id := range []string{"n1", "n2", "n3"} {
		if err := a.Registrar(id, "no_concluido", "ok"); err != nil {
			t.Fatal(err)
		}
	}
	linhas := strings.Split(strings.TrimSpace(saida.String()), "\n")
	if len(linhas) != 3 {
		t.Fatalf("%d linhas, esperado 3", len(linhas))
	}
	spans := map[string]bool{}
	for i, l := range linhas {
		var ev map[string]string
		if err := json.Unmarshal([]byte(l), &ev); err != nil {
			t.Fatalf("linha %d não é JSON: %v", i+1, err)
		}
		if ev["trace_id"] != "trace-abc" || ev["evento"] != "no_concluido" || ev["status"] != "ok" {
			t.Errorf("linha %d com campos errados: %v", i+1, ev)
		}
		if _, err := time.Parse(time.RFC3339Nano, ev["ts"]); err != nil {
			t.Errorf("linha %d com ts inválido: %v", i+1, err)
		}
		spans[ev["span_id"]] = true
	}
	if len(spans) != 3 {
		t.Errorf("%d span_id distintos, esperado 3", len(spans))
	}
}
