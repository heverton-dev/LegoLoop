package cli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// hashPlanoV5 roda `fabricar plano --dialeto v5` numa raiz nova e devolve o hash dos cinco arquivos gravados,
// com o caminho da raiz trocado por <raiz> (a raiz muda a cada execução).
func hashPlanoV5(t *testing.T) [sha256.Size]byte {
	t.Helper()
	raiz, spec, arq, _ := ambienteFabricarPlanoV5(t, processoDoPlanoV5(5))
	var out, errb bytes.Buffer
	if code := cmdFabricar(context.Background(), argsPlanoV5(raiz, spec, arq, "--json"), Deps{Stdout: &out, Stderr: &errb}); code != 0 {
		t.Fatalf("fabricar plano --dialeto v5 falhou: %d %s", code, errb.String())
	}
	var res fabricarPlanoResult
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	progresso := filepath.Join(raiz, "docs", "progress", "2026-11-21_plan-teste", "progresso.json")
	h := sha256.New()
	for _, p := range []string{res.PlanMarkdownPath, res.RouteJSONPath, res.DagJSONPath, res.DagV5JSONPath, progresso} {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		h.Write([]byte(strings.ReplaceAll(string(b), filepath.ToSlash(raiz), "<raiz>")))
	}
	var soma [sha256.Size]byte
	copy(soma[:], h.Sum(nil))
	return soma
}

func TestFabricarPlanoV5Determinismo(t *testing.T) {
	quer := hashPlanoV5(t)
	for i := 1; i < 20; i++ {
		if got := hashPlanoV5(t); got != quer {
			t.Fatalf("a execução %d divergiu da primeira", i+1)
		}
	}
}
