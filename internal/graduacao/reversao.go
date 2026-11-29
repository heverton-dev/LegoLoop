package graduacao

import "time"

func contratoMudou(est Estado, exec Execucao) bool {
	return est.ContratoHash != "" && exec.ContratoHash != "" && est.ContratoHash != exec.ContratoHash
}

func detectarMotivoReversao(est Estado, exec Execucao) (string, bool) {
	if est.Modo != ModoMecanico {
		return "", false
	}
	if exec.FalhaMecanica {
		return MotivoFalhaMecanica, true
	}
	if contratoMudou(est, exec) {
		return MotivoContratoMudou, true
	}
	return "", false
}

func aplicarReversaoAutomatica(reg *Registro, est Estado, exec Execucao, motivo string, agora time.Time) Estado {
	if exec.ContratoHash != "" {
		est.ContratoHash = exec.ContratoHash
	}
	est.Modo = ModoHumano
	est.Consecutivas = 0
	anexarRecibo(reg, Recibo{
		Em:           agora,
		GateID:       est.GateID,
		Evento:       EventoExecucao,
		Origem:       OrigemAutomatico,
		Motivo:       motivo,
		Consecutivas: 0,
	})
	anexarRecibo(reg, Recibo{
		Em:           agora,
		GateID:       est.GateID,
		Evento:       EventoReverteu,
		Origem:       OrigemAutomatico,
		Motivo:       motivo,
		Consecutivas: 0,
	})
	reg.Gates[est.GateID] = est
	return est
}
