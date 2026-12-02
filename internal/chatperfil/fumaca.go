package chatperfil

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/browser"
)

// PromptFumaca é o texto que o teste de fumaça envia ao chat.
const PromptFumaca = "Responda apenas: ok"

// OpcoesFumaca ajusta o teste. Campos zerados usam o padrão.
type OpcoesFumaca struct {
	Agora     func() time.Time
	Intervalo time.Duration // entre leituras da resposta; padrão 2 s
	Prazo     time.Duration // limite da resposta; padrão espera_resposta_seg do perfil
	Conta     string
}

// Aprovado diz se o teste passou.
func (f TesteFumaca) Aprovado() bool { return f.Status == "aprovado" }

// TestarFumaca abre o chat, envia PromptFumaca e espera uma resposta não vazia que se estabilize
// (duas leituras iguais seguidas). Reprovou: devolve status reprovado e ErrFumacaFalhou.
func TestarFumaca(ctx context.Context, sess browser.SessaoCDP, p Perfil, op OpcoesFumaca) (TesteFumaca, error) {
	if err := Validar(p); err != nil {
		return TesteFumaca{}, err
	}
	agora := op.Agora
	if agora == nil {
		agora = time.Now
	}
	inicio := agora()
	err := executarFumaca(ctx, sess, p, op)
	dur := agora().Sub(inicio)
	f := TesteFumaca{Status: "aprovado", Em: agora().UTC().Format(time.RFC3339), DuracaoMs: int64((dur + time.Millisecond - 1) / time.Millisecond), Conta: op.Conta}
	if f.DuracaoMs <= 0 {
		f.DuracaoMs = 1
	}
	if err != nil {
		f.Status = "reprovado"
		return f, fmt.Errorf("%w: %v", ErrFumacaFalhou, err)
	}
	return f, nil
}

func executarFumaca(ctx context.Context, sess browser.SessaoCDP, p Perfil, op OpcoesFumaca) error {
	if err := sess.Navegar(ctx, p.URL); err != nil {
		return fmt.Errorf("navegar: %w", err)
	}
	res, err := sess.Avaliar(ctx, JSEnviarPrompt(p, PromptFumaca))
	switch {
	case err != nil:
		return fmt.Errorf("enviar: %w", err)
	case res != "OK":
		return fmt.Errorf("enviar: %s", res)
	}
	return esperarRespostaEstavel(ctx, sess, p, op)
}

func esperarRespostaEstavel(ctx context.Context, sess browser.SessaoCDP, p Perfil, op OpcoesFumaca) error {
	leitura := JSUltimaResposta(p)
	intervalo, prazo := op.Intervalo, op.Prazo
	if intervalo <= 0 {
		intervalo = 2 * time.Second
	}
	if prazo <= 0 {
		prazo = time.Duration(p.EsperaRespSeg) * time.Second
	}
	limite, anterior := time.Now().Add(prazo), ""
	for time.Now().Before(limite) {
		texto, err := sess.Avaliar(ctx, leitura)
		if err != nil {
			return fmt.Errorf("ler resposta: %w", err)
		}
		if texto = strings.TrimSpace(texto); texto != "" && texto == anterior {
			return nil
		}
		anterior = texto
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(intervalo):
		}
	}
	return fmt.Errorf("resposta vazia ou instável em %s", prazo)
}
