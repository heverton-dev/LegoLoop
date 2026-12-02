package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/browser"
	"github.com/heverton-dev/LegoLoop/internal/chatperfil"
	"github.com/heverton-dev/LegoLoop/internal/geminicreator"
)

const usoChatPerfil = `uso: legoloop chat-perfil <subcomando> [opções]

Subcomandos:
  listar                                   perfis de chat mapeados  [--json]
  mapear  --url URL --id ID [--nome NOME] [--conta NOME]   mapeia os seletores do chat e grava o perfil
  testar  --id ID --conta NOME             teste de fumaça; só ele confirma o login da conta no chat
  remover --id ID                          apaga o perfil e os pares dele no cardápio

Saída 0 = ok, 1 = reprovado ou falha, 2 = uso incorreto.
`

// ChatPerfilDeps injeta a conexão com o Chrome, os prazos e o relógio do chat-perfil (nil = ambiente real).
type ChatPerfilDeps struct {
	Driver geminicreator.DepsDriver
	Fumaca chatperfil.OpcoesFumaca
	Login  chatperfil.OpcoesLogin
	Agora  func() time.Time
}

func (d Deps) chatPerfilDeps() ChatPerfilDeps {
	var c ChatPerfilDeps
	if d.ChatPerfil != nil {
		c = *d.ChatPerfil
	}
	if c.Agora == nil {
		c.Agora = time.Now
	}
	if c.Driver.Home == "" {
		c.Driver.Home = d.Home
	}
	return c
}

func failChat(d Deps, err error) int {
	fmt.Fprintf(d.Stderr, "chat-perfil: %v\n", err)
	return 1
}

// usoInvalidoChat é o erro de entrada do operador (exit 2).
func usoInvalidoChat(d Deps, err error) int {
	fmt.Fprintf(d.Stderr, "chat-perfil: %v\n", err)
	return 2
}

func cmdChatPerfil(ctx context.Context, args []string, d Deps) int {
	if len(args) == 0 {
		fmt.Fprint(d.Stderr, usoChatPerfil)
		return 2
	}
	switch args[0] {
	case "listar":
		return chatListar(args[1:], d)
	case "mapear":
		return chatMapear(ctx, args[1:], d)
	case "testar":
		return chatTestar(ctx, args[1:], d)
	case "remover":
		return chatRemover(args[1:], d)
	}
	fmt.Fprintf(d.Stderr, "chat-perfil: subcomando desconhecido %q\n\n%s", args[0], usoChatPerfil)
	return 2
}

func armazemDoHome(d Deps) *chatperfil.Armazem {
	return chatperfil.NovoArmazem(chatperfil.DirDoHome(d.Home))
}

