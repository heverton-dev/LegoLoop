package chatperfil

import (
	"context"
	"fmt"
	"os"
	"testing"
)

// Achado do teste real: a sessão já abriu a URL e o Page.navigate repetido expira em página pesada.
// Expirar o prazo na navegação não impede o mapeamento da página que já está aberta.
func TestMapearSegueQuandoANavegacaoExpiraOPrazo(t *testing.T) {
	sess := sessaoComDOM(t, domBasico())
	sess.erroNavegar = fmt.Errorf("read tcp: %w", os.ErrDeadlineExceeded)
	p, err := Mapear(context.Background(), sess, opcoesMapa())
	if err != nil || p.Seletores.CaixaTexto == "" {
		t.Fatalf("deve mapear a página aberta: %+v %v", p.Seletores, err)
	}
}
