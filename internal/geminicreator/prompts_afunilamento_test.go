package geminicreator

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCarregarPromptsAfunilamentoValido(t *testing.T) {
	dir := t.TempDir()
	arq := filepath.Join(dir, "prompts_afunilamento.json")
	conteudo := `{
  "schema_version": "prompts_afunilamento.v1",
  "rodadas_padrao": 3,
  "prompts_por_rodada": ["Prompt A", "Prompt B", "Prompt C"],
  "prompts_finais": ["Prompt Final"]
}`
	if err := os.WriteFile(arq, []byte(conteudo), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := CarregarPromptsAfunilamento(arq)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if cfg.RodadasPadrao != 3 || len(cfg.PromptsPorRodada) != 3 || len(cfg.PromptsFinais) != 1 {
		t.Fatalf("config inesperada: %+v", cfg)
	}
}

func TestCarregarPromptsAfunilamentoInvalido(t *testing.T) {
	dir := t.TempDir()
	arq := filepath.Join(dir, "invalido.json")
	if err := os.WriteFile(arq, []byte(`{"rodadas_padrao":1,"desconhecido":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := CarregarPromptsAfunilamento(arq); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava ErrEntradaInvalida, obtido %v", err)
	}
}

func TestDriverChromeUsaPromptsPersonalizadosEFinais(t *testing.T) {
	dir := t.TempDir()
	bastao := filepath.Join(dir, "bastao.md")
	spec := filepath.Join(dir, "spec.md")
	mestre := filepath.Join(dir, "mestre.md")
	for _, p := range []string{bastao, spec, mestre} {
		if err := os.WriteFile(p, []byte("## 0.2\n```text\nPrompt base\n```\n* [ ] App Teste (`studio-teste`)\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	sess := &sessaoCDPFalsa{evalRespostas: []string{
		"OK", "OK_MODO_EXEC", "OK", "PRONTO:resp1",
		"OK", "PRONTO:resp2", "OK", "PRONTO:resp3", "OK", "PRONTO:resp4",
		"OK", "PRONTO:resp5",
	}}
	drv := &DriverChrome{
		IntervaloPoll:  1 * time.Millisecond,
		ConectarSessao: func(_ context.Context) (SessaoCDP, error) { return sess, nil },
	}
	sol := Solicitacao{
		Bastao:               Bastao{Slug: "studio-teste", Nome: "Studio Teste", Prompt: "Prompt base"},
		Arquivos:             []string{bastao, spec, mestre},
		DirSaida:             dir,
		RodadasAprimoramento: 1,
		PromptsPorRodada:     []string{"Ideia Extra", "Aplique Tudo", "Revise Seguranca"},
		PromptsFinais:        []string{"Audite Finais"},
		Timeout:              2 * time.Second,
	}
	res, err := drv.Executar(context.Background(), sol)
	if err != nil {
		t.Fatalf("executar falhou: %v", err)
	}
	if res.RodadasExecutadas != 1 {
		t.Fatalf("esperava 1 rodada executada, obtido %d", res.RodadasExecutadas)
	}
	if len(sess.evalChamadas) < 8 {
		t.Fatalf("esperava envio de prompt base + 3 por rodada + 1 final, obtido %d avaliacoes", len(sess.evalChamadas))
	}
}
