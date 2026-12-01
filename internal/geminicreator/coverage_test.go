package geminicreator

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/browser"
)

func TestParserBordasEIdentidade(t *testing.T) {
	dir := t.TempDir()
	casosInvalidos := []string{
		"## 0.2 Prompt\nsem crases\n",
		"## 0.2 Prompt\n```\nnao fecha\n",
		"## 0.2 Prompt\n```\n   \n```\n",
	}
	for i, c := range casosInvalidos {
		arq := filepath.Join(dir, "inv_"+string(rune('a'+i))+".md")
		_ = os.WriteFile(arq, []byte(c), 0o600)
		if _, err := ParseBastao(arq); !errors.Is(err, ErrEntradaInvalida) {
			t.Fatalf("caso %d deveria falhar com ErrEntradaInvalida, obteve %v", i, err)
		}
	}

	comParenteses := filepath.Join(dir, "com_par.md")
	_ = os.WriteFile(comParenteses, []byte("## 0.2 Prompt\n```\n- Nome visível: Studio Terminal (AC-TAXONOMY-001)\n- Slug: studio-terminal\n```\n"), 0o600)
	b1, err := ParseBastao(comParenteses)
	if err != nil || b1.Nome != "Studio Terminal" {
		t.Fatalf("esperava Studio Terminal limpo, obteve %+v err=%v", b1, err)
	}

	viaProxima := filepath.Join(dir, "via_proxima.md")
	_ = os.WriteFile(viaProxima, []byte("**Próxima Aplicação a Construir:** #38 Studio Valuation (`studio-valuation`)\n## 0.2 Prompt\n```\nCriar app\n```\n"), 0o600)
	b2, err := ParseBastao(viaProxima)
	if err != nil || b2.Slug != "studio-valuation" || b2.Nome != "Studio Valuation" {
		t.Fatalf("fallback Proxima Aplicacao falhou: %+v err=%v", b2, err)
	}

	viaArquivo := filepath.Join(dir, "meu_app_teste.md")
	_ = os.WriteFile(viaArquivo, []byte("## 0.2 Prompt\n```\nCriar generico\n```\n"), 0o600)
	b3, err := ParseBastao(viaArquivo)
	if err != nil || b3.Slug != "meu-app-teste" {
		t.Fatalf("fallback nome arquivo falhou: %+v err=%v", b3, err)
	}

	if _, err := ResolverSpecPorSlug("", "slug"); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("dir vazio deveria falhar")
	}
	if _, err := ResolverSpecPorSlug(filepath.Join(dir, "nao_existe"), "slug"); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("dir inexistente deveria falhar")
	}
}

func TestDriverChromeAbrirSessaoEErros(t *testing.T) {
	fake := &sessaoCDPFalsa{evalRespostas: []string{"OK", "OK_MODO_EXEC", "OK", "PRONTO:feito"}}
	var abriu bool
	drv := &DriverChrome{
		Porta:         59991,
		IntervaloPoll: time.Millisecond,
		AbrirNavegador: func(_ context.Context, _ browser.OpcoesAbertura) error {
			abriu = true
			return nil
		},
		ConectarAlvo: func(_ context.Context, _, _ string) (SessaoCDP, error) {
			return fake, nil
		},
	}
	sol := Solicitacao{
		Alvo:     AlvoChrome,
		Bastao:   Bastao{Slug: "studio-x", Prompt: "Teste"},
		Arquivos: []string{"a.md", "b.md", "c.md"},
		DirSaida: t.TempDir(),
		Timeout:  time.Second,
	}
	res, err := drv.Executar(context.Background(), sol)
	if err != nil || !abriu || res.Status != "sucesso" {
		t.Fatalf("abrirSessao falhou: err=%v abriu=%v res=%+v", err, abriu, res)
	}

	drvErroAbrir := &DriverChrome{
		Porta: 59992,
		AbrirNavegador: func(_ context.Context, _ browser.OpcoesAbertura) error {
			return errors.New("sem chrome")
		},
	}
	if _, err := drvErroAbrir.Executar(context.Background(), sol); err == nil {
		t.Fatalf("esperava erro ao falhar AbrirNavegador")
	}

	ctxCancel, cancel := context.WithCancel(context.Background())
	cancel()
	fakeGerando := &sessaoCDPFalsa{evalRespostas: []string{"OK", "OK_MODO_EXEC", "OK", "GERANDO"}}
	drvCancel := &DriverChrome{
		IntervaloPoll:  time.Millisecond,
		ConectarSessao: func(_ context.Context) (SessaoCDP, error) { return fakeGerando, nil },
	}
	if _, err := drvCancel.Executar(ctxCancel, sol); !errors.Is(err, context.Canceled) {
		t.Fatalf("esperava context.Canceled, obteve %v", err)
	}
}

