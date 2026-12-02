package chatperfil

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

// sessaoFalsa implementa browser.SessaoCDP sem navegador. Cada Avaliar chama avaliar.
type sessaoFalsa struct {
	avaliar     func(expr string) (string, error)
	destinos    []string
	expressoes  []string
	erroNavegar error
}

func (s *sessaoFalsa) Navegar(_ context.Context, destino string) error {
	s.destinos = append(s.destinos, destino)
	return s.erroNavegar
}

func (s *sessaoFalsa) AnexarArquivos(context.Context, string, []string) error { return nil }

func (s *sessaoFalsa) Avaliar(_ context.Context, expr string) (string, error) {
	s.expressoes = append(s.expressoes, expr)
	return s.avaliar(expr)
}

func (s *sessaoFalsa) Fechar() error { return nil }

func domJSON(t *testing.T, els []elemento) string {
	t.Helper()
	raw, err := json.Marshal(els)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func sessaoComDOM(t *testing.T, els []elemento) *sessaoFalsa {
	t.Helper()
	dom := domJSON(t, els)
	return &sessaoFalsa{avaliar: func(string) (string, error) { return dom, nil }}
}

func domBasico() []elemento {
	return []elemento{
		{Seletor: `div[contenteditable="true"]`, Tag: "div", Editavel: true, Visivel: true, Role: "textbox"},
		{Seletor: `button[aria-label="Send"]`, Tag: "button", Aria: "Send", Visivel: true},
		{Seletor: `input[type="file"]`, Tag: "input", Tipo: "file", Visivel: false},
	}
}

func opcoesMapa() OpcoesMapa {
	return OpcoesMapa{ID: "meu-chat", Nome: "Meu Chat", URL: "https://chat.site.org/", Agora: func() time.Time { return time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC) }}
}

func TestMapearGravaSeletoresPorHeuristica(t *testing.T) {
	sess := sessaoComDOM(t, domBasico())
	p, err := Mapear(context.Background(), sess, opcoesMapa())
	if err != nil {
		t.Fatal(err)
	}
	if p.Seletores.CaixaTexto != `div[contenteditable="true"]` || p.Seletores.Enviar != `button[aria-label="Send"]` || p.Seletores.Anexo != `input[type="file"]` {
		t.Fatalf("seletores errados: %+v", p.Seletores)
	}
	if !p.Recursos.AnexarArquivo || p.Recursos.BaixarZip || p.Recursos.ModeloVisivel {
		t.Fatalf("recursos errados: %+v", p.Recursos)
	}
	if p.ID != "meu-chat" || p.SchemaVersion != SchemaPerfil || p.URL != "https://chat.site.org/" || p.EsperaRespSeg != 300 || p.MapeadoEm != "2026-12-02T10:00:00Z" {
		t.Fatalf("cabeçalho errado: %+v", p)
	}
	if len(sess.destinos) != 1 || sess.destinos[0] != "https://chat.site.org/" || len(sess.expressoes) != 1 {
		t.Fatalf("uma navegação e uma coleta esperadas: %v %d", sess.destinos, len(sess.expressoes))
	}
}

func TestMapearAchaRespostaLogadoPararEDownload(t *testing.T) {
	els := append(domBasico(),
		elemento{Seletor: `[data-message-author-role="assistant"]`, Tag: "div", Autor: "assistant", Visivel: true},
		elemento{Seletor: `[data-message-author-role="assistant"]`, Tag: "div", Autor: "assistant", Visivel: true},
		elemento{Seletor: `button[data-testid="profile-button"]`, Tag: "button", Testid: "profile-button", Visivel: true},
		elemento{Seletor: `button[aria-label="Stop generating"]`, Tag: "button", Aria: "Stop generating", Visivel: true},
		elemento{Seletor: `a[download]`, Tag: "a", Baixar: true, Visivel: true},
	)
	p, err := Mapear(context.Background(), sessaoComDOM(t, els), opcoesMapa())
	if err != nil {
		t.Fatal(err)
	}
	s := p.Seletores
	if s.Resposta != `[data-message-author-role="assistant"]` || s.Logado != `button[data-testid="profile-button"]` || s.Parar != `button[aria-label="Stop generating"]` || s.Download != "a[download]" || !p.Recursos.BaixarZip {
		t.Fatalf("seletores errados: %+v %+v", s, p.Recursos)
	}
	if f := Faltantes(p); len(f) != 0 {
		t.Fatalf("nada deve faltar: %v", f)
	}
}

func TestMapearIgnoraElementoInvisivel(t *testing.T) {
	els := append(domBasico(), elemento{Seletor: `button[aria-label="Enviar"]`, Tag: "button", Aria: "Enviar", Visivel: false})
	p, err := Mapear(context.Background(), sessaoComDOM(t, els), opcoesMapa())
	if err != nil || p.Seletores.Enviar != `button[aria-label="Send"]` {
		t.Fatalf("botão invisível não conta: %+v %v", p.Seletores, err)
	}
}

type perguntadorFalso struct {
	chamadas   int
	campo      string
	candidatos []string
	resposta   string
	err        error
}

func (f *perguntadorFalso) Escolher(_ context.Context, campo string, candidatos []string) (string, error) {
	f.chamadas, f.campo, f.candidatos = f.chamadas+1, campo, candidatos
	return f.resposta, f.err
}

func domAmbiguo() []elemento {
	return append(domBasico(), elemento{Seletor: `button[aria-label="Enviar"]`, Tag: "button", Aria: "Enviar", Visivel: true})
}

