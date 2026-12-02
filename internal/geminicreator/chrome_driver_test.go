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
	"github.com/heverton-dev/LegoLoop/internal/chatperfil"
)

type sessaoCDPFalsa struct {
	evalRespostas []string
	evalIndice    int
	evalChamadas  []string
	anexados      []string
	navegado      string
	fechado       bool
}

func (s *sessaoCDPFalsa) Navegar(_ context.Context, url string) error {
	s.navegado = url
	return nil
}

func (s *sessaoCDPFalsa) AnexarArquivos(_ context.Context, _ string, arquivos []string) error {
	s.anexados = append([]string(nil), arquivos...)
	return nil
}

func (s *sessaoCDPFalsa) Avaliar(_ context.Context, expr string) (string, error) {
	s.evalChamadas = append(s.evalChamadas, expr)
	if s.evalIndice >= len(s.evalRespostas) {
		return "PRONTO:resposta gerada com sucesso", nil
	}
	res := s.evalRespostas[s.evalIndice]
	s.evalIndice++
	return res, nil
}

func (s *sessaoCDPFalsa) Fechar() error {
	s.fechado = true
	return nil
}

func TestDriverChromeProcessoCompleto(t *testing.T) {
	dir := t.TempDir()
	fake := &sessaoCDPFalsa{
		evalRespostas: []string{
			"OK",                                // check login
			"OK_MODO_EXEC",                      // ativar modo executor
			"OK",                                // inserir prompt e enviar
			"GERANDO",                           // poll 1
			"PRONTO:# Resposta Studio Terminal", // poll 2
		},
	}
	drv := &DriverChrome{
		URLGemini:      "https://gemini.google.com/app",
		IntervaloPoll:  1 * time.Millisecond,
		ConectarSessao: func(_ context.Context) (SessaoCDP, error) { return fake, nil },
	}
	sol := Solicitacao{
		Alvo:     AlvoChrome,
		Bastao:   Bastao{Slug: "studio-terminal", Nome: "Studio Terminal", Prompt: "Criar app"},
		Arquivos: []string{"a.md", "b.md", "c.md"},
		DirSaida: dir,
		Timeout:  2 * time.Second,
	}
	res, err := drv.Executar(context.Background(), sol)
	if err != nil {
		t.Fatalf("esperava sucesso, obteve: %v", err)
	}
	if res.Status != "sucesso" || len(fake.anexados) != 3 || !fake.fechado {
		t.Fatalf("estado inesperado: res=%+v anexados=%v fechado=%v", res, fake.anexados, fake.fechado)
	}
	arqResp := filepath.Join(dir, "studio-terminal-resposta.md")
	dados, err := os.ReadFile(arqResp)
	if err != nil || !strings.Contains(string(dados), "Resposta Studio Terminal") {
		t.Fatalf("arquivo de resposta ausente ou invalido: err=%v conteudo=%q", err, string(dados))
	}
}

func TestDriverChromeSessaoBloqueada(t *testing.T) {
	fake := &sessaoCDPFalsa{evalRespostas: []string{"BLOQUEADO"}}
	drv := &DriverChrome{
		IntervaloPoll:  1 * time.Millisecond,
		ConectarSessao: func(_ context.Context) (SessaoCDP, error) { return fake, nil },
	}
	sol := Solicitacao{
		Alvo:     AlvoChrome,
		Bastao:   Bastao{Slug: "studio-terminal", Prompt: "Criar"},
		Arquivos: []string{"a.md", "b.md", "c.md"},
		DirSaida: t.TempDir(),
		Timeout:  1 * time.Second,
	}
	_, err := drv.Executar(context.Background(), sol)
	if !errors.Is(err, ErrSessaoBloqueada) {
		t.Fatalf("esperava ErrSessaoBloqueada, obteve: %v", err)
	}
}

func TestDriverChromeTimeout(t *testing.T) {
	fake := &sessaoCDPFalsa{
		evalRespostas: []string{"OK", "OK_MODO_EXEC", "OK", "GERANDO", "GERANDO", "GERANDO", "GERANDO"},
	}
	drv := &DriverChrome{
		IntervaloPoll:  5 * time.Millisecond,
		ConectarSessao: func(_ context.Context) (SessaoCDP, error) { return fake, nil },
	}
	sol := Solicitacao{
		Alvo:     AlvoChrome,
		Bastao:   Bastao{Slug: "studio-terminal", Prompt: "Criar"},
		Arquivos: []string{"a.md", "b.md", "c.md"},
		DirSaida: t.TempDir(),
		Timeout:  15 * time.Millisecond,
	}
	_, err := drv.Executar(context.Background(), sol)
	if !errors.Is(err, ErrTimeoutGeracao) {
		t.Fatalf("esperava ErrTimeoutGeracao, obteve: %v", err)
	}
}

