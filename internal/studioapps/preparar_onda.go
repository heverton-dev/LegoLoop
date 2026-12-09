package studioapps

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/reversa"
)

// ConfigPrepararOnda configura o despachante do nó n01 a partir do MODO.json da onda.
type ConfigPrepararOnda struct {
	DirModo       string
	DirSaida      string
	Raiz          string
	NomeApp       string
	Categoria     string
	Vertical      string
	Ancora        string
	CatalogoSuite string
	ExecutorCraft reversa.ExecutorCraft
}

// ResultadoPrepararOnda indica o caminho escolhido pelo MODO.json e o resultado da adaptação ou reversa.
type ResultadoPrepararOnda struct {
	Escolha       Escolha                    `json:"escolha"`
	UsarDiscovery bool                       `json:"usar_discovery"`
	Adaptacao     *ResultadoAdaptarSpec      `json:"adaptacao,omitempty"`
	Reversa       *reversa.ResultadoExtracao `json:"reversa,omitempty"`
}

// PrepararOnda lê e valida MODO.json e despacha:
// origem "processo" -> adapta SPEC/DAG;
// origem "reversa" -> executa extração determinística via Craft CLI (zero LLM);
// origem "descoberta" (ou vazio) -> devolve UsarDiscovery=true.
func PrepararOnda(cfg ConfigPrepararOnda) (ResultadoPrepararOnda, error) {
	e, err := ConfirmarModo(cfg.DirModo, "", cfg.Raiz)
	if err != nil {
		return ResultadoPrepararOnda{}, err
	}
	switch e.Origem {
	case OrigemProcesso:
		return prepararViaProcesso(cfg, e)
	case OrigemReversa:
		return prepararViaReversa(cfg, e)
	default:
		return ResultadoPrepararOnda{Escolha: e, UsarDiscovery: true}, nil
	}
}

func prepararViaProcesso(cfg ConfigPrepararOnda, e Escolha) (ResultadoPrepararOnda, error) {
	specPath := resolverCaminhoRef(e.SpecOrigem.Caminho, cfg.Raiz)
	dagPath := resolverCaminhoRef(e.DAGOrigem.Caminho, cfg.Raiz)
	res, err := AdaptarSpecProcesso(ConfigAdaptarSpec{
		SpecProcesso:  specPath,
		DAGProcesso:   dagPath,
		NomeApp:       cfg.NomeApp,
		Categoria:     cfg.Categoria,
		Vertical:      cfg.Vertical,
		Ancora:        cfg.Ancora,
		DirSaida:      cfg.DirSaida,
		CatalogoSuite: cfg.CatalogoSuite,
	})
	if err != nil {
		return ResultadoPrepararOnda{}, fmt.Errorf("%w: %w", ErrAdaptarSpec, err)
	}
	return ResultadoPrepararOnda{Escolha: e, UsarDiscovery: false, Adaptacao: &res}, nil
}

func prepararViaReversa(cfg ConfigPrepararOnda, e Escolha) (ResultadoPrepararOnda, error) {
	execCraft := cfg.ExecutorCraft
	if execCraft == nil {
		execCraft = reversa.NovoCraftCLIRunner()
	}
	slug := strings.TrimSpace(cfg.NomeApp)
	if slug == "" {
		slug = filepath.Base(strings.TrimRight(e.AlvoReversa, `/\`))
	}
	tipo := e.TipoAlvoReversa
	if tipo == "" {
		tipo = inferirTipoAlvoReversa(e.AlvoReversa)
	}
	res, err := reversa.ExecutarExtracaoDeterministica(context.Background(), execCraft, cfg.DirSaida, reversa.PedidoReversa{
		Schema:            reversa.SchemaPedido,
		JobID:             "reversa-" + slug,
		TipoOrigem:        tipo,
		Referencia:        e.AlvoReversa,
		SlugAlvo:          slug,
		BaseLegal:         e.BaseLegalReversa,
		QuebrarVendorLock: e.QuebrarVendorLock,
	})
	if err != nil {
		return ResultadoPrepararOnda{}, fmt.Errorf("%w: %w", ErrAlvoReversaInvalido, err)
	}
	return ResultadoPrepararOnda{Escolha: e, UsarDiscovery: false, Reversa: &res}, nil
}

func resolverCaminhoRef(caminho, raiz string) string {
	p := filepath.FromSlash(strings.TrimSpace(caminho))
	if !filepath.IsAbs(p) && strings.TrimSpace(raiz) != "" {
		return filepath.Join(raiz, p)
	}
	return p
}
