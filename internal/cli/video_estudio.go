package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/vetores"
)

const videoEstudioUsage = `Uso: legoloop video-estudio [opções]

Processo canônico de vídeo animado/explicativo (substitui viral-short-v2 e legoloop-pagina-viva-v1).
Aliases: /video-estudio, /legoloop-video-estudio, /video (roteador).
Qualquer parâmetro omitido mantém a pergunta interativa do Passo 1 como padrão; use --json para modo batch/automação.

Opções:
  --tema <texto>       tema ou história fechada
  --canal <ref>        canal (@handle, URL) ou busca/catálogo de estilos
  --estilo <slug>      style_id (kebab-case até 3 palavras)
  --template <id>      template_id (ex: pagina-viva-v3, cortes-diretos-blueprint, maquina-do-tempo, motion-editorial-25d)
  --formato <ratio>    proporção 9:16 ou 16:9
  --duracao <modo>     flexivel (50-90s) ou blueprint
  --elenco <modo>      cast_mode: original_historical, mascot_actors, stylized_real_person
  --legendas <modo>    clean-feed ou queimadas
  --voz <motor>        padrão pm_santa (Kokoro modulado) ou motor explícito
  --motor <visual>     auto, flow, flow-music, museai, google-vids, filme-py, threejs, blender, diagrama-svg-canvas, hyperframes, remotion (alias blender-threejs-hyperframes)
  --creditos <n>       orçamento máximo de créditos Flow (>= 0)
  --non-interactive    falha com exit 2 se faltar --tema ou --canal em modo batch/CI
  --dry-run            valida e exibe o plano sem iniciar execução
  --json               imprime saída estruturada em JSON
`

const videoRouterUsage = `Uso: legoloop video [consulta] [opções]

Orquestrador e roteador unificado de vídeo (/video). Consulta todo o catálogo
de processos video-* sem limite fixo de rotas e encaminha os parâmetros informados.

Opções:
  --q <consulta>       intenção, tema ou estilo desejado
  --top-k <n>          limite de rotas exibidas (0 = todas as rotas encontradas)
  --processos-dir <d>  pasta base de processos para descoberta (padrão: processos)
  --db <arquivo>       banco vetorial SQLite WAL opcional (.legoloop/vetores.db)
  --json               imprime recomendação e rotas em JSON

Aceita também todos os parâmetros opcionais de video-estudio (--tema, --canal,
--estilo, --template, --formato, --duracao, --elenco, --legendas, --voz,
--motor, --creditos); omitidos mantêm pergunta interativa no destino.
`

type paramsVideoEstudio struct {
	Tema     string
	Canal    string
	Estilo   string
	Template string
	Formato  string
	Duracao  string
	Elenco   string
	Legendas string
	Voz      string
	Motor    string
	Creditos string
}

type rotaVideoCatalogo struct {
	Slug      string   `json:"slug"`
	Slash     string   `json:"slash"`
	Descricao string   `json:"descricao"`
	Tags      []string `json:"tags"`
}

type rotaVideoScore struct {
	Slug       string  `json:"slug"`
	Slash      string  `json:"slash"`
	Descricao  string  `json:"descricao"`
	Score      float64 `json:"score"`
	Origem     string  `json:"origem"`
	NoCatalogo bool    `json:"no_catalogo"`
}

type contratoVideoEstudio struct {
	Processo            string            `json:"processo"`
	SkillVersion        string            `json:"skill_version"`
	Author              string            `json:"author"`
	License             string            `json:"license"`
	SlashCommands       []string          `json:"slash_commands"`
	Informados          map[string]string `json:"informados"`
	OmitidosInterativos []string          `json:"omitidos_interativos"`
	ModoKickoff         string            `json:"modo_kickoff"`
	NonInteractive      bool              `json:"non_interactive,omitempty"`
	Avisos              []string          `json:"avisos,omitempty"`
	DryRun              bool              `json:"dry_run"`
	Status              string            `json:"status"`
}

