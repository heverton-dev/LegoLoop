package geminicreator

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const bastaoExemplo = `# Bastão de Handoff — Suíte Studio: Onda 3 Finanças

**Próxima Aplicação a Construir:** #37 Studio Terminal (` + "`studio-terminal`" + `)

## 0.1 Status de Execução

* [x] **#36 Studio Extrato (` + "`studio-extrato`" + `)** — feito
* [ ] **#37 Studio Terminal (` + "`studio-terminal`" + `)** — pendente
* [ ] **#38 Studio Valuation (` + "`studio-valuation`" + `)** — pendente

## 0.2 Prompt Pronto para a Próxima Sessão (Copiar e Colar — App #37 Studio Terminal)

` + "```" + `
Vamos continuar a Onda 3 seguindo este bastão.
Dados do app:
- Nome visível: Studio Terminal
- Slug: studio-terminal
  3. Próximo bastão de handoff (` + "`roadmap_suite_studio_financas_handoff_06_valuation.md`" + `) marcando #37 como [x].
` + "```" + `
`

func TestParseBastaoValido(t *testing.T) {
	dir := t.TempDir()
	arq := filepath.Join(dir, "roadmap_handoff_05_terminal.md")
	if err := os.WriteFile(arq, []byte(bastaoExemplo), 0o600); err != nil {
		t.Fatalf("gravar bastao: %v", err)
	}
	b, err := ParseBastao(arq)
	if err != nil {
		t.Fatalf("esperava sucesso, obteve: %v", err)
	}
	if b.Slug != "studio-terminal" {
		t.Fatalf("slug = %q, esperava studio-terminal", b.Slug)
	}
	if b.Nome != "Studio Terminal" {
		t.Fatalf("nome = %q, esperava Studio Terminal", b.Nome)
	}
	if !strings.Contains(b.Prompt, "Vamos continuar a Onda 3") {
		t.Fatalf("prompt inesperado: %q", b.Prompt)
	}
	if b.ProximoBastao != "roadmap_suite_studio_financas_handoff_06_valuation.md" {
		t.Fatalf("proximo bastao = %q", b.ProximoBastao)
	}
	if len(b.Itens) != 3 {
		t.Fatalf("itens = %d, esperava 3", len(b.Itens))
	}
	if !b.Itens[0].Concluido || b.Itens[1].Concluido || b.Itens[2].Concluido {
		t.Fatalf("flags de conclusao incorretas: %+v", b.Itens)
	}
}

func TestParseBastaoInvalido(t *testing.T) {
	dir := t.TempDir()
	semSecao := filepath.Join(dir, "invalido.md")
	if err := os.WriteFile(semSecao, []byte("# Sem secao 0.2\n"), 0o600); err != nil {
		t.Fatalf("gravar: %v", err)
	}
	if _, err := ParseBastao(semSecao); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava ErrEntradaInvalida, obteve: %v", err)
	}
	if _, err := ParseBastao(filepath.Join(dir, "nao_existe.md")); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava ErrEntradaInvalida para ausente, obteve: %v", err)
	}
}

func TestValidarEntradaEAlvo(t *testing.T) {
	dir := t.TempDir()
	f1 := filepath.Join(dir, "bastao.md")
	f2 := filepath.Join(dir, "spec.md")
	f3 := filepath.Join(dir, "mestre.md")
	for _, f := range []string{f1, f2, f3} {
		if err := os.WriteFile(f, []byte("ok"), 0o600); err != nil {
			t.Fatalf("gravar %s: %v", f, err)
		}
	}
	if err := ValidarAlvo(AlvoChrome); err != nil {
		t.Fatalf("chrome deveria ser valido: %v", err)
	}
	if err := ValidarAlvo(AlvoGeminiApp); err != nil {
		t.Fatalf("gemini-app deveria ser valido: %v", err)
	}
	if err := ValidarAlvo(Alvo("invalido")); !errors.Is(err, ErrAlvoInvalido) {
		t.Fatalf("esperava ErrAlvoInvalido, obteve: %v", err)
	}
	if err := ValidarArquivos([]string{f1, f2, f3}); err != nil {
		t.Fatalf("arquivos validos falharam: %v", err)
	}
	if err := ValidarArquivos([]string{f1}); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava ErrEntradaInvalida para <2 arquivos, obteve: %v", err)
	}
	if err := ValidarArquivos([]string{f1, f2, f3, f1}); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava ErrEntradaInvalida para >3 arquivos, obteve: %v", err)
	}
	if err := ValidarArquivos([]string{f1, f2, filepath.Join(dir, "falta.md")}); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava ErrEntradaInvalida para ausente, obteve: %v", err)
	}
}

func TestResolverSpecPorSlug(t *testing.T) {
	dir := t.TempDir()
	alvo := filepath.Join(dir, "spec_06_studio_valuation.md")
	if err := os.WriteFile(alvo, []byte("# spec"), 0o600); err != nil {
		t.Fatalf("gravar: %v", err)
	}
	achado, err := ResolverSpecPorSlug(dir, "studio-valuation")
	if err != nil {
		t.Fatalf("esperava encontrar spec: %v", err)
	}
	if achado != alvo {
		t.Fatalf("achado = %q, esperava %q", achado, alvo)
	}
	if _, err := ResolverSpecPorSlug(dir, "studio-inexistente"); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava ErrEntradaInvalida, obteve: %v", err)
	}
}