func TestDriverChromeRenomearEFixarConversa(t *testing.T) {
	dir := t.TempDir()
	fake := &sessaoCDPFalsa{
		evalRespostas: []string{
			"OK",                             // check login
			"OK_MODO_EXEC",                   // ativar modo executor
			"OK",                             // inserir prompt e enviar
			"PRONTO:# Resposta Studio Audit", // poll
			"OK_DOWNLOAD",                    // download zip
			"OK_RENOMEADO",                   // renomear conversa
			"OK_FIXADA",                      // fixar conversa
		},
	}
	drv := &DriverChrome{
		IntervaloPoll:  1 * time.Millisecond,
		ConectarSessao: func(_ context.Context) (SessaoCDP, error) { return fake, nil },
	}
	sol := Solicitacao{
		Alvo:           AlvoChrome,
		Bastao:         Bastao{Slug: "studio-audit", Nome: "Studio Audit", Prompt: "Criar Audit"},
		Arquivos:       []string{"a.md", "b.md", "c.md"},
		DirSaida:       dir,
		Timeout:        time.Second,
		TituloConversa: "STUDIO AUDIT - APP 09 - Analistas",
		FixarConversa:  true,
	}
	res, err := drv.Executar(context.Background(), sol)
	if err != nil {
		t.Fatalf("esperava sucesso com renomear+fixar, obteve: %v", err)
	}
	if res.TituloConversa != "STUDIO AUDIT - APP 09 - Analistas" || !res.ConversaFixada {
		t.Fatalf("esperava titulo e fixacao registrados no resultado: %+v", res)
	}
}

func TestDriverChromeRodadasAprimoramento(t *testing.T) {
	dir := t.TempDir()
	pacotes := filepath.Join(dir, "pacotes")
	fake := &sessaoCDPFalsa{
		evalRespostas: []string{
			"OK",                    // check login
			"OK_MODO_EXEC",          // modo executor
			"OK",                    // prompt inicial
			"PRONTO:# App v1",       // resposta inicial
			"OK",                    // rodada 1: ideias
			"PRONTO:Ideias 1",       // resposta ideias 1
			"OK",                    // rodada 1: implementar
			"PRONTO:Implementado 1", // resposta impl 1
			"OK",                    // rodada 2: ideias
			"PRONTO:Ideias 2",       // resposta ideias 2
			"OK",                    // rodada 2: implementar
			"PRONTO:Implementado 2", // resposta impl 2
			"OK_DOWNLOAD",           // download zip
			"OK_RENOMEADO",          // renomear
			"OK_FIXADA",             // fixar
		},
	}
	drv := &DriverChrome{
		IntervaloPoll:  1 * time.Millisecond,
		ConectarSessao: func(_ context.Context) (SessaoCDP, error) { return fake, nil },
	}
	sol := Solicitacao{
		Alvo:                 AlvoChrome,
		Bastao:               Bastao{Slug: "studio-audit", Nome: "Studio Audit", Prompt: "Criar Audit"},
		Arquivos:             []string{"a.md", "b.md", "c.md"},
		DirSaida:             dir,
		DirPacotes:           pacotes,
		RodadasAprimoramento: 2,
		Timeout:              2 * time.Second,
		TituloConversa:       "STUDIO AUDIT - APP 09 - Analistas",
		FixarConversa:        true,
	}
	res, err := drv.Executar(context.Background(), sol)
	if err != nil {
		t.Fatalf("rodadas aprimoramento falharam: %v", err)
	}
	if res.RodadasExecutadas != 2 || res.Status != "sucesso" {
		t.Fatalf("resultado inesperado: %+v", res)
	}
}

func TestDriverChromeHerdaPerfilAtivoBrowser(t *testing.T) {
	home := t.TempDir()
	err := browser.SalvarEstado(home, browser.EstadoNavegador{
		PerfilDiretorio: "Profile 4",
		PerfilNome:      "Claudia",
		Porta:           19999,
	})
	if err != nil {
		t.Fatalf("SalvarEstado: %v", err)
	}
	var recebido browser.OpcoesAbertura
	fake := &sessaoCDPFalsa{}
	drv := &DriverChrome{
		Home: home,
		AbrirNavegador: func(_ context.Context, opts browser.OpcoesAbertura) error {
			recebido = opts
			return nil
		},
		ConectarAlvo: func(_ context.Context, _, _ string) (SessaoCDP, error) {
			return fake, nil
		},
	}
	sess, err := drv.abrirSessao(context.Background())
	if err != nil {
		t.Fatalf("abrirSessao: %v", err)
	}
	_ = sess.Fechar()
	if recebido.PerfilDiretorio != "Profile 4" || recebido.Porta != 19999 {
		t.Fatalf("esperava Profile 4 e porta 19999, obteve %+v", recebido)
	}
}

