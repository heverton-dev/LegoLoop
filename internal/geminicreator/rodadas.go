package geminicreator

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// Dialogo é a borda do motor de rodadas: envia um prompt a um chat e espera a resposta.
// O DriverChrome (Gemini) e o driver por perfil de chat implementam esta interface.
type Dialogo interface {
	// Enviar escreve o prompt no chat e o envia.
	Enviar(ctx context.Context, prompt string) error
	// Aguardar devolve a resposta pronta. Com anterior não vazio, espera uma resposta diferente dela.
	Aguardar(ctx context.Context, timeout time.Duration, anterior string) (string, error)
}

// ExecutarRodadas roda os grupos de prompts de sol sobre o diálogo, na ordem do contrato
// prompts_afunilamento.v2. A resposta mais recente fica em resposta.
func ExecutarRodadas(ctx context.Context, dlg Dialogo, sol Solicitacao, resposta *string, res *ResultadoItem) error {
	for _, grupo := range gruposEfetivos(sol) {
		if err := executarGrupoPrompt(ctx, dlg, grupo, sol.RodadasAprimoramento, sol.Timeout, resposta, res); err != nil {
			return err
		}
	}
	return nil
}

func gruposEfetivos(sol Solicitacao) []GrupoPrompt {
	if len(sol.GruposPrompts) > 0 {
		return sol.GruposPrompts
	}
	return []GrupoPrompt{{
		PromptsPorRodada: itensRodadaEfetivos(sol.PromptsPorRodada),
		PromptsFinais:    textosParaItens(sol.PromptsFinais),
	}}
}

func executarGrupoPrompt(ctx context.Context, dlg Dialogo, grupo GrupoPrompt, padrao int, timeout time.Duration, resposta *string, res *ResultadoItem) error {
	rodadas := padrao
	if grupo.Rodadas != nil {
		rodadas = *grupo.Rodadas
	}
	base := strings.TrimSpace(grupo.Prompt)
	if len(grupo.PromptsPorRodada) == 0 && len(grupo.PromptsFinais) == 0 && base != "" {
		return executarPromptDiretoN(ctx, dlg, base, rodadas, timeout, resposta, res)
	}
	if base != "" {
		if err := enviarFollowUp(ctx, dlg, base, resposta, timeout); err != nil {
			return err
		}
	}
	itensRodada := grupo.PromptsPorRodada
	if len(itensRodada) == 0 && len(grupo.PromptsFinais) == 0 {
		itensRodada = itensRodadaEfetivos(nil)
	}
	for r := 0; r < rodadas; r++ {
		if err := enviarItensPrompt(ctx, dlg, itensRodada, timeout, resposta); err != nil {
			return err
		}
		res.RodadasExecutadas++
	}
	return enviarItensPrompt(ctx, dlg, grupo.PromptsFinais, timeout, resposta)
}

func executarPromptDiretoN(ctx context.Context, dlg Dialogo, prompt string, rodadas int, timeout time.Duration, resposta *string, res *ResultadoItem) error {
	for r := 0; r < rodadas; r++ {
		if err := enviarFollowUp(ctx, dlg, prompt, resposta, timeout); err != nil {
			return err
		}
		res.RodadasExecutadas++
	}
	return nil
}

func enviarItensPrompt(ctx context.Context, dlg Dialogo, itens []ItemPrompt, timeout time.Duration, resposta *string) error {
	for _, it := range itens {
		texto := strings.TrimSpace(it.Prompt)
		if texto == "" {
			continue
		}
		vezes := 1
		if it.Iteracoes != nil {
			vezes = *it.Iteracoes
		}
		for k := 0; k < vezes; k++ {
			if err := enviarFollowUp(ctx, dlg, texto, resposta, timeout); err != nil {
				return err
			}
		}
	}
	return nil
}

func enviarFollowUp(ctx context.Context, dlg Dialogo, prompt string, resposta *string, timeout time.Duration) error {
	if err := dlg.Enviar(ctx, prompt); err != nil {
		return err
	}
	nova, err := dlg.Aguardar(ctx, timeout, *resposta)
	if err != nil {
		return err
	}
	*resposta = nova
	return nil
}

// dialogoChrome liga o motor de rodadas ao Gemini no Chrome CDP.
type dialogoChrome struct {
	d    *DriverChrome
	sess SessaoCDP
}

func (c dialogoChrome) Enviar(ctx context.Context, prompt string) error {
	expr, err := montarJSEnvioPrompt(prompt)
	if err != nil {
		return err
	}
	if _, err := c.sess.Avaliar(ctx, expr); err != nil {
		return fmt.Errorf("chrome: enviar aprimoramento: %w", err)
	}
	return nil
}

func (c dialogoChrome) Aguardar(ctx context.Context, timeout time.Duration, anterior string) (string, error) {
	return c.d.aguardarResposta(ctx, c.sess, timeout, anterior)
}
