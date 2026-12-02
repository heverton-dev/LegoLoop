package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/browser"
	"github.com/heverton-dev/LegoLoop/internal/studiodiscovery"
)

const usoStudioDiscovery = `uso: legoloop studio-discovery <subcomando> [opções]

Subcomandos:
  planejar   --categoria CAT [--vertical V] [--ancora A] [--paleta P] [--alvo local|chrome] [--json]
  ranquear   --entrada ARQ [--saida ARQ] [--limite N] [--json]
  manifesto  --entrada ARQ --categoria CAT [--vertical V] [--ancora A] [--paleta P] [--saida DIR] [--dir DIR] [--json]
  auditar    --dir DIR [--manifesto ARQ] [--paleta P] [--alvo local|chrome] [--json]
  executar   --categoria CAT [--vertical V] [--ancora A] [--entrada ARQ] [--dir DIR] [--saida DIR] [--paleta P] [--alvo chrome|local] [--porta N] [--perfil P] [--json]
`

type entradaDiscoveryJSON struct {
	Candidatos      []studiodiscovery.Candidato          `json:"candidatos"`
	Ranqueados      []studiodiscovery.CandidatoRanqueado `json:"ranqueados"`
	Existentes      []string                             `json:"existentes"`
	PaletaBloqueada []string                             `json:"paleta_bloqueada"`
}

func cmdStudioDiscovery(ctx context.Context, args []string, d Deps) int {
	if len(args) == 0 || hasHelpArg(args[:1]) {
		fmt.Fprint(d.Stderr, usoStudioDiscovery)
		return 2
	}
	switch sub, rest := args[0], args[1:]; sub {
	case "planejar":
		return cmdStudioDiscoveryPlanejar(rest, d)
	case "ranquear":
		return cmdStudioDiscoveryRanquear(rest, d)
	case "manifesto":
		return cmdStudioDiscoveryManifesto(rest, d)
	case "auditar":
		return cmdStudioDiscoveryAuditar(rest, d)
	case "executar":
		return cmdStudioDiscoveryExecutar(ctx, rest, d)
	default:
		fmt.Fprintf(d.Stderr, "studio-discovery: subcomando desconhecido %q\n\n%s", sub, usoStudioDiscovery)
		return 2
	}
}

func cmdStudioDiscoveryPlanejar(args []string, d Deps) int {
	fs := newFlags("studio-discovery planejar", d)
	vertical := fs.String("vertical", "", "vertical alvo da onda")
	ancora := fs.String("ancora", "", "app ancora da onda")
	categoria := fs.String("categoria", "", "categoria em palavra unica")
	paletaArg := fs.String("paleta", "", "cores bloqueadas separadas por virgula ou arquivo")
	alvo := fs.String("alvo", studiodiscovery.AlvoLocal, "alvo de execucao (local|chrome)")
	comoJSON := fs.Bool("json", false, "saida em JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if strings.TrimSpace(*categoria) == "" {
		fmt.Fprintln(d.Stderr, "studio-discovery planejar: informe --categoria")
		return 2
	}
	paleta, err := carregarPaletaDiscovery(*paletaArg)
	if err != nil {
		return failDiscovery(d, err)
	}
	plano, err := studiodiscovery.Planejar(studiodiscovery.OpcoesExecucao{
		VerticalAlvo: *vertical, AppAncora: *ancora, Categoria: *categoria,
		Alvo: *alvo, PaletaBloqueada: paleta,
	})
	if err != nil {
		return failDiscovery(d, err)
	}
	if *comoJSON {
		return escreverJSONDiscovery(d, plano)
	}
	fmt.Fprintf(d.Stdout, "Plano %s (%s) alvo=%s etapas=%d\n", plano.Categoria, plano.VerticalAlvo, plano.Alvo, len(plano.Etapas))
	return 0
}

