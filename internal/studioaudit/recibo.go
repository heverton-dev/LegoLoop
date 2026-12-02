package studioaudit

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

func shaValido(s string) bool { return regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(s) }

// validarSlug recusa slug fora de a a z antes de qualquer arquivo: a jaula contra .., separador e caminho absoluto.
func validarSlug(slug string) error {
	if !regexp.MustCompile(`^[a-z]+$`).MatchString(slug) {
		return fmt.Errorf("%w: slug %q deve ser uma palavra de a a z", ErrReciboInvalido, slug)
	}
	return nil
}

func tipoValido(t Tipo) bool { return t == TipoUIUX || t == TipoCiber || t == TipoEstresse }

// NovoRecibo monta o recibo. O Status sai dos checks: um check reprovado reprova o recibo.
func NovoRecibo(t Tipo, slug, sha string, checks []Check, agora time.Time) (Recibo, error) {
	r := Recibo{SchemaVersion: SchemaRecibo, Tipo: t, Slug: slug, SHA256Pacote: sha, Checks: checks, Status: StatusAprovado, CriadoEm: agora.UTC().Format(time.RFC3339)}
	for _, c := range checks {
		if c.Status == StatusReprovado {
			r.Status = StatusReprovado
		}
	}
	return r, r.validar()
}

func (r Recibo) validar() error {
	invalido := func(f string, a ...any) error { return fmt.Errorf("%w: %s", ErrReciboInvalido, fmt.Sprintf(f, a...)) }
	switch {
	case r.SchemaVersion != SchemaRecibo:
		return invalido("schema_version deve ser %s", SchemaRecibo)
	case !tipoValido(r.Tipo):
		return invalido("tipo %q desconhecido", r.Tipo)
	case !regexp.MustCompile(`^[a-z]+$`).MatchString(r.Slug):
		return invalido("slug %q deve ser uma palavra de a a z", r.Slug)
	case !shaValido(r.SHA256Pacote):
		return invalido("sha256_pacote deve ter 64 dígitos hexadecimais")
	case len(r.Checks) == 0:
		return invalido("recibo sem checks")
	case r.Status != StatusAprovado && r.Status != StatusReprovado:
		return invalido("status %q desconhecido", r.Status)
	}
	for i, c := range r.Checks {
		if c.ID == "" || (c.Status != StatusAprovado && c.Status != StatusReprovado && c.Status != StatusDispensado) {
			return invalido("checks[%d] sem id ou com status %q", i, c.Status)
		}
		if c.Status == StatusDispensado && c.Detalhe == "" {
			return invalido("check %s dispensado exige motivo", c.ID)
		}
	}
	return nil
}

// GravarRecibo valida o recibo e o grava de forma atômica em dir, com o nome do tipo.
func GravarRecibo(dir string, r Recibo) error {
	if err := r.validar(); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-auditoria-*")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(append(raw, '\n')); err != nil {
		return errors.Join(err, tmp.Close(), os.Remove(tmp.Name()))
	}
	if err := tmp.Close(); err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	if err := os.Rename(tmp.Name(), filepath.Join(dir, NomeArquivo(r.Tipo))); err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	return nil
}

// LerRecibo lê o recibo do tipo em JSON estrito e confere o contrato.
func LerRecibo(dir string, t Tipo) (Recibo, error) {
	if !tipoValido(t) {
		return Recibo{}, fmt.Errorf("%w: tipo %q desconhecido", ErrReciboInvalido, t)
	}
	raw, err := os.ReadFile(filepath.Join(dir, NomeArquivo(t)))
	if err != nil {
		return Recibo{}, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var r Recibo
	if err := dec.Decode(&r); err != nil {
		return Recibo{}, fmt.Errorf("%w: %s: %v", ErrReciboInvalido, NomeArquivo(t), err)
	}
	if err := r.validar(); err != nil {
		return Recibo{}, err
	}
	if r.Tipo != t {
		return Recibo{}, fmt.Errorf("%w: %s traz o tipo %s", ErrReciboInvalido, NomeArquivo(t), r.Tipo)
	}
	return r, nil
}

// ExigirRecibos confere os três recibos de dir para o app slug e o pacote com sha256Pacote.
// Ausente, ilegível, de outro app ou reprovado: ErrAuditoriaAusente. Todos aprovados, mas com
// SHA-256 diferente do pacote atual: ErrAuditoriaDesatualizada.
func ExigirRecibos(dir, slug, sha256Pacote string) error {
	if !shaValido(sha256Pacote) {
		return fmt.Errorf("%w: sha256 do pacote inválido", ErrReciboInvalido)
	}
	var velhos []Tipo
	for _, t := range Tipos() {
		r, err := LerRecibo(dir, t)
		if err != nil {
			return fmt.Errorf("%w: %s: %v", ErrAuditoriaAusente, t, err)
		}
		if err := conferirAprovado(r, slug); err != nil {
			return fmt.Errorf("%w: %s: %v", ErrAuditoriaAusente, t, err)
		}
		if r.SHA256Pacote != sha256Pacote {
			velhos = append(velhos, t)
		}
	}
	if len(velhos) > 0 {
		return fmt.Errorf("%w: %v auditados com outro pacote; rode as auditorias de novo", ErrAuditoriaDesatualizada, velhos)
	}
	return nil
}

func conferirAprovado(r Recibo, slug string) error {
	if r.Slug != slug {
		return fmt.Errorf("recibo do slug %q, esperado %q", r.Slug, slug)
	}
	if r.Status != StatusAprovado {
		return fmt.Errorf("status %s", r.Status)
	}
	for _, c := range r.Checks {
		if c.Status == StatusReprovado {
			return fmt.Errorf("status aprovado com o check %s reprovado", c.ID)
		}
	}
	return nil
}

// SHA256Arquivo devolve o SHA-256 do arquivo em hexadecimal.
func SHA256Arquivo(caminho string) (string, error) {
	f, err := os.Open(caminho)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	_, errCopia := io.Copy(h, f)
	if err := errors.Join(errCopia, f.Close()); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