func TestDriverGeminiAppBordasEPowerShell(t *testing.T) {
	out, err := executarPowerShellPadrao(context.Background(), "Write-Output 'TESTE_PS_OK'", os.Environ())
	if err != nil || !strings.Contains(out, "TESTE_PS_OK") {
		t.Fatalf("executarPowerShellPadrao ok falhou: out=%q err=%v", out, err)
	}
	if _, err := executarPowerShellPadrao(context.Background(), "exit 3", os.Environ()); err == nil {
		t.Fatalf("esperava erro para exit 3 no PowerShell")
	}

	if txt, err := interpretarSaidaUIA("STATUS:OK\nlinha"); err != nil || !strings.Contains(txt, "STATUS:OK") {
		t.Fatalf("interpretarSaidaUIA OK falhou: txt=%q err=%v", txt, err)
	}
	if _, err := interpretarSaidaUIA("saida qualquer sem marcador"); err == nil {
		t.Fatalf("esperava erro para saida inesperada")
	}

	// DetectarGeminiExe: LOCALAPPDATA vazio, subpasta app-* e ausente.
	t.Setenv("LOCALAPPDATA", "")
	if _, err := DetectarGeminiExe(); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava ErrEntradaInvalida com LOCALAPPDATA vazio")
	}
	base := t.TempDir()
	t.Setenv("LOCALAPPDATA", base)
	if _, err := DetectarGeminiExe(); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava ErrEntradaInvalida sem Gemini.exe")
	}
	sub := filepath.Join(base, "Google", "Gemini", "app-1.21.1", "Gemini.exe")
	_ = os.MkdirAll(filepath.Dir(sub), 0o755)
	_ = os.WriteFile(sub, []byte("exe"), 0o600)
	achado, err := DetectarGeminiExe()
	if err != nil || achado != sub {
		t.Fatalf("esperava achar %q, obteve %q err=%v", sub, achado, err)
	}

	// resolverExe via DetectarExe customizado + erro no ExecutarPS
	drv := &DriverGeminiApp{
		DetectarExe: func() (string, error) { return sub, nil },
		ExecutarPS:  func(_ context.Context, _ string, _ []string) (string, error) { return "", errors.New("falha ps") },
	}
	sol := Solicitacao{
		Alvo:     AlvoGeminiApp,
		Bastao:   Bastao{Slug: "studio-x", Prompt: "Teste"},
		Arquivos: []string{"a.md", "b.md", "c.md"},
		DirSaida: t.TempDir(),
	}
	if _, err := drv.Executar(context.Background(), sol); err == nil {
		t.Fatalf("esperava erro de ExecutarPS")
	}
}

