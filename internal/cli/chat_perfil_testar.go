package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/browser"
	"github.com/heverton-dev/LegoLoop/internal/chatperfil"
)

func chatTestar(ctx context.Context, args []string, d Deps) int {
	fs := newFlags("chat-perfil testar", d)
	id := fs.String("id", "", "id do perfil")
	conta := fs.String("conta", "", "conta da pasta de automação")
	if fs.Parse(args) != nil {
		return 2
	}
	if strings.TrimSpace(*id) == "" || strings.TrimSpace(*conta) == "" {
		fmt.Fprintln(d.Stderr, "chat-perfil testar: informe --id e --conta")
		return 2
	}
	p, err := armazemDoHome(d).Carregar(*id)
	if err != nil {
		return failChat(d, err)
	}
	c, err := contaDaConsulta(d, *conta)
	if err != nil {
		return failChat(d, err)
	}
	return testarComSessao(ctx, d, p, c)
}

// testarComSessao verifica o login ao vivo, roda a fumaça e registra o resultado. Só a fumaça aprovada
// confirma o login do par; seletor ausente tira o chat do cardápio até novo mapear.
func testarComSessao(ctx context.Context, d Deps, p chatperfil.Perfil, c browser.PerfilConta) int {
	cd := d.chatPerfilDeps()
	sess, err := abrirSessaoChat(ctx, cd, c.Diretorio, p.URL)
	if err != nil {
		return failChat(d, err)
	}
	defer sess.Fechar()
	if err := chatperfil.VerificarLogin(ctx, sess, p, c.Nome, cd.Login); err != nil {
		return failChat(d, err)
	}
	op := cd.Fumaca
	op.Conta, op.Agora = c.Nome, cd.Agora
	fum, errFum := chatperfil.TestarFumaca(ctx, sess, p, op)
	p.Fumaca = &fum
	if err := armazemDoHome(d).Salvar(p); err != nil {
		return failChat(d, err)
	}
	if errFum != nil {
		return reprovarFumaca(d, p, errFum)
	}
	menu, err := browser.CarregarCardapio(d.Home)
	if err != nil {
		return failChat(d, err)
	}
	par, err := menu.Registrar(browser.PerfilPadrao(d.Home), c.Diretorio, p.ID, "", cd.Agora())
	if err == nil {
		err = menu.ConfirmarLogin(par.ID, cd.Agora())
	}
	if err == nil {
		err = menu.Salvar(d.Home)
	}
	if err != nil {
		return failChat(d, err)
	}
	fmt.Fprintf(d.Stdout, "fumaça aprovada em %d ms; login de %s confirmado no chat %s\n", fum.DuracaoMs, c.Nome, p.ID)
	return 0
}

// reprovarFumaca imprime o erro e, se um seletor sumiu da tela, tira o chat do cardápio.
func reprovarFumaca(d Deps, p chatperfil.Perfil, errFum error) int {
	code := failChat(d, errFum)
	msg := errFum.Error()
	if !errors.Is(errFum, chatperfil.ErrFumacaFalhou) || !(strings.Contains(msg, "SEM_CAIXA") || strings.Contains(msg, "SEM_BOTAO")) {
		return code
	}
	menu, err := browser.CarregarCardapio(d.Home)
	if err != nil {
		return failChat(d, err)
	}
	if menu.RemoverChat(p.ID) > 0 {
		if err := menu.Salvar(d.Home); err != nil {
			return failChat(d, err)
		}
	}
	fmt.Fprintf(d.Stderr, "chat-perfil: o chat %s saiu do cardápio; rode: legoloop chat-perfil mapear --url %s --id %s\n", p.ID, p.URL, p.ID)
	return code
}
