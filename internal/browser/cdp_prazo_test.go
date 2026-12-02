package browser

import (
	"bufio"
	"context"
	"io"
	"net"
	"testing"
	"time"
)

// AC-NF.3: chamada CDP sem resposta e sem prazo no contexto falha pelo prazo padrão, em vez de travar.
func TestChamarSemRespostaFalhaPeloPrazoPadrao(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	go func() { _, _ = io.Copy(io.Discard, b) }() // lê tudo e nunca responde
	c := &clienteCDP{conn: a, r: bufio.NewReader(a), prazoPadrao: 100 * time.Millisecond}
	feito := make(chan error, 1)
	go func() {
		_, err := c.chamar(context.Background(), "Runtime.evaluate", map[string]any{})
		feito <- err
	}()
	select {
	case err := <-feito:
		if err == nil {
			t.Fatal("deve falhar sem resposta")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("a chamada travou")
	}
}
