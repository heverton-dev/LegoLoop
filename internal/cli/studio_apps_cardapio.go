package cli

import (
	"fmt"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/browser"
)

func failCardapio(d Deps, err error) int {
	fmt.Fprintf(d.Stderr, "studio-apps cardapio: %v\n", err)
	return 1
}

func cmdStudioAppsCardapio(args []string, d Deps) int {
	if len(args) == 0 {
		fmt.Fprint(d.Stderr, usoStudioApps)
		return 2
	}
	switch args[0] {
	case "listar":
		return cardapioListar(args[1:], d)
	case "registrar":
		return cardapioRegistrar(args[1:], d)
	case "remover":
		return cardapioRemover(args[1:], d)
	}
	fmt.Fprintf(d.Stderr, "studio-apps cardapio: ação desconhecida %q (use listar, registrar ou remover)\n", args[0])
	return 2
}

func cardapioListar(args []string, d Deps) int {
	fs := newFlags("studio-apps cardapio listar", d)
	comoJSON := fs.Bool("json", false, "saída em JSON")
	if fs.Parse(args) != nil {
		return 2
	}
	c, err := browser.CarregarCardapio(d.Home)
	if err != nil {
		return failCardapio(d, err)
	}
	c.Pares = c.Ordenados()
	if *comoJSON {
		return escreverJSONBrowser(d, c)
	}
	if len(c.Pares) == 0 {
		fmt.Fprintln(d.Stdout, "Cardápio vazio. Use: legoloop studio-apps cardapio registrar --conta NOME --chat ID --plano TEXTO")
		return 0
	}
	tw := tabwriter.NewWriter(d.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "CONTA\tCHAT\tPLANO\tLOGIN\tULTIMO USO")
	for _, p := range c.Pares {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", p.ContaNome, p.ChatID, p.Plano, p.LoginEm, p.UltimoUsoEm)
	}
	if err := tw.Flush(); err != nil {
		return failCardapio(d, err)
	}
	return 0
}

func cardapioRegistrar(args []string, d Deps) int {
	fs := newFlags("studio-apps cardapio registrar", d)
	conta := fs.String("conta", "", "nome, email ou diretório da conta")
	chat := fs.String("chat", "", "id do chat (a-z, 0-9 e hífen)")
	plano := fs.String("plano", "", "plano declarado pelo operador")
	if fs.Parse(args) != nil {
		return 2
	}
	if strings.TrimSpace(*conta) == "" || strings.TrimSpace(*chat) == "" {
		fmt.Fprintln(d.Stderr, "studio-apps cardapio registrar: informe --conta e --chat")
		return 2
	}
	c, err := browser.CarregarCardapio(d.Home)
	if err != nil {
		return failCardapio(d, err)
	}
	par, err := c.Registrar(browser.PerfilPadrao(d.Home), *conta, *chat, strings.TrimSpace(*plano), time.Now())
	if err != nil {
		return failCardapio(d, err)
	}
	if err := c.Salvar(d.Home); err != nil {
		return failCardapio(d, err)
	}
	fmt.Fprintf(d.Stdout, "par registrado: %s (conta %s, chat %s, plano %q)\n", par.ID, par.ContaNome, par.ChatID, par.Plano)
	return 0
}

func cardapioRemover(args []string, d Deps) int {
	fs := newFlags("studio-apps cardapio remover", d)
	conta := fs.String("conta", "", "nome, email ou diretório da conta")
	chat := fs.String("chat", "", "id do chat")
	if fs.Parse(args) != nil {
		return 2
	}
	if strings.TrimSpace(*conta) == "" || strings.TrimSpace(*chat) == "" {
		fmt.Fprintln(d.Stderr, "studio-apps cardapio remover: informe --conta e --chat")
		return 2
	}
	c, err := browser.CarregarCardapio(d.Home)
	if err != nil {
		return failCardapio(d, err)
	}
	perfis, err := browser.ListarPerfis(browser.PerfilPadrao(d.Home))
	if err != nil {
		return failCardapio(d, err)
	}
	dir, ok := diretorioDaConta(perfis, *conta)
	if !ok {
		return failCardapio(d, fmt.Errorf("%w: %q", browser.ErrPerfilNaoEncontrado, *conta))
	}
	if err := c.Remover(dir + "@" + *chat); err != nil {
		return failCardapio(d, err)
	}
	if err := c.Salvar(d.Home); err != nil {
		return failCardapio(d, err)
	}
	fmt.Fprintf(d.Stdout, "par removido: %s@%s\n", dir, *chat)
	return 0
}

// diretorioDaConta casa nome, email ou diretório, sem diferenciar maiúsculas.
func diretorioDaConta(perfis []browser.PerfilConta, consulta string) (string, bool) {
	q := strings.ToLower(strings.TrimSpace(consulta))
	for _, p := range perfis {
		if strings.ToLower(p.Diretorio) == q || strings.ToLower(p.Email) == q || strings.ToLower(p.Nome) == q {
			return p.Diretorio, true
		}
	}
	return "", false
}
