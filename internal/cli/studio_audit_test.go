package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/studioaudit"
)

type auditoriaFalsa struct {
	uiux     studioaudit.ConfigUIUX
	ciber    studioaudit.ConfigCiber
	estresse studioaudit.ConfigEstresse
	checks   []studioaudit.Check
	err      error
}

func (a *auditoriaFalsa) recibo(t studioaudit.Tipo, slug, sha string) (studioaudit.Recibo, error) {
	checks := a.checks
	if checks == nil {
		checks = []studioaudit.Check{{ID: "c1", Status: studioaudit.StatusAprovado}}
	}
	r, err := studioaudit.NovoRecibo(t, slug, sha, checks, time.Unix(0, 0))
	if err != nil {
		return r, err
	}
	return r, a.err
}

func (a *auditoriaFalsa) deps() *StudioAuditDeps {
	return &StudioAuditDeps{
		UIUX: func(_ context.Context, c studioaudit.ConfigUIUX) (studioaudit.Recibo, error) {
			a.uiux = c
			return a.recibo(studioaudit.TipoUIUX, c.Slug, c.SHA256Pacote)
		},
		Ciber: func(_ context.Context, c studioaudit.ConfigCiber) (studioaudit.Recibo, error) {
			a.ciber = c
			return a.recibo(studioaudit.TipoCiber, c.Slug, c.SHA256Pacote)
		},
		Estresse: func(_ context.Context, c studioaudit.ConfigEstresse) (studioaudit.Recibo, error) {
			a.estresse = c
			return a.recibo(studioaudit.TipoEstresse, c.Slug, c.SHA256Pacote)
		},
	}
}

func projetoParaAuditar(t *testing.T) (dest, sha string) {
	t.Helper()
	dest = t.TempDir()
	gravarArqCatalogo(t, filepath.Join(dest, "studio-agenda.zip"), "conteudo do zip")
	sha, err := studioaudit.SHA256Arquivo(filepath.Join(dest, "studio-agenda.zip"))
	if err != nil {
		t.Fatal(err)
	}
	return dest, sha
}

func rodarAudit(t *testing.T, args []string, f *auditoriaFalsa) (int, string, string) {
	t.Helper()
	var out, errBuf bytes.Buffer
	code := cmdStudioAudit(context.Background(), args, Deps{Stdout: &out, Stderr: &errBuf, Audit: f.deps()})
	return code, out.String(), errBuf.String()
}

// AC-E06.1/2/3: cada subcomando chama a auditoria com o SHA-256 do zip e imprime o recibo.
func TestStudioAuditPassaOShaDoZipEAprova(t *testing.T) {
	dest, sha := projetoParaAuditar(t)
	f := &auditoriaFalsa{}
	code, out, errOut := rodarAudit(t, []string{"uiux", "--dest", dest, "--slug", "agenda", "--amostra", "a.png", "--json"}, f)
	if code != 0 || f.uiux.SHA256Pacote != sha || f.uiux.Slug != "agenda" || f.uiux.Dest != dest || f.uiux.Amostra != "a.png" {
		t.Fatalf("uiux: code=%d cfg=%+v err=%s", code, f.uiux, errOut)
	}
	var r studioaudit.Recibo
	if err := json.Unmarshal([]byte(out), &r); err != nil || r.Status != studioaudit.StatusAprovado {
		t.Fatalf("json: %s %v", out, err)
	}
	code, _, errOut = rodarAudit(t, []string{"ciber", "--dest", dest, "--slug", "agenda", "--sem-vuln", "CI sem govulncheck"}, f)
	if code != 0 || f.ciber.SemVuln != "CI sem govulncheck" || f.ciber.Zip != filepath.Join(dest, "studio-agenda.zip") || f.ciber.SHA256Pacote != sha {
		t.Fatalf("ciber: code=%d cfg=%+v err=%s", code, f.ciber, errOut)
	}
	code, _, errOut = rodarAudit(t, []string{"estresse", "--dest", dest, "--slug", "agenda", "--tier", "2", "--sem-sqlite", "CI sem sqlite3"}, f)
	if code != 0 || f.estresse.Tier != 2 || f.estresse.SemSQLite != "CI sem sqlite3" || f.estresse.SHA256Pacote != sha {
		t.Fatalf("estresse: code=%d cfg=%+v err=%s", code, f.estresse, errOut)
	}
}

