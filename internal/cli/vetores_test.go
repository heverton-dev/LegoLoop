package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/vetores"
)

func TestVetoresCLICicloCompleto(t *testing.T) {
	root := t.TempDir()
	skillDir := filepath.Join(root, "skills", "demo-svg")
	procDir := filepath.Join(root, "processos")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(procDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("# Demo SVG\nGera animacoes vetoriais scene_ir em camadas identificadas.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(procDir, "audio-qc.processo.json"), []byte(`{"id":"audio-qc","title":"Controle Audio LUFS","steps":["lufs","ducking"]}`), 0o644); err != nil {
		t.Fatal(err)
	}

	dbPath := filepath.Join(root, "vetores.db")
	run := func(args ...string) (int, string, string) {
		var out, errBuf bytes.Buffer
		d := Deps{Stdout: &out, Stderr: &errBuf}
		code := cmdVetores(context.Background(), args, d)
		return code, out.String(), errBuf.String()
	}

	if code, out, errStr := run("indexar", "--db", dbPath, "--raiz", root, "--json"); code != 0 {
		t.Fatalf("indexar falhou (%d): out=%s err=%s", code, out, errStr)
	}
	code, out, errStr := run("buscar", "--db", dbPath, "--q", "camadas vetoriais animacoes", "--top-k", "2", "--json")
	if code != 0 {
		t.Fatalf("buscar falhou (%d): err=%s", code, errStr)
	}
	var hits []vetores.BuscaHit
	if err := json.Unmarshal([]byte(out), &hits); err != nil || len(hits) == 0 || hits[0].ID != "skill:demo-svg" {
		t.Fatalf("esperado skill:demo-svg em #1, got out=%s err=%v", out, err)
	}

	if code, _, errStr := run("cluster", "--db", dbPath, "--k", "2", "--json"); code != 0 {
		t.Fatalf("cluster falhou (%d): err=%s", code, errStr)
	}
	if code, _, errStr := run("telemetria", "--db", dbPath, "--target", "skill:demo-svg", "--qc", "0.98", "--ok=true", "--json"); code != 0 {
		t.Fatalf("telemetria falhou (%d): err=%s", code, errStr)
	}
	code, out, errStr = run("status", "--db", dbPath, "--json")
	if code != 0 {
		t.Fatalf("status falhou (%d): err=%s", code, errStr)
	}
	var st map[string]any
	if err := json.Unmarshal([]byte(out), &st); err != nil || st["documents"].(float64) < 2 || st["telemetry_count"].(float64) < 1 {
		t.Fatalf("status inesperado: %s (err=%v)", out, err)
	}
}
