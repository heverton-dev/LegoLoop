package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/browser"
	"github.com/heverton-dev/LegoLoop/internal/geminicreator"
)

const usoGeminiCreator = `uso: legoloop studio-creator --spec ARQ --mestre ARQ [--bastao ARQ] [opções]

Opções:
  --alvo chrome|gemini-app   Alvo de execução (padrão: chrome)
  --perfil ID                Perfil do chat no alvo chrome (padrão: gemini; outros via chat-perfil mapear)
  --spec ARQ                 Especificação individual do app (.md)
  --mestre ARQ               Especificação mestre da suíte (.md)
  --bastao ARQ               Bastão de handoff (.md, opcional na 1ª aplicação; obrigatório da 2ª em diante)
  --prompt TEXTO             Prompt inicial opcional para a 1ª aplicação sem bastão
  --projeto DIR              Pasta temática do projeto (cria pacotes, roadmaps, specs, referencias)
  --origem-referencias DIR   Pasta origem das referências fixas a copiar para o projeto
  --correcoes ARQ            CORRECOES_<slug>.md como último anexo; sem --rodadas, roda com 0 rodadas
  --rodadas N                Rodadas de solicitação + implementação de melhorias (padrão: JSON ou 2)
  --prompts-afunilamento ARQ JSON opcional com rodadas_padrao, prompts (grupos), prompts_por_rodada e prompts_finais
  --nicho TEXTO              Profissão/nicho para o título da conversa (ex.: Analistas)
  --fixar                    Fixa a conversa ao concluir (padrão: true)
  --saida DIR                Diretório de saída e recibo (padrão: ./saida-gemini)
  --dir-specs DIR            Pasta com specs individuais para modo --lote
  --porta N                  Porta CDP para --alvo chrome (padrão: 9222)
  --gemini-exe ARQ           Caminho opcional do Gemini.exe para --alvo gemini-app
  --timeout DUR              Tempo limite por app (padrão: 15m)
  --lote                     Encadeia o próximo bastão gerado automaticamente
  --limite N                 Máximo de apps no modo --lote (padrão: 10)
  --dry-run                  Valida entradas e grava recibo sem acionar o Gemini
  --json                     Emite o recibo em JSON no stdout
`

