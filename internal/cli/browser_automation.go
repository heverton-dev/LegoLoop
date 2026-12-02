package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"github.com/heverton-dev/LegoLoop/internal/browser"
)

// BrowserAutomationDeps injeta executores de navegador para testes hermeticos.
type BrowserAutomationDeps struct {
	AbrirPersistente func(ctx context.Context, opts browser.OpcoesAbertura) error
	VerificarSessao  func(ctx context.Context, opts browser.OpcoesVerificacao) (browser.ReciboSessao, error)
}

const usoBrowserAutomation = `uso: legoloop browser-automation <subcomando> [opções]

Subcomandos:
  listar     [--json]                                                     lista contas cadastradas na pasta de automação
  selecionar --perfil <nome|email|dir> [--json]                           define a conta ativa em ~/.legoloop/browser_state.json
  atual      [--json]                                                     exibe a conta ativa atual (ou padrão Default)
  abrir      [--perfil <nome>] [--porta N] [--url URL] [--json]           abre o Chrome/Edge na porta CDP com o perfil escolhido
  verificar  [--perfil <nome>] [--porta N] [--url URL] [--saida DIR] [--json]  verifica sessão Google e grava BROWSER_SESSION.json
`

func cmdBrowserAutomation(ctx context.Context, args []string, d Deps) int {
	if len(args) == 0 || hasHelpArg(args[:1]) {
		fmt.Fprint(d.Stderr, usoBrowserAutomation)
		return 2
	}
	switch sub, rest := args[0], args[1:]; sub {
	case "listar":
		return cmdBrowserListar(rest, d)
	case "selecionar":
		return cmdBrowserSelecionar(rest, d)
	case "atual":
		return cmdBrowserAtual(rest, d)
	case "abrir":
		return cmdBrowserAbrir(ctx, rest, d)
	case "verificar":
		return cmdBrowserVerificar(ctx, rest, d)
	default:
		fmt.Fprintf(d.Stderr, "browser-automation: subcomando desconhecido %q\n\n%s", sub, usoBrowserAutomation)
		return 2
	}
}

