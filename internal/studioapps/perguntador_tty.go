package studioapps

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// PerguntadorTTY faz a pergunta no terminal: mostra "[1] ... | [2] ... | [0] cancelar" e lê o número.
type PerguntadorTTY struct {
	in  *bufio.Reader
	out io.Writer
}

// NovoPerguntadorTTY cria o Perguntador de terminal. Entrada nula cancela toda pergunta.
func NovoPerguntadorTTY(in io.Reader, out io.Writer) *PerguntadorTTY {
	p := &PerguntadorTTY{out: out}
	if in != nil {
		p.in = bufio.NewReader(in)
	}
	return p
}

// Perguntar mostra a pergunta e devolve o valor da opção escolhida. [0] e fim da entrada dão ErrCancelado.
func (p *PerguntadorTTY) Perguntar(_ context.Context, q Pergunta) (string, error) {
	partes := make([]string, 0, len(q.Opcoes)+1)
	for i, o := range q.Opcoes {
		partes = append(partes, fmt.Sprintf("[%d] %s", i+1, o.Rotulo))
	}
	partes = append(partes, "[0] cancelar")
	fmt.Fprintf(p.out, "%s\n%s\n", q.Texto, strings.Join(partes, " | "))
	for _, o := range q.Opcoes {
		if o.Valor == q.Sugestao && q.Sugestao != "" {
			fmt.Fprintf(p.out, "Sugestão: %s\n", o.Rotulo)
		}
	}
	fmt.Fprint(p.out, "> ")
	if p.in == nil {
		return "", ErrCancelado
	}
	linha, err := p.in.ReadString('\n')
	if err != nil && strings.TrimSpace(linha) == "" {
		return "", ErrCancelado
	}
	if len(q.Opcoes) == 0 {
		if texto := strings.TrimSpace(linha); texto != "" && texto != "0" {
			return texto, nil
		}
		return "", ErrCancelado
	}
	n, errNum := strconv.Atoi(strings.TrimSpace(linha))
	switch {
	case errNum == nil && n == 0:
		return "", ErrCancelado
	case errNum != nil || n < 0 || n > len(q.Opcoes):
		return "", fmt.Errorf("%w: %q", ErrRespostaInvalida, strings.TrimSpace(linha))
	}
	return q.Opcoes[n-1].Valor, nil
}
