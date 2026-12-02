package chatperfil

import (
	"context"
	"fmt"
	"os"
	"testing"
)

// Achado do teste real: a sessão já abriu a URL e a segunda navegação expira. A verificação segue na página aberta.
func TestVerificarLoginSegueQuandoANavegacaoExpiraOPrazo(t *testing.T) {
	s := sessaoDeEstado("LOGADO")
	s.erroNavegar = fmt.Errorf("read tcp: %w", os.ErrDeadlineExceeded)
	if err := VerificarLogin(context.Background(), s, perfilValido(), "Claudia", opcoesLogin()); err != nil {
		t.Fatalf("deve verificar a página aberta: %v", err)
	}
}
