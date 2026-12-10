package cli

import (
	"fmt"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/studioapps"
)

// studioAppsAdaptarSpec converte a SPEC e o DAG de um Processo LegoLoop em pacote Studio auditado.
func studioAppsAdaptarSpec(args []string, d Deps) int {
	fs := newFlags("studio-apps adaptar-spec", d)
	processo := fs.String("processo", "", "slug de um Processo canonizado (preenche --spec e --dag)")
	raiz := fs.String("raiz", ".", "raiz do repositório para localizar --processo")
	spec := fs.String("spec", "", "caminho da SPEC do Processo LegoLoop")
	dagArq := fs.String("dag", "", "caminho do DAG do Processo LegoLoop")
	nome := fs.String("nome", "", "nome do app Studio (ex.: Studio Fiscal; opcional)")
	categoria := fs.String("categoria", "", "categoria em palavra única (padrão: Automacao)")
	vertical := fs.String("vertical", "", "vertical alvo da onda (padrão: nome do Processo)")
	ancora := fs.String("ancora", "", "app âncora da onda (padrão: nome do app)")
	catalogo := fs.String("catalogo", raizArtefatos+"/CATALOGO_SUITE.json", "catálogo local para bloqueio de cor")
	dest := fs.String("dest", "", "pasta de saída (padrão: n01_studio_discovery da --onda)")
	onda := fs.String("onda", "", "nome da onda: grava em projetos/studio-apps/<onda>/n01_studio_discovery")
	comoJSON := fs.Bool("json", false, "saída em JSON")
	if fs.Parse(args) != nil {
		return 2
	}
	specCaminho, dagCaminho, codigo := resolverSpecDAGAdaptar(*processo, *raiz, *spec, *dagArq, d)
	if codigo != 0 {
		return codigo
	}
	destino, ok := destinoSeguro(d, "studio-apps adaptar-spec", *dest, *onda, "n01_studio_discovery")
	if !ok {
		return 2
	}
	return executarAdaptarSpec(d, studioapps.ConfigAdaptarSpec{
		SpecProcesso:  specCaminho,
		DAGProcesso:   dagCaminho,
		NomeApp:       *nome,
		Categoria:     *categoria,
		Vertical:      *vertical,
		Ancora:        *ancora,
		CatalogoSuite: *catalogo,
		DirSaida:      destino,
	}, *comoJSON)
}

// executarAdaptarSpec adapta a SPEC do Processo e imprime o resultado em texto ou JSON.
func executarAdaptarSpec(d Deps, cfg studioapps.ConfigAdaptarSpec, comoJSON bool) int {
	res, err := studioapps.AdaptarSpecProcesso(cfg)
	if err != nil {
		fmt.Fprintf(d.Stderr, "studio-apps adaptar-spec: %v\n", err)
		return 1
	}
	if comoJSON {
		return escreverJSONBrowser(d, res)
	}
	fmt.Fprintf(d.Stdout, "SPEC Studio gravada em %s (%s, porte=%s tier=%d, manifesto %s)\n", res.ArquivoSpec, res.App.Slug, res.Porte, res.Tier, res.ArquivoManifesto)
	return 0
}

func resolverSpecDAGAdaptar(processo, raiz, spec, dagArq string, d Deps) (string, string, int) {
	spec, dagArq = strings.TrimSpace(spec), strings.TrimSpace(dagArq)
	if p := strings.TrimSpace(processo); p != "" && (spec == "" || dagArq == "") {
		lista, err := listarProcessosStudioCLI(raiz)
		if err != nil {
			fmt.Fprintf(d.Stderr, "studio-apps adaptar-spec: listar Processos: %v\n", err)
			return "", "", 1
		}
		for _, item := range lista {
			if strings.EqualFold(item.Slug, p) {
				if spec == "" {
					spec = item.Spec
				}
				if dagArq == "" {
					dagArq = item.DAG
				}
				return spec, dagArq, 0
			}
		}
		fmt.Fprintf(d.Stderr, "studio-apps adaptar-spec: Processo %q não encontrado\n", p)
		return "", "", 2
	}
	if spec == "" || dagArq == "" {
		fmt.Fprintln(d.Stderr, "studio-apps adaptar-spec: informe --processo SLUG ou --spec e --dag")
		return "", "", 2
	}
	return spec, dagArq, 0
}
