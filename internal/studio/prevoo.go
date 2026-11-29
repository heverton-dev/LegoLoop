package studio

import (
	"fmt"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/prevoo"
)

// BotaoCartaoPreVoo representa um botão no cartão de Stop-Gate do Studio.
type BotaoCartaoPreVoo struct {
	Opcao  string `json:"opcao"`
	Rotulo string `json:"rotulo"`
	Acao   string `json:"acao"`
}

// CartaoPreVoo define o payload A2UI exibido no Studio quando falta requisito.
type CartaoPreVoo struct {
	Titulo    string              `json:"titulo"`
	Requisito string              `json:"requisito"`
	Mensagem  string              `json:"mensagem"`
	Botoes    []BotaoCartaoPreVoo `json:"botoes"`
}

// MontarCartaoStopGatePreVoo cria o cartão do Studio com os 3 botões canônicos.
func MontarCartaoStopGatePreVoo(req dag.Requisito) CartaoPreVoo {
	opcoes := prevoo.OpcoesStopGateInstalacao()
	botoes := make([]BotaoCartaoPreVoo, 0, len(opcoes))
	acoes := map[string]string{
		prevoo.OpcaoEuInstalo:   "prevoo_instalar_manual",
		prevoo.OpcaoAutoInstala: "prevoo_instalar_auto",
		prevoo.OpcaoCancelar:    "prevoo_cancelar",
	}
	for _, op := range opcoes {
		botoes = append(botoes, BotaoCartaoPreVoo{
			Opcao:  op.Valor,
			Rotulo: op.Rotulo,
			Acao:   acoes[op.Valor],
		})
	}
	return CartaoPreVoo{
		Titulo:    "Stop-Gate de Pré-Voo: Requisito Ausente",
		Requisito: req.Nome,
		Mensagem:  fmt.Sprintf("O requisito obrigatório %q é necessário para prosseguir.", req.Nome),
		Botoes:    botoes,
	}
}

// TratarAcaoPreVoo converte a ação do botão do Studio no valor canônico da resposta.
func TratarAcaoPreVoo(acao string) (string, error) {
	switch acao {
	case "prevoo_instalar_manual":
		return prevoo.OpcaoEuInstalo, nil
	case "prevoo_instalar_auto":
		return prevoo.OpcaoAutoInstala, nil
	case "prevoo_cancelar":
		return prevoo.OpcaoCancelar, nil
	default:
		return "", fmt.Errorf("ação de pré-voo desconhecida: %q", acao)
	}
}
