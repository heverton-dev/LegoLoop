package graduacao

import (
	"context"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/processo"
)

// Acao representa a operação solicitada por humano ou agente em um Stop-Gate.
type Acao string

// Origem identifica a via pela qual o pedido explícito chegou.
type Origem string

const (
	AcaoGraduar  Acao = "graduar"
	AcaoReverter Acao = "reverter"
)

// Pedir aplica graduação ou reversão explícita via CLI, agente ou Studio.
func Pedir(ctx context.Context, dir, gateID string, acao Acao, origem Origem) (Estado, error) {
	return PedirComCategoria(ctx, dir, gateID, "", acao, origem)
}

// PedirComCategoria aplica o pedido explícito considerando a categoria do Stop-Gate.
func PedirComCategoria(ctx context.Context, dir, gateID, categoria string, acao Acao, origem Origem) (Estado, error) {
	return pedirComDeps(ctx, processo.OSFS(), dir, gateID, categoria, acao, origem, time.Now)
}

func pedirComDeps(ctx context.Context, fsys processo.FS, dir, gateID, categoria string, acao Acao, origem Origem, agora func() time.Time) (Estado, error) {
	if err := ctx.Err(); err != nil {
		return Estado{}, err
	}
	catInformada, err := validarPedido(gateID, categoria, acao, origem)
	if err != nil {
		return Estado{}, err
	}
	relogio := relogioSeguro(agora)
	var saida Estado
	var recusado bool
	_, err = transacionarRegistro(fsys, dir, func(reg *Registro) error {
		saida, recusado = aplicarPedido(reg, gateID, catInformada, categoria != "", acao, origem, relogio())
		return nil
	})
	if err != nil {
		return Estado{}, err
	}
	if recusado {
		return saida, ErrGateImune
	}
	return saida, nil
}

func validarPedido(gateID, categoria string, acao Acao, origem Origem) (string, error) {
	if strings.TrimSpace(gateID) == "" {
		return "", ErrGraduacaoInvalida
	}
	if acao != AcaoGraduar && acao != AcaoReverter {
		return "", ErrGraduacaoInvalida
	}
	switch string(origem) {
	case OrigemCLI, OrigemAgente, OrigemStudio:
	default:
		return "", ErrGraduacaoInvalida
	}
	return normalizarCategoria(categoria)
}

func resolverCategoriaPedido(est Estado, catInformada string, informada bool, gateID string) string {
	if gateImune(est.Categoria) {
		return est.Categoria
	}
	if informada && gateImune(catInformada) {
		return catInformada
	}
	if strings.Contains(gateID, CategoriaInstala) {
		return CategoriaInstala
	}
	if strings.Contains(gateID, CategoriaPublica) {
		return CategoriaPublica
	}
	if informada {
		return catInformada
	}
	if est.Categoria != "" {
		return est.Categoria
	}
	return CategoriaComum
}

func aplicarPedido(reg *Registro, gateID, catInformada string, informada bool, acao Acao, origem Origem, agora time.Time) (Estado, bool) {
	est := obterOuIniciarEstado(reg, Execucao{GateID: gateID}, CategoriaComum)
	cat := resolverCategoriaPedido(est, catInformada, informada, gateID)
	est.Categoria = cat
	if acao == AcaoGraduar && gateImune(cat) {
		est.Modo = ModoHumano
		anexarRecibo(reg, Recibo{Em: agora, GateID: gateID, Evento: EventoRecusou, Origem: string(origem), Motivo: MotivoImune, Consecutivas: est.Consecutivas})
		reg.Gates[gateID] = est
		return est, true
	}
	if acao == AcaoGraduar {
		est.Modo = ModoMecanico
		anexarRecibo(reg, Recibo{Em: agora, GateID: gateID, Evento: EventoGraduou, Origem: string(origem), Motivo: MotivoPedido, Consecutivas: est.Consecutivas})
	} else {
		est.Modo = ModoHumano
		est.Consecutivas = 0
		anexarRecibo(reg, Recibo{Em: agora, GateID: gateID, Evento: EventoReverteu, Origem: string(origem), Motivo: MotivoPedido, Consecutivas: 0})
	}
	reg.Gates[gateID] = est
	return est, false
}