func TestParseSpecInicialSemBastao(t *testing.T) {
	dir := t.TempDir()
	specArq := filepath.Join(dir, "spec_01_studio_fpa.md")
	conteudo := "# Especificação Técnica #01 — Studio FPA (`studio-fpa`)\n\n- **Nome Visível:** Studio FPA\n"
	if err := os.WriteFile(specArq, []byte(conteudo), 0o600); err != nil {
		t.Fatalf("gravar spec: %v", err)
	}
	b, err := MontarBastaoInicial(specArq, "spec_suite_studio_apps-v2.md", "")
	if err != nil {
		t.Fatalf("MontarBastaoInicial falhou: %v", err)
	}
	if b.Slug != "studio-fpa" || b.Nome != "Studio FPA" || b.Prompt == "" {
		t.Fatalf("bastao inicial inesperado: %+v", b)
	}
	if err := ValidarArquivos([]string{specArq, specArq}); err != nil {
		t.Fatalf("2 arquivos deveriam ser validos para app 1: %v", err)
	}
	if err := ValidarArquivos([]string{specArq}); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("1 arquivo deveria falhar com ErrEntradaInvalida, obteve: %v", err)
	}
	if _, err := MontarBastaoInicial(filepath.Join(dir, "ausente.md"), "m.md", ""); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("spec ausente deveria falhar")
	}
	semTitulo := filepath.Join(dir, "spec_generica.md")
	_ = os.WriteFile(semTitulo, []byte("conteudo sem titulo"), 0o600)
	bGen, err := MontarBastaoInicial(semTitulo, "m.md", "prompt custom")
	if err != nil || bGen.Slug != "spec-generica" || bGen.Prompt != "prompt custom" {
		t.Fatalf("fallback spec generica falhou: %+v err=%v", bGen, err)
	}
	if got := LocalizarHandoffGerado(filepath.Join(dir, "nao_existe"), ""); got != "" {
		t.Fatalf("dir inexistente deveria retornar vazio, obteve %q", got)
	}
	_ = os.MkdirAll(filepath.Join(dir, "subpasta"), 0o755)
	if got := LocalizarHandoffGerado(dir, ""); got != "" {
		t.Fatalf("dir sem handoff deveria retornar vazio, obteve %q", got)
	}
}

func TestFormatarTituloConversaENumeroApp(t *testing.T) {
	dir := t.TempDir()
	spec := filepath.Join(dir, "spec_09_studio_audit.md")
	_ = os.WriteFile(spec, []byte("# Especificação Técnica #09 — Studio Audit (`studio-audit`)\n"), 0o600)

	got := FormatarTituloConversa("Studio Audit", "studio-audit", spec, "Analistas")
	if got != "STUDIO AUDIT - APP 09 - Analistas" {
		t.Fatalf("titulo = %q, esperava STUDIO AUDIT - APP 09 - Analistas", got)
	}
	gotSemNicho := FormatarTituloConversa("Studio Prep", "studio-prep", "spec_07_studio_prep.md", "")
	if gotSemNicho != "STUDIO PREP - APP 07" {
		t.Fatalf("titulo sem nicho = %q", gotSemNicho)
	}
	gotFallbackSlug := FormatarTituloConversa("", "studio-sped", "handoff_10_sped.md", "Analistas")
	if gotFallbackSlug != "STUDIO SPED - APP 10 - Analistas" {
		t.Fatalf("titulo fallback slug = %q", gotFallbackSlug)
	}
}

func TestPrepararEstruturaProjetoECopiaReferencias(t *testing.T) {
	base := t.TempDir()
	origemRef := filepath.Join(base, "ref-origem")
	_ = os.MkdirAll(origemRef, 0o755)
	_ = os.WriteFile(filepath.Join(origemRef, "spec_suite_studio_apps-v2.md"), []byte("# mestre"), 0o600)
	_ = os.WriteFile(filepath.Join(origemRef, "PROMPT_MESTRE_NOVO_APP.md"), []byte("# prompt"), 0o600)

	proj := filepath.Join(base, "Apps Novo")
	est, err := PrepararEstruturaProjeto(proj, origemRef)
	if err != nil {
		t.Fatalf("PrepararEstruturaProjeto falhou: %v", err)
	}
	for _, d := range []string{est.Pacotes, est.ParaDeploy, est.EmProducao, est.Roadmaps, est.Specs, est.Referencias} {
		if info, err := os.Stat(d); err != nil || !info.IsDir() {
			t.Fatalf("subpasta ausente %s: %v", d, err)
		}
	}
	if _, err := os.Stat(filepath.Join(est.Referencias, "spec_suite_studio_apps-v2.md")); err != nil {
		t.Fatalf("referencia nao copiada: %v", err)
	}
	// Nao deve sobrescrever referencia ja existente
	_ = os.WriteFile(filepath.Join(est.Referencias, "PROMPT_MESTRE_NOVO_APP.md"), []byte("custom"), 0o600)
	if _, err := PrepararEstruturaProjeto(proj, origemRef); err != nil {
		t.Fatalf("segunda chamada falhou: %v", err)
	}
	got, _ := os.ReadFile(filepath.Join(est.Referencias, "PROMPT_MESTRE_NOVO_APP.md"))
	if string(got) != "custom" {
		t.Fatalf("sobrescreveu referencia existente: %q", string(got))
	}
}
