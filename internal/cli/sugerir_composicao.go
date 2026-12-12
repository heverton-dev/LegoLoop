package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/suggest"
)

type sugerirComposicaoOpts struct {
	tema, vault, docs string
	limite, escolher  int
	yes, asJSON       bool
}

type sugerirComposicaoDeps struct {
	carregar      func(vault, docs string) (suggest.DepsComposicao, error)
	executarEtapa func(ctx context.Context, etapa string, sug suggest.SugestaoComposicao) error
}

func cmdSugerirComposicao(ctx context.Context, args []string, d Deps) int {
	return executarSugerirComposicao(ctx, args, d, sugerirComposicaoDeps{})
}

func executarSugerirComposicao(ctx context.Context, args []string, d Deps, scDeps sugerirComposicaoDeps) int {
	o, code := parseSugerirComposicaoOpts(args, d)
	if code != 0 {
		return code
	}
	roots, err := refinarRoots(refinarOpts{vault: o.vault, docs: o.docs}, d)
	if err != nil {
		return fail(d, err)
	}
	deps, err := carregarComposicao(roots.Vault, roots.Docs, scDeps)
	if err != nil {
		return fail(d, err)
	}
	res, err := suggest.SugerirComposicoes(montarPedidoComposicao(o), deps)
	if err != nil {
		return fail(d, err)
	}
	if o.asJSON && o.escolher == 0 {
		return escreverJSON(d, res)
	}
	imprimirSugestoesComposicao(d, res)
	escolha := resolverEscolha(o, d, len(res.Sugestoes))
	if escolha == 0 {
		return 0
	}
	if escolha < 1 || escolha > len(res.Sugestoes) {
		return fail(d, suggest.ErrEscolhaInvalida)
	}
	return aplicarEscolhaComposicao(ctx, res.Sugestoes[escolha-1], roots.Vault, roots.Docs, d, scDeps)
}

func parseSugerirComposicaoOpts(args []string, d Deps) (sugerirComposicaoOpts, int) {
	var o sugerirComposicaoOpts
	fs := newFlags("sugerir-composicao", d)
	fs.StringVar(&o.tema, "tema", "", "tema para direcionar as sugestões")
	fs.IntVar(&o.limite, "limite", 5, "máximo de sugestões exibidas")
	fs.IntVar(&o.escolher, "escolher", 0, "índice da sugestão para fabricar e canonizar")
	fs.BoolVar(&o.yes, "yes", false, "executa sem pedir confirmação interativa")
	fs.BoolVar(&o.asJSON, "json", false, "imprime as sugestões em JSON")
	fs.StringVar(&o.vault, "vault", "", "cofre canônico (padrão ~/.aidd/canonical)")
	fs.StringVar(&o.docs, "docs", "", "raiz do projeto que tem docs/ (padrão: diretório atual)")
	if err := fs.Parse(args); err != nil {
		return o, 2
	}
	return o, 0
}

func montarPedidoComposicao(o sugerirComposicaoOpts) suggest.PedidoComposicao {
	modo := suggest.ModoGeral
	if strings.TrimSpace(o.tema) != "" {
		modo = suggest.ModoTema
	}
	return suggest.PedidoComposicao{Modo: modo, Tema: o.tema, Limite: o.limite}
}

func carregarComposicao(vault, docs string, scDeps sugerirComposicaoDeps) (suggest.DepsComposicao, error) {
	if scDeps.carregar != nil {
		return scDeps.carregar(vault, docs)
	}
	return suggest.CarregarDepsComposicao(vault)
}

func escreverJSON(d Deps, v any) int {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fail(d, err)
	}
	fmt.Fprintln(d.Stdout, string(b))
	return 0
}

func imprimirSugestoesComposicao(d Deps, res suggest.ResultadoComposicao) {
	fmt.Fprint(d.Stdout, suggest.FormatarMarkdownComposicao(res))
	if caminho, err := suggest.GravarMarkdownTemporario(res); err == nil {
		fmt.Fprintf(d.Stdout, "Markdown temporário: %s\n\n", caminho)
	}
}

func resolverEscolha(o sugerirComposicaoOpts, d Deps, total int) int {
	if o.escolher != 0 {
		return o.escolher
	}
	if total == 0 || o.yes || d.Stdin == nil {
		return 0
	}
	fmt.Fprint(d.Stdout, "Escolha o número da sugestão (0 para sair): ")
	sc := bufio.NewScanner(d.Stdin)
	if !sc.Scan() {
		return 0
	}
	n, err := strconv.Atoi(strings.TrimSpace(sc.Text()))
	if err != nil {
		return -1
	}
	return n
}

func aplicarEscolhaComposicao(ctx context.Context, sug suggest.SugestaoComposicao, vault, docs string, d Deps, scDeps sugerirComposicaoDeps) int {
	exec := scDeps.executarEtapa
	if exec == nil {
		exec = executarEtapaPadrao(vault, docs, d)
	}
	for _, etapa := range []string{"fabricar", "canonizar", "espinha-verificar"} {
		if err := exec(ctx, etapa, sug); err != nil {
			return fail(d, err)
		}
	}
	return 0
}

func executarEtapaPadrao(vault, docs string, d Deps) func(context.Context, string, suggest.SugestaoComposicao) error {
	return func(ctx context.Context, etapa string, sug suggest.SugestaoComposicao) error {
		switch etapa {
		case "fabricar":
			code := cmdFabricar(ctx, []string{sug.NomeSugerido, "--goal", sug.ResumoParagrafo, "--vault", vault, "--docs", docs, "--yes"}, d)
			if code != 0 {
				return fmt.Errorf("fabricar falhou com código %d", code)
			}
		case "canonizar":
			code := cmdExec(ctx, []string{"legoloop-canonizar", "--vault", vault, "--docs", docs}, d)
			if code != 0 {
				return fmt.Errorf("canonizar falhou com código %d", code)
			}
		case "espinha-verificar":
			code := cmdEspinha(ctx, []string{"verificar"}, d)
			if code != 0 {
				return fmt.Errorf("espinha verificar falhou com código %d", code)
			}
		}
		return nil
	}
}
