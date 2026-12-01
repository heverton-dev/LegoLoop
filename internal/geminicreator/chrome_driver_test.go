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