func cmdBrowserListar(args []string, d Deps) int {
	fs := newFlags("browser-automation listar", d)
	comoJSON := fs.Bool("json", false, "saída em JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	perfilDir := browser.PerfilPadrao(d.Home)
	perfis, err := browser.ListarPerfis(perfilDir)
	if err != nil {
		return failBrowser(d, err)
	}
	estado, err := browser.CarregarEstado(d.Home)
	if err != nil {
		return failBrowser(d, err)
	}
	perfis = browser.MarcarAtivo(perfis, estado)
	if *comoJSON {
		return escreverJSONBrowser(d, map[string]any{
			"pasta_automacao": filepath.ToSlash(perfilDir),
			"perfil_ativo":    estado.PerfilDiretorio,
			"porta":           estado.Porta,
			"perfis":          perfis,
		})
	}
	if err := imprimirListaPerfis(d, perfilDir, perfis); err != nil {
		return failBrowser(d, err)
	}
	return 0
}

func imprimirListaPerfis(d Deps, perfilDir string, perfis []browser.PerfilConta) error {
	if len(perfis) == 0 {
		fmt.Fprintf(d.Stdout, "Nenhuma conta encontrada em %s.\nExecute 'legoloop browser-automation abrir' para iniciar o primeiro login.\n",
			filepath.ToSlash(perfilDir))
		return nil
	}
	tw := tabwriter.NewWriter(d.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "ATIVO\tNOME\tEMAIL\tDIRETORIO")
	for _, p := range perfis {
		marca := ""
		if p.Ativo {
			marca = "*"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", marca, p.Nome, p.Email, p.Diretorio)
	}
	return tw.Flush()
}

func cmdBrowserSelecionar(args []string, d Deps) int {
	fs := newFlags("browser-automation selecionar", d)
	perfil := fs.String("perfil", "", "nome, email ou diretório do perfil")
	comoJSON := fs.Bool("json", false, "saída em JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if strings.TrimSpace(*perfil) == "" {
		fmt.Fprintln(d.Stderr, "browser-automation selecionar: informe --perfil <nome|email|diretorio>")
		return 2
	}
	conta, estado, err := browser.SelecionarPerfil(d.Home, browser.PerfilPadrao(d.Home), *perfil)
	if err != nil {
		return failBrowser(d, err)
	}
	if *comoJSON {
		return escreverJSONBrowser(d, map[string]any{"perfil": conta, "estado": estado})
	}
	fmt.Fprintf(d.Stdout, "Conta ativa definida: %s (%s) [porta %d]\n", conta.Nome, conta.Diretorio, estado.Porta)
	return 0
}

func cmdBrowserAtual(args []string, d Deps) int {
	fs := newFlags("browser-automation atual", d)
	comoJSON := fs.Bool("json", false, "saída em JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	estado, err := browser.CarregarEstado(d.Home)
	if err != nil {
		return failBrowser(d, err)
	}
	if *comoJSON {
		return escreverJSONBrowser(d, map[string]any{
			"pasta_automacao": filepath.ToSlash(browser.PerfilPadrao(d.Home)),
			"estado":          estado,
		})
	}
	if strings.TrimSpace(estado.PerfilDiretorio) == "" {
		fmt.Fprintf(d.Stdout, "Nenhuma conta ativa fixada (padrão: Default, porta %d).\n", estado.Porta)
		return 0
	}
	fmt.Fprintf(d.Stdout, "Conta ativa: %s (%s) [porta %d]\n", estado.PerfilNome, estado.PerfilDiretorio, estado.Porta)
	return 0
}

func cmdBrowserAbrir(ctx context.Context, args []string, d Deps) int {
	fs := newFlags("browser-automation abrir", d)
	perfil := fs.String("perfil", "", "nome, email ou diretório do perfil")
	porta := fs.Int("porta", 0, "porta CDP (padrão: estado salvo ou 9222)")
	urlInicial := fs.String("url", "", "URL inicial opcional")
	comoJSON := fs.Bool("json", false, "saída em JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	conta, portaResolvida, err := resolverAlvoBrowser(d.Home, *perfil, *porta)
	if err != nil {
		return failBrowser(d, err)
	}
	opts := browser.OpcoesAbertura{
		Home:            d.Home,
		Porta:           portaResolvida,
		URLInicial:      strings.TrimSpace(*urlInicial),
		PerfilDiretorio: conta.Diretorio,
	}
	if err := abrirNavegadorCLI(ctx, d, opts); err != nil {
		return failBrowser(d, err)
	}
	return emitirSaidaAbrirBrowser(d, conta, opts, *comoJSON)
}

func abrirNavegadorCLI(ctx context.Context, d Deps, opts browser.OpcoesAbertura) error {
	if d.BrowserAutomation != nil && d.BrowserAutomation.AbrirPersistente != nil {
		return d.BrowserAutomation.AbrirPersistente(ctx, opts)
	}
	return browser.AbrirPersistente(ctx, opts)
}

func emitirSaidaAbrirBrowser(d Deps, conta browser.PerfilConta, opts browser.OpcoesAbertura, comoJSON bool) int {
	if comoJSON {
		return escreverJSONBrowser(d, map[string]any{
			"status":           "aberto",
			"pasta_automacao":  filepath.ToSlash(browser.PerfilPadrao(d.Home)),
			"perfil_diretorio": conta.Diretorio,
			"perfil_nome":      conta.Nome,
			"porta":            opts.Porta,
			"url":              opts.URLInicial,
		})
	}
	fmt.Fprintf(d.Stdout, "Navegador aberto na porta %d (perfil: %s).\n", opts.Porta, rotuloPerfil(conta))
	return 0
}

func cmdBrowserVerificar(ctx context.Context, args []string, d Deps) int {
	opts, comoJSON, ok := parseFlagsBrowserVerificar(args, d)
	if !ok {
		return 2
	}
	conta, portaResolvida, err := resolverAlvoBrowser(d.Home, opts.PerfilNome, opts.Porta)
	if err != nil {
		return failBrowser(d, err)
	}
	opts.Home, opts.Porta = d.Home, portaResolvida
	opts.PerfilDiretorio, opts.PerfilNome = conta.Diretorio, conta.Nome
	verificarFn := browser.VerificarSessao
	if d.BrowserAutomation != nil && d.BrowserAutomation.VerificarSessao != nil {
		verificarFn = d.BrowserAutomation.VerificarSessao
	}
	recibo, err := verificarFn(ctx, opts)
	return reportarVerificacaoBrowser(d, recibo, err, comoJSON)
}

func parseFlagsBrowserVerificar(args []string, d Deps) (browser.OpcoesVerificacao, bool, bool) {
	fs := newFlags("browser-automation verificar", d)
	var opts browser.OpcoesVerificacao
	var comoJSON bool
	fs.StringVar(&opts.PerfilNome, "perfil", "", "nome, email ou diretório do perfil")
	fs.IntVar(&opts.Porta, "porta", 0, "porta CDP (padrão: estado salvo ou 9222)")
	fs.StringVar(&opts.URLAlvo, "url", browser.URLVerificacaoPadrao, "URL para verificar autenticação")
	fs.StringVar(&opts.DirSaida, "saida", "", "diretório opcional para gravar BROWSER_SESSION.json")
	var onda string
	fs.StringVar(&onda, "onda", "", "nome da onda: BROWSER_SESSION.json vai para projetos/studio-apps/<onda>/n01_browser_automation")
	fs.BoolVar(&comoJSON, "json", false, "saída em JSON")
	if err := fs.Parse(args); err != nil {
		return opts, false, false
	}
	if strings.TrimSpace(opts.DirSaida) == "" && ondaValida(onda) {
		opts.DirSaida = dirDaOnda(onda, "n01_browser_automation")
	}
	return opts, comoJSON, jaulaFlags("browser-automation verificar", d, map[string]string{"saida": opts.DirSaida})
}

func reportarVerificacaoBrowser(d Deps, recibo browser.ReciboSessao, err error, comoJSON bool) int {
	if errors.Is(err, browser.ErrSessaoBloqueada) {
		if comoJSON {
			if code := escreverJSONBrowser(d, recibo); code != 0 {
				return code
			}
		}
		fmt.Fprintln(d.Stderr, "browser-automation: login humano necessário na janela aberta do navegador; conclua o acesso e execute verificar novamente.")
		return 1
	}
	if err != nil {
		return failBrowser(d, err)
	}
	if comoJSON {
		return escreverJSONBrowser(d, recibo)
	}
	fmt.Fprintf(d.Stdout, "Sessão pronta (%s) na porta %d para %s.\n", recibo.Status, recibo.Porta, recibo.URLVerificada)
	return 0
}

func resolverAlvoBrowser(home, consulta string, porta int) (browser.PerfilConta, int, error) {
	estado, err := browser.CarregarEstado(home)
	if err != nil {
		return browser.PerfilConta{}, 0, err
	}
	if porta <= 0 {
		porta = estado.Porta
		if porta <= 0 {
			porta = browser.PortaPadrao
		}
	}
	q := strings.TrimSpace(consulta)
	if q == "" {
		return browser.PerfilConta{Diretorio: estado.PerfilDiretorio, Nome: estado.PerfilNome}, porta, nil
	}
	perfis, err := browser.ListarPerfis(browser.PerfilPadrao(home))
	if err != nil {
		return browser.PerfilConta{}, 0, err
	}
	ql := strings.ToLower(q)
	for _, p := range perfis {
		if strings.ToLower(p.Diretorio) == ql || strings.ToLower(p.Email) == ql || strings.ToLower(p.Nome) == ql {
			return p, porta, nil
		}
	}
	return browser.PerfilConta{}, 0, fmt.Errorf("%w: %q", browser.ErrPerfilNaoEncontrado, consulta)
}

func rotuloPerfil(c browser.PerfilConta) string {
	if strings.TrimSpace(c.Nome) != "" {
		return c.Nome
	}
	if strings.TrimSpace(c.Diretorio) != "" {
		return c.Diretorio
	}
	return "Default"
}

func escreverJSONBrowser(d Deps, valor any) int {
	enc := json.NewEncoder(d.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(valor); err != nil {
		return failBrowser(d, err)
	}
	return 0
}

func failBrowser(d Deps, err error) int {
	fmt.Fprintf(d.Stderr, "browser-automation: %v\n", err)
	return 1
}