func rotasVideoCatalogo() []rotaVideoCatalogo {
	return []rotaVideoCatalogo{
		{
			Slug:      "legoloop-video-estudio",
			Slash:     "/video-estudio",
			Descricao: "Estúdio completo de shorts e vídeos animados com 3 eixos, clonagem 14 seções, Flow/Kokoro/HyperFrames e 55 anticorpos",
		Tags:      []string{"short", "animado", "historia", "pagina-viva", "maquina-do-tempo", "canal", "viral", "flow", "kokoro", "estilo", "estudio"},
	},
	{
		Slug:      "legoloop-video-explicativo",
		Slash:     "/legoloop-video-explicativo",
		Descricao: "Vídeos explicativos de conceitos abstratos, arquitetura, código, APIs, SVG contínuo e modelos 3D didáticos",
		Tags:      []string{"explicativo", "conceito", "abstrato", "api", "mcp", "rest", "svg", "diagrama", "3d", "blender", "threejs", "didatico"},
	},
	{
		Slug:      "legoloop-video-rea",
		Slash:     "/legoloop-video-rea",
		Descricao: "Engenharia reversa quadro a quadro de vídeos de referência com análise de cortes, movimento, áudio e roteiro",
		Tags:      []string{"rea", "engenharia-reversa", "clonar", "analisar", "referencia", "youtube", "blueprint", "desmontar"},
	},
	{
		Slug:      "legoloop-video-master",
		Slash:     "/legoloop-video-master",
		Descricao: "Orquestração audiovisual composta ligando roteiro, ativos, render e distribuição ponta a ponta",
		Tags:      []string{"master", "completo", "composto", "audiovisual", "ponta-a-ponta"},
	},
	{
		Slug:      "legoloop-video-animado",
		Slash:     "/legoloop-video-animado",
		Descricao: "Produção em ondas composta por video-roteiro, video-ativos, video-render e video-distribuicao com sprites 2D",
		Tags:      []string{"animado", "sprites", "2d", "diorama", "episodio", "mascotes"},
	},
	{
		Slug:      "legoloop-cartoon-shorts",
		Slash:     "/legoloop-cartoon-shorts",
		Descricao: "Geração rápida e determinística de Cartoon Shorts verticais 9:16 com Edge-TTS",
		Tags:      []string{"cartoon", "short", "rapido", "vertical", "9:16", "curiosidade"},
	},
	{
		Slug:      "legoloop-video-motion",
		Slash:     "/legoloop-video-motion",
		Descricao: "Edição determinística e motion graphics em código via GSAP, HyperFrames e Remotion sem geração por difusão",
		Tags:      []string{"motion", "gsap", "hyperframes", "remotion", "edicao", "kinetic", "codigo", "promo"},
	},
	{
		Slug:      "legoloop-video-tutorial",
		Slash:     "/legoloop-video-tutorial",
		Descricao: "Tutoriais passo a passo de ferramentas, terminal e interfaces com captura e marcações claras",
		Tags:      []string{"tutorial", "passo-a-passo", "howto", "tela", "demo", "software"},
	},
	{
		Slug:      "legoloop-video-feature",
		Slash:     "/legoloop-video-feature",
		Descricao: "Vídeos verticais 9:16 de anúncio e lançamento de funcionalidades em três atos",
		Tags:      []string{"feature", "lancamento", "produto", "saas", "app", "anuncio"},
	},
	{
		Slug:      "legoloop-video-generativo",
		Slash:     "/legoloop-video-generativo",
		Descricao: "Síntese audiovisual generativa por difusão para cenas cinemáticas e visuais sem render em código",
		Tags:      []string{"generativo", "difusao", "veo", "cinema", "ai-video"},
	},
	{
		Slug:      "legoloop-video-edition",
		Slash:     "/legoloop-video-edition",
		Descricao: "Pós-produção, cortes de retenção, normalização LUFS e empacotamento de áudio e vídeo existentes",
		Tags:      []string{"edicao", "cortes", "pos-producao", "lufs", "mixagem", "legenda"},
	},
	{
		Slug:      "legoloop-canal-redc",
		Slash:     "/legoloop-canal-redc",
		Descricao: "Pesquisa, descoberta e clonagem estrutural de canais e nichos no YouTube (REDC)",
		Tags:      []string{"canal", "redc", "nicho", "pesquisa", "metricas", "tendencia"},
		},
	}
}