func TestRunnerBordasEErros(t *testing.T) {
	if _, err := Executar(context.Background(), Config{Alvo: Alvo("x")}, nil); !errors.Is(err, ErrAlvoInvalido) {
		t.Fatalf("esperava ErrAlvoInvalido")
	}
	dir := t.TempDir()
	// Arquivos ausentes
	_, err := Executar(context.Background(), Config{
		Alvo:     AlvoChrome,
		Bastao:   filepath.Join(dir, "nao_existe.md"),
		Spec:     filepath.Join(dir, "spec.md"),
		Mestre:   filepath.Join(dir, "mestre.md"),
		DirSaida: filepath.Join(dir, "out"),
		DryRun:   true,
	}, nil)
	if !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava ErrEntradaInvalida para arquivos ausentes, obteve %v", err)
	}

	// Bastao malformado com 3 arquivos existentes
	bBad := filepath.Join(dir, "bad.md")
	sOk := filepath.Join(dir, "spec.md")
	mOk := filepath.Join(dir, "mestre.md")
	_ = os.WriteFile(bBad, []byte("# sem 0.2"), 0o600)
	_ = os.WriteFile(sOk, []byte("# spec"), 0o600)
	_ = os.WriteFile(mOk, []byte("# mestre"), 0o600)
	if _, err := Executar(context.Background(), Config{
		Alvo:     AlvoChrome,
		Bastao:   bBad,
		Spec:     sOk,
		Mestre:   mOk,
		DirSaida: filepath.Join(dir, "out2"),
		DryRun:   true,
	}, nil); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava ErrEntradaInvalida para bastao sem 0.2, obteve %v", err)
	}

	// resolverProximoLote: sem ProximoBastao, arquivo ausente, bastao invalido, spec ausente
	if _, _, ok := resolverProximoLote(Config{DirSaida: dir}, Bastao{}); ok {
		t.Fatalf("nao deveria resolver proximo sem nome")
	}
	if _, _, ok := resolverProximoLote(Config{DirSaida: dir}, Bastao{ProximoBastao: "falta.md"}); ok {
		t.Fatalf("nao deveria resolver proximo ausente")
	}
	_ = os.WriteFile(filepath.Join(dir, "prox_bad.md"), []byte("# invalido"), 0o600)
	if _, _, ok := resolverProximoLote(Config{DirSaida: dir}, Bastao{ProximoBastao: "prox_bad.md"}); ok {
		t.Fatalf("nao deveria resolver proximo invalido")
	}
	_ = os.WriteFile(filepath.Join(dir, "prox_ok.md"), []byte("## 0.2 Prompt\n```\n- Slug: studio-sem-spec\n```\n"), 0o600)
	if _, _, ok := resolverProximoLote(Config{DirSaida: dir, Spec: sOk}, Bastao{ProximoBastao: "prox_ok.md"}); ok {
		t.Fatalf("nao deveria resolver quando spec correspondente nao existe")
	}
}

type sessaoCDPErro struct {
	errEval   error
	errAnexar error
	step      int
}

func (s *sessaoCDPErro) Navegar(_ context.Context, _ string) error { return nil }
func (s *sessaoCDPErro) Fechar() error                             { return nil }
func (s *sessaoCDPErro) AnexarArquivos(_ context.Context, _ string, _ []string) error {
	return s.errAnexar
}
func (s *sessaoCDPErro) Avaliar(_ context.Context, _ string) (string, error) {
	s.step++
	if s.errEval != nil && s.step == 1 {
		return "", s.errEval
	}
	if s.step == 1 {
		return "OK", nil
	}
	if s.errEval != nil {
		return "", s.errEval
	}
	return "OK", nil
}

func TestCDPErrosProtocoloEHandshake(t *testing.T) {
	if _, err := conectarAlvoCDP(context.Background(), "http://127.0.0.1:1", "https://gemini.google.com"); err == nil {
		t.Fatalf("esperava erro em conectarAlvoCDP")
	}
}

