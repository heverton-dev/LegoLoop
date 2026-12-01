package studiodiscovery

import (
	"context"
	"fmt"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/browser"
)

// Planejar produz o plano deterministico das Etapas F0 a F4 para uma onda.
func Planejar(opts OpcoesExecucao) (PlanoOnda, error) {
	cat, err := validarPalavraUnica(opts.Categoria, "categoria")
	if err != nil {
		return PlanoOnda{}, err
	}
	alvo, err := resolverAlvo(opts.Alvo, AlvoLocal)
	if err != nil {
		return PlanoOnda{}, err
	}
	tamSublote, universo, err := resolverParametrosManifesto(OpcoesManifesto{
		TamanhoSublote:     opts.TamanhoSublote,
		UniversoDescoberta: opts.UniversoDescoberta,
	})
	if err != nil {
		return PlanoOnda{}, err
	}
	limite := opts.Limite
	if limite <= 0 {
		limite = SelecaoFinalPadrao
	}
	return PlanoOnda{
		VerticalAlvo: strings.TrimSpace(opts.VerticalAlvo), AppAncora: strings.TrimSpace(opts.AppAncora),
		Categoria: cat, Alvo: alvo, UniversoDescoberta: universo,
		SelecaoFinal: limite, TamanhoSublote: tamSublote,
		Etapas: []string{
			"F0-Ingestao", "F1-Pesquisa-Ranking", "F2-Acoplamento-Manifesto",
			"F3-Sintese-Sublotes", "F4-Auditoria-Binaria",
		},
		PaletaBloqueada: append([]string(nil), opts.PaletaBloqueada...),
	}, nil
}

// Executar coordena sessao opcional no Chrome 9222, planejamento, ranking, manifesto e auditoria.
func Executar(ctx context.Context, opts OpcoesExecucao) (ResultadoExecucao, error) {
	alvo, err := resolverAlvo(opts.Alvo, AlvoChrome)
	if err != nil {
		return ResultadoExecucao{}, err
	}
	opts.Alvo = alvo
	plano, err := Planejar(opts)
	if err != nil {
		return ResultadoExecucao{}, err
	}
	res := ResultadoExecucao{Alvo: alvo, Plano: plano}
	if alvo == AlvoChrome {
		sess, err := verificarSessaoChrome(ctx, opts)
		res.Sessao = &sess
		if err != nil {
			return res, err
		}
	}
	return executarNucleo(opts, res)
}

func executarNucleo(opts OpcoesExecucao, res ResultadoExecucao) (ResultadoExecucao, error) {
	if len(opts.Candidatos) == 0 {
		return res, nil
	}
	ranqueados, err := Ranquear(opts.Candidatos, opts.Existentes, opts.Limite)
	if err != nil {
		return res, err
	}
	res.Ranqueados = ranqueados
	if len(ranqueados) == 0 {
		return res, nil
	}
	manifest, err := GerarManifestoOnda(ranqueados, OpcoesManifesto{
		VerticalAlvo:       opts.VerticalAlvo,
		AppAncora:          opts.AppAncora,
		Categoria:          opts.Categoria,
		UniversoDescoberta: opts.UniversoDescoberta,
		TamanhoSublote:     opts.TamanhoSublote,
		PaletaBloqueada:    opts.PaletaBloqueada,
		DirSaida:           opts.DiretorioOnda,
	})
	if err != nil {
		return res, err
	}
	res.Manifesto = &manifest
	if opts.AuditarAposManifesto && strings.TrimSpace(opts.DiretorioOnda) != "" {
		recibo, err := AuditarLote(opts.DiretorioOnda, manifest, opts.PaletaBloqueada, OpcoesAuditoria{
			Alvo:  res.Alvo,
			Agora: opts.Agora,
		})
		res.Recibo = &recibo
		return res, err
	}
	return res, nil
}

func verificarSessaoChrome(ctx context.Context, opts OpcoesExecucao) (browser.ReciboSessao, error) {
	verificar := opts.VerificarSessao
	if verificar == nil {
		verificar = browser.VerificarSessao
	}
	nav := opts.Navegador
	if strings.TrimSpace(nav.DirSaida) == "" {
		nav.DirSaida = strings.TrimSpace(opts.DiretorioOnda)
	}
	return verificar(ctx, nav)
}

func resolverAlvo(alvo, padrao string) (string, error) {
	limpo := strings.ToLower(strings.TrimSpace(alvo))
	if limpo == "" {
		return padrao, nil
	}
	if limpo != AlvoChrome && limpo != AlvoLocal {
		return "", fmt.Errorf("%w: alvo %q deve ser %q ou %q", ErrEntradaInvalida, alvo, AlvoChrome, AlvoLocal)
	}
	return limpo, nil
}
