// Package studiocaderno gera e valida docs/caderno-auditoria.html, a auditoria de pré-produção do macroprocesso
// legoloop-studio-apps (AC-REA-005 e AC-SEP-001). Roda depois das três auditorias e antes do deploy. O caderno junta prints reais, métricas medidas
// e o painel de auditoria de cada rota do app. Nada aqui fabrica evidência: o que falta vira pendência.
package studiocaderno

import (
	"context"
	"errors"
	"time"
)

const (
	// ArquivoCaderno é o caminho do caderno dentro da pasta do app.
	ArquivoCaderno = "docs/caderno-auditoria.html"
	// LarguraDesktop e LarguraMobile são as larguras dos prints (AC-UI-001).
	LarguraDesktop = 1280
	AlturaDesktop  = 800
	LarguraMobile  = 390
	AlturaMobile   = 844
	// UsuarioTeste e SenhaTeste são as credenciais de teste local mostradas na capa. Valem só no computador do auditor.
	UsuarioTeste = "admin"
	SenhaTeste   = "teste-local-2026"
	// PortaPadrao é a porta que o app usa quando PORT não existe.
	PortaPadrao = "8080"
	// MensagemSemIteracao aparece no bloco do prompt quando nada exige nova rodada.
	MensagemSemIteracao = "Nenhuma iteração a ser feita • Aplicação 100% funcional e aprovada no Studio Gate."
	// travessao e meiaRisca nunca aparecem no caderno (AC-SEP-001). Ficam como constantes para o fonte não carregar o caractere.
	travessao = string(rune(0x2014))
	meiaRisca = string(rune(0x2013))
	// StatusSemIteracao e StatusComPendencias resumem o recibo.
	StatusSemIteracao   = "sem_iteracao"
	StatusComPendencias = "com_pendencias"
)

var (
	// ErrSemWeb indica app sem a pasta web/.
	ErrSemWeb = errors.New("app sem a pasta web/")
	// ErrCaderno indica caderno que não cumpre o contrato.
	ErrCaderno = errors.New("caderno fora do contrato")
	// ErrSemNavegador indica máquina sem Chrome ou Edge para os prints.
	ErrSemNavegador = errors.New("Chrome ou Edge não encontrado: instale o Chrome ou defina CHROME_PATH")
	// ErrSemPrints indica que nenhum print saiu: o caderno não pode nascer sem imagem real.
	ErrSemPrints = errors.New("nenhum print foi capturado")
)

// Capturador grava em destino o PNG da url na largura e altura pedidas.
type Capturador func(ctx context.Context, url string, largura, altura int, destino string) error

// Servidor sobe o app de dest com DATA_DIR em dados e devolve a URL base e a função que o encerra.
type Servidor func(ctx context.Context, dest, dados string) (string, func(), error)

// Deps reúne as costuras de teste. Campo nulo usa o padrão real (Servir e Capturar não têm padrão aqui: a CLI injeta).
type Deps struct {
	Servir   Servidor
	Capturar Capturador
	Agora    func() time.Time
}

func (d Deps) agora() time.Time {
	if d.Agora != nil {
		return d.Agora()
	}
	return time.Now()
}

// Config descreve o app e a rodada.
type Config struct {
	Dest   string // pasta do app (com web/, studio-app.json e gate.json)
	Slug   string // palavra do app
	Onda   string // nome da onda, só para o comando do prompt
	Rodada string // rN; vazio escolhe a próxima a partir do caderno anterior
}

// Rota é uma tela real do app.
type Rota struct {
	Caminho string `json:"caminho"`
	Titulo  string `json:"titulo"`
}

// Contraste é a menor razão WCAG medida entre os pares de leitura dos tokens.
type Contraste struct {
	Razao float64 `json:"razao"`
	Nivel string  `json:"nivel"`
	Pares int     `json:"pares"`
}

// Gate resume gate.json.
type Gate struct {
	Status string   `json:"status"`
	GoTest string   `json:"go_test"`
	Falhas []string `json:"falhas,omitempty"`
	// Dispensados são os checks que o gate dispensou com motivo. Contam como aprovados, mas o caderno os mostra.
	Dispensados []string `json:"dispensados,omitempty"`
}

// Folha é a página de uma rota no caderno.
type Folha struct {
	ID        string    `json:"id"`
	Rota      Rota      `json:"rota"`
	PesoKB    float64   `json:"peso_kb"`
	Contraste Contraste `json:"contraste"`
	Desktop   string    `json:"-"` // data URI do PNG, vazio se a captura falhou
	Mobile    string    `json:"-"`
}

// Pendencia é um defeito técnico medido. Rota vazia vale para o app inteiro.
type Pendencia struct {
	Rota  string `json:"rota"`
	Texto string `json:"texto"`
}

// Dados é tudo que o caderno mostra.
type Dados struct {
	Slug       string
	Binario    string
	Nome       string
	Onda       string
	Rodada     string
	Data       string
	Cor        string
	Logo       string
	Gate       Gate
	ZipNome    string // studio-<slug>.zip: o pacote que o caderno certifica
	ZipSHA256  string // vazio quando o zip não existe
	Folhas     []Folha
	Pendencias []Pendencia
}

// Resultado é o recibo de uma geração.
type Resultado struct {
	Arquivo   string `json:"arquivo"`
	SHA256    string `json:"sha256"`
	Rodada    string `json:"rodada"`
	ZipNome   string `json:"zip,omitempty"`
	ZipSHA256 string `json:"zip_sha256,omitempty"`
	// ChecksDispensados lista o que o gate dispensou, para o recibo registrar a garantia reduzida.
	ChecksDispensados []string `json:"checks_dispensados,omitempty"`
	Folhas            int      `json:"folhas"`
	Prints            int      `json:"prints"`
	Pendencias        int      `json:"pendencias"`
	Status            string   `json:"status"`
	Gerado            string   `json:"gerado_em"`
}