func chatListar(args []string, d Deps) int {
	fs := newFlags("chat-perfil listar", d)
	comoJSON := fs.Bool("json", false, "saída em JSON")
	if fs.Parse(args) != nil {
		return 2
	}
	perfis, err := armazemDoHome(d).Listar()
	if err != nil {
		return failChat(d, err)
	}
	if *comoJSON {
		if perfis == nil {
			perfis = []chatperfil.Perfil{}
		}
		return escreverJSONBrowser(d, perfis)
	}
	if len(perfis) == 0 {
		fmt.Fprintln(d.Stdout, "nenhum perfil mapeado. Use: legoloop chat-perfil mapear --url URL --id ID")
		return 0
	}
	tw := tabwriter.NewWriter(d.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tNOME\tURL\tFUMACA")
	for _, p := range perfis {
		fumaca := "-"
		if p.Fumaca != nil {
			fumaca = p.Fumaca.Status
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", p.ID, p.Nome, p.URL, fumaca)
	}
	if err := tw.Flush(); err != nil {
		return failChat(d, err)
	}
	return 0
}

// contaDaConsulta acha a conta na pasta de automação pelo nome, e-mail ou diretório.
func contaDaConsulta(d Deps, consulta string) (browser.PerfilConta, error) {
	perfis, err := browser.ListarPerfis(browser.PerfilPadrao(d.Home))
	if err != nil {
		return browser.PerfilConta{}, err
	}
	q := strings.ToLower(strings.TrimSpace(consulta))
	for _, p := range perfis {
		if strings.ToLower(p.Diretorio) == q || strings.ToLower(p.Email) == q || strings.ToLower(p.Nome) == q {
			return p, nil
		}
	}
	return browser.PerfilConta{}, fmt.Errorf("%w: %q", browser.ErrPerfilNaoEncontrado, consulta)
}

// abrirSessaoChat abre a url na conta escolhida (diretório vazio usa a conta ativa do navegador).
func abrirSessaoChat(ctx context.Context, c ChatPerfilDeps, contaDir, url string) (geminicreator.SessaoCDP, error) {
	deps := c.Driver
	deps.PerfilDiretorio = contaDir
	return geminicreator.AbrirSessao(ctx, deps, url)
}

// perguntadorTerminal pede ao operador, no terminal, que escolha entre candidatos de seletor.
type perguntadorTerminal struct {
	in  *bufio.Reader
	out io.Writer
}

func (p perguntadorTerminal) Escolher(_ context.Context, campo string, candidatos []string) (string, error) {
	fmt.Fprintf(p.out, "Mais de um candidato para %s:\n", campo)
	for i, c := range candidatos {
		fmt.Fprintf(p.out, "  [%d] %s\n", i+1, c)
	}
	fmt.Fprint(p.out, "  [0] cancelar\n> ")
	if p.in == nil {
		return "", errors.New("sem entrada para escolher")
	}
	linha, err := p.in.ReadString('\n')
	if err != nil && strings.TrimSpace(linha) == "" {
		return "", errors.New("sem escolha")
	}
	n, err := strconv.Atoi(strings.TrimSpace(linha))
	if err != nil || n < 1 || n > len(candidatos) {
		return "", errors.New("sem escolha")
	}
	return candidatos[n-1], nil
}

func chatMapear(ctx context.Context, args []string, d Deps) int {
	fs := newFlags("chat-perfil mapear", d)
	url := fs.String("url", "", "url https do chat")
	id := fs.String("id", "", "id do perfil (a-z, 0-9 e hífen)")
	nome := fs.String("nome", "", "nome do chat (padrão: o id)")
	conta := fs.String("conta", "", "conta da pasta de automação (padrão: a ativa)")
	if fs.Parse(args) != nil {
		return 2
	}
	if strings.TrimSpace(*url) == "" || strings.TrimSpace(*id) == "" {
		fmt.Fprintln(d.Stderr, "chat-perfil mapear: informe --url e --id")
		return 2
	}
	if !chatperfil.IDValido(*id) {
		return usoInvalidoChat(d, fmt.Errorf("%w: id %q fora de a-z, 0-9 e hífen", chatperfil.ErrPerfilInvalido, *id))
	}
	if err := chatperfil.ValidarURL(*url); err != nil {
		return usoInvalidoChat(d, err)
	}
	return mapearEGravar(ctx, d, chatperfil.OpcoesMapa{ID: *id, Nome: ou(*nome, *id), URL: *url}, *conta)
}

func ou(v, padrao string) string {
	if strings.TrimSpace(v) == "" {
		return padrao
	}
	return v
}

func mapearEGravar(ctx context.Context, d Deps, op chatperfil.OpcoesMapa, conta string) int {
	cd := d.chatPerfilDeps()
	contaDir := ""
	if strings.TrimSpace(conta) != "" {
		c, err := contaDaConsulta(d, conta)
		if err != nil {
			return failChat(d, err)
		}
		contaDir = c.Diretorio
	}
	sess, err := abrirSessaoChat(ctx, cd, contaDir, op.URL)
	if err != nil {
		return failChat(d, err)
	}
	defer sess.Fechar()
	op.Agora = cd.Agora
	op.Perguntador = perguntadorTerminal{in: leitorDe(d), out: d.Stdout}
	p, err := chatperfil.Mapear(ctx, sess, op)
	if err != nil {
		return failChat(d, err)
	}
	if falta := chatperfil.Faltantes(p); len(falta) > 0 {
		return failChat(d, fmt.Errorf("seletores obrigatórios não encontrados: %s; abra o chat logado e rode mapear de novo", strings.Join(falta, ", ")))
	}
	if err := armazemDoHome(d).Salvar(p); err != nil {
		return failChat(d, err)
	}
	fmt.Fprintf(d.Stdout, "perfil %s gravado em %s\nconfirme o login: legoloop chat-perfil testar --id %s --conta NOME\n", p.ID, chatperfil.DirDoHome(d.Home), p.ID)
	return 0
}

func leitorDe(d Deps) *bufio.Reader {
	if d.Stdin == nil {
		return nil
	}
	return bufio.NewReader(d.Stdin)
}

func chatRemover(args []string, d Deps) int {
	fs := newFlags("chat-perfil remover", d)
	id := fs.String("id", "", "id do perfil")
	if fs.Parse(args) != nil {
		return 2
	}
	if strings.TrimSpace(*id) == "" {
		fmt.Fprintln(d.Stderr, "chat-perfil remover: informe --id")
		return 2
	}
	if err := armazemDoHome(d).Remover(*id); err != nil {
		return failChat(d, err)
	}
	c, err := browser.CarregarCardapio(d.Home)
	if err != nil {
		return failChat(d, err)
	}
	if c.RemoverChat(*id) > 0 {
		if err := c.Salvar(d.Home); err != nil {
			return failChat(d, err)
		}
	}
	fmt.Fprintf(d.Stdout, "perfil %s removido\n", *id)
	return 0
}