func TestMapearAmbiguidadeRetornaErroComOsDoisCandidatos(t *testing.T) {
	pergunta := &perguntadorFalso{err: errors.New("operador cancelou")}
	op := opcoesMapa()
	op.Perguntador = pergunta
	p, err := Mapear(context.Background(), sessaoComDOM(t, domAmbiguo()), op)
	if !errors.Is(err, ErrSeletorAmbiguo) || p.ID != "" {
		t.Fatalf("esperava ErrSeletorAmbiguo e perfil vazio: %+v %v", p, err)
	}
	var amb *AmbiguidadeError
	if !errors.As(err, &amb) || amb.Campo != "enviar" || len(amb.Candidatos) != 2 {
		t.Fatalf("ambiguidade deve trazer os 2 candidatos: %+v", amb)
	}
	if pergunta.chamadas != 1 || pergunta.campo != "enviar" || len(pergunta.candidatos) != 2 {
		t.Fatalf("o Perguntador deve receber os 2 candidatos: %+v", pergunta)
	}
}

func TestMapearAmbiguidadeSemPerguntadorOuEscolhaInvalida(t *testing.T) {
	if _, err := Mapear(context.Background(), sessaoComDOM(t, domAmbiguo()), opcoesMapa()); !errors.Is(err, ErrSeletorAmbiguo) {
		t.Fatalf("sem Perguntador: %v", err)
	}
	op := opcoesMapa()
	op.Perguntador = &perguntadorFalso{resposta: `button[aria-label="Outro"]`}
	if _, err := Mapear(context.Background(), sessaoComDOM(t, domAmbiguo()), op); !errors.Is(err, ErrSeletorAmbiguo) {
		t.Fatalf("escolha fora dos candidatos deve reprovar: %v", err)
	}
}

func TestMapearUsaAEscolhaDoOperador(t *testing.T) {
	op := opcoesMapa()
	op.Perguntador = &perguntadorFalso{resposta: `button[aria-label="Enviar"]`}
	p, err := Mapear(context.Background(), sessaoComDOM(t, domAmbiguo()), op)
	if err != nil || p.Seletores.Enviar != `button[aria-label="Enviar"]` {
		t.Fatalf("deve usar a escolha: %+v %v", p.Seletores, err)
	}
}

func TestMapearFalhasDeEntradaESessao(t *testing.T) {
	vazia := &sessaoFalsa{avaliar: func(string) (string, error) { t.Fatal("não deve avaliar"); return "", nil }}
	op := opcoesMapa()
	op.URL = "http://inseguro.org"
	if _, err := Mapear(context.Background(), vazia, op); !errors.Is(err, ErrURLInsegura) || len(vazia.destinos) != 0 {
		t.Fatalf("url insegura não toca a sessão: %v", err)
	}
	nav := &sessaoFalsa{erroNavegar: errors.New("sem rede"), avaliar: vazia.avaliar}
	if _, err := Mapear(context.Background(), nav, opcoesMapa()); err == nil || !strings.Contains(err.Error(), "sem rede") {
		t.Fatalf("erro de navegação: %v", err)
	}
	falha := &sessaoFalsa{avaliar: func(string) (string, error) { return "", errors.New("cdp caiu") }}
	if _, err := Mapear(context.Background(), falha, opcoesMapa()); err == nil || !strings.Contains(err.Error(), "cdp caiu") {
		t.Fatalf("erro de coleta: %v", err)
	}
	ruim := &sessaoFalsa{avaliar: func(string) (string, error) { return "{nao json", nil }}
	if _, err := Mapear(context.Background(), ruim, opcoesMapa()); err == nil {
		t.Fatal("saída que não é JSON deve falhar")
	}
}

func TestFaltantesListaOsObrigatoriosAusentes(t *testing.T) {
	p, err := Mapear(context.Background(), sessaoComDOM(t, domBasico()), opcoesMapa())
	if err != nil {
		t.Fatal(err)
	}
	f := Faltantes(p)
	if len(f) != 2 || f[0] != "resposta" || f[1] != "logado" {
		t.Fatalf("faltam resposta e logado: %v", f)
	}
}

func TestJSColetarNaoCarregaTextoDeUsuario(t *testing.T) {
	js := JSColetarElementos()
	if !strings.Contains(js, "JSON.stringify") || strings.Contains(js, "%s") {
		t.Fatalf("script de coleta inesperado: %s", js)
	}
}

func TestMapearPrefereSubmitEDicasDeTexto(t *testing.T) {
	els := []elemento{
		{Seletor: "textarea.a", Tag: "textarea", Visivel: true, Dica: "Ask me"},
		{Seletor: `button[aria-label="Send"]`, Tag: "button", Aria: "Send", Visivel: true},
		{Seletor: `input[type="submit"]`, Tag: "input", Tipo: "submit", Dica: "Send", Visivel: true},
		{Seletor: `button[aria-label="Account menu"]`, Tag: "button", Aria: "Account menu", Visivel: true},
	}
	op := opcoesMapa()
	op.Agora = nil
	p, err := Mapear(context.Background(), sessaoComDOM(t, els), op)
	if err != nil {
		t.Fatal(err)
	}
	if p.Seletores.Enviar != `input[type="submit"]` || p.Seletores.CaixaTexto != "textarea.a" || p.Seletores.Logado != `button[aria-label="Account menu"]` {
		t.Fatalf("seleção inesperada: %+v", p.Seletores)
	}
	if p.MapeadoEm == "" {
		t.Fatal("o relógio padrão deve preencher mapeado_em")
	}
}

func TestAmbiguidadeErrorCitaOsCandidatos(t *testing.T) {
	msg := (&AmbiguidadeError{Campo: "enviar", Candidatos: []string{"a", "b"}}).Error()
	if !strings.Contains(msg, "enviar") || !strings.Contains(msg, "a | b") || !strings.Contains(msg, "2 candidatos") {
		t.Fatalf("mensagem inesperada: %s", msg)
	}
}
