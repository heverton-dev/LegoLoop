package studiodiscovery

import (
	"context"
	"errors"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/browser"
)

const (
	SchemaWaveManifest       = "wave_manifest.v1"
	SchemaDiscoveryReceipt   = "discovery_receipt.v1"
	ContrasteMinimoAAA       = 7.0
	TamanhoSublotePadrao     = 5
	SelecaoFinalPadrao       = 10
	UniversoDescobertaPadrao = 50
	AlvoChrome               = "chrome"
	AlvoLocal                = "local"
	FundoDark1               = "#111827"
	FundoDark2               = "#18181B"
	FundoLight1              = "#FFFFFF"
	FundoLight2              = "#F8F9FA"
	NomeArquivoWaveManifest  = "wave_manifest.json"
	NomeArquivoRecibo        = "DISCOVERY_RECEIPT.json"
)

var (
	ErrEntradaInvalida       = errors.New("studiodiscovery: entrada invalida")
	ErrContrasteInsuficiente = errors.New("studiodiscovery: contraste abaixo de 7.0 AAA")
	ErrColisaoPaleta         = errors.New("studiodiscovery: colisao com paleta bloqueada")
	ErrTaxonomiaInvalida     = errors.New("studiodiscovery: taxonomia invalida")
	ErrAuditoriaReprovada    = errors.New("studiodiscovery: auditoria reprovada")
)

// Candidato representa um app candidato avaliado nas quatro dimensoes.
type Candidato struct {
	Nome         string  `json:"nome"`
	Adocao       float64 `json:"adocao"`
	Paywall      float64 `json:"paywall"`
	Dor          float64 `json:"dor"`
	Gratuidade   float64 `json:"gratuidade"`
	CorHex       string  `json:"cor_hex,omitempty"`
	BrandTextHex string  `json:"brand_text_hex,omitempty"`
}

// CandidatoRanqueado representa um candidato ordenado com score deterministico.
type CandidatoRanqueado struct {
	Ordem        int     `json:"ordem"`
	Nome         string  `json:"nome"`
	Adocao       float64 `json:"adocao"`
	Paywall      float64 `json:"paywall"`
	Dor          float64 `json:"dor"`
	Gratuidade   float64 `json:"gratuidade"`
	Score        float64 `json:"score"`
	CorHex       string  `json:"cor_hex,omitempty"`
	BrandTextHex string  `json:"brand_text_hex,omitempty"`
}

// IdentidadeApp guarda os identificadores normalizados segundo AC-TAXONOMY-001.
type IdentidadeApp struct {
	Nome       string `json:"nome"`
	Palavra    string `json:"palavra"`
	Slug       string `json:"slug"`
	Cookie     string `json:"cookie"`
	Pacote     string `json:"pacote"`
	Subdominio string `json:"subdominio"`
	Categoria  string `json:"categoria"`
}

// ParCores representa um par de cores validado com contraste sRGB WCAG AAA.
type ParCores struct {
	CorHex            string  `json:"cor_hex"`
	BrandTextHex      string  `json:"brand_text_hex"`
	ContrasteDarkMin  float64 `json:"contraste_dark_min"`
	ContrasteLightMin float64 `json:"contraste_light_min"`
}

// AppOnda descreve uma aplicacao selecionada no manifesto da onda.
type AppOnda struct {
	Ordem             int     `json:"ordem"`
	Nome              string  `json:"nome"`
	Slug              string  `json:"slug"`
	Cookie            string  `json:"cookie"`
	Pacote            string  `json:"pacote"`
	ArquivoSpec       string  `json:"arquivo_spec"`
	CorHex            string  `json:"cor_hex"`
	BrandTextHex      string  `json:"brand_text_hex"`
	ContrasteDarkMin  float64 `json:"contraste_dark_min"`
	ContrasteLightMin float64 `json:"contraste_light_min"`
	Score             float64 `json:"score"`
}

