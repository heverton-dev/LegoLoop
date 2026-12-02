package browser

import (
	"bufio"
	"bytes"
	"context"
	"net"
	"testing"
	"time"
)

func TestLerQuadroWSRecusaQuadrosTruncados(t *testing.T) {
	casos := map[string][]byte{
		"vazio":                {},
		"só o primeiro byte":   {0x81},
		"tamanho 126 truncado": {0x81, 126, 0x01},
		"tamanho 127 truncado": {0x81, 127, 0, 0, 0},
		"corpo truncado":       {0x81, 5, 'a', 'b'},
	}
	for nome, raw := range casos {
		if _, err := lerQuadroWS(bufio.NewReader(bytes.NewReader(raw))); err == nil {
			t.Fatalf("%s: esperava erro", nome)
		}
	}
	if msg, err := lerQuadroWS(bufio.NewReader(bytes.NewReader([]byte{0x81, 2, 'o', 'k'}))); err != nil || string(msg) != "ok" {
		t.Fatalf("quadro válido: %q %v", msg, err)
	}
}

func TestClienteCDPSobConexaoFechadaDevolveErro(t *testing.T) {
	a, b := net.Pipe()
	_ = b.Close()
	_ = a.Close()
	c := &clienteCDP{conn: a, r: bufio.NewReader(a)}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, err := c.chamar(ctx, "X.y", nil); err == nil {
		t.Fatal("chamar sob conexão fechada deve falhar")
	}
	if err := c.AnexarArquivos(context.Background(), "input", nil); err == nil {
		t.Fatal("anexar sob conexão fechada deve falhar")
	}
	if _, err := c.Avaliar(context.Background(), "1"); err == nil {
		t.Fatal("avaliar sob conexão fechada deve falhar")
	}
}
