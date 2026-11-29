package graduacao

import (
	"context"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/processo"
)

// Avaliar registra uma execução de Stop-Gate, atualiza o contador e gradua na 7ª limpa.
func Avaliar(ctx context.Context, dir string, exec Execucao) (Estado, error) {
	return AvaliarComDeps(ctx, processo.OSFS(), dir, exec, time.Now)
}

// AvaliarComDeps permite injetar FS e relógio em testes mantendo as mesmas regras.
func AvaliarComDeps(ctx context.Context, fsys processo.FS, dir string, exec Execucao, agora func() time.Time) (Estado, error) {
	if err := ctx.Err(); err != nil {
		return Estado{}, err
	}
	cat, err := validarExecucao(exec)
	if err != nil {
		return Estado{}, err
	}
	relogio := relogioSeguro(agora)
	var saida Estado
	_, err = transacionarRegistro(fsys, dir, func(reg *Registro) error {
		saida = aplicarAvaliacao(reg, exec, cat, relogio())
		return nil
	})
	return saida, err
}

func relogioSeguro(agora func() time.Time) func() time.Time {
	if agora == nil {
		return time.Now
	}
	return agora
}

func validarExecucao(exec Execucao) (string, error) {
	if strings.TrimSpace(exec.GateID) == "" {
		return "", ErrGraduacaoInvalida
	}
	return normalizarCategoria(exec.Categoria)
}

func normalizarCategoria(cat string) (string, error) {
	limpa := strings.TrimSpace(cat)
	if limpa == "" {
		return CategoriaComum, nil
	}
	switch limpa {
	case CategoriaComum, CategoriaInstala, CategoriaPublica:
		return limpa, nil
	default:
		return "", ErrGraduacaoInvalida
	}
}

func gateImune(categoria string) bool {
	return categoria == CategoriaInstala || categoria == CategoriaPublica
}

func obterOuIniciarEstado(reg *Registro, exec Execucao, cat string) Estado {
	est, ok := reg.Gates[exec.GateID]
	if !ok {
		return Estado{
			GateID:       exec.GateID,
			Categoria:    cat,
			Modo:         ModoHumano,
			ContratoHash: exec.ContratoHash,
		}
	}
	if est.Categoria == "" || gateImune(cat) {
		est.Categoria = cat
	}
	if est.ContratoHash == "" && exec.ContratoHash != "" {
		est.ContratoHash = exec.ContratoHash
	}
	return est
}

func aplicarAvaliacao(reg *Registro, exec Execucao, cat string, agora time.Time) Estado {
	est := obterOuIniciarEstado(reg, exec, cat)
	est.Execucoes++
	if est.Modo == ModoMecanico {
		return avaliarModoMecanico(reg, est, exec, agora)
	}
	if contratoMudou(est, exec) {
		est.ContratoHash = exec.ContratoHash
		est.Consecutivas = 0
	}
	motivo, limpa := classificarExecucaoHumana(exec)
	if limpa {
		est.Aprovadas++
		est.Consecutivas++
	} else {
		est.Consecutivas = 0
		if exec.AprovadoHumano && !exec.Corrigiu && !exec.FalhaMecanica {
			est.Aprovadas++
		}
	}
	anexarRecibo(reg, Recibo{Em: agora, GateID: exec.GateID, Evento: EventoExecucao, Origem: OrigemAutomatico, Motivo: motivo, Consecutivas: est.Consecutivas})
	if !gateImune(cat) && est.Consecutivas >= NGraduacao {
		est.Modo = ModoMecanico
		anexarRecibo(reg, Recibo{Em: agora, GateID: exec.GateID, Evento: EventoGraduou, Origem: OrigemAutomatico, Motivo: MotivoNAtingido, Consecutivas: est.Consecutivas})
	}
	reg.Gates[exec.GateID] = est
	return est
}

func avaliarModoMecanico(reg *Registro, est Estado, exec Execucao, agora time.Time) Estado {
	if motivo, reverter := detectarMotivoReversao(est, exec); reverter {
		return aplicarReversaoAutomatica(reg, est, exec, motivo, agora)
	}
	est.Aprovadas++
	est.Consecutivas++
	anexarRecibo(reg, Recibo{Em: agora, GateID: exec.GateID, Evento: EventoExecucao, Origem: OrigemAutomatico, Motivo: MotivoExecucao, Consecutivas: est.Consecutivas})
	reg.Gates[exec.GateID] = est
	return est
}

func classificarExecucaoHumana(exec Execucao) (string, bool) {
	switch {
	case exec.FalhaMecanica:
		return MotivoFalhaMecanica, false
	case exec.Corrigiu:
		return MotivoCorrecao, false
	case !exec.AprovadoHumano:
		return "reprovado", false
	case !exec.SombraConcorda:
		return MotivoDiscordancia, false
	default:
		return MotivoExecucao, true
	}
}
