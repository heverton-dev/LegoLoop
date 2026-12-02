package geminicreator

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Config agrega os parametros de execucao do Processo legoloop-studio-creator.
type Config struct {
	Alvo Alvo
	// Perfil escolhe o chat do alvo chrome: vazio ou "gemini" usa o Gemini embutido.
	Perfil string
	// DirPerfis troca o diretório de perfis (padrão ~/.legoloop/chats); existe para testes herméticos.
	DirPerfis         string
	Projeto           string
	OrigemReferencias string
	Bastao            string
	Spec              string
	Mestre            string
	PromptInicial     string
	// Correcoes é o arquivo CORRECOES_<slug>.md enviado como último anexo (AC-E06.9).
	Correcoes            string
	semAfunilamento      bool
	Nicho                string
	FixarConversa        bool
	RodadasAprimoramento int
	PromptsAfunilamento  string
	PromptsPorRodada     []string
	PromptsFinais        []string
	GruposPrompts        []GrupoPrompt
	DirSpecs             string
	DirSaida             string
	DirPacotes           string
	DirRoadmaps          string
	PortaCDP             int
	GeminiExe            string
	Timeout              time.Duration
	Lote                 bool
	Limite               int
	DryRun               bool
}

// NovoDriver instancia o driver oficial conforme o alvo selecionado (chrome ou gemini-app).
func NovoDriver(cfg Config) (Driver, error) {
	if err := ValidarAlvo(cfg.Alvo); err != nil {
		return nil, err
	}
	if cfg.Alvo == AlvoGeminiApp {
		if id := strings.TrimSpace(cfg.Perfil); id != "" && id != IDPerfilGemini {
			return nil, fmt.Errorf("%w: --perfil %q só vale com o alvo chrome", ErrEntradaInvalida, id)
		}
		return &DriverGeminiApp{CaminhoExe: cfg.GeminiExe}, nil
	}
	return driverDoPerfil(cfg)
}

// Executar valida entradas, executa o Processo unitario ou em lote e grava CREATOR_RECEIPT.json.
func Executar(ctx context.Context, cfg Config, drv Driver) (Recibo, error) {
	if err := ValidarAlvo(cfg.Alvo); err != nil {
		return Recibo{}, err
	}
	if err := prepararConfig(&cfg); err != nil {
		return Recibo{}, err
	}
	if drv == nil && !cfg.DryRun {
		var err error
		drv, err = NovoDriver(cfg)
		if err != nil {
			return Recibo{}, err
		}
	}
	rec := Recibo{
		Alvo:       cfg.Alvo,
		ModoLote:   cfg.Lote,
		DryRun:     cfg.DryRun,
		Avisos:     avisosDoAlvo(cfg),
		IniciadoEm: time.Now().UTC().Format(time.RFC3339),
	}
	errExec := executarCiclo(ctx, cfg, drv, &rec)
	rec.Concluido = time.Now().UTC().Format(time.RFC3339)
	if cfg.DirSaida != "" {
		if errGravar := gravarRecibo(cfg.DirSaida, rec); errGravar != nil && errExec == nil {
			errExec = errGravar
		}
	}
	return rec, errExec
}

// avisosDoAlvo lista o que o alvo não cumpre. O gemini-app roda um script único e não executa rodadas.
func avisosDoAlvo(cfg Config) []string {
	if cfg.Alvo == AlvoGeminiApp && rodadasEfetivas(cfg) > 0 {
		return []string{AvisoRodadasIgnoradas}
	}
	return nil
}

// rodadasEfetivas devolve as rodadas que o alvo chrome executaria: as do Processo ou as de algum grupo.
func rodadasEfetivas(cfg Config) int {
	total := max(cfg.RodadasAprimoramento, 0)
	for _, g := range cfg.GruposPrompts {
		if g.Rodadas != nil {
			total += max(*g.Rodadas, 0)
		}
	}
	return total
}

func aplicarProjetoPadrao(cfg *Config) error {
	if strings.TrimSpace(cfg.Projeto) == "" {
		if strings.TrimSpace(cfg.DirSaida) == "" {
			cfg.DirSaida = "saida-gemini"
		}
		return nil
	}
	est, err := PrepararEstruturaProjeto(cfg.Projeto, cfg.OrigemReferencias)
	if err != nil {
		return err
	}
	if strings.TrimSpace(cfg.DirPacotes) == "" {
		cfg.DirPacotes = est.ParaDeploy
	}
	if strings.TrimSpace(cfg.DirRoadmaps) == "" {
		cfg.DirRoadmaps = est.Roadmaps
	}
	if strings.TrimSpace(cfg.DirSpecs) == "" {
		cfg.DirSpecs = est.Specs
	}
	if strings.TrimSpace(cfg.DirSaida) == "" {
		cfg.DirSaida = est.Roadmaps
	}
	return nil
}

