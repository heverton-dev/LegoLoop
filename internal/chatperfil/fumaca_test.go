package chatperfil

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func opcoesFumaca() OpcoesFumaca {
	return OpcoesFumaca{
		Agora:     func() time.Time { return time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC) },
		Intervalo: time.Millisecond,
		Prazo:     80 * time.Millisecond,
		Conta:     "Claudia",
	}
}

// roteiroFumaca devolve "OK" ao envio e as respostas na ordem a cada leitura; repete a última.
func roteiroFumaca(envio string, leituras ...string) *sessaoFalsa {
	i := 0
	return &sessaoFalsa{avaliar: func(expr string) (string, error) {
		if strings.Contains(expr, "insertText") || strings.Contains(expr, ".click()") {
			return envio, nil
		}
		if len(leituras) == 0 {
			return "", nil
		}
		r := leituras[min(i, len(leituras)-1)]
		i++
		return r, nil
	}}
}

func TestTestarFumacaAprovaRespostaEstavel(t *testing.T) {
	sess := roteiroFumaca("OK", "", "o", "ok", "ok")
	f, err := TestarFumaca(context.Background(), sess, perfilValido(), opcoesFumaca())
	if err != nil {
		t.Fatal(err)
	}
	if f.Status != "aprovado" || f.DuracaoMs <= 0 || f.Em != "2026-12-02T10:00:00Z" || f.Conta != "Claudia" {
		t.Fatalf("fumaça inesperada: %+v", f)
	}
	if len(sess.destinos) != 1 || sess.destinos[0] != perfilValido().URL {
		t.Fatalf("deve navegar à url do perfil: %v", sess.destinos)
	}
	envio := sess.expressoes[0]
	if !strings.Contains(envio, `"Responda apenas: ok"`) || !strings.Contains(envio, `"#prompt-textarea"`) {
		t.Fatalf("o envio deve levar texto e seletores como argumento JSON: %s", envio)
	}
}

func TestTestarFumacaReprovaSemEstabilizarOuVazia(t *testing.T) {
	n := 0
	muda := &sessaoFalsa{avaliar: func(expr string) (string, error) {
		if strings.Contains(expr, "insertText") {
			return "OK", nil
		}
		n++
		return strings.Repeat("x", n), nil
	}}
	casos := map[string]*sessaoFalsa{"vazia": roteiroFumaca("OK"), "não estabiliza": muda}
	for nome, sess := range casos {
		f, err := TestarFumaca(context.Background(), sess, perfilValido(), opcoesFumaca())
		if !errors.Is(err, ErrFumacaFalhou) || f.Status != "reprovado" {
			t.Fatalf("%s: esperava reprovado e ErrFumacaFalhou: %+v %v", nome, f, err)
		}
	}
}

func TestTestarFumacaReprovaComSeletorAusenteEErroDeSessao(t *testing.T) {
	for _, envio := range []string{"SEM_CAIXA", "SEM_BOTAO"} {
		f, err := TestarFumaca(context.Background(), roteiroFumaca(envio), perfilValido(), opcoesFumaca())
		if !errors.Is(err, ErrFumacaFalhou) || f.Status != "reprovado" || !strings.Contains(err.Error(), envio) {
			t.Fatalf("%s: %+v %v", envio, f, err)
		}
	}
	caiu := &sessaoFalsa{avaliar: func(string) (string, error) { return "", errors.New("cdp caiu") }}
	if _, err := TestarFumaca(context.Background(), caiu, perfilValido(), opcoesFumaca()); !errors.Is(err, ErrFumacaFalhou) || !strings.Contains(err.Error(), "cdp caiu") {
		t.Fatalf("erro de sessão: %v", err)
	}
	leitura := &sessaoFalsa{avaliar: func(expr string) (string, error) {
		if strings.Contains(expr, "insertText") {
			return "OK", nil
		}
		return "", errors.New("leitura caiu")
	}}
	if _, err := TestarFumaca(context.Background(), leitura, perfilValido(), opcoesFumaca()); !errors.Is(err, ErrFumacaFalhou) {
		t.Fatalf("erro na leitura: %v", err)
	}
}

func TestTestarFumacaRecusaPerfilInvalidoENavegacaoComErro(t *testing.T) {
	p := perfilValido()
	p.URL = "http://x.org"
	sess := roteiroFumaca("OK", "ok")
	if _, err := TestarFumaca(context.Background(), sess, p, opcoesFumaca()); !errors.Is(err, ErrURLInsegura) || len(sess.destinos) != 0 {
		t.Fatalf("perfil inválido não toca a sessão: %v", err)
	}
	nav := roteiroFumaca("OK", "ok")
	nav.erroNavegar = errors.New("sem rede")
	if _, err := TestarFumaca(context.Background(), nav, perfilValido(), opcoesFumaca()); !errors.Is(err, ErrFumacaFalhou) {
		t.Fatalf("erro de navegação: %v", err)
	}
}

func TestTestarFumacaRespeitaContextoCancelado(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	op := opcoesFumaca()
	op.Prazo = time.Second
	if _, err := TestarFumaca(ctx, roteiroFumaca("OK", ""), perfilValido(), op); !errors.Is(err, ErrFumacaFalhou) {
		t.Fatalf("contexto cancelado deve reprovar: %v", err)
	}
}

func TestJSEnviarPromptLevaTextoESeletoresComoJSON(t *testing.T) {
	p := perfilValido()
	p.Seletores.CaixaTexto = `div[data-x="a"]`
	texto := "linha 1\n\"aspas\" </script><b>"
	expr := JSEnviarPrompt(p, texto)
	for _, arg := range []string{texto, p.Seletores.CaixaTexto, p.Seletores.Enviar} {
		raw, _ := json.Marshal(arg)
		if !strings.Contains(expr, string(raw)) {
			t.Fatalf("argumento %q deve entrar como JSON", arg)
		}
	}
	if strings.Contains(expr, "</script>") || strings.Contains(expr, "linha 1\n") {
		t.Fatal("texto cru não pode entrar no script")
	}
}

func TestJSUltimaRespostaLevaOSeletorComoJSON(t *testing.T) {
	p := perfilValido()
	p.Seletores.Resposta = `div[x="</script>"]`
	expr := JSUltimaResposta(p)
	raw, _ := json.Marshal(p.Seletores.Resposta)
	if !strings.Contains(expr, string(raw)) || strings.Contains(expr, "</script>") {
		t.Fatalf("seletor deve entrar como JSON: %s", expr)
	}
}

func TestTestarFumacaUsaPadroesDeRelogioIntervaloEPrazo(t *testing.T) {
	if testing.Short() {
		t.Skip("espera o intervalo padrão de 2 s")
	}
	f, err := TestarFumaca(context.Background(), roteiroFumaca("OK", "ok"), perfilValido(), OpcoesFumaca{})
	if err != nil || !f.Aprovado() || f.DuracaoMs < 1 {
		t.Fatalf("fumaça com padrões: %+v %v", f, err)
	}
	if (TesteFumaca{Status: "reprovado"}).Aprovado() {
		t.Fatal("reprovado não é aprovado")
	}
}