// AC-E06.9: auditoria reprovada grava CORRECOES_<slug>.md, sai 1 e sugere o registro do anticorpo.
func TestStudioAuditReprovadaGravaCorrecoesESugereAnticorpo(t *testing.T) {
	dest, _ := projetoParaAuditar(t)
	f := &auditoriaFalsa{err: studioaudit.ErrAuditoriaReprovada, checks: []studioaudit.Check{
		{ID: "contraste", Status: studioaudit.StatusReprovado, Detalhe: "4.1:1", Arquivo: "web/app.css", Linha: 9, Correcao: "subir para 7:1"},
	}}
	recibos := filepath.Join(dest, "auditoria")
	code, _, errOut := rodarAudit(t, []string{"uiux", "--dest", dest, "--slug", "agenda", "--recibos", recibos}, f)
	if code != 1 || !strings.Contains(errOut, "legoloop anticorpos registrar") || !strings.Contains(errOut, "contraste") {
		t.Fatalf("code=%d stderr=%q", code, errOut)
	}
	raw, err := os.ReadFile(filepath.Join(recibos, "CORRECOES_agenda.md"))
	if err != nil || !strings.Contains(string(raw), "web/app.css") || !strings.Contains(string(raw), "subir para 7:1") {
		t.Fatalf("CORRECOES: %s %v", raw, err)
	}
}

func TestStudioAuditErroDeExecucaoSaiComUmSemCorrecoes(t *testing.T) {
	dest, _ := projetoParaAuditar(t)
	f := &auditoriaFalsa{err: os.ErrPermission}
	code, _, errOut := rodarAudit(t, []string{"ciber", "--dest", dest, "--slug", "agenda"}, f)
	if code != 1 || strings.Contains(errOut, "anticorpos") {
		t.Fatalf("code=%d stderr=%q", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(dest, "auditoria", "CORRECOES_agenda.md")); err == nil {
		t.Fatal("erro de execução não gera CORRECOES")
	}
}

func TestStudioAuditRecusaUsoIncorretoEZipAusente(t *testing.T) {
	dest, _ := projetoParaAuditar(t)
	casos := map[string]struct {
		args []string
		code int
	}{
		"sem subcomando":   {nil, 2},
		"subcomando falso": {[]string{"pdf"}, 2},
		"sem slug":         {[]string{"uiux", "--dest", dest}, 2},
		"slug com ..":      {[]string{"uiux", "--dest", dest, "--slug", "../x"}, 2},
		"flag falsa":       {[]string{"uiux", "--xx"}, 2},
		"tier inválido":    {[]string{"estresse", "--dest", dest, "--slug", "agenda", "--tier", "9"}, 2},
		"zip ausente":      {[]string{"uiux", "--dest", t.TempDir(), "--slug", "agenda"}, 1},
	}
	for nome, c := range casos {
		f := &auditoriaFalsa{}
		if code, _, errOut := rodarAudit(t, c.args, f); code != c.code || errOut == "" {
			t.Fatalf("%s: code=%d (esperado %d) stderr=%q", nome, code, c.code, errOut)
		}
	}
}

func TestStudioAuditRegistradoNoRoteadorEnoUso(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := Run(context.Background(), []string{"studio-audit"}, Deps{Stdout: &out, Stderr: &errBuf}); code != 2 {
		t.Fatalf("o verbo deve existir: code=%d %s", code, errBuf.String())
	}
	for _, quer := range []string{"studio-audit uiux", "--sem-vuln", "--sem-sqlite"} {
		if !strings.Contains(usoStudioAudit, quer) {
			t.Fatalf("o uso deve citar %s", quer)
		}
	}
}
