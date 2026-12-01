package studiodiscovery

import (
	"context"
	"errors"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/browser"
)

func TestPlanejarDeterministico(t *testing.T) {
	plano, err := Planejar(OpcoesExecucao{
		VerticalAlvo: "Analistas Financeiros",
		AppAncora:    "Studio BI",
		Categoria:    "Financas",
		Alvo:         AlvoLocal,
	})
	if err != nil {
		t.Fatalf("Planejar falhou: %v", err)
	}
	if plano.Alvo != AlvoLocal || plano.TamanhoSublote != 5 || len(plano.Etapas) != 5 {
		t.Fatalf("plano inesperado: %+v", plano)
	}
	if _, err := Planejar(OpcoesExecucao{Categoria: "Financas", Alvo: "invalido"}); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava ErrEntradaInvalida para alvo invalido, obteve %v", err)
	}
}

func TestExecutarModoChromeVerificaSessao(t *testing.T) {
	chamou := false
	dir := t.TempDir()
	res, err := Executar(context.Background(), OpcoesExecucao{
		VerticalAlvo:  "Analistas Financeiros",
		AppAncora:     "Studio BI",
		Categoria:     "Financas",
		DiretorioOnda: dir,
		Candidatos: []Candidato{
			{Nome: "Studio FPA", Adocao: 90, Paywall: 90, Dor: 90, Gratuidade: 90},
		},
		VerificarSessao: func(_ context.Context, opts browser.OpcoesVerificacao) (browser.ReciboSessao, error) {
			chamou = true
			return browser.ReciboSessao{
				SchemaVersion: browser.SchemaReciboSessao,
				Porta:         9222,
				Autenticado:   true,
				Status:        "pronto",
			}, nil
		},
	})
	if err != nil {
		t.Fatalf("Executar modo chrome falhou: %v", err)
	}
	if !chamou {
		t.Fatalf("VerificarSessao nao foi chamado no modo chrome padrao")
	}
	if res.Alvo != AlvoChrome || res.Sessao == nil || !res.Sessao.Autenticado {
		t.Fatalf("sessao inesperada: %+v", res.Sessao)
	}
	if res.Manifesto == nil || len(res.Manifesto.Apps) != 1 {
		t.Fatalf("manifesto nao gerado: %+v", res.Manifesto)
	}
}

func TestExecutarModoChromeBloqueadoSemBurlar(t *testing.T) {
	_, err := Executar(context.Background(), OpcoesExecucao{
		Categoria: "Financas",
		Alvo:      AlvoChrome,
		VerificarSessao: func(_ context.Context, _ browser.OpcoesVerificacao) (browser.ReciboSessao, error) {
			return browser.ReciboSessao{Autenticado: false, Status: "login_necessario"}, browser.ErrSessaoBloqueada
		},
	})
	if !errors.Is(err, browser.ErrSessaoBloqueada) {
		t.Fatalf("esperava ErrSessaoBloqueada, obteve %v", err)
	}
}

func TestExecutarModoLocalNaoChamaBrowser(t *testing.T) {
	chamou := false
	dir := t.TempDir()
	res, err := Executar(context.Background(), OpcoesExecucao{
		Alvo:          AlvoLocal,
		VerticalAlvo:  "Analistas Financeiros",
		AppAncora:     "Studio BI",
		Categoria:     "Financas",
		DiretorioOnda: dir,
		Candidatos: []Candidato{
			{Nome: "Studio FPA", Adocao: 95, Paywall: 90, Dor: 85, Gratuidade: 80},
		},
		VerificarSessao: func(_ context.Context, _ browser.OpcoesVerificacao) (browser.ReciboSessao, error) {
			chamou = true
			return browser.ReciboSessao{}, nil
		},
	})
	if err != nil {
		t.Fatalf("Executar modo local falhou: %v", err)
	}
	if chamou {
		t.Fatalf("modo local nao deveria chamar VerificarSessao")
	}
	if res.Alvo != AlvoLocal || res.Sessao != nil || res.Manifesto == nil {
		t.Fatalf("resultado modo local inesperado: %+v", res)
	}
}

func TestExecutarComAuditoriaAposManifesto(t *testing.T) {
	dir := t.TempDir()
	res, err := Executar(context.Background(), OpcoesExecucao{
		Alvo:                 AlvoLocal,
		Categoria:            "Financas",
		DiretorioOnda:        dir,
		AuditarAposManifesto: true,
		Candidatos: []Candidato{
			{Nome: "Studio FPA", Adocao: 95, Paywall: 90, Dor: 85, Gratuidade: 80},
		},
	})
	if !errors.Is(err, ErrAuditoriaReprovada) {
		t.Fatalf("esperava ErrAuditoriaReprovada sem arquivos .md, obteve %v", err)
	}
	if res.Recibo == nil || res.Recibo.CodigoSaida != 1 {
		t.Fatalf("recibo esperado com codigo 1, obteve %+v", res.Recibo)
	}
}