func cmdGeminiCreator(ctx context.Context, args []string, d Deps) int {
	cfg, comoJSON, ok := parseFlagsGeminiCreator(args, d)
	if !ok {
		return 2
	}
	rec, err := geminicreator.Executar(ctx, cfg, nil)
	if err != nil {
		fmt.Fprintf(d.Stderr, "studio-creator: %v\n", err)
		return 1
	}
	for _, aviso := range rec.Avisos {
		fmt.Fprintf(d.Stderr, "studio-creator: aviso: %s\n", aviso)
	}
	if comoJSON {
		enc := json.NewEncoder(d.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(rec); err != nil {
			fmt.Fprintf(d.Stderr, "studio-creator: %v\n", err)
			return 1
		}
		return 0
	}
	fmt.Fprintf(d.Stdout, "studio-creator concluido (%s): %d item(ns), recibo em %s\n",
		rec.Alvo, len(rec.Itens), filepath.Join(cfg.DirSaida, "CREATOR_RECEIPT.json"))
	return 0
}

func parseFlagsGeminiCreator(args []string, d Deps) (geminicreator.Config, bool, bool) {
	fs := flag.NewFlagSet("studio-creator", flag.ContinueOnError)
	fs.SetOutput(d.Stderr)
	fs.Usage = func() { fmt.Fprint(d.Stderr, usoGeminiCreator) }
	var alvoStr string
	var cfg geminicreator.Config
	var comoJSON bool
	registrarFlagsGeminiCreator(fs, &cfg, &alvoStr, &comoJSON)
	var onda string
	fs.StringVar(&onda, "onda", "", "nome da onda: os artefatos ficam em projetos/studio-apps/<onda>/n03_studio_creator")
	if err := fs.Parse(args); err != nil {
		return cfg, false, false
	}
	if !pastasDoCreator(d, onda, &cfg) {
		return cfg, false, false
	}
	if cfg.RodadasAprimoramento < 0 && strings.TrimSpace(cfg.Correcoes) == "" && strings.TrimSpace(cfg.PromptsAfunilamento) == "" && geminicreator.ResolverCaminhoPromptsPadrao(".") == "" {
		cfg.RodadasAprimoramento = 2
	}
	cfg.Alvo = geminicreator.Alvo(strings.TrimSpace(alvoStr))
	if strings.TrimSpace(cfg.Spec) == "" || strings.TrimSpace(cfg.Mestre) == "" {
		fmt.Fprintln(d.Stderr, "studio-creator: informe --spec e --mestre (--bastao e opcional na 1a aplicacao)")
		return cfg, false, false
	}
	return cfg, comoJSON, true
}

func registrarFlagsGeminiCreator(fs *flag.FlagSet, cfg *geminicreator.Config, alvoStr *string, comoJSON *bool) {
	fs.StringVar(alvoStr, "alvo", string(geminicreator.AlvoChrome), "alvo: chrome ou gemini-app")
	fs.StringVar(&cfg.Perfil, "perfil", geminicreator.IDPerfilGemini, "perfil do chat (padrão gemini; outros vindos de chat-perfil mapear)")
	fs.StringVar(&cfg.Bastao, "bastao", "", "caminho opcional do bastao de handoff")
	fs.StringVar(&cfg.Spec, "spec", "", "caminho da spec individual")
	fs.StringVar(&cfg.Mestre, "mestre", "", "caminho da spec mestre")
	fs.StringVar(&cfg.PromptInicial, "prompt", "", "prompt inicial opcional para a 1a aplicacao")
	fs.StringVar(&cfg.Correcoes, "correcoes", "", "CORRECOES_<slug>.md como quarto anexo (0 rodadas sem --rodadas)")
	fs.StringVar(&cfg.Projeto, "projeto", "", "pasta tematica (pacotes, roadmaps, specs, referencias)")
	fs.StringVar(&cfg.OrigemReferencias, "origem-referencias", "", "origem das referencias fixas")
	fs.IntVar(&cfg.RodadasAprimoramento, "rodadas", -1, "rodadas de melhoria antes de salvar artefatos")
	fs.StringVar(&cfg.PromptsAfunilamento, "prompts-afunilamento", "", "JSON com prompts de afunilamento")
	fs.StringVar(&cfg.Nicho, "nicho", "", "profissao ou nicho para nome da conversa")
	fs.BoolVar(&cfg.FixarConversa, "fixar", true, "fixar conversa no Gemini ao concluir")
	fs.StringVar(&cfg.DirSaida, "saida", "", "diretorio de saida")
	fs.StringVar(&cfg.DirSpecs, "dir-specs", "", "diretorio de specs para modo lote")
	fs.IntVar(&cfg.PortaCDP, "porta", browser.PortaPadrao, "porta CDP do Chrome")
	fs.StringVar(&cfg.GeminiExe, "gemini-exe", "", "caminho opcional do Gemini.exe")
	fs.DurationVar(&cfg.Timeout, "timeout", 15*time.Minute, "tempo limite por app")
	fs.BoolVar(&cfg.Lote, "lote", false, "encadeia proximos bastoes automaticamente")
	fs.IntVar(&cfg.Limite, "limite", 10, "limite de apps no modo lote")
	fs.BoolVar(&cfg.DryRun, "dry-run", false, "valida sem executar no Gemini")
	fs.BoolVar(comoJSON, "json", false, "saida em JSON")
}

// pastasDoCreator fecha as pastas de saída do creator dentro da pasta única de artefatos. Sem --saida e sem
// --projeto, --onda escolhe n03_studio_creator; sem nenhum dos três, o comando recusa (nada vai à raiz).
func pastasDoCreator(d Deps, onda string, cfg *geminicreator.Config) bool {
	if strings.TrimSpace(cfg.Projeto) == "" {
		saida, ok := resolverDestino(d, "studio-creator", "saida", cfg.DirSaida, onda, "n03_studio_creator")
		if !ok {
			return false
		}
		cfg.DirSaida = saida
	}
	return jaulaFlags("studio-creator", d, map[string]string{"saida": cfg.DirSaida, "projeto": cfg.Projeto})
}