func cmdStudioDiscoveryRanquear(args []string, d Deps) int {
	fs := newFlags("studio-discovery ranquear", d)
	entrada := fs.String("entrada", "", "arquivo JSON de candidatos")
	saida := fs.String("saida", "", "arquivo JSON opcional de saida")
	limite := fs.Int("limite", studiodiscovery.SelecaoFinalPadrao, "limite do Top N")
	comoJSON := fs.Bool("json", false, "saida em JSON")
	if err := fs.Parse(args); err != nil || !jaulaFlags("studio-discovery ranquear", d, map[string]string{"saida": *saida}) {
		return 2
	}
	if strings.TrimSpace(*entrada) == "" {
		fmt.Fprintln(d.Stderr, "studio-discovery ranquear: informe --entrada ARQ")
		return 2
	}
	dados, err := carregarEntradaDiscovery(*entrada)
	if err != nil {
		return failDiscovery(d, err)
	}
	ranqueados, err := studiodiscovery.Ranquear(dados.Candidatos, dados.Existentes, *limite)
	if err != nil {
		return failDiscovery(d, err)
	}
	if strings.TrimSpace(*saida) != "" {
		if err := gravarJSONDiscovery(*saida, ranqueados); err != nil {
			return failDiscovery(d, err)
		}
	}
	if *comoJSON {
		return escreverJSONDiscovery(d, ranqueados)
	}
	fmt.Fprintf(d.Stdout, "Ranqueados %d apps (Top 1: %s)\n", len(ranqueados), primeiroNomeRanqueado(ranqueados))
	return 0
}

func cmdStudioDiscoveryManifesto(args []string, d Deps) int {
	opts, entrada, comoJSON, ok := parseFlagsDiscoveryManifesto(args, d)
	if !ok {
		return 2
	}
	dados, err := carregarEntradaDiscovery(entrada)
	if err != nil {
		return failDiscovery(d, err)
	}
	ranqueados, err := resolverRanqueadosDiscovery(dados)
	if err != nil {
		return failDiscovery(d, err)
	}
	opts.PaletaBloqueada = append(dados.PaletaBloqueada, opts.PaletaBloqueada...)
	manifest, err := studiodiscovery.GerarManifestoOnda(ranqueados, opts)
	if err != nil {
		return failDiscovery(d, err)
	}
	if comoJSON {
		return escreverJSONDiscovery(d, manifest)
	}
	fmt.Fprintf(d.Stdout, "Manifesto %s gerado com %d apps em %d sublotes.\n", manifest.Categoria, len(manifest.Apps), len(manifest.Sublotes))
	return 0
}

func parseFlagsDiscoveryManifesto(args []string, d Deps) (studiodiscovery.OpcoesManifesto, string, bool, bool) {
	fs := newFlags("studio-discovery manifesto", d)
	var opts studiodiscovery.OpcoesManifesto
	var entrada, paletaArg, dirArg string
	var comoJSON bool
	fs.StringVar(&entrada, "entrada", "", "arquivo JSON de ranqueados ou candidatos")
	fs.StringVar(&opts.VerticalAlvo, "vertical", "", "vertical alvo da onda")
	fs.StringVar(&opts.AppAncora, "ancora", "", "app ancora da onda")
	fs.StringVar(&opts.Categoria, "categoria", "", "categoria em palavra unica")
	fs.StringVar(&paletaArg, "paleta", "", "cores bloqueadas separadas por virgula ou arquivo")
	fs.StringVar(&opts.DirSaida, "saida", "", "diretorio de saida para wave_manifest.json")
	fs.StringVar(&dirArg, "dir", "", "diretorio da onda (alias de --saida)")
	var ondaArg string
	fs.StringVar(&ondaArg, "onda", "", "nome da onda: os artefatos ficam em projetos/studio-apps/<onda>/n01_studio_discovery")
	fs.BoolVar(&comoJSON, "json", false, "saida em JSON")
	if err := fs.Parse(args); err != nil {
		return opts, "", false, false
	}
	if strings.TrimSpace(entrada) == "" || strings.TrimSpace(opts.Categoria) == "" {
		fmt.Fprintln(d.Stderr, "studio-discovery manifesto: informe --entrada ARQ e --categoria CAT")
		return opts, "", false, false
	}
	dirManifesto, ok := dirDoDiscovery(d, "studio-discovery manifesto", opts.DirSaida, dirArg, ondaArg)
	if !ok {
		return opts, "", false, false
	}
	opts.DirSaida = dirManifesto
	paleta, err := carregarPaletaDiscovery(paletaArg)
	if err != nil {
		fmt.Fprintf(d.Stderr, "studio-discovery: %v\n", err)
		return opts, "", false, false
	}
	opts.PaletaBloqueada = paleta
	return opts, entrada, comoJSON, true
}

