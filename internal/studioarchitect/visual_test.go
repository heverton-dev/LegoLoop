package studioarchitect

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestExecutarVisualGeraVisualJSONQuandoWebQAPassa(t *testing.T) {
	dest := t.TempDir()
	var gotArgs []string
	deps := Deps{
		Servir: func(_ context.Context, _ string) (string, func(), error) {
			return "http://127.0.0.1:49999", func() {}, nil
		},
		Exec: func(_ context.Context, _ string, nome string, args ...string) (Saida, error) {
			gotArgs = append([]string{nome}, args...)
			return Saida{Codigo: 0, Texto: `{"ok":true}`}, nil
		},
	}
	if err := ExecutarVisual(context.Background(), dest, deps); err != nil {
		t.Fatalf("ExecutarVisual falhou: %v", err)
	}
	if !slices.Contains(gotArgs, "web-qa") || !slices.Contains(gotArgs, "http://127.0.0.1:49999") {
		t.Fatalf("argumentos inesperados do web-qa: %v", gotArgs)
	}
	if prob := problemaVisual(dest); prob != "" {
		t.Fatalf("visual.json inválido após ExecutarVisual: %s", prob)
	}
}

func TestExecutarVisualNaoGravaVisualJSONQuandoWebQAFalha(t *testing.T) {
	dest := t.TempDir()
	deps := Deps{
		Servir: func(_ context.Context, _ string) (string, func(), error) {
			return "http://127.0.0.1:49999", func() {}, nil
		},
		Exec: func(_ context.Context, _ string, _ string, _ ...string) (Saida, error) {
			return Saida{Codigo: 1, Texto: "overflow horizontal em 390px"}, nil
		},
	}
	err := ExecutarVisual(context.Background(), dest, deps)
	if err == nil || !strings.Contains(err.Error(), "overflow horizontal") {
		t.Fatalf("esperava erro do web-qa, obteve: %v", err)
	}
	if prob := problemaVisual(dest); prob == "" {
		t.Fatal("não deveria gravar visual.json quando web-qa reprova")
	}
}

func TestRodarGateComVisualExecutaWebQAAntesDosChecks(t *testing.T) {
	dest := projetoGate(t)
	res, err := RodarGate(context.Background(), Config{Slug: "agenda", Dest: dest}, OpcoesGate{SemVuln: "ok", ComVisual: true}, depsGate(t, http.StatusOK))
	if err != nil {
		t.Fatalf("RodarGate com ComVisual deveria aprovar: %v", err)
	}
	for _, c := range res.Checks {
		if c.ID == "visual-1280-390" && c.Status != statusAprovado {
			t.Fatalf("visual-1280-390 deveria estar aprovado (não dispensado): %+v", c)
		}
	}
}

func TestExecutorGoPermiteApenasLegoloopWebQARun(t *testing.T) {
	_, err := ExecutorGo(context.Background(), "", "legoloop", "exec", "x")
	if !errors.Is(err, ErrComandoNegado) {
		t.Fatalf("legoloop exec deveria ser negado: %v", err)
	}
	_, err = ExecutorGo(context.Background(), "", "legoloop", "web-qa", "run", "--help")
	if errors.Is(err, ErrComandoNegado) {
		t.Fatalf("legoloop web-qa run deveria ser permitido pela allowlist: %v", err)
	}
}

func TestExecutarVisualAceitaBaselineInicialSemFalhas(t *testing.T) {
	dest := t.TempDir()
	deps := Deps{
		Servir: func(_ context.Context, _ string) (string, func(), error) {
			return "http://127.0.0.1:49999", func() {}, nil
		},
		Exec: func(_ context.Context, _ string, _ string, _ ...string) (Saida, error) {
			return Saida{Codigo: 2, Texto: `{"status":"NEEDS_BASELINE_STOP_GATE"}`}, nil
		},
	}
	if err := ExecutarVisual(context.Background(), dest, deps); err != nil {
		t.Fatalf("ExecutarVisual deveria aceitar NEEDS_BASELINE_STOP_GATE em app novo: %v", err)
	}
	if prob := problemaVisual(dest); prob != "" {
		t.Fatalf("visual.json inválido: %s", prob)
	}
}

func TestExecutarVisualIncluiFailuresDoRelatorioJSON(t *testing.T) {
	rel := filepath.Join(t.TempDir(), "RELATORIO_QA_WEB.json")
	_ = os.WriteFile(rel, []byte(`{"status":"FAILED","failures":["renderlint: 1 violação(ões) de layout/botão"],"findings":[{"tool":"renderlint","message":"overflow em 375px"}]}`), 0o600)
	deps := Deps{
		Servir: func(_ context.Context, _ string) (string, func(), error) {
			return "http://127.0.0.1:49999", func() {}, nil
		},
		Exec: func(_ context.Context, _ string, _ string, _ ...string) (Saida, error) {
			return Saida{Codigo: 1, Texto: `{"status":"FAILED","jsonPath":` + `"` + filepath.ToSlash(rel) + `"}`}, nil
		},
	}
	err := ExecutarVisual(context.Background(), t.TempDir(), deps)
	if err == nil || !strings.Contains(err.Error(), "renderlint: 1 violação") || !strings.Contains(err.Error(), "overflow em 375px") {
		t.Fatalf("esperava detalhes do relatório JSON no erro, obteve: %v", err)
	}
}
