package prevoo

import (
	"context"
	"errors"
	"time"
)

// Erros sentinela do pré-voo universal.
var (
	ErrCanceladoPeloUsuario = errors.New("pré-voo: cancelado pelo usuário")
	ErrSemInteracaoHumana   = errors.New("pré-voo: sem resposta ou interação humana")
	ErrEntradaAusente       = errors.New("pré-voo: artefato de entrada ausente")
	ErrRequisitoFaltando    = errors.New("pré-voo: requisito obrigatório ausente")
)

// Detector averigua a presença de binários, arquivos, portas locais e variáveis.
type Detector interface {
	ExisteBinario(nome string) bool
	ExisteArquivo(caminho string) bool
	PortaAberta(porta int) bool
	VariavelDefinida(nome string) bool
}

// Instalador executa o comando de instalação no sistema operacional atual.
type Instalador interface {
	Instalar(ctx context.Context, cmd string) error
}

// Perguntador obtém resposta interativa humana no terminal ou canal equivalente.
type Perguntador interface {
	Perguntar(ctx context.Context, prompt string) (string, error)
}

// Relogio provê o instante temporal atual.
type Relogio func() time.Time

// ItemResultado reporta a condição de um requisito individual.
type ItemResultado struct {
	Nome    string `json:"nome"`
	Nivel   string `json:"nivel"` // "OK" | "FALTA" | "AVISO"
	Detalhe string `json:"detalhe,omitempty"`
}

// Resultado sintetiza a checagem global do pré-voo.
type Resultado struct {
	Duracao time.Duration   `json:"duracao_ms"`
	Avisos  []string        `json:"avisos,omitempty"`
	Itens   []ItemResultado `json:"itens"`
}
