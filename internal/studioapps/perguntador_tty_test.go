package studioapps

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

func perguntaModo() Pergunta {
	return Pergunta{ID: "modo", Texto: "Como executar?", Sugestao: "automacao", Opcoes: []Opcao{
		{Valor: "automacao", Rotulo: "automação externa (Chrome 9222)"}, {Valor: "harness", Rotulo: "dentro do harness"},
	}}
}

// AC-E02.2: o terminal mostra as opções no formato [1] ... | [2] ... | [0] cancelar.
func TestPerguntadorTTYMostraAsOpcoesEDevolveOValor(t *testing.T) {
	var out bytes.Buffer
	p := NovoPerguntadorTTY(strings.NewReader("2\n"), &out)
	v, err := p.Perguntar(context.Background(), perguntaModo())
	if err != nil || v != "harness" {
		t.Fatalf("escolha 2: %q %v", v, err)
	}
	quer := "[1] automação externa (Chrome 9222) | [2] dentro do harness | [0] cancelar"
	if !strings.Contains(out.String(), quer) || !strings.Contains(out.String(), "Como executar?") || !strings.Contains(out.String(), "Sugestão: automação externa (Chrome 9222)") {
		t.Fatalf("saída do terminal: %s", out.String())
	}
}

func TestPerguntadorTTYCancelaEmZeroOuFimDaEntrada(t *testing.T) {
	for _, entrada := range []string{"0\n", "", "  0  \n"} {
		p := NovoPerguntadorTTY(strings.NewReader(entrada), &bytes.Buffer{})
		if _, err := p.Perguntar(context.Background(), perguntaModo()); !errors.Is(err, ErrCancelado) {
			t.Fatalf("entrada %q: esperava ErrCancelado, obteve %v", entrada, err)
		}
	}
}

func TestPerguntadorTTYRecusaRespostaInvalida(t *testing.T) {
	for _, entrada := range []string{"x\n", "3\n", "-1\n", "\n"} {
		p := NovoPerguntadorTTY(strings.NewReader(entrada), &bytes.Buffer{})
		if _, err := p.Perguntar(context.Background(), perguntaModo()); !errors.Is(err, ErrRespostaInvalida) {
			t.Fatalf("entrada %q: esperava ErrRespostaInvalida, obteve %v", entrada, err)
		}
	}
}

func TestPerguntadorTTYLeVariasRespostasDaMesmaEntrada(t *testing.T) {
	p := NovoPerguntadorTTY(strings.NewReader("1\n2\n"), &bytes.Buffer{})
	a, _ := p.Perguntar(context.Background(), perguntaModo())
	b, _ := p.Perguntar(context.Background(), perguntaModo())
	if a != "automacao" || b != "harness" {
		t.Fatalf("respostas em sequência: %q %q", a, b)
	}
}

func TestPerguntadorTTYSemSugestaoNemEntrada(t *testing.T) {
	p := NovoPerguntadorTTY(nil, &bytes.Buffer{})
	q := perguntaModo()
	q.Sugestao = ""
	if _, err := p.Perguntar(context.Background(), q); !errors.Is(err, ErrCancelado) {
		t.Fatalf("sem entrada cancela: %v", err)
	}
}

func TestPerguntadorPendenteDevolveErroDePendencia(t *testing.T) {
	if _, err := (PerguntadorPendente{}).Perguntar(context.Background(), perguntaModo()); !errors.Is(err, ErrPerguntaPendente) {
		t.Fatalf("esperava ErrPerguntaPendente: %v", err)
	}
}

func TestPerguntadorTTYTextoLivreSemOpcoes(t *testing.T) {
	q := Pergunta{ID: "url", Texto: "Qual a URL?"}
	p := NovoPerguntadorTTY(strings.NewReader("https://chat.org/\n"), &bytes.Buffer{})
	if v, err := p.Perguntar(context.Background(), q); err != nil || v != "https://chat.org/" {
		t.Fatalf("texto livre: %q %v", v, err)
	}
	for _, entrada := range []string{"\n", "0\n", ""} {
		if _, err := NovoPerguntadorTTY(strings.NewReader(entrada), &bytes.Buffer{}).Perguntar(context.Background(), q); !errors.Is(err, ErrCancelado) {
			t.Fatalf("entrada %q: esperava cancelar: %v", entrada, err)
		}
	}
}
