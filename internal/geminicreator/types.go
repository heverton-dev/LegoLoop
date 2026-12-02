package geminicreator

import (
	"context"
	"errors"
	"time"
)

var (
	// ErrEntradaInvalida indica bastao ou arquivo de entrada ausente ou malformado.
	ErrEntradaInvalida = errors.New("geminicreator: entrada invalida")
	// ErrAlvoInvalido indica alvo diferente de chrome ou gemini-app.
	ErrAlvoInvalido = errors.New("geminicreator: alvo invalido (use chrome ou gemini-app)")
	// ErrSessaoBloqueada indica tela de login, MFA ou verificacao humana ativa.
	ErrSessaoBloqueada = errors.New("geminicreator: sessao requer login ou verificacao humana")
	// ErrTimeoutGeracao indica que a geracao excedeu o limite configurado.
	ErrTimeoutGeracao = errors.New("geminicreator: tempo limite excedido aguardando geracao")
)

// AvisoRodadasIgnoradas vai ao recibo quando o alvo gemini-app recebe rodadas efetivas maiores que zero.
const AvisoRodadasIgnoradas = "rodadas ignoradas no alvo gemini-app"

// Alvo identifica o cliente utilizado para operar o Gemini.
type Alvo string

const (
	AlvoChrome    Alvo = "chrome"
	AlvoGeminiApp Alvo = "gemini-app"

	// PromptSolicitarIdeias e enviado apos a geracao inicial em cada rodada de melhoria.
	PromptSolicitarIdeias = "Tem alguma melhoria, alguma feature, alguma aba, alguma função, algo inusitado que você queira adicionar para agregar ainda mais valor à aplicação?"
	// PromptImplementarIdeias ordena a aplicacao integral das sugestoes apresentadas.
	PromptImplementarIdeias = "Implemente TODAS as sugestões que apresentou"
)

// EstruturaProjeto define as quatro subpastas padrao de um projeto de 10 aplicacoes.
type EstruturaProjeto struct {
	Raiz        string `json:"raiz"`
	Pacotes     string `json:"pacotes"`
	ParaDeploy  string `json:"para_deploy"`
	EmProducao  string `json:"em_producao"`
	Roadmaps    string `json:"roadmaps"`
	Specs       string `json:"specs"`
	Referencias string `json:"referencias"`
}

// ItemOnda representa uma aplicacao listada na checklist do bastao.
type ItemOnda struct {
	Numero    string `json:"numero"`
	Nome      string `json:"nome"`
	Slug      string `json:"slug"`
	Concluido bool   `json:"concluido"`
}

// Bastao consolida os metadados e o prompt extraido da secao 0.2 do handoff.
type Bastao struct {
	Caminho       string     `json:"caminho"`
	Slug          string     `json:"slug"`
	Nome          string     `json:"nome"`
	Prompt        string     `json:"prompt"`
	ProximoBastao string     `json:"proximo_bastao,omitempty"`
	Itens         []ItemOnda `json:"itens"`
}

// ItemPrompt define um prompt configuravel com repeticao opcional por execucao.
type ItemPrompt struct {
	Prompt    string `json:"prompt"`
	Iteracoes *int   `json:"iteracoes,omitempty"`
}

// GrupoPrompt define um estagio de prompt com rodadas, prompts por rodada e prompts finais proprios.
type GrupoPrompt struct {
	Nome             string       `json:"nome,omitempty"`
	Prompt           string       `json:"prompt,omitempty"`
	Rodadas          *int         `json:"rodadas,omitempty"`
	PromptsPorRodada []ItemPrompt `json:"prompts_por_rodada,omitempty"`
	PromptsFinais    []ItemPrompt `json:"prompts_finais,omitempty"`
}

// Solicitacao descreve uma execucao unitaria de criacao no Gemini.
type Solicitacao struct {
	Alvo                 Alvo          `json:"alvo"`
	Bastao               Bastao        `json:"bastao"`
	Arquivos             []string      `json:"arquivos"`
	DirSaida             string        `json:"dir_saida"`
	DirPacotes           string        `json:"dir_pacotes,omitempty"`
	DirRoadmaps          string        `json:"dir_roadmaps,omitempty"`
	RodadasAprimoramento int           `json:"rodadas_aprimoramento,omitempty"`
	PromptsPorRodada     []string      `json:"prompts_por_rodada,omitempty"`
	PromptsFinais        []string      `json:"prompts_finais,omitempty"`
	GruposPrompts        []GrupoPrompt `json:"grupos_prompts,omitempty"`
	Timeout              time.Duration `json:"timeout"`
	DryRun               bool          `json:"dry_run"`
	TituloConversa       string        `json:"titulo_conversa,omitempty"`
	FixarConversa        bool          `json:"fixar_conversa,omitempty"`
}

// ResultadoItem registra o desfecho de uma aplicacao executada.
type ResultadoItem struct {
	Slug              string   `json:"slug"`
	Nome              string   `json:"nome,omitempty"`
	Status            string   `json:"status"`
	Arquivos          []string `json:"arquivos_enviados"`
	Saidas            []string `json:"artefatos_coletados,omitempty"`
	RodadasExecutadas int      `json:"rodadas_executadas,omitempty"`
	TituloConversa    string   `json:"titulo_conversa,omitempty"`
	ConversaFixada    bool     `json:"conversa_fixada,omitempty"`
	Modelo            string   `json:"modelo,omitempty"`
	Erro              string   `json:"erro,omitempty"`
	DuracaoMs         int64    `json:"duracao_ms"`
}

// Recibo e gravado em CREATOR_RECEIPT.json ao fim da execucao.
type Recibo struct {
	Alvo       Alvo            `json:"alvo"`
	ModoLote   bool            `json:"modo_lote"`
	DryRun     bool            `json:"dry_run"`
	Itens      []ResultadoItem `json:"itens"`
	Avisos     []string        `json:"avisos,omitempty"`
	IniciadoEm string          `json:"iniciado_em"`
	Concluido  string          `json:"concluido_em"`
}

// Driver define o contrato de execucao sobre um cliente Gemini (chrome ou gemini-app).
type Driver interface {
	Executar(ctx context.Context, sol Solicitacao) (ResultadoItem, error)
}
