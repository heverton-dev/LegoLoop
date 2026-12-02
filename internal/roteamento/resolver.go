package roteamento

import (
	"errors"
	"fmt"
	"sort"
)

var (
	ErrInventarioVazio = errors.New("inventario vazio")
	ErrGatilhoInvalido = errors.New("gatilho de telemetria invalido")
)

// EventoFalha representa um registro histórico de execução para calibração de candidatos.
type EventoFalha struct {
	Harness string
	Via     Via
	Modelo  string
	Gatilho string
	Sucesso bool
}

// HistoricoModelo agrega sucessos e falhas de um candidato.
type HistoricoModelo struct {
	Harness  string
	Via      Via
	Modelo   string
	Sucessos int
	Falhas   int
}

// TaxaSucesso retorna a taxa histórica de sucesso (1.0 quando ainda não há histórico).
func (h HistoricoModelo) TaxaSucesso() float64 {
	total := h.Sucessos + h.Falhas
	if total == 0 {
		return 1.0
	}
	return float64(h.Sucessos) / float64(total)
}

func chaveCandidato(harness string, via Via, modelo string) string {
	return harness + "|" + string(via) + "|" + modelo
}

func gatilhoCalibracaoValido(g string) bool {
	switch g {
	case "executor_error", "http_429", "timeout", "gate_repeated":
		return true
	default:
		return false
	}
}

// AgregarHistorico consolida eventos históricos por (harness, via, modelo).
func AgregarHistorico(eventos []EventoFalha) map[string]HistoricoModelo {
	hist := make(map[string]HistoricoModelo)
	for _, ev := range eventos {
		k := chaveCandidato(ev.Harness, ev.Via, ev.Modelo)
		h := hist[k]
		h.Harness, h.Via, h.Modelo = ev.Harness, ev.Via, ev.Modelo
		if ev.Sucesso {
			h.Sucessos++
		} else {
			h.Falhas++
		}
		hist[k] = h
	}
	return hist
}

// RanquearCandidatos ordena de forma estável priorizando maior taxa de sucesso histórica.
func RanquearCandidatos(candidatos []CandidatoVia, historico map[string]HistoricoModelo) []CandidatoVia {
	out := append([]CandidatoVia(nil), candidatos...)
	sort.SliceStable(out, func(i, j int) bool {
		ti := historico[chaveCandidato(out[i].Harness, out[i].Via, out[i].Modelo)].TaxaSucesso()
		tj := historico[chaveCandidato(out[j].Harness, out[j].Via, out[j].Modelo)].TaxaSucesso()
		return ti > tj
	})
	return out
}

// ResolverComCalibracao seleciona o próximo candidato disponível ranqueado por taxa de sucesso histórica.
func ResolverComCalibracao(no, classe string, elegiveis map[string][]CandidatoVia, inv []ItemInv, eventos []EventoFalha, gatilhoAtual string) (ResolucaoVia, error) {
	if len(inv) == 0 {
		return ResolucaoVia{}, ErrInventarioVazio
	}
	if gatilhoAtual != "" && !gatilhoCalibracaoValido(gatilhoAtual) {
		return ResolucaoVia{}, fmt.Errorf("%w: %q", ErrGatilhoInvalido, gatilhoAtual)
	}
	orig := elegiveis[classe]
	ranqueados := RanquearCandidatos(orig, AgregarHistorico(eventos))
	res := ResolucaoVia{No: no, Classe: classe}
	for _, c := range ranqueados {
		if !disponivelVia(c, inv) {
			continue
		}
		res.Usado = c
		if len(orig) > 0 && (c != orig[0] || gatilhoAtual != "") {
			motivo := "candidato priorizado por taxa de sucesso historica"
			if gatilhoAtual != "" {
				motivo = fmt.Sprintf("fallback apos %s; priorizado por taxa de sucesso", gatilhoAtual)
			}
			res.Substituicoes = append(res.Substituicoes, SubstituicaoVia{
				No: no, Classe: classe, Pedido: orig[0], Usado: c, Motivo: motivo,
			})
		}
		return res, nil
	}
	res.Politica = PoliticaDeFalha(classe)
	res.StopGate = classe == ClasseExtreme
	return res, nil
}

type Resolucao struct {
	No            string
	Classe        string
	Usado         Candidato
	StopGate      bool
	Substituicoes []Substituicao
}

func (inv Inventario) tem(c Candidato) bool {
	for _, h := range inv.Harnesses {
		if h.Nome != c.Harness {
			continue
		}
		for _, m := range h.Modelos {
			if m == c.Modelo {
				return true
			}
		}
	}
	return false
}

type SubstituicaoVia struct {
	No, Classe    string
	Pedido, Usado CandidatoVia
	Motivo        string
}

type ResolucaoVia struct {
	No            string
	Classe        string
	Usado         CandidatoVia
	Politica      string
	StopGate      bool
	Substituicoes []SubstituicaoVia
}

func disponivelVia(c CandidatoVia, inv []ItemInv) bool {
	par := Par{Harness: c.Harness, Via: c.Via}
	for _, item := range inv {
		if item.Par != par || item.Estado != EstadoHomologado {
			continue
		}
		for _, m := range item.Modelos {
			if m == c.Modelo {
				return true
			}
		}
	}
	return false
}

func ResolverVia(no, classe string, elegiveis map[string][]CandidatoVia, inv []ItemInv) (ResolucaoVia, error) {
	if len(inv) == 0 {
		return ResolucaoVia{}, ErrInventarioVazio
	}
	res := ResolucaoVia{No: no, Classe: classe}
	candidatos := elegiveis[classe]
	for i, c := range candidatos {
		if !disponivelVia(c, inv) {
			continue
		}
		res.Usado = c
		if i > 0 {
			res.Substituicoes = append(res.Substituicoes, SubstituicaoVia{
				No:     no,
				Classe: classe,
				Pedido: candidatos[0],
				Usado:  c,
				Motivo: "primeiro candidato ausente do inventario",
			})
		}
		return res, nil
	}
	res.Politica = PoliticaDeFalha(classe)
	res.StopGate = classe == ClasseExtreme
	return res, nil
}

func Resolver(no, classe string, perfil Perfil, inv Inventario) (Resolucao, error) {
	if len(inv.Harnesses) == 0 {
		return Resolucao{}, ErrInventarioVazio
	}
	res := Resolucao{No: no, Classe: classe}
	candidatos := perfil[classe]
	for i, c := range candidatos {
		if !inv.tem(c) {
			continue
		}
		res.Usado = c
		if i > 0 {
			res.Substituicoes = append(res.Substituicoes, Substituicao{
				No:     no,
				Classe: classe,
				Pedido: candidatos[0],
				Usado:  c,
				Motivo: "primeiro candidato ausente do inventario",
			})
		}
		return res, nil
	}
	if classe == "extreme" {
		res.StopGate = true
	}
	return res, nil
}