func executarCiclo(ctx context.Context, cfg Config, drv Driver, rec *Recibo) error {
	bastaoAtual, specAtual := cfg.Bastao, cfg.Spec
	limite := cfg.Limite
	if !cfg.Lote || limite <= 0 {
		limite = 1
		if cfg.Lote {
			limite = 20
		}
	}
	for i := 0; i < limite; i++ {
		item, bastao, err := executarItem(ctx, cfg, drv, bastaoAtual, specAtual)
		rec.Itens = append(rec.Itens, item)
		if err != nil || !cfg.Lote || cfg.DryRun {
			return err
		}
		proxBastao, proxSpec, ok := resolverProximoLote(cfg, bastao)
		if !ok {
			return nil
		}
		bastaoAtual, specAtual = proxBastao, proxSpec
	}
	return nil
}

func executarItem(ctx context.Context, cfg Config, drv Driver, bastaoArq, specArq string) (ResultadoItem, Bastao, error) {
	arquivos := []string{specArq, cfg.Mestre}
	if strings.TrimSpace(bastaoArq) != "" {
		arquivos = []string{bastaoArq, specArq, cfg.Mestre}
	}
	if err := ValidarArquivos(arquivos); err != nil {
		return ResultadoItem{Status: "erro", Arquivos: arquivos, Erro: err.Error()}, Bastao{}, err
	}
	bastao, err := carregarContextoItem(cfg, bastaoArq, specArq)
	if err != nil {
		return ResultadoItem{Status: "erro", Arquivos: arquivos, Erro: err.Error()}, Bastao{}, err
	}
	if strings.TrimSpace(cfg.Correcoes) != "" {
		arquivos = append(arquivos, cfg.Correcoes)
		bastao.Prompt = PromptCorrecoes(cfg.Correcoes)
	}
	titulo := FormatarTituloConversa(bastao.Nome, bastao.Slug, specArq, cfg.Nicho)
	if cfg.DryRun {
		return ResultadoItem{Slug: bastao.Slug, Nome: bastao.Nome, Status: "dry-run", Arquivos: arquivos, TituloConversa: titulo}, bastao, nil
	}
	res, err := drv.Executar(ctx, montarSolicitacao(cfg, bastao, arquivos, titulo))
	return res, bastao, err
}

func montarSolicitacao(cfg Config, bastao Bastao, arquivos []string, titulo string) Solicitacao {
	return Solicitacao{
		Alvo:                 cfg.Alvo,
		Bastao:               bastao,
		Arquivos:             arquivos,
		DirSaida:             cfg.DirSaida,
		DirPacotes:           cfg.DirPacotes,
		DirRoadmaps:          cfg.DirRoadmaps,
		RodadasAprimoramento: cfg.RodadasAprimoramento,
		PromptsPorRodada:     cfg.PromptsPorRodada,
		PromptsFinais:        cfg.PromptsFinais,
		GruposPrompts:        cfg.GruposPrompts,
		Timeout:              cfg.Timeout,
		TituloConversa:       titulo,
		FixarConversa:        cfg.FixarConversa,
	}
}

func carregarContextoItem(cfg Config, bastaoArq, specArq string) (Bastao, error) {
	if strings.TrimSpace(bastaoArq) == "" {
		return MontarBastaoInicial(specArq, cfg.Mestre, cfg.PromptInicial)
	}
	return ParseBastao(bastaoArq)
}

func resolverProximoLote(cfg Config, atual Bastao) (string, string, bool) {
	proxBastao := ""
	if strings.TrimSpace(atual.ProximoBastao) != "" {
		proxBastao = filepath.Join(cfg.DirSaida, atual.ProximoBastao)
	} else {
		proxBastao = LocalizarHandoffGerado(cfg.DirSaida, atual.Caminho)
	}
	if proxBastao == "" {
		return "", "", false
	}
	if _, err := os.Stat(proxBastao); err != nil {
		return "", "", false
	}
	proxParsed, err := ParseBastao(proxBastao)
	if err != nil {
		return "", "", false
	}
	dirSpecs := cfg.DirSpecs
	if strings.TrimSpace(dirSpecs) == "" {
		dirSpecs = filepath.Dir(cfg.Spec)
	}
	proxSpec, err := ResolverSpecPorSlug(dirSpecs, proxParsed.Slug)
	if err != nil {
		return "", "", false
	}
	return proxBastao, proxSpec, true
}

func gravarRecibo(dirSaida string, rec Recibo) error {
	if err := os.MkdirAll(dirSaida, 0o755); err != nil {
		return fmt.Errorf("geminicreator: criar dir saida: %w", err)
	}
	dados, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	alvo := filepath.Join(dirSaida, "CREATOR_RECEIPT.json")
	tmp := alvo + ".tmp"
	if err := os.WriteFile(tmp, dados, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, alvo)
}
