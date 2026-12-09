package cli

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/studioapps"
	"github.com/heverton-dev/LegoLoop/internal/studiodiscovery"
)

type flagsPrepararOnda struct {
	onda, dest, modoDir, raiz, categoria, vertical, ancora, nome, alvo, paleta, entrada, perfil, catalogo string
	porta                                                                                                 int
	comoJSON                                                                                              bool
}

// studioAppsPrepararOnda é o despachante do n01: lê MODO.json e escolhe adaptar-spec ou studio-discovery.
func studioAppsPrepararOnda(ctx context.Context, args []string, d Deps) int {
	f, ok := parseFlagsPrepararOnda(args, d)
	if !ok {
		return 2
	}
	dirModo, ok := destinoSeguro(d, "studio-apps preparar-onda", f.modoDir, f.onda, "n00_confirmar_modo")
	if !ok {
		return 2
	}
	dirSaida, ok := destinoSeguro(d, "studio-apps preparar-onda", f.dest, f.onda, "n01_studio_discovery")
	if !ok {
		return 2
	}
	res, err := studioapps.PrepararOnda(studioapps.ConfigPrepararOnda{
		DirModo: dirModo, DirSaida: dirSaida, Raiz: f.raiz,
		NomeApp: f.nome, Categoria: f.categoria, Vertical: f.vertical, Ancora: f.ancora,
		CatalogoSuite: f.catalogo,
	})
	if err != nil {
		fmt.Fprintf(d.Stderr, "studio-apps preparar-onda: %v\n", err)
		return 1
	}
	if res.UsarDiscovery {
		return despacharDiscoveryOnda(ctx, f, dirSaida, d)
	}
	if f.comoJSON {
		return escreverJSONBrowser(d, res)
	}
	if res.Reversa != nil {
		rv := res.Reversa
		fmt.Fprintf(d.Stdout, "onda preparada via engenharia reversa (%s): %s (%d arquivos, craft=%v)\n", rv.Classificacao.ClasseAlvo, rv.CaminhoEnvelope, rv.ArquivosLidos, rv.CraftUtilizado)
		return 0
	}
	ad := res.Adaptacao
	fmt.Fprintf(d.Stdout, "onda preparada via processo %s: %s (%s, porte=%s tier=%d)\n", res.Escolha.Processo, ad.ArquivoSpec, ad.App.Slug, ad.Porte, ad.Tier)
	return 0
}

func parseFlagsPrepararOnda(args []string, d Deps) (flagsPrepararOnda, bool) {
	fs := newFlags("studio-apps preparar-onda", d)
	var f flagsPrepararOnda
	fs.StringVar(&f.onda, "onda", "", "nome da onda em projetos/studio-apps/<onda>")
	fs.StringVar(&f.dest, "dest", "", "pasta de saída do n01 (padrão: --onda)")
	fs.StringVar(&f.modoDir, "modo-dir", "", "pasta com MODO.json (padrão: n00_confirmar_modo da --onda)")
	fs.StringVar(&f.raiz, "raiz", "", "raiz para caminhos relativos de MODO.json")
	fs.StringVar(&f.categoria, "categoria", "", "categoria em palavra única")
	fs.StringVar(&f.vertical, "vertical", "", "vertical alvo da onda")
	fs.StringVar(&f.ancora, "ancora", "", "app âncora da onda")
	fs.StringVar(&f.nome, "nome", "", "nome do app Studio (caminho processo)")
	fs.StringVar(&f.alvo, "alvo", studiodiscovery.AlvoLocal, "alvo do discovery quando origem=descoberta (local|chrome)")
	fs.StringVar(&f.paleta, "paleta", "", "cores bloqueadas para o discovery")
	fs.StringVar(&f.entrada, "entrada", "", "arquivo JSON opcional de candidatos para o discovery")
	fs.StringVar(&f.perfil, "perfil", "", "perfil Chrome para o discovery")
	fs.IntVar(&f.porta, "porta", 0, "porta CDP para o discovery")
	fs.StringVar(&f.catalogo, "catalogo", raizArtefatos+"/CATALOGO_SUITE.json", "catálogo local para bloqueio de cor")
	fs.BoolVar(&f.comoJSON, "json", false, "saída em JSON")
	return f, fs.Parse(args) == nil
}

func despacharDiscoveryOnda(ctx context.Context, f flagsPrepararOnda, dirSaida string, d Deps) int {
	var dArgs []string
	adicionar := func(chave, valor string) {
		if strings.TrimSpace(valor) != "" {
			dArgs = append(dArgs, chave, valor)
		}
	}
	adicionar("--categoria", f.categoria)
	adicionar("--vertical", f.vertical)
	adicionar("--ancora", f.ancora)
	adicionar("--alvo", f.alvo)
	adicionar("--dir", dirSaida)
	adicionar("--paleta", f.paleta)
	adicionar("--entrada", f.entrada)
	adicionar("--perfil", f.perfil)
	if f.porta > 0 {
		dArgs = append(dArgs, "--porta", strconv.Itoa(f.porta))
	}
	if f.comoJSON {
		dArgs = append(dArgs, "--json")
	}
	return cmdStudioDiscoveryExecutar(ctx, dArgs, d)
}