func TestChromeEGeminiAppERunnerErrosSaida(t *testing.T) {
	dir := t.TempDir()
	arqBloqueio := filepath.Join(dir, "eh_arquivo")
	_ = os.WriteFile(arqBloqueio, []byte("x"), 0o600)

	sol := Solicitacao{
		Alvo:     AlvoChrome,
		Bastao:   Bastao{Slug: "studio-x", Prompt: "Teste"},
		Arquivos: []string{"a.md", "b.md", "c.md"},
		DirSaida: arqBloqueio,
		Timeout:  time.Second,
	}

	// Erros em enviarEAnexar e salvarRespostaMarkdown
	drv1 := &DriverChrome{ConectarSessao: func(_ context.Context) (SessaoCDP, error) {
		return &sessaoCDPErro{errEval: errors.New("eval falhou")}, nil
	}}
	if _, err := drv1.Executar(context.Background(), sol); err == nil {
		t.Fatalf("esperava erro em avaliar sessao")
	}
	drv2 := &DriverChrome{ConectarSessao: func(_ context.Context) (SessaoCDP, error) {
		return &sessaoCDPErro{errAnexar: errors.New("anexar falhou")}, nil
	}}
	if _, err := drv2.Executar(context.Background(), sol); err == nil {
		t.Fatalf("esperava erro em anexar")
	}
	drv3 := &DriverChrome{
		IntervaloPoll: time.Millisecond,
		ConectarSessao: func(_ context.Context) (SessaoCDP, error) {
			return &sessaoCDPFalsa{evalRespostas: []string{"OK", "OK_MODO_EXEC", "OK", "PRONTO:ok"}}, nil
		},
	}
	if _, err := drv3.Executar(context.Background(), sol); err == nil {
		t.Fatalf("esperava erro ao salvar markdown em arquivo regular")
	}
	drvSemModoExec := &DriverChrome{
		IntervaloPoll: time.Millisecond,
		ConectarSessao: func(_ context.Context) (SessaoCDP, error) {
			return &sessaoCDPFalsa{evalRespostas: []string{"OK", "SEM_MODO_EXEC"}}, nil
		},
	}
	if _, err := drvSemModoExec.Executar(context.Background(), sol); err == nil {
		t.Fatalf("esperava erro quando botao de modo executor nao existe")
	}

	// DriverGeminiApp: erro ao salvar markdown + resolverExe via DetectarGeminiExe
	fakeLocal := t.TempDir()
	exePadrao := filepath.Join(fakeLocal, "Google", "Gemini", "Gemini.exe")
	_ = os.MkdirAll(filepath.Dir(exePadrao), 0o755)
	_ = os.WriteFile(exePadrao, []byte("exe"), 0o600)
	t.Setenv("LOCALAPPDATA", fakeLocal)
	drvApp := &DriverGeminiApp{
		ExecutarPS: func(_ context.Context, _ string, _ []string) (string, error) {
			return "STATUS:OK\nRESPOSTA:ok", nil
		},
	}
	if _, err := drvApp.Executar(context.Background(), sol); err == nil {
		t.Fatalf("esperava erro ao salvar markdown no DriverGeminiApp")
	}

	// Runner: drv==nil com Lote=true e Limite=0 + erro de gravarRecibo
	bArq := filepath.Join(dir, "b.md")
	sArq := filepath.Join(dir, "s.md")
	mArq := filepath.Join(dir, "m.md")
	_ = os.WriteFile(bArq, []byte(bastaoExemplo), 0o600)
	_ = os.WriteFile(sArq, []byte("# s"), 0o600)
	_ = os.WriteFile(mArq, []byte("# m"), 0o600)
	if _, err := Executar(context.Background(), Config{
		Alvo:     AlvoChrome,
		Bastao:   bArq,
		Spec:     sArq,
		Mestre:   mArq,
		DirSaida: arqBloqueio,
		Lote:     true,
		DryRun:   true,
	}, nil); err == nil {
		t.Fatalf("esperava erro ao gravar recibo em arquivo regular")
	}
	if _, err := Executar(context.Background(), Config{
		Alvo:      AlvoGeminiApp,
		Bastao:    bArq,
		Spec:      sArq,
		Mestre:    mArq,
		GeminiExe: filepath.Join(dir, "inexistente.exe"),
		DirSaida:  filepath.Join(dir, "out_err"),
	}, nil); err == nil {
		t.Fatalf("esperava erro com drv nil e Gemini.exe inexistente")
	}
}

type sessaoCDPErroPasso struct {
	falharNoPasso int
	passo         int
}

func (s *sessaoCDPErroPasso) Navegar(_ context.Context, _ string) error { return nil }
func (s *sessaoCDPErroPasso) AnexarArquivos(_ context.Context, _ string, _ []string) error {
	return nil
}
func (s *sessaoCDPErroPasso) Fechar() error { return nil }
func (s *sessaoCDPErroPasso) Avaliar(_ context.Context, _ string) (string, error) {
	s.passo++
	if s.passo == s.falharNoPasso {
		return "", errors.New("falha injetada")
	}
	return "OK", nil
}

