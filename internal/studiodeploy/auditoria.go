package studiodeploy

import (
	"path/filepath"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/studioaudit"
)

// exigirAuditorias é a trava do deploy (AC-E06.8): com ExigirAuditoria, os três recibos (UI/UX, ciber e
// estresse) precisam estar aprovados e cobrir o SHA-256 do zip atual. Sem recibo ou com recibo reprovado
// dá studioaudit.ErrAuditoriaAusente; com o zip alterado depois da auditoria, ErrAuditoriaDesatualizada.
// A pasta padrão dos recibos é <pasta do zip>/auditoria/<slug>. A trava roda antes de tocar a VPS.
func exigirAuditorias(cfg Config, slug string) error {
	if !cfg.ExigirAuditoria {
		return nil
	}
	slug = strings.TrimPrefix(slug, "studio-") // o recibo usa a palavra do app, sem o prefixo do pacote
	sha, err := studioaudit.SHA256Arquivo(cfg.ZipPath)
	if err != nil {
		return err
	}
	dir := cfg.DirAuditoria
	if dir == "" {
		dir = filepath.Join(filepath.Dir(cfg.ZipPath), "auditoria", slug)
	}
	return studioaudit.ExigirRecibos(dir, slug, sha)
}
