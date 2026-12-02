package geminicreator

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func configCorrecoes(t *testing.T) Config {
	t.Helper()
	cfg := entradasDryRun(t)
	cfg.DryRun = false
	cfg.Alvo = AlvoChrome
	cfg.RodadasAprimoramento = -1
	cfg.Correcoes = filepath.Join(filepath.Dir(cfg.Spec), "CORRECOES_agenda.md")
	if err := os.WriteFile(cfg.Correcoes, []byte("- uiux/contraste\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return cfg
}

func escreverPromptsAfunilamento(t *testing.T, dir string) string {
	t.Helper()
	cam := filepath.Join(dir, "prompts.json")
	if err := os.WriteFile(cam, []byte(`{"rodadas_padrao":2,"prompts_por_rodada":["a"],"prompts_finais":["f"]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	return cam
}

// AC-E06.9: --correcoes entra como quarto anexo, por último, com 0 rodadas e prompt de correção.
func TestExecutarCorrecoesViraOQuartoAnexoComZeroRodadas(t *testing.T) {
	cfg := configCorrecoes(t)
	bastao := filepath.Join(filepath.Dir(cfg.Spec), "bastao.md")
	conteudo := "# Bastão\n## 0.2 Prompt\n```\n- Nome visível: Agenda\n- Slug: agenda\n```\n"
	if err := os.WriteFile(bastao, []byte(conteudo), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg.Bastao = bastao
	cfg.PromptsAfunilamento = escreverPromptsAfunilamento(t, filepath.Dir(cfg.Spec))
	drv := &driverFalso{}
	if _, err := Executar(context.Background(), cfg, drv); err != nil {
		t.Fatal(err)
	}
	sol := drv.chamadas[0]
	if len(sol.Arquivos) != 4 || sol.Arquivos[3] != cfg.Correcoes {
		t.Fatalf("arquivos: %v", sol.Arquivos)
	}
	if sol.RodadasAprimoramento != 0 || len(sol.GruposPrompts) != 0 || len(sol.PromptsPorRodada) != 0 {
		t.Fatalf("rodadas=%d grupos=%v", sol.RodadasAprimoramento, sol.GruposPrompts)
	}
	if !strings.Contains(sol.Bastao.Prompt, "CORRECOES_agenda.md") || !strings.Contains(sol.Bastao.Prompt, "zip completo") {
		t.Fatalf("prompt de correção: %q", sol.Bastao.Prompt)
	}
}

func TestExecutarCorrecoesSemBastaoUsaTresArquivos(t *testing.T) {
	cfg := configCorrecoes(t)
	drv := &driverFalso{}
	if _, err := Executar(context.Background(), cfg, drv); err != nil {
		t.Fatal(err)
	}
	if n := len(drv.chamadas[0].Arquivos); n != 3 || drv.chamadas[0].Arquivos[2] != cfg.Correcoes {
		t.Fatalf("arquivos: %v", drv.chamadas[0].Arquivos)
	}
}

func TestExecutarCorrecoesComRodadasExplicitasMantemOAfunilamento(t *testing.T) {
	cfg := configCorrecoes(t)
	cfg.RodadasAprimoramento = 3
	cfg.PromptsAfunilamento = escreverPromptsAfunilamento(t, filepath.Dir(cfg.Spec))
	drv := &driverFalso{}
	if _, err := Executar(context.Background(), cfg, drv); err != nil {
		t.Fatal(err)
	}
	if drv.chamadas[0].RodadasAprimoramento != 3 {
		t.Fatalf("rodadas explícitas: %d", drv.chamadas[0].RodadasAprimoramento)
	}
}

func TestExecutarCorrecoesAusenteFalhaAntesDoDriver(t *testing.T) {
	cfg := configCorrecoes(t)
	cfg.Correcoes = filepath.Join(t.TempDir(), "nao-existe.md")
	drv := &driverFalso{}
	_, err := Executar(context.Background(), cfg, drv)
	if !errors.Is(err, ErrEntradaInvalida) || len(drv.chamadas) != 0 {
		t.Fatalf("err=%v chamadas=%d", err, len(drv.chamadas))
	}
}

func TestExecutarSemCorrecoesMantemOPromptEOsArquivos(t *testing.T) {
	cfg := entradasDryRun(t)
	cfg.DryRun, cfg.Alvo, cfg.RodadasAprimoramento = false, AlvoChrome, 0
	drv := &driverFalso{}
	if _, err := Executar(context.Background(), cfg, drv); err != nil {
		t.Fatal(err)
	}
	if len(drv.chamadas[0].Arquivos) != 2 || strings.Contains(drv.chamadas[0].Bastao.Prompt, "CORRECOES") {
		t.Fatalf("regressão: %+v", drv.chamadas[0])
	}
}