func TestCoberturaFinalAcima95(t *testing.T) {
	sol := Solicitacao{
		Alvo:     AlvoChrome,
		Bastao:   Bastao{Slug: "studio-x", Prompt: "Teste"},
		Arquivos: []string{"a.md", "b.md", "c.md"},
		DirSaida: t.TempDir(),
	}
	// Erro no passo 2 (ativar modo executor), passo 3 (envio) e passo 4 (poll)
	for _, passo := range []int{2, 3, 4} {
		drvPasso := &DriverChrome{
			IntervaloPoll:  time.Millisecond,
			ConectarSessao: func(_ context.Context) (SessaoCDP, error) { return &sessaoCDPErroPasso{falharNoPasso: passo}, nil },
		}
		if _, err := drvPasso.Executar(context.Background(), sol); err == nil {
			t.Fatalf("esperava erro no passo %d", passo)
		}
	}
	// abrirSessao com Porta==0 e URLGemini==""
	drvDefaults := &DriverChrome{
		IntervaloPoll: time.Millisecond,
		AbrirNavegador: func(_ context.Context, opts browser.OpcoesAbertura) error {
			if opts.Porta != browser.PortaPadrao || opts.URLInicial != urlGeminiPadrao {
				return errors.New("defaults incorretos")
			}
			return nil
		},
		ConectarAlvo: func(_ context.Context, _, _ string) (SessaoCDP, error) {
			return &sessaoCDPFalsa{evalRespostas: []string{"OK", "OK_MODO_EXEC", "OK", "PRONTO:ok"}}, nil
		},
	}
	if _, err := drvDefaults.Executar(context.Background(), sol); err != nil {
		t.Fatalf("drvDefaults falhou: %v", err)
	}

	// executarCiclo atingindo limite no modo lote
	dir := t.TempDir()
	b1 := filepath.Join(dir, "b1.md")
	s1 := filepath.Join(dir, "spec_05_studio_terminal.md")
	s2 := filepath.Join(dir, "spec_06_studio_valuation.md")
	m1 := filepath.Join(dir, "m.md")
	_ = os.WriteFile(b1, []byte(bastaoExemplo), 0o600)
	_ = os.WriteFile(s1, []byte("# s1"), 0o600)
	_ = os.WriteFile(s2, []byte("# s2"), 0o600)
	_ = os.WriteFile(m1, []byte("# m"), 0o600)
	saida := filepath.Join(dir, "out")
	_ = os.MkdirAll(saida, 0o755)
	_ = os.WriteFile(filepath.Join(saida, "roadmap_suite_studio_financas_handoff_06_valuation.md"),
		[]byte("## 0.2 Prompt\n```\n- Slug: studio-valuation\n```\n"), 0o600)
	rec, err := Executar(context.Background(), Config{
		Alvo:     AlvoChrome,
		Bastao:   b1,
		Spec:     s1,
		Mestre:   m1,
		DirSpecs: dir,
		DirSaida: saida,
		Lote:     true,
		Limite:   1,
	}, &driverFalso{})
	if err != nil || len(rec.Itens) != 1 {
		t.Fatalf("esperava parar no limite 1, obteve err=%v itens=%d", err, len(rec.Itens))
	}
}

func TestDataTransferEBuscarAbaEAlinharHost(t *testing.T) {
	dir := t.TempDir()
	f1 := filepath.Join(dir, "a.md")
	_ = os.WriteFile(f1, []byte("# ok"), 0o600)
	fakeOK := &sessaoCDPFalsa{evalRespostas: []string{"OK:1"}}
	if err := anexarViaDataTransfer(context.Background(), fakeOK, []string{f1}); err != nil {
		t.Fatalf("anexarViaDataTransfer ok falhou: %v", err)
	}
	fakeSemCaixa := &sessaoCDPFalsa{evalRespostas: []string{"SEM_CAIXA"}}
	if err := anexarViaDataTransfer(context.Background(), fakeSemCaixa, []string{f1}); err == nil {
		t.Fatalf("anexarViaDataTransfer SEM_CAIXA deveria falhar")
	}
	if err := anexarViaDataTransfer(context.Background(), fakeOK, []string{filepath.Join(dir, "nao_existe.md")}); err == nil {
		t.Fatalf("anexarViaDataTransfer arquivo ausente deveria falhar")
	}
}

