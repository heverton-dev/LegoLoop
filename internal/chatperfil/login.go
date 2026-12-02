package chatperfil

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/browser"
)

// ErrContaSemLogin indica que a conta não tem sessão ativa no chat. Nada é enviado.
var ErrContaSemLogin = errors.New("chatperfil: conta sem login confirmado no chat")

// OpcoesLogin ajusta a verificação. Campos zerados usam o padrão (2 s e 5 leituras).
type OpcoesLogin struct {
	Intervalo  time.Duration
	Tentativas int
}

// VerificarLogin abre o chat do perfil e confere, ao vivo, se a sessão está ativa: o host não é de
// login e o seletor logado existe. Sem sessão, devolve ErrContaSemLogin com a instrução para abrir o
// perfil da conta. A verificação não envia nada ao chat.
func VerificarLogin(ctx context.Context, sess browser.SessaoCDP, p Perfil, conta string, op OpcoesLogin) error {
	if err := Validar(p); err != nil {
		return err
	}
	intervalo, tentativas := op.Intervalo, op.Tentativas
	if intervalo <= 0 {
		intervalo = 2 * time.Second
	}
	if tentativas <= 0 {
		tentativas = 5
	}
	if err := sess.Navegar(ctx, p.URL); err != nil && !errors.Is(err, os.ErrDeadlineExceeded) {
		return fmt.Errorf("chatperfil: abrir %s: %w", p.URL, err)
	}
	for i := 0; i < tentativas; i++ {
		estado, err := sess.Avaliar(ctx, JSEstadoSessao(p))
		if err != nil {
			return fmt.Errorf("chatperfil: verificar sessão: %w", err)
		}
		switch strings.TrimSpace(estado) {
		case "LOGADO":
			return nil
		case "BLOQUEADO":
			return semLogin(conta)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(intervalo):
		}
	}
	return semLogin(conta)
}

func semLogin(conta string) error {
	return fmt.Errorf("%w; rode: legoloop browser-automation abrir --perfil %s", ErrContaSemLogin, conta)
}

// DirDoHome devolve <home>/.legoloop/chats. Home vazio usa o diretório do usuário.
func DirDoHome(home string) string {
	if strings.TrimSpace(home) != "" {
		return filepath.Join(home, ".legoloop", "chats")
	}
	dir, err := DirPadrao()
	if err != nil {
		return filepath.Join(".legoloop", "chats")
	}
	return dir
}
