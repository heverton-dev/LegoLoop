package prevoo

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/dag"
)

// Opções canônicas de Stop-Gate de pré-voo.
const (
	OpcaoEuInstalo   = "1"
	OpcaoAutoInstala = "2"
	OpcaoCancelar    = "0"
)

// OpcaoCanonica define uma das três alternativas de Stop-Gate.
type OpcaoCanonica struct {
	Valor     string `json:"valor"`
	Rotulo    string `json:"rotulo"`
	Descricao string `json:"descricao"`
}

// OpcoesStopGateInstalacao retorna as 3 opções canônicas de instalação do pré-voo.
func OpcoesStopGateInstalacao() []OpcaoCanonica {
	return []OpcaoCanonica{
		{Valor: OpcaoEuInstalo, Rotulo: "[1] eu instalo", Descricao: "Instalação manual pelo usuário"},
		{Valor: OpcaoAutoInstala, Rotulo: "[2] autorizo o pré-voo a instalar", Descricao: "Instalação automática pelo script do SO"},
		{Valor: OpcaoCancelar, Rotulo: "[0] cancelar", Descricao: "Cancela a execução do Processo"},
	}
}

// FormatarPromptStopGate constrói a mensagem padrão para o chat de agentes.
func FormatarPromptStopGate(req dag.Requisito) string {
	return fmt.Sprintf("Requisito obrigatório ausente: %s.\n"+
		"Opções: [1] eu instalo | [2] autorizo o pré-voo a instalar | [0] cancelar", req.Nome)
}

// PerguntadorChat implementa a interface Perguntador via canal de chat / CLI.
type PerguntadorChat struct {
	Leitor io.Reader
	Saida  io.Writer
}

// Perguntar exibe a pergunta ao usuário e lê a resposta no chat.
func (p *PerguntadorChat) Perguntar(ctx context.Context, prompt string) (string, error) {
	if p.Saida != nil {
		fmt.Fprintln(p.Saida, prompt)
	}
	if p.Leitor == nil {
		return "", ErrSemInteracaoHumana
	}
	var resp string
	if _, err := fmt.Fscanln(p.Leitor, &resp); err != nil {
		return "", fmt.Errorf("%w: %v", ErrSemInteracaoHumana, err)
	}
	return strings.TrimSpace(resp), nil
}
