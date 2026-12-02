// Package studioaudit guarda os recibos das três auditorias (UI/UX, cibersegurança e estresse) que
// o deploy exige: cada recibo traz o SHA-256 do pacote auditado. O recibo nunca guarda valor de segredo.
package studioaudit

import "errors"

var (
	// ErrAuditoriaAusente indica recibo ausente, ilegível, de outro app ou reprovado.
	ErrAuditoriaAusente = errors.New("studioaudit: recibo de auditoria ausente ou reprovado")
	// ErrAuditoriaDesatualizada indica recibo que não cobre o pacote atual (SHA-256 diferente).
	ErrAuditoriaDesatualizada = errors.New("studioaudit: recibo nao cobre o pacote atual")
	// ErrAuditoriaReprovada indica que a auditoria rodou e o recibo ficou reprovado (o recibo é gravado).
	ErrAuditoriaReprovada = errors.New("studioaudit: auditoria reprovada")
	// ErrParecerFalhou indica que o parecer informativo não saiu; o recibo segue gravado e válido.
	ErrParecerFalhou = errors.New("studioaudit: parecer nao gerado")
	// ErrReciboInvalido indica recibo fora do contrato studio_auditoria.v1.
	ErrReciboInvalido = errors.New("studioaudit: recibo invalido")
)

// SchemaRecibo é a versão do recibo de auditoria.
const SchemaRecibo = "studio_auditoria.v1"

// Status de um check ou de um recibo. Dispensado exige motivo no detalhe.
const (
	StatusAprovado   = "aprovado"
	StatusReprovado  = "reprovado"
	StatusDispensado = "dispensado"
)

// Tipo identifica a auditoria.
type Tipo string

// Tipos de auditoria, na ordem em que o deploy confere.
const (
	TipoUIUX     Tipo = "uiux"
	TipoCiber    Tipo = "ciber"
	TipoEstresse Tipo = "estresse"
)

// Tipos devolve os três tipos na ordem de conferência.
func Tipos() []Tipo { return []Tipo{TipoUIUX, TipoCiber, TipoEstresse} }

// NomeArquivo devolve o nome do recibo do tipo (AUDITORIA_UIUX.json, AUDITORIA_CIBER.json, AUDITORIA_ESTRESSE.json).
func NomeArquivo(t Tipo) string { return "AUDITORIA_" + upper(string(t)) + ".json" }

func upper(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - 'a' + 'A'
		}
	}
	return string(b)
}

// Check é o resultado de uma verificação. O detalhe nunca traz valor de segredo.
type Check struct {
	ID      string `json:"id"`
	Status  string `json:"status"` // aprovado | reprovado | dispensado
	Detalhe string `json:"detalhe,omitempty"`
	// Arquivo, Linha e Correcao são opcionais: dizem onde está o defeito e o que corrigir.
	Arquivo  string `json:"arquivo,omitempty"`
	Linha    int    `json:"linha,omitempty"`
	Correcao string `json:"correcao,omitempty"`
}

// Recibo é o resultado de uma auditoria sobre um pacote.
type Recibo struct {
	SchemaVersion string  `json:"schema_version"`
	Tipo          Tipo    `json:"tipo"`
	Slug          string  `json:"slug"`
	SHA256Pacote  string  `json:"sha256_pacote"`
	Checks        []Check `json:"checks"`
	Status        string  `json:"status"`            // aprovado | reprovado
	Parecer       string  `json:"parecer,omitempty"` // arquivo informativo; nunca altera o Status
	CriadoEm      string  `json:"criado_em"`
}