// O perfil gemini embutido e o DriverChrome precisam concordar nos seletores e no host de login.
func TestPerfilGeminiValidaEFicaSincronizadoComODriverChrome(t *testing.T) {
	p, err := PerfilGemini()
	if err != nil {
		t.Fatal(err)
	}
	if p.ID != "gemini" || p.URL != urlGeminiPadrao || p.Seletores.Anexo != seletorArquivoGemini || len(p.HostsLogin) != 1 || !strings.Contains(jsCheckSessao, p.HostsLogin[0]) {
		t.Fatalf("perfil divergente da constante do driver: %+v", p)
	}
	for _, parte := range strings.Split(p.Seletores.Parar, ", ") {
		if !strings.Contains(jsStatusGeracao, parte) {
			t.Fatalf("jsStatusGeracao sem o seletor parar %q", parte)
		}
	}
	for _, parte := range strings.Split(p.Seletores.Resposta, ", ") {
		if !strings.Contains(jsStatusGeracao, parte) {
			t.Fatalf("jsStatusGeracao sem o seletor resposta %q", parte)
		}
	}
	envio, err := montarJSEnvioPrompt("x")
	if err != nil {
		t.Fatal(err)
	}
	for _, parte := range append(strings.Split(p.Seletores.Enviar, ", "), strings.Split(p.Seletores.CaixaTexto, ", ")...) {
		if !strings.Contains(envio, parte) {
			t.Fatalf("montarJSEnvioPrompt sem o seletor %q", parte)
		}
	}
	o := p.Organizacao
	renomear, err := montarJSRenomearConversa("t")
	if err != nil || !strings.Contains(renomear, o.Renomear[len(`button[data-test-id="`):len(o.Renomear)-2]) || !strings.Contains(renomear, o.Confirmar[len(`button[data-test-id="`):len(o.Confirmar)-2]) {
		t.Fatalf("renomear divergente: %v", err)
	}
	if !strings.Contains(montarJSFixarConversa(), o.Fixar[len(`button[data-test-id="`):len(o.Fixar)-2]) {
		t.Fatal("fixar divergente")
	}
	alvos := []string{"tare" + "fas", "tas" + "ks", "tas" + "k"}
	if len(p.Preparo) != 1 || len(p.Preparo[0].ClicarTexto) != len(alvos) {
		t.Fatalf("preparo do modo executor: %+v", p.Preparo)
	}
	for i, a := range alvos {
		if p.Preparo[0].ClicarTexto[i] != a || !strings.Contains(jsAtivarModoExec, `"`+a[:3]) {
			t.Fatalf("texto do modo executor %d: %q", i, p.Preparo[0].ClicarTexto[i])
		}
	}
}

func TestNovoDriverEscolheOPerfil(t *testing.T) {
	for _, id := range []string{"", "gemini"} {
		d, err := NovoDriver(Config{Alvo: AlvoChrome, Perfil: id, PortaCDP: 9222})
		if _, ok := d.(*DriverChrome); err != nil || !ok {
			t.Fatalf("perfil %q usa o DriverChrome: %T %v", id, d, err)
		}
	}
	dir := t.TempDir()
	if err := chatperfil.NovoArmazem(dir).Salvar(perfilDeTeste()); err != nil {
		t.Fatal(err)
	}
	d, err := NovoDriver(Config{Alvo: AlvoChrome, Perfil: "chat-teste", DirPerfis: dir})
	if _, ok := d.(*DriverPerfil); err != nil || !ok {
		t.Fatalf("perfil do armaém usa o DriverPerfil: %T %v", d, err)
	}
	_, err = NovoDriver(Config{Alvo: AlvoChrome, Perfil: "nao-existe", DirPerfis: dir})
	if !errors.Is(err, ErrEntradaInvalida) || !strings.Contains(err.Error(), "chat-perfil mapear") {
		t.Fatalf("perfil desconhecido: %v", err)
	}
	_, err = NovoDriver(Config{Alvo: AlvoGeminiApp, Perfil: "chat-teste", DirPerfis: dir})
	if !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("perfil com gemini-app deve falhar: %v", err)
	}
	_, err = NovoDriver(Config{Alvo: AlvoChrome, Perfil: "Inválido/..", DirPerfis: dir})
	if !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("id inválido: %v", err)
	}
}