func TestExecutarComProjetoPadraoECoberturaAprimoramento(t *testing.T) {
	base := t.TempDir()
	origemRef := filepath.Join(base, "refs")
	_ = os.MkdirAll(origemRef, 0o755)
	_ = os.WriteFile(filepath.Join(origemRef, "spec_suite_studio_apps-v2.md"), []byte("# mestre"), 0o600)

	proj := filepath.Join(base, "Apps Analistas")
	spec := filepath.Join(base, "spec_09_studio_audit.md")
	mestre := filepath.Join(base, "spec_suite_studio_apps-v2.md")
	_ = os.WriteFile(spec, []byte("# Especificação Técnica #09 — Studio Audit (`studio-audit`)\n"), 0o600)
	_ = os.WriteFile(mestre, []byte("# mestre"), 0o600)

	drv := &driverFalso{}
	rec, err := Executar(context.Background(), Config{
		Alvo:                 AlvoChrome,
		Projeto:              proj,
		OrigemReferencias:    origemRef,
		Spec:                 spec,
		Mestre:               mestre,
		Nicho:                "Analistas",
		FixarConversa:        true,
		RodadasAprimoramento: 2,
	}, drv)
	if err != nil {
		t.Fatalf("Executar com projeto falhou: %v", err)
	}
	if len(rec.Itens) != 1 || drv.chamadas[0].DirPacotes != filepath.Join(proj, "pacotes", "para-deploy") {
		t.Fatalf("DirPacotes inesperado: %+v", drv.chamadas[0])
	}
	if _, err := os.Stat(filepath.Join(proj, "roadmaps", "CREATOR_RECEIPT.json")); err != nil {
		t.Fatalf("recibo nao gravado em roadmaps: %v", err)
	}
	if _, err := PrepararEstruturaProjeto("", ""); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("raiz vazia deveria falhar")
	}
	if _, err := PrepararEstruturaProjeto(filepath.Join(base, "p2"), filepath.Join(base, "nao_existe")); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("origemRefs inexistente deveria falhar")
	}
}

func TestCoberturaDefinirDownloadEAprimoramentoErros(t *testing.T) {
	// Rodadas de aprimoramento com erro no passo 5 (ideias) e passo 7 (implementar)
	sol := Solicitacao{
		Alvo:                 AlvoChrome,
		Bastao:               Bastao{Slug: "studio-x", Prompt: "Criar"},
		Arquivos:             []string{"a.md", "b.md", "c.md"},
		DirSaida:             t.TempDir(),
		RodadasAprimoramento: 1,
		Timeout:              50 * time.Millisecond,
	}
	for _, passo := range []int{5, 6, 7} {
		drv := &DriverChrome{
			IntervaloPoll:  time.Millisecond,
			ConectarSessao: func(_ context.Context) (SessaoCDP, error) { return &sessaoCDPErroPasso{falharNoPasso: passo}, nil },
		}
		if _, err := drv.Executar(context.Background(), sol); err == nil {
			t.Fatalf("esperava erro no passo %d do aprimoramento", passo)
		}
	}
	if got := FormatarTituloConversa("", "", "spec_5_teste.md", "Analistas"); got != "STUDIO APP - APP 05 - Analistas" {
		t.Fatalf("titulo fallback falhou: %q", got)
	}
	if got := FormatarTituloConversa("Studio X", "studio-x", "sem_numero.md", ""); got != "STUDIO X - APP 01" {
		t.Fatalf("titulo sem numero falhou: %q", got)
	}

	// baixarPacoteZIP com DirSaida vazio
	(&DriverChrome{}).baixarPacoteZIP(context.Background(), &sessaoCDPFalsa{}, Solicitacao{}, new([]string))

	// PrepararEstruturaProjeto ignorando subdiretorios em origemRefs e erro de criacao quando raiz eh arquivo
	base := t.TempDir()
	arq := filepath.Join(base, "eh_arquivo")
	_ = os.WriteFile(arq, []byte("x"), 0o600)
	if _, err := PrepararEstruturaProjeto(arq, ""); err == nil {
		t.Fatalf("esperava erro quando raiz eh arquivo")
	}
	origem := filepath.Join(base, "orig")
	_ = os.MkdirAll(filepath.Join(origem, "subpasta"), 0o755)
	_ = os.WriteFile(filepath.Join(origem, "ref.md"), []byte("# ref"), 0o600)
	if _, err := PrepararEstruturaProjeto(filepath.Join(base, "proj_ok"), origem); err != nil {
		t.Fatalf("PrepararEstruturaProjeto com subpasta falhou: %v", err)
	}
	if _, err := Executar(context.Background(), Config{Alvo: AlvoChrome, Projeto: arq}, nil); err == nil {
		t.Fatalf("esperava erro em Executar quando Projeto eh arquivo")
	}
}

