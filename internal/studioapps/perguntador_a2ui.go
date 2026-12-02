package studioapps

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/a2ui"
)

// PerguntadorA2UI renderiza a Pergunta como superfície A2UI no Studio LegoLoop e espera a ação do operador.
// A superfície é studio-apps:<id da pergunta>. As ações são escolher (com o valor) e cancelar.
type PerguntadorA2UI struct {
	Hub      *a2ui.Hub
	SessaoID string
}

// Perguntar publica a pergunta no hub e devolve o valor da ação escolher. A ação cancelar dá ErrCancelado.
func (p PerguntadorA2UI) Perguntar(ctx context.Context, q Pergunta) (string, error) {
	if p.Hub == nil {
		return "", errors.New("studioapps: hub A2UI ausente")
	}
	sess := p.Hub.EnsureSession(p.SessaoID, "legoloop-studio-apps")
	superficie := "studio-apps:" + q.ID
	env := a2ui.Envelope{
		SessionID: p.SessaoID, SurfaceID: superficie, ProtocolVer: "v0.9", MessageType: "createSurface",
		Components: pecasDaPergunta(q), DataModel: map[string]any{"pergunta": modeloDaPergunta(q)},
		FallbackTxt: q.Texto, RequiresAttention: true,
	}
	if err := p.Hub.Publish(env); err != nil {
		return "", fmt.Errorf("studioapps: publicar pergunta %s: %w", q.ID, err)
	}
	for {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case act := <-sess.Actions():
			if act.SurfaceID != "" && act.SurfaceID != superficie {
				continue
			}
			switch act.Name {
			case "cancelar":
				return "", ErrCancelado
			case "escolher":
				return valorDaAcao(act.Payload), nil
			}
		}
	}
}

// modeloDaPergunta converte a Pergunta no mapa JSON do contrato (id, texto, opcoes, sugestao).
func modeloDaPergunta(q Pergunta) map[string]any {
	opcoes := make([]any, len(q.Opcoes))
	for i, o := range q.Opcoes {
		opcoes[i] = map[string]any{"valor": o.Valor, "rotulo": o.Rotulo}
	}
	m := map[string]any{"id": q.ID, "texto": q.Texto, "opcoes": opcoes}
	if q.Sugestao != "" {
		m["sugestao"] = q.Sugestao
	}
	return m
}

func pecasDaPergunta(q Pergunta) []a2ui.ComponentRef {
	comps := []a2ui.ComponentRef{{ID: "pergunta-titulo", Kind: "Heading", Props: map[string]any{"text": q.Texto}}}
	if q.Sugestao != "" {
		comps = append(comps, a2ui.ComponentRef{ID: "pergunta-sugestao", Kind: "Text", Props: map[string]any{"text": "Sugestão: " + q.Sugestao}})
	}
	if len(q.Opcoes) == 0 {
		comps = append(comps,
			a2ui.ComponentRef{ID: "pergunta-campo", Kind: "TextField", Props: map[string]any{"label": q.Texto, "placeholder": "Digite a resposta"}},
			a2ui.ComponentRef{ID: "pergunta-enviar", Kind: "Button", Props: map[string]any{"label": "Enviar", "action": "escolher"}})
	}
	for i, o := range q.Opcoes {
		comps = append(comps, a2ui.ComponentRef{ID: fmt.Sprintf("opcao-%d", i+1), Kind: "Button", Props: map[string]any{"label": o.Rotulo, "action": "escolher", "value": o.Valor}})
	}
	return append(comps, a2ui.ComponentRef{ID: "pergunta-cancelar", Kind: "Button", Props: map[string]any{"label": "Cancelar", "action": "cancelar"}})
}

// valorDaAcao lê o valor escolhido do payload (valor, value, answer ou text).
func valorDaAcao(payload map[string]any) string {
	for _, k := range []string{"valor", "value", "answer", "text"} {
		if v, ok := payload[k].(string); ok && strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
