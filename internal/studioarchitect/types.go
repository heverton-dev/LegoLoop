// Package studioarchitect implementa os nós determinísticos do Processo
// legoloop-studio-architect: classificar o porte (n01), criar a fundação (n03)
// e executar o Quality Gate com empacotamento (n05). Os nós n02 e n04 usam LLM;
// este pacote só valida os artefatos deles.
package studioarchitect

import "errors"

// ErrPorteInvalido sinaliza porte fora de micro, medio e macro.
var ErrPorteInvalido = errors.New("studioarchitect: porte inválido")

// ErrSlugInvalido sinaliza slug que não é uma palavra minúscula de a a z.
var ErrSlugInvalido = errors.New("studioarchitect: slug deve ser uma palavra minúscula")

// ErrEspecIncompleta sinaliza especificação sem alguma das 4 seções obrigatórias.
var ErrEspecIncompleta = errors.New("studioarchitect: especificação incompleta")

// ErrMatrizInvalida sinaliza Matriz de Rastreabilidade ausente ou mal formada.
var ErrMatrizInvalida = errors.New("studioarchitect: matriz de rastreabilidade inválida")

// ErrEspecSemAprovo sinaliza especificação sem aprovação humana registrada.
var ErrEspecSemAprovo = errors.New("studioarchitect: especificação sem aprovação")

// ErrInsumoAusente sinaliza arquivo de entrada (spec do app ou bastão) ausente ou ilegível.
var ErrInsumoAusente = errors.New("studioarchitect: arquivo de entrada ausente")

// ErrDestExistente sinaliza arquivo que a fundação recusa sobrescrever.
var ErrDestExistente = errors.New("studioarchitect: arquivo existente em dest")

// ErrDominioInvalido sinaliza domínio base com caractere ou forma inválida.
var ErrDominioInvalido = errors.New("studioarchitect: domínio base inválido")

// ErrDestInvalido sinaliza que dest não é uma pasta existente.
var ErrDestInvalido = errors.New("studioarchitect: dest deve ser uma pasta existente")

// ErrFatiaInvalida sinaliza nome de fatia fora de [a-z][a-z0-9_]*.
var ErrFatiaInvalida = errors.New("studioarchitect: nome de fatia inválido")

// ErrFatiaInexistente sinaliza fatia sem a pasta internal/<dominio>/.
var ErrFatiaInexistente = errors.New("studioarchitect: fatia inexistente")

// ErrFatiaReprovada sinaliza fatia com algum check reprovado.
var ErrFatiaReprovada = errors.New("studioarchitect: fatia reprovada")

// ErrComandoNegado sinaliza comando fora da lista permitida do executor.
var ErrComandoNegado = errors.New("studioarchitect: comando fora da lista permitida")

// ErrGateReprovado sinaliza Quality Gate com algum check reprovado.
var ErrGateReprovado = errors.New("studioarchitect: quality gate reprovado")

// ErrPacoteIncompleto sinaliza arquivo obrigatório ausente do pacote.
var ErrPacoteIncompleto = errors.New("studioarchitect: pacote incompleto")

// ErrArquivoProibido sinaliza arquivo que nunca entra no pacote.
var ErrArquivoProibido = errors.New("studioarchitect: arquivo proibido no projeto")

// ErrGateDesatualizado sinaliza arquivo alterado depois do gate.
var ErrGateDesatualizado = errors.New("studioarchitect: gate desatualizado")

// Status de um check ou de uma fatia. O status dispensado exige motivo declarado.
const (
	statusAprovado   = "aprovado"
	statusReprovado  = "reprovado"
	statusDispensado = "dispensado"
)

// ResultadoGate é o artefato gate.json emitido pelo nó n05.
type ResultadoGate struct {
	Slug      string  `json:"slug"`
	Checks    []Check `json:"checks"`
	Pacote    string  `json:"pacote,omitempty"` // studio-<slug>.zip
	Status    string  `json:"status"`           // aprovado ou reprovado
	Timestamp string  `json:"timestamp"`        // UTC RFC 3339
}

// Check é o resultado binário de uma verificação do gate.
type Check struct {
	ID      string `json:"id"`
	Status  string `json:"status"` // aprovado ou reprovado
	Detalhe string `json:"detalhe,omitempty"`
}

// RegistroFatia guarda o último resultado do gate de uma fatia vertical.
type RegistroFatia struct {
	Dominio   string  `json:"dominio"`
	Status    string  `json:"status"`
	Checks    []Check `json:"checks"`
	Timestamp string  `json:"timestamp"` // UTC RFC 3339
}

// ArquivoFatias é o artefato fatias.json emitido pelo nó n04.
type ArquivoFatias struct {
	Fatias []RegistroFatia `json:"fatias"`
}

// Porte é o porte do app, declarado pelo operador.
type Porte string

// Portes aceitos. O porte decide o motor de persistência.
const (
	PorteMicro Porte = "micro"
	PorteMedio Porte = "medio"
	PorteMacro Porte = "macro"
)

// Config reúne a entrada do Processo declarada pelo operador.
type Config struct {
	Slug   string
	Porte  Porte
	Legado bool
	// Edge marca o app PWA de mobilidade, mídia ou hardware local, ou sem conexão contínua ([EDGE-OFFLINE]).
	Edge bool
	// SpecApp e Bastao são caminhos de entrada do agente; o n01 registra o SHA-256 de cada um.
	SpecApp    string
	Bastao     string
	SpecMestre string
	// Dest é a pasta do projeto. O Processo escreve só dentro dela.
	Dest string
	// Dominio substitui o domínio de exemplo do template de stack. Vazio mantém o do template.
	Dominio string
	// Force permite sobrescrever arquivos que a fundação já encontra em Dest.
	Force bool
}

// ArquivoFundado registra um arquivo criado pela fundação e o hash dele.
type ArquivoFundado struct {
	Caminho string `json:"caminho"`
	SHA256  string `json:"sha256"`
}

// Fundacao é o artefato fundacao.json emitido pelo nó n03.
type Fundacao struct {
	Slug     string           `json:"slug"`
	Arquivos []ArquivoFundado `json:"arquivos"`
}

// Ref guarda o caminho e o SHA-256 de um arquivo de entrada.
type Ref struct {
	Caminho string `json:"caminho"`
	SHA256  string `json:"sha256"`
}

// Classificacao é o artefato porte.json emitido pelo nó n01.
type Classificacao struct {
	Slug   string `json:"slug"`
	Porte  Porte  `json:"porte"`
	Tier   int    `json:"tier"`  // 1, 2 ou 3
	Motor  string `json:"motor"` // json_atomico, sqlite_wal ou postgres_pgx
	Legado bool   `json:"legado"`
	Edge   bool   `json:"edge,omitempty"`
	// SpecApp e Bastao guardam o caminho e o SHA-256 das entradas do agente (AC-E01.7).
	SpecApp    *Ref `json:"spec_app,omitempty"`
	Bastao     *Ref `json:"bastao,omitempty"`
	SpecMestre *Ref `json:"spec_mestre,omitempty"`
	// Modulos lista as referências que cada nó carrega (carga lazy).
	Modulos map[string][]string `json:"modulos"`
}
