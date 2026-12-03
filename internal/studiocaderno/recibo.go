package studiocaderno

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// ArquivoRecibo é o recibo da geração do caderno, na pasta de recibos do app.
	ArquivoRecibo = "CADERNO_RECEIPT.json"
	// ArquivoAprovacao guarda o sim do operador para uma rodada e um pacote.
	ArquivoAprovacao = "CADERNO_APROVACAO.json"
)

var (
	// ErrCadernoAusente indica que não há recibo do caderno para o app.
	ErrCadernoAusente = errors.New("caderno de auditoria ausente")
	// ErrCadernoDesatualizado indica que o caderno certifica outro pacote que não o zip atual.
	ErrCadernoDesatualizado = errors.New("caderno gerado para outro pacote")
	// ErrCadernoComPendencias indica que o caderno ainda lista defeitos técnicos.
	ErrCadernoComPendencias = errors.New("caderno com pendências técnicas")
	// ErrCadernoSemAprovacao indica que o operador ainda não aprovou este caderno.
	ErrCadernoSemAprovacao = errors.New("caderno sem a aprovação do operador")
	// ErrSemAprovador indica aprovação sem o nome de quem aprovou.
	ErrSemAprovador = errors.New("informe quem aprovou (--por): é o operador, com o sim dado no chat")
)

// Recibo é o CADERNO_RECEIPT.json: o resultado da geração mais a identidade do app.
type Recibo struct {
	Slug string `json:"slug"`
	Onda string `json:"onda,omitempty"`
	Resultado
}

// Aprovacao é o CADERNO_APROVACAO.json. Vale só para a rodada e o zip que ela cita.
type Aprovacao struct {
	Slug        string `json:"slug"`
	Rodada      string `json:"rodada"`
	ZipSHA256   string `json:"zip_sha256"`
	AprovadoPor string `json:"aprovado_por"`
	AprovadoEm  string `json:"aprovado_em"`
}

// GravarRecibo grava CADERNO_RECEIPT.json em pasta.
func GravarRecibo(pasta string, r Recibo) error {
	return gravarJSON(filepath.Join(pasta, ArquivoRecibo), r)
}

// LerRecibo lê CADERNO_RECEIPT.json de pasta. Sem o arquivo, devolve ErrCadernoAusente.
func LerRecibo(pasta string) (Recibo, error) {
	var r Recibo
	if err := lerJSON(filepath.Join(pasta, ArquivoRecibo), &r); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return Recibo{}, fmt.Errorf("%w: gere com legoloop studio-caderno gerar", ErrCadernoAusente)
		}
		return Recibo{}, err
	}
	return r, nil
}

// Aprovar registra o sim do operador. Só aprova caderno do app, sem pendência técnica e do mesmo zip que está em dest.
// Quem chama deve ter o sim do operador no chat: o agente nunca aprova por ele.
func Aprovar(pasta, dest, slug, por string, agora func() time.Time) (Aprovacao, error) {
	por = strings.TrimSpace(por)
	if por == "" {
		return Aprovacao{}, ErrSemAprovador
	}
	r, err := LerRecibo(pasta)
	if err != nil {
		return Aprovacao{}, err
	}
	if r.Slug != slug {
		return Aprovacao{}, fmt.Errorf("%w: o recibo é do app %q, esperado %q", ErrCadernoAusente, r.Slug, slug)
	}
	if r.Pendencias > 0 {
		return Aprovacao{}, fmt.Errorf("%w: %d; itere com o prompt do caderno e gere de novo", ErrCadernoComPendencias, r.Pendencias)
	}
	_, sha, err := SHA256DoPacote(dest, slug)
	if err != nil {
		return Aprovacao{}, err
	}
	if sha == "" || sha != r.ZipSHA256 {
		return Aprovacao{}, fmt.Errorf("%w: o zip atual não é o do caderno %s; gere o caderno de novo", ErrCadernoDesatualizado, r.Rodada)
	}
	ap := Aprovacao{Slug: slug, Rodada: r.Rodada, ZipSHA256: sha, AprovadoPor: por, AprovadoEm: agora().UTC().Format(time.RFC3339)}
	return ap, gravarJSON(filepath.Join(pasta, ArquivoAprovacao), ap)
}

// ExigirAprovacao é a trava do deploy: o caderno do app precisa existir, certificar o pacote shaPacote e ter a
// aprovação do operador para essa mesma rodada e esse mesmo pacote.
func ExigirAprovacao(pasta, slug, shaPacote string) error {
	r, err := LerRecibo(pasta)
	if err != nil {
		return err
	}
	if r.Slug != slug {
		return fmt.Errorf("%w: o recibo é do app %q, esperado %q", ErrCadernoAusente, r.Slug, slug)
	}
	if r.ZipSHA256 != shaPacote {
		return fmt.Errorf("%w: o caderno %s certifica outro zip; gere o caderno de novo", ErrCadernoDesatualizado, r.Rodada)
	}
	var ap Aprovacao
	if err := lerJSON(filepath.Join(pasta, ArquivoAprovacao), &ap); err != nil {
		if errors.Is(err, fs.ErrNotExist) || isJSONInvalido(err) {
			return fmt.Errorf("%w: peça o sim do operador no chat e rode legoloop studio-caderno aprovar --slug %s --por OPERADOR", ErrCadernoSemAprovacao, slug)
		}
		return err
	}
	if ap.Slug != slug || ap.ZipSHA256 != shaPacote || ap.Rodada != r.Rodada || strings.TrimSpace(ap.AprovadoPor) == "" {
		return fmt.Errorf("%w: a aprovação é da rodada %s e o caderno atual é %s; aprove de novo", ErrCadernoSemAprovacao, ap.Rodada, r.Rodada)
	}
	return nil
}

// erroDeJSON marca JSON ilegível para não confundir com erro de disco.
type erroDeJSON struct{ err error }

func (e erroDeJSON) Error() string { return e.err.Error() }
func (e erroDeJSON) Unwrap() error { return e.err }

func isJSONInvalido(err error) bool {
	var e erroDeJSON
	return errors.As(err, &e)
}

func lerJSON(caminho string, alvo any) error {
	raw, err := os.ReadFile(caminho)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, alvo); err != nil {
		return erroDeJSON{fmt.Errorf("%s ilegível: %w", filepath.Base(caminho), err)}
	}
	return nil
}

func gravarJSON(caminho string, v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
		return err
	}
	return os.WriteFile(caminho, append(raw, '\n'), 0o600)
}