type sessaoCDPFalsaComErroNa struct {
	erroNa    int
	chamada   int
	respostas []string
}

func (s *sessaoCDPFalsaComErroNa) Navegar(_ context.Context, _ string) error { return nil }
func (s *sessaoCDPFalsaComErroNa) AnexarArquivos(_ context.Context, _ string, _ []string) error {
	return nil
}
func (s *sessaoCDPFalsaComErroNa) Fechar() error { return nil }
func (s *sessaoCDPFalsaComErroNa) Avaliar(_ context.Context, _ string) (string, error) {
	s.chamada++
	if s.chamada == s.erroNa {
		return "", errors.New("falha injetada")
	}
	if s.chamada-1 < len(s.respostas) {
		return s.respostas[s.chamada-1], nil
	}
	return "PRONTO:fim", nil
}

func TestCoberturaFollowUpImplErroEListaCDPInvalida(t *testing.T) {
	sol := Solicitacao{
		Alvo:                 AlvoChrome,
		Bastao:               Bastao{Slug: "studio-x", Prompt: "Criar"},
		Arquivos:             []string{"a.md", "b.md", "c.md"},
		DirSaida:             t.TempDir(),
		RodadasAprimoramento: 1,
		Timeout:              50 * time.Millisecond,
	}
	for _, erroNa := range []int{5, 6, 7, 8} {
		drv := &DriverChrome{
			IntervaloPoll: time.Millisecond,
			ConectarSessao: func(_ context.Context) (SessaoCDP, error) {
				return &sessaoCDPFalsaComErroNa{
					erroNa:    erroNa,
					respostas: []string{"OK", "OK_MODO_EXEC", "OK", "PRONTO:v1", "OK", "PRONTO:v2", "OK", "PRONTO:v3"},
				}, nil
			},
		}
		if _, err := drv.Executar(context.Background(), sol); err == nil {
			t.Fatalf("esperava erro no passo %d", erroNa)
		}
	}
}

type sessaoCDPFalhaNavegar struct{ sessaoCDPFalsa }

func (s *sessaoCDPFalhaNavegar) Navegar(_ context.Context, _ string) error {
	return errors.New("falha navegar")
}

func TestAbrirSessaoFalhaNavegarNovaConversa(t *testing.T) {
	drv := &DriverChrome{
		IntervaloPoll:  time.Millisecond,
		AbrirNavegador: func(_ context.Context, _ browser.OpcoesAbertura) error { return nil },
		ConectarAlvo:   func(_ context.Context, _, _ string) (SessaoCDP, error) { return &sessaoCDPFalhaNavegar{}, nil },
	}
	sol := Solicitacao{Alvo: AlvoChrome, Bastao: Bastao{Slug: "x", Prompt: "y"}, Arquivos: []string{"a", "b", "c"}, DirSaida: t.TempDir()}
	if _, err := drv.Executar(context.Background(), sol); err == nil {
		t.Fatalf("esperava erro quando Navegar para nova conversa falha")
	}
}

func TestAbrirSessaoErroConectarAlvo(t *testing.T) {
	drv := &DriverChrome{
		IntervaloPoll:  time.Millisecond,
		AbrirNavegador: func(_ context.Context, _ browser.OpcoesAbertura) error { return nil },
		ConectarAlvo:   func(_ context.Context, _, _ string) (SessaoCDP, error) { return nil, errors.New("falha conectar") },
	}
	sol := Solicitacao{Alvo: AlvoChrome, Bastao: Bastao{Slug: "x", Prompt: "y"}, Arquivos: []string{"a", "b", "c"}, DirSaida: t.TempDir()}
	if _, err := drv.Executar(context.Background(), sol); err == nil {
		t.Fatalf("esperava erro quando ConectarAlvo falha")
	}
}
