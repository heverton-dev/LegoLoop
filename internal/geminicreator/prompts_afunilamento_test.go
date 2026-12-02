package geminicreator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func intPtr(v int) *int { return &v }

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
	if cfg.PromptsPorRodada[0].Prompt != "Prompt A" || cfg.PromptsFinais[0].Prompt != "Prompt Final" {
		t.Fatalf("itens inesperados: %+v", cfg)
	}
}

func TestCarregarPromptsAfunilamentoV2ComGruposEIteracoes(t *testing.T) {
	dir := t.TempDir()
	arq := filepath.Join(dir, "prompts_v2.json")
	conteudo := `{
  "schema_version": "prompts_afunilamento.v2",
  "rodadas_padrao": 2,
  "prompts": [
    {
      "nome": "prompt 1",
      "rodadas": 3,
      "prompts_por_rodada": [
        "Prompt 1A",
        {"prompt": "Prompt 1B", "iteracoes": 2}
      ],
      "prompts_finais": [
        {"prompt": "Final 1", "rodadas": 2}
      ]
    },
    {
      "nome": "prompt 2",
      "rodadas": null,
      "prompts_por_rodada": ["Prompt 2A"],
      "prompts_finais": ["Final 2"]
    },
    {
      "nome": "prompt 3",
      "prompt": "Base 3",
      "rodadas": ""
    },
    {
      "nome": "prompt 4",
      "prompt": "Base 4",
      "rodadas": 0,
      "prompts_finais": ["Final 4"]
    },
    "Prompt direto 5"
  ]
}`
	if err := os.WriteFile(arq, []byte(conteudo), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := CarregarPromptsAfunilamento(arq)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if cfg.RodadasPadrao != 2 || len(cfg.Prompts) != 5 {
		t.Fatalf("config inesperada: %+v", cfg)
	}
	b0 := cfg.Prompts[0]
	if b0.Rodadas == nil || *b0.Rodadas != 3 || len(b0.PromptsPorRodada) != 2 || *b0.PromptsPorRodada[1].Iteracoes != 2 {
		t.Fatalf("grupo 0 inesperado: %+v", b0)
	}
	if *b0.PromptsFinais[0].Iteracoes != 2 {
		t.Fatalf("final do grupo 0 inesperado: %+v", b0.PromptsFinais)
	}
	if cfg.Prompts[1].Rodadas != nil || cfg.Prompts[2].Rodadas != nil {
		t.Fatalf("rodadas em branco deveriam ficar nil para herdar padrao: %+v / %+v", cfg.Prompts[1], cfg.Prompts[2])
	}
	if cfg.Prompts[3].Rodadas == nil || *cfg.Prompts[3].Rodadas != 0 {
		t.Fatalf("rodadas 0 explicito deveria ser preservado: %+v", cfg.Prompts[3])
	}
	if cfg.Prompts[4].Prompt != "Prompt direto 5" || cfg.Prompts[4].Rodadas != nil {
		t.Fatalf("grupo 4 string simples inesperado: %+v", cfg.Prompts[4])
	}
}

func TestCarregarPromptsAfunilamentoInvalido(t *testing.T) {
	dir := t.TempDir()
	casos := []struct {
		nome string
		json string
	}{
		{"campo_desconhecido", `{"rodadas_padrao":1,"desconhecido":true}`},
		{"schema_invalido", `{"schema_version":"prompts_afunilamento.v99","rodadas_padrao":1}`},
		{"rodadas_padrao_negativa", `{"rodadas_padrao":-1}`},
		{"grupo_vazio", `{"rodadas_padrao":2,"prompts":[{"nome":"vazio"}]}`},
		{"grupo_rodada_negativa", `{"rodadas_padrao":2,"prompts":[{"prompt":"ok","rodadas":-1}]}`},
		{"grupo_rodada_invalida", `{"rodadas_padrao":2,"prompts":[{"prompt":"ok","rodadas":"abc"}]}`},
		{"grupo_tipo_invalido", `{"rodadas_padrao":2,"prompts":[123]}`},
		{"grupo_campo_extra", `{"rodadas_padrao":2,"prompts":[{"prompt":"ok","extra":1}]}`},
		{"item_prompt_vazio", `{"rodadas_padrao":2,"prompts_por_rodada":[{"prompt":"  "}]}`},
		{"item_ambos_iteracoes_rodadas", `{"rodadas_padrao":2,"prompts_por_rodada":[{"prompt":"ok","iteracoes":1,"rodadas":2}]}`},
		{"item_iteracao_negativa", `{"rodadas_padrao":2,"prompts_por_rodada":[{"prompt":"ok","iteracoes":-1}]}`},
		{"item_tipo_invalido", `{"rodadas_padrao":2,"prompts_por_rodada":[123]}`},
		{"item_campo_extra", `{"rodadas_padrao":2,"prompts_por_rodada":[{"prompt":"ok","extra":true}]}`},
	}
	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			arq := filepath.Join(dir, tc.nome+".json")
			if err := os.WriteFile(arq, []byte(tc.json), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := CarregarPromptsAfunilamento(arq); !errors.Is(err, ErrEntradaInvalida) {
				t.Fatalf("%s: esperava ErrEntradaInvalida, obtido %v", tc.nome, err)
			}
		})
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

func TestDriverChromeVariosGruposRodadasVariaveisEHeranca(t *testing.T) {
	dir := t.TempDir()
	respostas := []string{"OK", "OK_MODO_EXEC", "OK", "PRONTO:base"}
	// Grupo 1: 2 rodadas x (1 P1A + 2 P1B = 3) + 1 F1 = 7 envios
	// Grupo 2: herda 1 rodada x (1 Intro2 + 1 P2A + 2 F2) = 4 envios
	// Grupo 3: 0 rodadas x (1 Intro3 + 1 F3) = 2 envios
	// Grupo 4: direto 2 rodadas = 2 envios
	// Total follow-ups = 15 (cada envio gera OK + PRONTO)
	for i := 0; i < 15; i++ {
		respostas = append(respostas, "OK", fmt.Sprintf("PRONTO:ok-%d", i))
	}
	sess := &sessaoCDPFalsa{evalRespostas: respostas}
	drv := &DriverChrome{
		IntervaloPoll:  1 * time.Millisecond,
		ConectarSessao: func(_ context.Context) (SessaoCDP, error) { return sess, nil },
	}
	sol := Solicitacao{
		Bastao:               Bastao{Slug: "studio-multi", Nome: "Studio Multi", Prompt: "Prompt base"},
		Arquivos:             []string{"a.md", "b.md"},
		DirSaida:             dir,
		RodadasAprimoramento: 1,
		GruposPrompts: []GrupoPrompt{
			{
				Nome:    "prompt 1",
				Rodadas: intPtr(2),
				PromptsPorRodada: []ItemPrompt{
					{Prompt: "P1A"},
					{Prompt: "P1B", Iteracoes: intPtr(2)},
				},
				PromptsFinais: []ItemPrompt{{Prompt: "F1"}},
			},
			{
				Nome:             "prompt 2",
				Prompt:           "Intro2",
				Rodadas:          nil,
				PromptsPorRodada: []ItemPrompt{{Prompt: "P2A"}},
				PromptsFinais:    []ItemPrompt{{Prompt: "F2", Iteracoes: intPtr(2)}},
			},
			{
				Nome:          "prompt 3",
				Prompt:        "Intro3",
				Rodadas:       intPtr(0),
				PromptsFinais: []ItemPrompt{{Prompt: "F3"}},
			},
			{
				Nome:    "prompt 4",
				Prompt:  "Direto4",
				Rodadas: intPtr(2),
			},
		},
		Timeout: 2 * time.Second,
	}
	res, err := drv.Executar(context.Background(), sol)
	if err != nil {
		t.Fatalf("executar multi-grupos falhou: %v", err)
	}
	if res.RodadasExecutadas != 5 {
		t.Fatalf("esperava 5 rodadas executadas (2+1+0+2), obtido %d", res.RodadasExecutadas)
	}
	esperados := []string{
		"P1A", "P1B", "P1B",
		"P1A", "P1B", "P1B",
		"F1",
		"Intro2", "P2A", "F2", "F2",
		"Intro3", "F3",
		"Direto4", "Direto4",
	}
	enviados := extrairFollowUpsEnviados(sess.evalChamadas)
	if len(enviados) != len(esperados) {
		t.Fatalf("esperava %d follow-ups, obtido %d: %v", len(esperados), len(enviados), enviados)
	}
	for i, esp := range esperados {
		if !strings.Contains(enviados[i], esp) {
			t.Fatalf("follow-up %d: esperava conter %q, obtido %q", i, esp, enviados[i])
		}
	}
}

func extrairFollowUpsEnviados(chamadas []string) []string {
	const marca = `document.execCommand("insertText", false, `
	var out []string
	for _, c := range chamadas {
		if strings.Contains(c, "Prompt base") {
			continue
		}
		if idx := strings.Index(c, marca); idx >= 0 {
			rest := c[idx+len(marca):]
			if end := strings.Index(rest, ");"); end >= 0 {
				var s string
				if json.Unmarshal([]byte(rest[:end]), &s) == nil {
					out = append(out, s)
				}
			}
		}
	}
	return out
}

func TestAplicarPromptsAfunilamentoV2ERunner(t *testing.T) {
	dir := t.TempDir()
	spec := filepath.Join(dir, "spec_01_app.md")
	mestre := filepath.Join(dir, "mestre.md")
	arqPrompts := filepath.Join(dir, "prompts.json")
	_ = os.WriteFile(spec, []byte("# App 1 (`app-1`)"), 0o600)
	_ = os.WriteFile(mestre, []byte("# Mestre"), 0o600)
	_ = os.WriteFile(arqPrompts, []byte(`{
  "schema_version": "prompts_afunilamento.v2",
  "rodadas_padrao": 3,
  "prompts_por_rodada": ["PadraoRaiz"],
  "prompts_finais": ["FinalRaiz"],
  "prompts": [
    {"nome": "p1", "rodadas": "4"},
    {"nome": "p2", "rodadas": 5, "prompts_por_rodada": ["B"], "prompts_finais": ["FB"]}
  ]
}`), 0o600)

	drv := &driverFalso{}
	_, err := Executar(context.Background(), Config{
		Alvo:                 AlvoChrome,
		Spec:                 spec,
		Mestre:               mestre,
		DirSaida:             filepath.Join(dir, "out"),
		RodadasAprimoramento: -1,
		PromptsAfunilamento:  arqPrompts,
	}, drv)
	if err != nil {
		t.Fatalf("Executar com prompts v2 falhou: %v", err)
	}
	if len(drv.chamadas) != 1 || drv.chamadas[0].RodadasAprimoramento != 3 || len(drv.chamadas[0].GruposPrompts) != 3 {
		t.Fatalf("solicitacao inesperada: %+v", drv.chamadas)
	}
	if len(drv.chamadas[0].GruposPrompts[0].PromptsPorRodada) != 1 || drv.chamadas[0].GruposPrompts[0].PromptsPorRodada[0].Prompt != "PadraoRaiz" {
		t.Fatalf("esperava heranca da raiz no grupo 0: %+v", drv.chamadas[0].GruposPrompts[0])
	}
	if *drv.chamadas[0].GruposPrompts[0].Rodadas != 4 || *drv.chamadas[0].GruposPrompts[2].Rodadas != 0 {
		t.Fatalf("rodadas herdadas/finais inesperadas: %+v", drv.chamadas[0].GruposPrompts)
	}
}

func TestPromptsAfunilamentoCaminhosExtraEErros(t *testing.T) {
	dir := t.TempDir()
	// ResolverCaminhoPromptsPadrao com e sem arquivo
	if got := ResolverCaminhoPromptsPadrao(dir); got != "" {
		t.Fatalf("esperava vazio, obteve %q", got)
	}
	arqPadrao := filepath.Join(dir, filepath.FromSlash(CaminhoRelativoPromptsPadrao))
	_ = os.MkdirAll(filepath.Dir(arqPadrao), 0o755)
	_ = os.WriteFile(arqPadrao, []byte(`{"rodadas_padrao":2,"prompts_por_rodada":["R1"],"prompts_finais":["F1"]}`), 0o600)
	if got := ResolverCaminhoPromptsPadrao(dir); got != arqPadrao {
		t.Fatalf("esperava %q, obteve %q", arqPadrao, got)
	}

	// Arquivo inexistente e JSON vazio em UnmarshalJSON
	if _, err := CarregarPromptsAfunilamento(filepath.Join(dir, "ausente.json")); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava ErrEntradaInvalida para ausente")
	}
	var it ItemPrompt
	if err := it.UnmarshalJSON([]byte("")); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava erro em item vazio")
	}
	if err := it.UnmarshalJSON([]byte(`"ok"`)); err != nil || it.Prompt != "ok" {
		t.Fatalf("item string falhou: %v", err)
	}
	if err := it.UnmarshalJSON([]byte(`"\"`)); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava erro em string invalida")
	}
	var gp GrupoPrompt
	if err := gp.UnmarshalJSON([]byte("")); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava erro em grupo vazio")
	}
	if err := gp.UnmarshalJSON([]byte(`"   "`)); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava erro em grupo string vazia")
	}
	if _, err := parseRodadasOpcional([]byte(`1.5`)); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava erro em float")
	}
	if _, err := parseRodadasOpcional([]byte(`"-1"`)); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava erro em string negativa")
	}
	if _, err := parseRodadasOpcional([]byte(`"\`)); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava erro em string JSON malformada")
	}
	if g := gruposDoArquivo(ConfigPromptsAfunilamento{RodadasPadrao: 2}); g != nil {
		t.Fatalf("esperava nil quando sem prompts")
	}
	if g := gruposDoArquivo(ConfigPromptsAfunilamento{
		PromptsPorRodada: []ItemPrompt{{Prompt: "A"}},
		PromptsFinais:    []ItemPrompt{{Prompt: "F"}},
	}); len(g) != 1 {
		t.Fatalf("esperava 1 grupo v1, obteve %+v", g)
	}
	if err := aplicarPromptsAfunilamento(&Config{PromptsAfunilamento: filepath.Join(dir, "nao_existe.json")}); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava erro ao aplicar arquivo ausente")
	}
}

func TestDriverChromeErrosEmGruposEItens(t *testing.T) {
	baseSol := Solicitacao{
		Bastao:               Bastao{Slug: "s", Prompt: "Prompt base"},
		Arquivos:             []string{"a.md"},
		DirSaida:             t.TempDir(),
		RodadasAprimoramento: 1,
		Timeout:              50 * time.Millisecond,
	}
	// Erro ao enviar grupo.Prompt (intro) e ao enviar item de grupo vazio
	for _, errCall := range []int{5, 6} {
		sol := baseSol
		sol.GruposPrompts = []GrupoPrompt{{Prompt: "Intro", PromptsPorRodada: []ItemPrompt{{Prompt: ""}}, PromptsFinais: []ItemPrompt{{Prompt: "Fim"}}}}
		drv := &DriverChrome{
			IntervaloPoll: time.Millisecond,
			ConectarSessao: func(_ context.Context) (SessaoCDP, error) {
				return &sessaoCDPFalsaComErroNa{erroNa: errCall, respostas: []string{"OK", "OK_MODO_EXEC", "OK", "PRONTO:v1", "OK", "PRONTO:v2"}}, nil
			},
		}
		if _, err := drv.Executar(context.Background(), sol); err == nil {
			t.Fatalf("esperava erro na chamada %d", errCall)
		}
	}
	// Erro em executarPromptDiretoN
	solDireto := baseSol
	solDireto.GruposPrompts = []GrupoPrompt{{Prompt: "Direto", Rodadas: intPtr(1)}}
	drvDir := &DriverChrome{
		IntervaloPoll: time.Millisecond,
		ConectarSessao: func(_ context.Context) (SessaoCDP, error) {
			return &sessaoCDPFalsaComErroNa{erroNa: 5, respostas: []string{"OK", "OK_MODO_EXEC", "OK", "PRONTO:v1"}}, nil
		},
	}
	if _, err := drvDir.Executar(context.Background(), solDireto); err == nil {
		t.Fatalf("esperava erro em executarPromptDiretoN")
	}
	// Grupo vazio em GruposPrompts usa itensRodadaEfetivos(nil)
	solPadrao := baseSol
	solPadrao.GruposPrompts = []GrupoPrompt{{Rodadas: intPtr(1)}}
	drvPadrao := &DriverChrome{
		IntervaloPoll: time.Millisecond,
		ConectarSessao: func(_ context.Context) (SessaoCDP, error) {
			return &sessaoCDPFalsa{evalRespostas: []string{"OK", "OK_MODO_EXEC", "OK", "PRONTO:v1", "OK", "PRONTO:v2", "OK", "PRONTO:v3"}}, nil
		},
	}
	res, err := drvPadrao.Executar(context.Background(), solPadrao)
	if err != nil || res.RodadasExecutadas != 1 {
		t.Fatalf("esperava grupo padrao com 1 rodada, err=%v res=%+v", err, res)
	}
}