// WaveManifest segue o contrato wave_manifest.v1 da SPEC.
type WaveManifest struct {
	SchemaVersion      string     `json:"schema_version"`
	VerticalAlvo       string     `json:"vertical_alvo"`
	AppAncora          string     `json:"app_ancora"`
	Categoria          string     `json:"categoria"`
	UniversoDescoberta int        `json:"universo_descoberta"`
	SelecaoFinal       int        `json:"selecao_final"`
	TamanhoSublote     int        `json:"tamanho_sublote"`
	Apps               []AppOnda  `json:"apps"`
	ArquivoHandoff     string     `json:"arquivo_handoff"`
	Sublotes           [][]string `json:"sublotes"`
}

// OpcoesManifesto configura a geracao atomica de wave_manifest.json.
type OpcoesManifesto struct {
	VerticalAlvo       string   `json:"vertical_alvo"`
	AppAncora          string   `json:"app_ancora"`
	Categoria          string   `json:"categoria"`
	UniversoDescoberta int      `json:"universo_descoberta"`
	TamanhoSublote     int      `json:"tamanho_sublote"`
	PaletaBloqueada    []string `json:"paleta_bloqueada"`
	DirSaida           string   `json:"dir_saida"`
}

// DiscoveryReceipt segue o contrato discovery_receipt.v1 da SPEC.
type DiscoveryReceipt struct {
	SchemaVersion string   `json:"schema_version"`
	Alvo          string   `json:"alvo"`
	DiretorioOnda string   `json:"diretorio_onda"`
	Esperados     int      `json:"esperados"`
	Encontrados   int      `json:"encontrados"`
	Aprovado      bool     `json:"aprovado"`
	CodigoSaida   int      `json:"codigo_saida"`
	Violacoes     []string `json:"violacoes"`
	GeradoEm      string   `json:"gerado_em"`
}

// OpcoesAuditoria configura alvo e relogio para AuditarLote.
type OpcoesAuditoria struct {
	Alvo  string
	Agora func() time.Time
}

// PlanoOnda descreve o plano deterministico das Etapas F0 a F4.
type PlanoOnda struct {
	VerticalAlvo       string   `json:"vertical_alvo"`
	AppAncora          string   `json:"app_ancora"`
	Categoria          string   `json:"categoria"`
	Alvo               string   `json:"alvo"`
	UniversoDescoberta int      `json:"universo_descoberta"`
	SelecaoFinal       int      `json:"selecao_final"`
	TamanhoSublote     int      `json:"tamanho_sublote"`
	Etapas             []string `json:"etapas"`
	PaletaBloqueada    []string `json:"paleta_bloqueada"`
}

// OpcoesExecucao configura a execucao coordenada do Processo studio-discovery.
type OpcoesExecucao struct {
	Alvo                 string
	VerticalAlvo         string
	AppAncora            string
	Categoria            string
	DiretorioOnda        string
	Candidatos           []Candidato
	Existentes           []string
	PaletaBloqueada      []string
	Limite               int
	UniversoDescoberta   int
	TamanhoSublote       int
	Navegador            browser.OpcoesVerificacao
	VerificarSessao      func(ctx context.Context, opts browser.OpcoesVerificacao) (browser.ReciboSessao, error)
	AuditarAposManifesto bool
	Agora                func() time.Time
}

// ResultadoExecucao consolida saidas de Executar para consumo pela CLI.
type ResultadoExecucao struct {
	Alvo       string                `json:"alvo"`
	Sessao     *browser.ReciboSessao `json:"sessao,omitempty"`
	Plano      PlanoOnda             `json:"plano"`
	Ranqueados []CandidatoRanqueado  `json:"ranqueados,omitempty"`
	Manifesto  *WaveManifest         `json:"manifesto,omitempty"`
	Recibo     *DiscoveryReceipt     `json:"recibo,omitempty"`
}
