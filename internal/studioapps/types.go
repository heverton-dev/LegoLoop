// Package studioapps coordena a porta de entrada do macroprocesso legoloop-studio-apps:
// escolhe o modo (automação externa ou harness), o chat e a conta, e grava MODO.json.
// As três vias (terminal, agente de IA e Studio LegoLoop) fazem as mesmas perguntas.
package studioapps

import (
	"context"
	"errors"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/browser"
	"github.com/heverton-dev/LegoLoop/internal/chatperfil"
)

var (
	// ErrModoInvalido indica modo fora de automacao e harness.
	ErrModoInvalido = errors.New("studioapps: modo deve ser automacao ou harness")
	// ErrChatDesconhecido indica chat fora do cardápio.
	ErrChatDesconhecido = errors.New("studioapps: chat fora do cardapio; rode chat-perfil mapear")
	// ErrContaSemLogin indica conta sem login confirmado no chat.
	ErrContaSemLogin = chatperfil.ErrContaSemLogin
	// ErrModoAusente indica MODO.json ausente ou incoerente com o Processo.
	ErrModoAusente = errors.New("studioapps: MODO.json ausente ou incoerente com o Processo")
	// ErrRespostaInvalida indica resposta fora das opções da pergunta.
	ErrRespostaInvalida = errors.New("studioapps: resposta fora das opcoes da pergunta")
	// ErrCancelado indica que o operador escolheu [0] cancelar.
	ErrCancelado = errors.New("studioapps: cancelado pelo operador")
	// ErrPerguntaPendente indica que a via não responde na hora; a pergunta volta ao chamador (via agente).
	ErrPerguntaPendente = errors.New("studioapps: pergunta pendente")
)

// ArquivoModo é o nome do arquivo que guarda a escolha. SchemaModo é a versão dele.
const (
	ArquivoModo = "MODO.json"
	SchemaModo  = "studio_modo.v1"
)

// Modo escolhe o Processo que roda.
type Modo string

// Modos aceitos.
const (
	ModoAutomacao Modo = "automacao"
	ModoHarness   Modo = "harness"
)

// Via diz por onde a pergunta chegou ao operador.
type Via string

// Vias aceitas.
const (
	ViaCLI    Via = "cli"
	ViaAgente Via = "agente"
	ViaStudio Via = "studio"
)

// Ref guarda o caminho e o SHA-256 de um arquivo.
type Ref struct {
	Caminho string `json:"caminho"`
	SHA256  string `json:"sha256"`
}

// Escolha é o conteúdo de MODO.json (schema studio_modo.v1).
type Escolha struct {
	SchemaVersion string `json:"schema_version"`
	Modo          Modo   `json:"modo"`
	Via           Via    `json:"via"`
	ChatID        string `json:"chat_id,omitempty"`         // só no modo automacao
	ContaDir      string `json:"conta_diretorio,omitempty"` // só no modo automacao
	ContaNome     string `json:"conta_nome,omitempty"`
	Mestre        Ref    `json:"spec_mestre"` // caminho e sha256 da spec v8
	CriadoEm      string `json:"criado_em"`   // UTC RFC 3339
}

// Pergunta é a única forma de interação. Três Perguntadores a renderizam.
type Pergunta struct {
	ID       string  `json:"id"` // modo | chat | conta
	Texto    string  `json:"texto"`
	Opcoes   []Opcao `json:"opcoes"`
	Sugestao string  `json:"sugestao,omitempty"`
}

// Opcao é uma resposta possível: o valor volta ao programa, o rótulo vai ao operador.
type Opcao struct {
	Valor  string `json:"valor"`
	Rotulo string `json:"rotulo"`
}

// Perguntador renderiza a Pergunta e devolve o valor da opção escolhida.
type Perguntador interface {
	Perguntar(ctx context.Context, p Pergunta) (valor string, err error)
}

// PerguntadorPendente é o Perguntador da via agente: não responde, devolve ErrPerguntaPendente.
type PerguntadorPendente struct{}

// Perguntar devolve ErrPerguntaPendente.
func (PerguntadorPendente) Perguntar(context.Context, Pergunta) (string, error) {
	return "", ErrPerguntaPendente
}

// Resultado traz a escolha completa, a próxima pergunta pendente ou o cancelamento.
type Resultado struct {
	Escolha   *Escolha  `json:"escolha,omitempty"`
	Pendente  *Pergunta `json:"pendente,omitempty"`
	Cancelado bool      `json:"cancelado,omitempty"`
}

// Config reune a entrada de Iniciar. Modo, Chat e Conta vazios viram perguntas.
type Config struct {
	Modo   string
	Chat   string
	Conta  string
	Via    Via
	Dest   string // pasta que recebe MODO.json
	Mestre string // caminho da spec v8
	URL    string // url https de um chat sem perfil (vazio pergunta)
}

// Deps reune as bordas de Iniciar. Campos nulos usam o padrão (agente, cardápio vazio e relógio real).
type Deps struct {
	Perguntador Perguntador
	Cardapio    func() (browser.Cardapio, error)
	Agora       func() time.Time
	// Contas lista as contas da pasta de automação. NovoChat mapeia, testa e registra o par de um chat
	// sem perfil. Com NovoChat nulo, chat fora do cardápio dá ErrChatDesconhecido.
	Contas   func() ([]browser.PerfilConta, error)
	NovoChat func(ctx context.Context, chatID, url string, conta browser.PerfilConta) error
}
