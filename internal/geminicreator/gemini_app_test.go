package geminicreator

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDriverGeminiAppProcessoCompleto(t *testing.T) {
	dir := t.TempDir()
	fakeExe := filepath.Join(dir, "Gemini.exe")
	if err := os.WriteFile(fakeExe, []byte("exe"), 0o600); err != nil {
		t.Fatalf("criar fake exe: %v", err)
	}
	var scriptRecebido string
	drv := &DriverGeminiApp{
		CaminhoExe: fakeExe,
		ExecutarPS: func(_ context.Context, script string, _ []string) (string, error) {
			scriptRecebido = script
			return "STATUS:OK\nRESPOSTA:App Studio Terminal gerado via Gemini.exe", nil
		},
	}
	sol := Solicitacao{
		Alvo:     AlvoGeminiApp,
		Bastao:   Bastao{Slug: "studio-terminal", Nome: "Studio Terminal", Prompt: "Criar Studio Terminal"},
		Arquivos: []string{"a.md", "b.md", "c.md"},
		DirSaida: dir,
		Timeout:  2 * time.Second,
	}
	res, err := drv.Executar(context.Background(), sol)
	if err != nil {
		t.Fatalf("esperava sucesso, obteve: %v", err)
	}
	if res.Status != "sucesso" || !strings.Contains(scriptRecebido, "UIAutomationClient") {
		t.Fatalf("resultado ou script invalido: res=%+v", res)
	}
	dados, err := os.ReadFile(filepath.Join(dir, "studio-terminal-resposta.md"))
	if err != nil || !strings.Contains(string(dados), "Gemini.exe") {
		t.Fatalf("resposta nao gravada: err=%v dados=%q", err, string(dados))
	}
}

func TestDriverGeminiAppAusenteEBloqueado(t *testing.T) {
	drvAusente := &DriverGeminiApp{CaminhoExe: filepath.Join(t.TempDir(), "nao_existe.exe")}
	sol := Solicitacao{
		Alvo:     AlvoGeminiApp,
		Bastao:   Bastao{Slug: "studio-terminal", Prompt: "Criar"},
		Arquivos: []string{"a.md", "b.md", "c.md"},
		DirSaida: t.TempDir(),
		Timeout:  1 * time.Second,
	}
	if _, err := drvAusente.Executar(context.Background(), sol); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava ErrEntradaInvalida para exe ausente, obteve: %v", err)
	}

	fakeExe := filepath.Join(t.TempDir(), "Gemini.exe")
	_ = os.WriteFile(fakeExe, []byte("exe"), 0o600)
	drvBloq := &DriverGeminiApp{
		CaminhoExe: fakeExe,
		ExecutarPS: func(_ context.Context, _ string, _ []string) (string, error) {
			return "STATUS:BLOQUEADO", nil
		},
	}
	if _, err := drvBloq.Executar(context.Background(), sol); !errors.Is(err, ErrSessaoBloqueada) {
		t.Fatalf("esperava ErrSessaoBloqueada, obteve: %v", err)
	}

	drvTimeout := &DriverGeminiApp{
		CaminhoExe: fakeExe,
		ExecutarPS: func(_ context.Context, _ string, _ []string) (string, error) {
			return "STATUS:TIMEOUT", nil
		},
	}
	if _, err := drvTimeout.Executar(context.Background(), sol); !errors.Is(err, ErrTimeoutGeracao) {
		t.Fatalf("esperava ErrTimeoutGeracao, obteve: %v", err)
	}
}