func cmdStudioDiscoveryAuditar(args []string, d Deps) int {
	fs := newFlags("studio-discovery auditar", d)
	dir := fs.String("dir", "", "diretorio da onda com specs e handoff")
	ondaAud := fs.String("onda", "", "nome da onda: os artefatos ficam em projetos/studio-apps/<onda>/n01_studio_discovery")
	manifestoPath := fs.String("manifesto", "", "caminho para wave_manifest.json")
	paletaArg := fs.String("paleta", "", "cores bloqueadas separadas por virgula ou arquivo")
	alvo := fs.String("alvo", studiodiscovery.AlvoLocal, "alvo registrado no recibo (local|chrome)")
	comoJSON := fs.Bool("json", false, "saida em JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	dirAud, okDir := dirDoDiscovery(d, "studio-discovery auditar", *dir, "", *ondaAud)
	if !okDir {
		return 2
	}
	*dir = dirAud
	caminhoManifesto := strings.TrimSpace(*manifestoPath)
	if caminhoManifesto == "" {
		caminhoManifesto = filepath.Join(*dir, studiodiscovery.NomeArquivoWaveManifest)
	}
	manifest, err := studiodiscovery.CarregarManifestoOnda(caminhoManifesto)
	if err != nil {
		return failDiscovery(d, err)
	}
	paleta, err := carregarPaletaDiscovery(*paletaArg)
	if err != nil {
		return failDiscovery(d, err)
	}
	recibo, err := studiodiscovery.AuditarLote(*dir, manifest, paleta, studiodiscovery.OpcoesAuditoria{Alvo: *alvo})
	return reportarAuditoriaDiscovery(d, recibo, err, *comoJSON)
}

func reportarAuditoriaDiscovery(d Deps, recibo studiodiscovery.DiscoveryReceipt, err error, comoJSON bool) int {
	if errors.Is(err, studiodiscovery.ErrAuditoriaReprovada) {
		if comoJSON {
			if code := escreverJSONDiscovery(d, recibo); code != 0 {
				return code
			}
			return 1
		}
		fmt.Fprintf(d.Stderr, "studio-discovery auditar: reprovado (%d violacoes).\n", len(recibo.Violacoes))
		return 1
	}
	if err != nil {
		return failDiscovery(d, err)
	}
	if comoJSON {
		return escreverJSONDiscovery(d, recibo)
	}
	fmt.Fprintf(d.Stdout, "Auditoria aprovada (%d/%d arquivos) em %s.\n", recibo.Encontrados, recibo.Esperados, recibo.DiretorioOnda)
	return 0
}

type flagsDiscoveryExecutar struct {
	vertical, ancora, categoria, entrada, dir, saida, paleta, alvo, perfil, onda string
	porta                                                                        int
	comoJSON                                                                     bool
}

func cmdStudioDiscoveryExecutar(ctx context.Context, args []string, d Deps) int {
	f, ok := parseFlagsDiscoveryExecutar(args, d)
	if !ok {
		return 2
	}
	opts, err := montarOpcoesExecucaoDiscovery(f, d)
	if err != nil {
		return failDiscovery(d, err)
	}
	res, err := studiodiscovery.Executar(ctx, opts)
	return reportarExecucaoDiscovery(d, res, err, f.comoJSON)
}

func parseFlagsDiscoveryExecutar(args []string, d Deps) (flagsDiscoveryExecutar, bool) {
	fs := newFlags("studio-discovery executar", d)
	var f flagsDiscoveryExecutar
	fs.StringVar(&f.vertical, "vertical", "", "vertical alvo da onda")
	fs.StringVar(&f.ancora, "ancora", "", "app ancora da onda")
	fs.StringVar(&f.categoria, "categoria", "", "categoria em palavra unica")
	fs.StringVar(&f.entrada, "entrada", "", "arquivo JSON opcional de candidatos")
	fs.StringVar(&f.dir, "dir", "", "diretorio da onda")
	fs.StringVar(&f.saida, "saida", "", "diretorio de saida (alias de --dir)")
	fs.StringVar(&f.onda, "onda", "", "nome da onda: os artefatos ficam em projetos/studio-apps/<onda>/n01_studio_discovery")
	fs.StringVar(&f.paleta, "paleta", "", "cores bloqueadas separadas por virgula ou arquivo")
	fs.StringVar(&f.alvo, "alvo", studiodiscovery.AlvoChrome, "alvo de execucao (chrome|local)")
	fs.IntVar(&f.porta, "porta", 0, "porta CDP do navegador (padrao: estado salvo ou 9222)")
	fs.StringVar(&f.perfil, "perfil", "", "nome, email ou diretorio do perfil Chrome")
	fs.BoolVar(&f.comoJSON, "json", false, "saida em JSON")
	if err := fs.Parse(args); err != nil {
		return f, false
	}
	if strings.TrimSpace(f.categoria) == "" {
		fmt.Fprintln(d.Stderr, "studio-discovery executar: informe --categoria CAT")
		return f, false
	}
	dir, ok := dirDoDiscovery(d, "studio-discovery executar", f.dir, f.saida, f.onda)
	f.dir, f.saida = dir, ""
	return f, ok
}

func montarOpcoesExecucaoDiscovery(f flagsDiscoveryExecutar, d Deps) (studiodiscovery.OpcoesExecucao, error) {
	paleta, err := carregarPaletaDiscovery(f.paleta)
	if err != nil {
		return studiodiscovery.OpcoesExecucao{}, err
	}
	dirOnda := strings.TrimSpace(f.dir)
	if dirOnda == "" {
		dirOnda = strings.TrimSpace(f.saida)
	}
	opts := studiodiscovery.OpcoesExecucao{
		Alvo: f.alvo, VerticalAlvo: f.vertical, AppAncora: f.ancora, Categoria: f.categoria,
		DiretorioOnda: dirOnda, PaletaBloqueada: paleta,
	}
	if strings.TrimSpace(f.entrada) != "" {
		dados, err := carregarEntradaDiscovery(f.entrada)
		if err != nil {
			return opts, err
		}
		opts.Candidatos, opts.Existentes = dados.Candidatos, dados.Existentes
		opts.PaletaBloqueada = append(dados.PaletaBloqueada, opts.PaletaBloqueada...)
	}
	return configurarNavegadorDiscovery(opts, f, d)
}

func configurarNavegadorDiscovery(opts studiodiscovery.OpcoesExecucao, f flagsDiscoveryExecutar, d Deps) (studiodiscovery.OpcoesExecucao, error) {
	if strings.EqualFold(strings.TrimSpace(opts.Alvo), studiodiscovery.AlvoLocal) {
		return opts, nil
	}
	conta, porta, err := resolverAlvoBrowser(d.Home, f.perfil, f.porta)
	if err != nil {
		return opts, err
	}
	opts.Navegador = browser.OpcoesVerificacao{
		Home: d.Home, Porta: porta, URLAlvo: browser.URLVerificacaoPadrao,
		PerfilDiretorio: conta.Diretorio, PerfilNome: conta.Nome, DirSaida: opts.DiretorioOnda,
	}
	if d.BrowserAutomation != nil && d.BrowserAutomation.VerificarSessao != nil {
		opts.VerificarSessao = d.BrowserAutomation.VerificarSessao
	}
	return opts, nil
}

func reportarExecucaoDiscovery(d Deps, res studiodiscovery.ResultadoExecucao, err error, comoJSON bool) int {
	if errors.Is(err, browser.ErrSessaoBloqueada) {
		if comoJSON {
			if code := escreverJSONDiscovery(d, res); code != 0 {
				return code
			}
		}
		fmt.Fprintln(d.Stderr, "studio-discovery: login humano necessario na janela aberta do navegador; conclua o acesso e execute novamente.")
		return 1
	}
	if err != nil {
		return failDiscovery(d, err)
	}
	if comoJSON {
		return escreverJSONDiscovery(d, res)
	}
	fmt.Fprintf(d.Stdout, "Studio Discovery concluido (alvo=%s categoria=%s).\n", res.Alvo, res.Plano.Categoria)
	return 0
}

func carregarEntradaDiscovery(caminho string) (entradaDiscoveryJSON, error) {
	raw, err := os.ReadFile(caminho)
	if err != nil {
		return entradaDiscoveryJSON{}, err
	}
	var obj entradaDiscoveryJSON
	if err := json.Unmarshal(raw, &obj); err == nil && (len(obj.Candidatos) > 0 || len(obj.Ranqueados) > 0) {
		return obj, nil
	}
	var ranqueados []studiodiscovery.CandidatoRanqueado
	if err := json.Unmarshal(raw, &ranqueados); err == nil && len(ranqueados) > 0 && ranqueados[0].Score > 0 {
		return entradaDiscoveryJSON{Ranqueados: ranqueados}, nil
	}
	var candidatos []studiodiscovery.Candidato
	if err := json.Unmarshal(raw, &candidatos); err == nil {
		return entradaDiscoveryJSON{Candidatos: candidatos}, nil
	}
	return entradaDiscoveryJSON{}, fmt.Errorf("%w: formato JSON invalido em %s", studiodiscovery.ErrEntradaInvalida, caminho)
}

func resolverRanqueadosDiscovery(dados entradaDiscoveryJSON) ([]studiodiscovery.CandidatoRanqueado, error) {
	if len(dados.Ranqueados) > 0 {
		return dados.Ranqueados, nil
	}
	return studiodiscovery.Ranquear(dados.Candidatos, dados.Existentes, studiodiscovery.SelecaoFinalPadrao)
}

func carregarPaletaDiscovery(valor string) ([]string, error) {
	limpo := strings.TrimSpace(valor)
	if limpo == "" {
		return nil, nil
	}
	if strings.HasPrefix(limpo, "#") || strings.Contains(limpo, ",") {
		return dividirCoresDiscovery(limpo), nil
	}
	raw, err := os.ReadFile(limpo)
	if err != nil {
		return nil, err
	}
	var lista []string
	if err := json.Unmarshal(raw, &lista); err == nil {
		return lista, nil
	}
	var obj struct {
		PaletaBloqueada []string `json:"paleta_bloqueada"`
	}
	if err := json.Unmarshal(raw, &obj); err == nil && len(obj.PaletaBloqueada) > 0 {
		return obj.PaletaBloqueada, nil
	}
	return dividirCoresDiscovery(strings.ReplaceAll(string(raw), "\n", ",")), nil
}

func dividirCoresDiscovery(texto string) []string {
	var cores []string
	for _, parte := range strings.Split(texto, ",") {
		if cor := strings.TrimSpace(parte); cor != "" {
			cores = append(cores, cor)
		}
	}
	return cores
}

func gravarJSONDiscovery(caminho string, valor any) error {
	if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(valor, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(caminho, append(raw, '\n'), 0o600)
}

func primeiroNomeRanqueado(lista []studiodiscovery.CandidatoRanqueado) string {
	if len(lista) == 0 {
		return "nenhum"
	}
	return lista[0].Nome
}

func escreverJSONDiscovery(d Deps, valor any) int {
	enc := json.NewEncoder(d.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(valor); err != nil {
		return failDiscovery(d, err)
	}
	return 0
}

func failDiscovery(d Deps, err error) int {
	fmt.Fprintf(d.Stderr, "studio-discovery: %v\n", err)
	return 1
}
