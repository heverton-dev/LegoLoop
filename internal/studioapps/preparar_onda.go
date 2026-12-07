package studioapps

import (
	"fmt"
	"path/filepath"
	"strings"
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
}

// ResultadoPrepararOnda indica o caminho escolhido pelo MODO.json e o resultado da adaptação, quando aplicável.
type ResultadoPrepararOnda struct {
	Escolha       Escolha               `json:"escolha"`
	UsarDiscovery bool                  `json:"usar_discovery"`
	Adaptacao     *ResultadoAdaptarSpec `json:"adaptacao,omitempty"`
}

// PrepararOnda lê e valida MODO.json (inclusive hashes de spec_origem e dag_origem) e despacha:
// quando origem é "processo", gera o pacote Studio auditado em DirSaida;
// quando origem é "descoberta" (ou legado vazio), devolve UsarDiscovery=true para seguir ao studio-discovery.
func PrepararOnda(cfg ConfigPrepararOnda) (ResultadoPrepararOnda, error) {
	e, err := ConfirmarModo(cfg.DirModo, "", cfg.Raiz)
	if err != nil {
		return ResultadoPrepararOnda{}, err
	}
	if e.Origem != OrigemProcesso {
		return ResultadoPrepararOnda{Escolha: e, UsarDiscovery: true}, nil
	}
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

func resolverCaminhoRef(caminho, raiz string) string {
	p := filepath.FromSlash(strings.TrimSpace(caminho))
	if !filepath.IsAbs(p) && strings.TrimSpace(raiz) != "" {
		return filepath.Join(raiz, p)
	}
	return p
}
