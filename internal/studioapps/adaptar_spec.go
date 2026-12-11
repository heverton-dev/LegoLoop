package studioapps

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/jail"
	"github.com/heverton-dev/LegoLoop/internal/studiodiscovery"
)

// ErrAdaptarSpec indica falha de contrato ou entrada inválida ao converter um Processo em SPEC Studio.
var ErrAdaptarSpec = errors.New("studioapps: adaptar spec")

const categoriaAdaptarPadrao = "Automacao"

// ConfigAdaptarSpec define as entradas do adaptador de Processo (SPEC + DAG) para SPEC Studio.
type ConfigAdaptarSpec struct {
	SpecProcesso    string   `json:"spec_processo"`
	DAGProcesso     string   `json:"dag_processo"`
	NomeApp         string   `json:"nome_app,omitempty"`
	Categoria       string   `json:"categoria,omitempty"`
	Vertical        string   `json:"vertical,omitempty"`
	Ancora          string   `json:"ancora,omitempty"`
	DirSaida        string   `json:"dir_saida"`
	CatalogoSuite   string   `json:"catalogo_suite,omitempty"`
	PaletaBloqueada []string `json:"paleta_bloqueada,omitempty"`
}

// ResultadoAdaptarSpec reúne os artefatos gerados e o recibo de auditoria do pacote Studio.
type ResultadoAdaptarSpec struct {
	App              studiodiscovery.AppOnda          `json:"app"`
	Porte            string                           `json:"porte"`
	Tier             int                              `json:"tier"`
	Manifesto        studiodiscovery.WaveManifest     `json:"manifesto"`
	Recibo           studiodiscovery.DiscoveryReceipt `json:"recibo"`
	ArquivoManifesto string                           `json:"arquivo_manifesto"`
	ArquivoSpec      string                           `json:"arquivo_spec"`
	ArquivoHandoff   string                           `json:"arquivo_handoff"`
	ArquivoRecibo    string                           `json:"arquivo_recibo"`
}

// AdaptarSpecProcesso lê a SPEC e o DAG de um Processo LegoLoop e grava o pacote Studio auditado.
func AdaptarSpecProcesso(cfg ConfigAdaptarSpec) (ResultadoAdaptarSpec, error) {
	specTexto, grafo, err := carregarEntradasAdaptar(cfg)
	if err != nil {
		return ResultadoAdaptarSpec{}, err
	}
	paleta := unirPaletaBloqueada(cfg.PaletaBloqueada, CarregarPaletaBloqueadaCatalogo(cfg.CatalogoSuite))
	cfgEfetivo := cfg
	cfgEfetivo.PaletaBloqueada = paleta
	manifest, err := gerarManifestoAdaptado(cfgEfetivo, grafo)
	if err != nil {
		return ResultadoAdaptarSpec{}, err
	}
	app := manifest.Apps[0]
	porte, tier := InferirPorte(grafo)
	specStudio, err := renderizarSpecStudio(cfgEfetivo, specTexto, grafo, app, manifest.Categoria, porte, tier)
	if err != nil {
		return ResultadoAdaptarSpec{}, err
	}
	handoff := renderizarHandoffStudio(cfgEfetivo, grafo, app, manifest, porte, tier)
	arqSpec, arqHandoff, err := gravarPacoteAdaptado(cfg.DirSaida, app.ArquivoSpec, specStudio, manifest.ArquivoHandoff, handoff)
	if err != nil {
		return ResultadoAdaptarSpec{}, err
	}
	recibo, err := studiodiscovery.AuditarLote(cfg.DirSaida, manifest, paleta)
	if err != nil {
		return ResultadoAdaptarSpec{}, fmt.Errorf("%w: auditoria do lote falhou: %w", ErrAdaptarSpec, err)
	}
	return resultadoAdaptado(cfg, app, manifest, porte, tier, recibo, arqSpec, arqHandoff), nil
}

// resultadoAdaptado monta o resultado da adaptação com os caminhos do pacote gravado.
func resultadoAdaptado(cfg ConfigAdaptarSpec, app studiodiscovery.AppOnda, manifest studiodiscovery.WaveManifest, porte string, tier int, recibo studiodiscovery.DiscoveryReceipt, arqSpec, arqHandoff string) ResultadoAdaptarSpec {
	return ResultadoAdaptarSpec{
		App:              app,
		Porte:            porte,
		Tier:             tier,
		Manifesto:        manifest,
		Recibo:           recibo,
		ArquivoManifesto: filepath.Join(cfg.DirSaida, studiodiscovery.NomeArquivoWaveManifest),
		ArquivoSpec:      arqSpec,
		ArquivoHandoff:   arqHandoff,
		ArquivoRecibo:    filepath.Join(cfg.DirSaida, studiodiscovery.NomeArquivoRecibo),
	}
}

func unirPaletaBloqueada(base, catalogo []string) []string {
	if len(base) == 0 && len(catalogo) == 0 {
		return nil
	}
	vistos := map[string]bool{}
	var out []string
	for _, cor := range append(append([]string{}, base...), catalogo...) {
		c := strings.ToUpper(strings.TrimSpace(cor))
		if c == "" || vistos[c] {
			continue
		}
		vistos[c] = true
		out = append(out, c)
	}
	return out
}