func bindParamsVideoEstudio(fs *flag.FlagSet, p *paramsVideoEstudio) {
	fs.StringVar(&p.Tema, "tema", "", "tema ou história fechada")
	fs.StringVar(&p.Canal, "canal", "", "canal (@handle, URL) ou catálogo")
	fs.StringVar(&p.Estilo, "estilo", "", "style_id em kebab-case até 3 palavras")
	fs.StringVar(&p.Template, "template", "", "template_id")
	fs.StringVar(&p.Formato, "formato", "", "proporção 9:16 ou 16:9")
	fs.StringVar(&p.Duracao, "duracao", "", "flexivel ou blueprint")
	fs.StringVar(&p.Elenco, "elenco", "", "cast_mode")
	fs.StringVar(&p.Legendas, "legendas", "", "clean-feed ou queimadas")
	fs.StringVar(&p.Voz, "voz", "", "motor ou perfil de voz (padrão pm_santa)")
	fs.StringVar(&p.Motor, "motor", "", "motor visual")
	fs.StringVar(&p.Creditos, "creditos", "", "orçamento máximo de créditos Flow (>= 0)")
}

func (p paramsVideoEstudio) ordenadoPares() [][2]string {
	return [][2]string{
		{"tema", strings.TrimSpace(p.Tema)},
		{"canal", strings.TrimSpace(p.Canal)},
		{"estilo", strings.TrimSpace(p.Estilo)},
		{"template", strings.TrimSpace(p.Template)},
		{"formato", strings.TrimSpace(p.Formato)},
		{"duracao", strings.TrimSpace(p.Duracao)},
		{"elenco", strings.TrimSpace(p.Elenco)},
		{"legendas", strings.TrimSpace(p.Legendas)},
		{"voz", strings.TrimSpace(p.Voz)},
		{"motor", strings.TrimSpace(p.Motor)},
		{"creditos", strings.TrimSpace(p.Creditos)},
	}
}

