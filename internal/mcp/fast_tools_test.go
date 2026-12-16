package mcp

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestFastBatchSearch(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "alpha.go"), []byte("package demo\n\nfunc SomaTotal(a, b int) int {\n\treturn a + b\n}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "beta.py"), []byte("def calc_media(x, y):\n    return (x + y) / 2\n"), 0644); err != nil {
		t.Fatal(err)
	}

	r := gatewayRouter(t)
	resps := gwServe(t, r, chamadaTool(1, "fast", "batch_search", map[string]any{
		"cwd": dir,
		"queries": []map[string]any{
			{"query": "SomaTotal", "mode": "text"},
			{"query": "def calc_\\w+", "mode": "regex"},
			{"query": "*.py", "mode": "glob"},
		},
	}))

	txt, isErr := textoDe(t, resps[0])
	if isErr {
		t.Fatalf("erro inesperado em batch_search: %s", txt)
	}
	if !strings.Contains(txt, "alpha.go:3:") || !strings.Contains(txt, "beta.py:1:") || !strings.Contains(txt, "beta.py") {
		t.Fatalf("resultado incompleto em batch_search:\n%s", txt)
	}
}

func TestFastQuickOutline(t *testing.T) {
	dir := t.TempDir()
	goPath := filepath.Join(dir, "sample.go")
	pyPath := filepath.Join(dir, "sample.py")
	mdPath := filepath.Join(dir, "README.md")

	if err := os.WriteFile(goPath, []byte("package demo\n\ntype Motor struct{}\n\nfunc (m *Motor) Rodar() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pyPath, []byte("class Runner:\n    pass\n\ndef executar():\n    return 1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mdPath, []byte("# Titulo\n\n## Subsecao\nTexto\n"), 0644); err != nil {
		t.Fatal(err)
	}

	r := gatewayRouter(t)
	resps := gwServe(t, r, chamadaTool(2, "ws", "quick_outline", map[string]any{
		"cwd":   dir,
		"paths": []string{"sample.go", "sample.py", "README.md"},
	}))

	txt, isErr := textoDe(t, resps[0])
	if isErr {
		t.Fatalf("erro inesperado em quick_outline: %s", txt)
	}
	for _, esperado := range []string{"type Motor", "method Rodar", "class Runner", "def executar", "# Titulo", "## Subsecao"} {
		if !strings.Contains(txt, esperado) {
			t.Fatalf("esperava %q em quick_outline, obtido:\n%s", esperado, txt)
		}
	}
}

func TestFastReadSlices(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "notas.txt"), []byte("L1\nL2\nL3\nL4\nL5\n"), 0644); err != nil {
		t.Fatal(err)
	}

	r := gatewayRouter(t)
	resps := gwServe(t, r, chamadaTool(3, "fast", "read_slices", map[string]any{
		"cwd": dir,
		"slices": []map[string]any{
			{"path": "notas.txt", "start_line": 2, "end_line": 4},
		},
	}))

	txt, isErr := textoDe(t, resps[0])
	if isErr {
		t.Fatalf("erro inesperado em read_slices: %s", txt)
	}
	if !strings.Contains(txt, "2: L2") || !strings.Contains(txt, "4: L4") || strings.Contains(txt, "1: L1") {
		t.Fatalf("recorte incorreto em read_slices:\n%s", txt)
	}
}

func TestFastApplyEditsAtomicAndMultiFile(t *testing.T) {
	dir := t.TempDir()
	p1 := filepath.Join(dir, "a.txt")
	p2 := filepath.Join(dir, "b.txt")

	if err := os.WriteFile(p1, []byte("um\ndois\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p2, []byte("tres\nquatro\n"), 0644); err != nil {
		t.Fatal(err)
	}

	r := gatewayRouter(t)
	// Falha no segundo hunk deve abortar sem gravar p1
	resps := gwServe(t, r, chamadaTool(4, "fast", "apply_edits", map[string]any{
		"cwd":         dir,
		"best_effort": false,
		"edits": []map[string]any{
			{"path": "a.txt", "old_text": "um", "new_text": "UM"},
			{"path": "b.txt", "old_text": "inexistente", "new_text": "X"},
		},
	}))
	txt, isErr := textoDe(t, resps[0])
	if !isErr {
		t.Fatalf("esperava erro no rollback atomico, obtido:\n%s", txt)
	}
	rawA, err := os.ReadFile(p1)
	if err != nil {
		t.Fatal(err)
	}
	if string(rawA) != "um\ndois\n" {
		t.Fatalf("a.txt nao deveria ter sido alterado no rollback: %q", string(rawA))
	}

	// Sucesso multi-arquivo
	resps2 := gwServe(t, r, chamadaTool(5, "ws", "apply_edits", map[string]any{
		"cwd": dir,
		"edits": []map[string]any{
			{"path": "a.txt", "old_text": "um", "new_text": "UM"},
			{"path": "b.txt", "old_text": "tres", "new_text": "TRES"},
		},
	}))
	txt2, isErr2 := textoDe(t, resps2[0])
	if isErr2 {
		t.Fatalf("erro inesperado em apply_edits valido: %s", txt2)
	}
	rawA2, _ := os.ReadFile(p1)
	rawB2, _ := os.ReadFile(p2)
	if string(rawA2) != "UM\ndois\n" || string(rawB2) != "TRES\nquatro\n" {
		t.Fatalf("edicoes nao aplicadas corretamente: a=%q b=%q", string(rawA2), string(rawB2))
	}
}

func TestFastRunChecksConcurrent(t *testing.T) {
	dir := t.TempDir()
	okCmd := "echo OK_CHECK"
	failCmd := "exit 3"
	if runtime.GOOS != "windows" {
		okCmd = "printf 'OK_CHECK\\n'"
	}

	r := gatewayRouter(t)
	resps := gwServe(t, r, chamadaTool(6, "fast", "run_checks", map[string]any{
		"cwd":         dir,
		"timeout_sec": 15,
		"commands": []any{
			map[string]any{"name": "passo_ok", "command": okCmd},
			map[string]any{"name": "passo_erro", "command": failCmd},
		},
	}))

	txt, isErr := textoDe(t, resps[0])
	if !isErr {
		t.Fatalf("run_checks deveria marcar isError quando um comando falha, obtido: %s", txt)
	}
	if !strings.Contains(txt, "[PASS] passo_ok (exit=0") || !strings.Contains(txt, "[FAIL] passo_erro (exit=3") {
		t.Fatalf("saida inesperada em run_checks:\n%s", txt)
	}
}