func carregarEntradasAdaptar(cfg ConfigAdaptarSpec) (string, *dag.DAG, error) {
	if strings.TrimSpace(cfg.SpecProcesso) == "" {
		return "", nil, fmt.Errorf("%w: informe spec_processo", ErrAdaptarSpec)
	}
	if strings.TrimSpace(cfg.DAGProcesso) == "" {
		return "", nil, fmt.Errorf("%w: informe dag_processo", ErrAdaptarSpec)
	}
	if strings.TrimSpace(cfg.DirSaida) == "" {
		return "", nil, fmt.Errorf("%w: informe dir_saida", ErrAdaptarSpec)
	}
	specBytes, err := os.ReadFile(cfg.SpecProcesso)
	if err != nil {
		return "", nil, fmt.Errorf("%w: ler spec %s: %w", ErrAdaptarSpec, cfg.SpecProcesso, err)
	}
	if strings.TrimSpace(string(specBytes)) == "" {
		return "", nil, fmt.Errorf("%w: spec vazia em %s", ErrAdaptarSpec, cfg.SpecProcesso)
	}
	dagBytes, err := os.ReadFile(cfg.DAGProcesso)
	if err != nil {
		return "", nil, fmt.Errorf("%w: ler dag %s: %w", ErrAdaptarSpec, cfg.DAGProcesso, err)
	}
	grafo, err := dag.Ler(dagBytes)
	if err != nil {
		return "", nil, fmt.Errorf("%w: dag inválido em %s: %w", ErrAdaptarSpec, cfg.DAGProcesso, err)
	}
	return string(specBytes), grafo, nil
}

func gerarManifestoAdaptado(cfg ConfigAdaptarSpec, grafo *dag.DAG) (studiodiscovery.WaveManifest, error) {
	nomeApp := derivarNomeApp(cfg.NomeApp, grafo)
	categoria := strings.TrimSpace(cfg.Categoria)
	if categoria == "" {
		categoria = categoriaAdaptarPadrao
	}
	vertical := strings.TrimSpace(cfg.Vertical)
	if vertical == "" {
		vertical = nomeDoProcesso(grafo)
	}
	ancora := strings.TrimSpace(cfg.Ancora)
	if ancora == "" {
		ancora = nomeApp
	}
	candidatos := []studiodiscovery.CandidatoRanqueado{{
		Ordem: 1, Nome: nomeApp, Adocao: 90, Paywall: 85, Dor: 90, Gratuidade: 95, Score: 90,
	}}
	if err := os.MkdirAll(cfg.DirSaida, 0o755); err != nil {
		return studiodiscovery.WaveManifest{}, fmt.Errorf("%w: criar dir_saida: %w", ErrAdaptarSpec, err)
	}
	manifest, err := studiodiscovery.GerarManifestoOnda(candidatos, studiodiscovery.OpcoesManifesto{
		VerticalAlvo:       vertical,
		AppAncora:          ancora,
		Categoria:          categoria,
		UniversoDescoberta: 1,
		TamanhoSublote:     1,
		PaletaBloqueada:    cfg.PaletaBloqueada,
		DirSaida:           cfg.DirSaida,
	})
	if err != nil {
		return studiodiscovery.WaveManifest{}, fmt.Errorf("%w: gerar manifesto: %w", ErrAdaptarSpec, err)
	}
	return manifest, nil
}

func gravarPacoteAdaptado(dir, arqSpec, specMD, arqHandoff, handoffMD string) (string, string, error) {
	caminhoSpec, err := jail.DentroDaRaiz(dir, arqSpec)
	if err != nil {
		return "", "", fmt.Errorf("%w: caminho spec: %w", ErrAdaptarSpec, err)
	}
	caminhoHandoff, err := jail.DentroDaRaiz(dir, arqHandoff)
	if err != nil {
		return "", "", fmt.Errorf("%w: caminho handoff: %w", ErrAdaptarSpec, err)
	}
	if err := escreverArquivoAtomico(caminhoSpec, []byte(specMD)); err != nil {
		return "", "", fmt.Errorf("%w: gravar spec studio: %w", ErrAdaptarSpec, err)
	}
	if err := escreverArquivoAtomico(caminhoHandoff, []byte(handoffMD)); err != nil {
		return "", "", fmt.Errorf("%w: gravar handoff studio: %w", ErrAdaptarSpec, err)
	}
	return caminhoSpec, caminhoHandoff, nil
}

func escreverArquivoAtomico(destino string, dados []byte) error {
	tmp := destino + ".tmp"
	if err := os.WriteFile(tmp, dados, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, destino); err != nil {
		if rmErr := os.Remove(tmp); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
			return errors.Join(err, rmErr)
		}
		return err
	}
	return nil
}

func derivarNomeApp(informado string, grafo *dag.DAG) string {
	if limpo := strings.TrimSpace(informado); limpo != "" {
		return limpo
	}
	base := strings.ToLower(nomeDoProcesso(grafo))
	for _, pref := range []string{"legoloop-", "studio-", "processo-"} {
		base = strings.TrimPrefix(base, pref)
	}
	partes := strings.FieldsFunc(base, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	for _, p := range partes {
		if len(p) >= 2 {
			return "Studio " + capitalizarPalavra(p)
		}
	}
	return "Studio Processo"
}

func nomeDoProcesso(grafo *dag.DAG) string {
	if strings.TrimSpace(grafo.Name) != "" {
		return strings.TrimSpace(grafo.Name)
	}
	return strings.TrimSpace(grafo.ID)
}

func capitalizarPalavra(s string) string {
	runas := []rune(strings.ToLower(strings.TrimSpace(s)))
	if len(runas) == 0 {
		return ""
	}
	runas[0] = unicode.ToUpper(runas[0])
	return string(runas)
}
