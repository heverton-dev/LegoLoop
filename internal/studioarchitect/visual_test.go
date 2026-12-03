package studioarchitect

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func relatorioWebQAMock(t *testing.T, status, printPng string) string {
	t.Helper()
	rel := filepath.Join(t.TempDir(), "RELATORIO_QA_WEB.json")
	payload := `{"status":"` + status + `","metrics":{"axe":{"critical":0,"serious":0},"scroll":{"1280":false,"390":false},"printSamplePath":"` + filepath.ToSlash(printPng) + `"}}`
	if err := os.WriteFile(rel, []byte(payload), 0o600); err != nil {
		t.Fatal(err)
	}
	return rel
}

func TestExecutarVisualGeraVisualJSONQuandoWebQAPassa(t *testing.T) {
	dest := t.TempDir()
	printSrc := filepath.Join(t.TempDir(), "amostra-print.png")
	_ = os.WriteFile(printSrc, []byte("PNG"), 0o600)
	rel := relatorioWebQAMock(t, "PASSED", printSrc)
	var gotArgs []string
	deps := Deps{
		Servir: func(_ context.Context, _ string) (string, func(), error) {
			return "http://127.0.0.1:49999", func() {}, nil
		},
		Exec: func(_ context.Context, _ string, nome string, args ...string) (Saida, error) {
			gotArgs = append([]string{nome}, args...)
			return Saida{Codigo: 0, Texto: `{"status":"PASSED","jsonPath":"` + filepath.ToSlash(rel) + `"}`}, nil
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
	raw, err := os.ReadFile(filepath.Join(dest, arquivoVisual))
	if err != nil {
		t.Fatal(err)
	}
	var reg visualRegistro
	if err := json.Unmarshal(raw, &reg); err != nil || reg.A11y == nil || *reg.A11y != 0 || reg.Rolagem["1280"] || reg.Rolagem["390"] || len(reg.Rolagem) != 2 {
		t.Fatalf("visual.json sem a11y/rolagem completos: %s", string(raw))
	}
	if _, err := os.Stat(filepath.Join(dest, "amostra-print.png")); err != nil {
		t.Fatalf("amostra-print.png não foi copiada para dest: %v", err)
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
	rel := relatorioWebQAMock(t, "PASSED", "")
	deps := depsGate(t, http.StatusOK)
	deps.Exec = func(_ context.Context, _ string, _ string, _ ...string) (Saida, error) {
		return Saida{Codigo: 0, Texto: `{"status":"PASSED","jsonPath":"` + filepath.ToSlash(rel) + `"}`}, nil
	}
	res, err := RodarGate(context.Background(), Config{Slug: "agenda", Dest: dest}, OpcoesGate{SemVuln: "ok", ComVisual: true}, deps)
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
	rel := relatorioWebQAMock(t, "NEEDS_BASELINE_STOP_GATE", "")
	deps := Deps{
		Servir: func(_ context.Context, _ string) (string, func(), error) {
			return "http://127.0.0.1:49999", func() {}, nil
		},
		Exec: func(_ context.Context, _ string, _ string, _ ...string) (Saida, error) {
			return Saida{Codigo: 2, Texto: `{"status":"NEEDS_BASELINE_STOP_GATE","jsonPath":"` + filepath.ToSlash(rel) + `"}`}, nil
		},
	}
	if err := ExecutarVisual(context.Background(), dest, deps); err != nil {
		t.Fatalf("ExecutarVisual deveria aceitar NEEDS_BASELINE_STOP_GATE em app novo: %v", err)
	}
	if prob := problemaVisual(dest); prob != "" {
		t.Fatalf("visual.json inválido: %s", prob)
	}
}

func TestExecutarVisualFalhaSemMetricasA11yOuRolagem(t *testing.T) {
	dest := t.TempDir()
	deps := Deps{
		Servir: func(_ context.Context, _ string) (string, func(), error) {
			return "http://127.0.0.1:49999", func() {}, nil
		},
		Exec: func(_ context.Context, _ string, _ string, _ ...string) (Saida, error) {
			return Saida{Codigo: 0, Texto: `{"status":"PASSED"}`}, nil
		},
	}
	if err := ExecutarVisual(context.Background(), dest, deps); err == nil {
		t.Fatal("esperava erro quando relatório web-qa não traz métricas a11y/rolagem")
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