var reEstiloKebab3 = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+){0,2}$`)

var motoresVideoEstudio = map[string]bool{
	"auto":                        true,
	"flow":                        true,
	"flow-music":                  true,
	"museai":                      true,
	"google-vids":                 true,
	"filme-py":                    true,
	"threejs":                     true,
	"blender":                     true,
	"diagrama-svg-canvas":         true,
	"hyperframes":                 true,
	"remotion":                    true,
	"blender-threejs-hyperframes": true,
}

func (p paramsVideoEstudio) validar() error {
	if est := strings.TrimSpace(p.Estilo); est != "" && !reEstiloKebab3.MatchString(est) {
		return fmt.Errorf("--estilo inválido %q (use kebab-case até 3 palavras, ex: cartum-minimalista-2d)", est)
	}
	if d := strings.TrimSpace(p.Duracao); d != "" && d != "flexivel" && d != "blueprint" {
		return fmt.Errorf("--duracao inválido %q (use flexivel ou blueprint)", d)
	}
	if f := strings.TrimSpace(p.Formato); f != "" && f != "9:16" && f != "16:9" {
		return fmt.Errorf("--formato inválido %q (use 9:16 ou 16:9)", f)
	}
	if l := strings.TrimSpace(p.Legendas); l != "" && l != "clean-feed" && l != "queimadas" {
		return fmt.Errorf("--legendas inválido %q (use clean-feed ou queimadas)", l)
	}
	if e := strings.TrimSpace(p.Elenco); e != "" {
		switch e {
		case "original_historical", "mascot_actors", "stylized_real_person":
		default:
			return fmt.Errorf("--elenco inválido %q (use original_historical, mascot_actors ou stylized_real_person)", e)
		}
	}
	if m := strings.TrimSpace(p.Motor); m != "" && !motoresVideoEstudio[m] {
		return fmt.Errorf("--motor inválido %q (use auto, flow, flow-music, museai, google-vids, filme-py, threejs, blender, diagrama-svg-canvas, hyperframes, remotion ou blender-threejs-hyperframes)", m)
	}
	if c := strings.TrimSpace(p.Creditos); c != "" {
		v, err := strconv.Atoi(c)
		if err != nil || v < 0 {
			return fmt.Errorf("--creditos inválido %q (informe inteiro >= 0)", c)
		}
	}
	return nil
}

func (p paramsVideoEstudio) avisosComerciais() []string {
	if strings.Contains(strings.ToLower(strings.TrimSpace(p.Voz)), "f5-tts") {
		return []string{"AC-ROTAS-22: F5-TTS-pt-br possui licença cc-by-nc-4.0 (proibido em produções monetizadas)"}
	}
	return nil
}

func (p paramsVideoEstudio) resumirMaps() (map[string]string, []string) {
	inf := map[string]string{}
	var omit []string
	for _, par := range p.ordenadoPares() {
		if par[1] != "" {
			inf[par[0]] = par[1]
		} else {
			omit = append(omit, par[0])
		}
	}
	return inf, omit
}

func (p paramsVideoEstudio) toQueryExtra() string {
	var parts []string
	for _, par := range p.ordenadoPares() {
		if par[1] != "" {
			parts = append(parts, par[0]+" "+par[1])
		}
	}
	return strings.Join(parts, " ")
}

func (p paramsVideoEstudio) toFlagsString() string {
	var parts []string
	for _, par := range p.ordenadoPares() {
		if par[1] != "" {
			val := par[1]
			if strings.ContainsAny(val, " \t") {
				val = `"` + strings.ReplaceAll(val, `"`, `\"`) + `"`
			}
			parts = append(parts, "--"+par[0]+" "+val)
		}
	}
	return strings.Join(parts, " ")
}

// cmdVideoEstudio valida parâmetros opcionais do processo legoloop-video-estudio
// e marca parâmetros omitidos como interativos para o Passo 1.
func cmdVideoEstudio(_ context.Context, args []string, d Deps) int {
	var params paramsVideoEstudio
	var dryRun, asJSON, nonInteractive bool
	fs := newFlags("video-estudio", d)
	bindParamsVideoEstudio(fs, &params)
	fs.BoolVar(&nonInteractive, "non-interactive", false, "falha com exit 2 se faltar --tema ou --canal em modo batch/CI")
	fs.BoolVar(&dryRun, "dry-run", false, "valida contrato sem iniciar execução")
	fs.BoolVar(&asJSON, "json", false, "imprime saída estruturada em JSON")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(d.Stdout, videoEstudioUsage)
			return 0
		}
		return 2
	}
	if err := params.validar(); err != nil {
		fmt.Fprintf(d.Stderr, "erro: %v\n", err)
		return 2
	}
	if nonInteractive && strings.TrimSpace(params.Tema) == "" && strings.TrimSpace(params.Canal) == "" {
		fmt.Fprintln(d.Stderr, "erro: --non-interactive exige --tema ou --canal")
		return 2
	}
	inf, omit := params.resumirMaps()
	modo := "interativo_parcial"
	if len(inf) == 0 {
		modo = "interativo_completo"
	} else if len(omit) == 0 {
		modo = "completo_automatico"
	}
	contrato := contratoVideoEstudio{
		Processo:            "legoloop-video-estudio",
		SkillVersion:        "1.5.0",
		Author:              "Heverton Eduardo Peres",
		License:             "MIT",
		SlashCommands:       []string{"/video-estudio", "/legoloop-video-estudio"},
		Informados:          inf,
		OmitidosInterativos: omit,
		ModoKickoff:         modo,
		NonInteractive:      nonInteractive,
		Avisos:              params.avisosComerciais(),
		DryRun:              dryRun,
		Status:              "contrato_validado",
	}
	if asJSON {
		return printJSON(d, contrato)
	}
	fmt.Fprintf(d.Stdout, "Processo: %s (/video-estudio)\n", contrato.Processo)
	fmt.Fprintf(d.Stdout, "Modo Kickoff: %s\n", contrato.ModoKickoff)
	for _, par := range params.ordenadoPares() {
		val := par[1]
		if val == "" {
			val = "<INTERATIVO PASSO 1>"
		}
		fmt.Fprintf(d.Stdout, "  --%-10s %s\n", par[0], val)
	}
	return 0
}

// cmdVideo implementa o orquestrador/roteador unificado (/video), consultando todo
// o catálogo de processos de vídeo (sem teto fixo) e encaminhando parâmetros.
func cmdVideo(_ context.Context, args []string, d Deps) int {
	var query, dbPath, dirProcessos string
	var topK int
	var asJSON bool
	var params paramsVideoEstudio
	fs := newFlags("video", d)
	fs.StringVar(&query, "q", "", "intenção, tema ou estilo desejado")
	fs.IntVar(&topK, "top-k", 0, "máximo de rotas (0 = todas)")
	fs.StringVar(&dirProcessos, "processos-dir", "processos", "diretório de processos")
	fs.StringVar(&dbPath, "db", "", "caminho opcional para vetores.db")
	fs.BoolVar(&asJSON, "json", false, "imprime saída estruturada em JSON")
	bindParamsVideoEstudio(fs, &params)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(d.Stdout, videoRouterUsage)
			return 0
		}
		return 2
	}
	if err := params.validar(); err != nil {
		fmt.Fprintf(d.Stderr, "erro: %v\n", err)
		return 2
	}
	if strings.TrimSpace(query) == "" && fs.NArg() > 0 {
		query = strings.Join(fs.Args(), " ")
	}
	consultaEfetiva := strings.TrimSpace(strings.TrimSpace(query) + " " + params.toQueryExtra())
	if consultaEfetiva == "" {
		consultaEfetiva = "short video animado canal estilo"
	}

	rotas := ranquearRotasVideo(consultaEfetiva, dirProcessos, resolverBancoSeExiste(dbPath))
	if topK > 0 && topK < len(rotas) {
		rotas = rotas[:topK]
	}
	inf, omit := params.resumirMaps()
	recomendada := rotas[0]
	cmdEncaminhado := montarComandoDestino(recomendada.Slug, params)

	res := map[string]any{
		"router":               "/video",
		"recomendador":         "brain recommend + catalogo completo",
		"query":                consultaEfetiva,
		"total_rotas":          len(rotas),
		"recomendada":          recomendada,
		"rotas":                rotas,
		"comando_encaminhado":  cmdEncaminhado,
		"parametros_recebidos": inf,
		"omitidos_interativos": omit,
	}
	if asJSON {
		return printJSON(d, res)
	}
	fmt.Fprintf(d.Stdout, "Roteador Unificado /video (%d rotas ranqueadas)\n", len(rotas))
	fmt.Fprintf(d.Stdout, "Recomendada: %s (%s) — score %.4f\n", recomendada.Slug, recomendada.Slash, recomendada.Score)
	fmt.Fprintf(d.Stdout, "Comando: %s\n", cmdEncaminhado)
	w := table(d.Stdout)
	fmt.Fprintln(w, "SLUG\tSLASH\tSCORE\tORIGEM\tDESCRICAO")
	for _, r := range rotas {
		fmt.Fprintf(w, "%s\t%s\t%.4f\t%s\t%s\n", r.Slug, r.Slash, r.Score, r.Origem, r.Descricao)
	}
	if err := w.Flush(); err != nil {
		fmt.Fprintf(d.Stderr, "erro: %v\n", err)
		return 2
	}
	return 0
}

func resolverBancoSeExiste(dbFlag string) string {
	cands := []string{}
	if strings.TrimSpace(dbFlag) != "" {
		cands = append(cands, dbFlag)
	} else {
		cands = append(cands, filepath.Join(".legoloop", "vetores.db"), filepath.Join(".legoloop", "brain.db"))
	}
	for _, c := range cands {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c
		}
	}
	return ""
}

func descobrirProcessosVideoNoDisco(dirProcessos string) map[string]bool {
	presentes := map[string]bool{}
	ents, err := os.ReadDir(dirProcessos)
	if err != nil {
		return presentes
	}
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		nome := e.Name()
		if strings.Contains(nome, "video") || strings.Contains(nome, "cartoon") || strings.Contains(nome, "canal") {
			presentes[nome] = true
		}
	}
	return presentes
}

func ranquearRotasVideo(query, dirProcessos, dbPath string) []rotaVideoScore {
	presentes := descobrirProcessosVideoNoDisco(dirProcessos)
	vetScores := consultarVetoresProcessos(dbPath, query)
	qVec := vetores.GerarVetorSemantico(query, 256)
	qTokens := vetores.Tokenizar(query)

	vistos := map[string]bool{}
	var out []rotaVideoScore
	for _, r := range rotasVideoCatalogo() {
		vistos[r.Slug] = true
		out = append(out, pontuarRota(r, qVec, qTokens, vetScores, presentes[r.Slug]))
	}
	// Inclui qualquer processo de vídeo novo descoberto no disco que ainda não esteja na tabela base.
	for slug := range presentes {
		if vistos[slug] {
			continue
		}
		extra := rotaVideoCatalogo{
			Slug:      slug,
			Slash:     "/" + strings.TrimPrefix(slug, "legoloop-"),
			Descricao: "Processo de vídeo descoberto no diretório de processos",
			Tags:      []string{strings.ReplaceAll(slug, "-", " ")},
		}
		out = append(out, pontuarRota(extra, qVec, qTokens, vetScores, true))
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].Slug < out[j].Slug
	})
	return out
}

func consultarVetoresProcessos(dbPath, query string) map[string]float64 {
	res := map[string]float64{}
	if dbPath == "" {
		return res
	}
	st, err := vetores.Abrir(dbPath)
	if err != nil {
		return res
	}
	defer st.Close()
	hits, err := st.BuscarHibrido(query, vetores.BuscaOpcoes{TopK: 20, Modo: "hibrido", Kind: "processo"})
	if err != nil {
		return res
	}
	for _, h := range hits {
		slug := strings.TrimPrefix(h.ID, "processo:")
		if h.Score > res[slug] {
			res[slug] = h.Score
		}
	}
	return res
}

func pontuarRota(r rotaVideoCatalogo, qVec []float32, qTokens []string, vetScores map[string]float64, noDisco bool) rotaVideoScore {
	docTexto := r.Slug + " " + r.Descricao + " " + strings.Join(r.Tags, " ")
	dVec := vetores.GerarVetorSemantico(docTexto, 256)
	cos := vetores.Cosseno(qVec, dVec)

	lex := 0.0
	if len(qTokens) > 0 {
		matches := 0
		lowerDoc := vetores.NormalizarTexto(docTexto)
		for _, tok := range qTokens {
			if strings.Contains(lowerDoc, tok) {
				matches++
			}
		}
		lex = float64(matches) / float64(len(qTokens))
	}

	score := 0.55*cos + 0.45*lex
	origem := "catalogo+vetorial"
	if vs, ok := vetScores[r.Slug]; ok {
		score = 0.5*score + 0.5*vs
		origem = "brain_vetores+catalogo"
	}
	if r.Slug == "legoloop-video-estudio" && score < 0.05 {
		score += 0.05
	}
	return rotaVideoScore{
		Slug:       r.Slug,
		Slash:      r.Slash,
		Descricao:  r.Descricao,
		Score:      score,
		Origem:     origem,
		NoCatalogo: noDisco,
	}
}

func montarComandoDestino(slug string, params paramsVideoEstudio) string {
	flags := params.toFlagsString()
	base := "legoloop exec " + slug
	if slug == "legoloop-video-estudio" {
		base = "legoloop video-estudio"
	}
	if flags == "" {
		return base
	}
	return base + " " + flags
}
