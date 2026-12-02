package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/studioaudit"
)

const usoStudioAudit = `uso: legoloop studio-audit <uiux|ciber|estresse> --dest DIR --slug SLUG [opções]

Roda uma das três auditorias do pacote e grava AUDITORIA_<TIPO>.json com o SHA-256 do zip.
Auditoria reprovada sai com 1, grava CORRECOES_<slug>.md e sugere legoloop anticorpos registrar.

Opções:
  --dest DIR          Projeto extraído (padrão: .)
  --slug SLUG         Palavra do app (a a z)
  --zip ARQ           Pacote .zip (padrão: <dest>/studio-<slug>.zip)
  --recibos DIR       Pasta dos recibos e das correções (padrão: <dest>/auditoria)
  --amostra ARQ       PNG da tela de impressão (studio-audit uiux)
  --tier N            Tier do app, de 1 a 3 (studio-audit estresse; padrão: porte.json)
  --sem-vuln MOTIVO   Dispensa o govulncheck ausente (studio-audit ciber)
  --sem-sqlite MOTIVO Dispensa o backup do Tier 2 sem sqlite3 (studio-audit estresse)
  --json              Saída em JSON
`

// StudioAuditDeps troca a execução de cada auditoria (nil usa a real; usado em testes).
type StudioAuditDeps struct {
	UIUX     func(context.Context, studioaudit.ConfigUIUX) (studioaudit.Recibo, error)
	Ciber    func(context.Context, studioaudit.ConfigCiber) (studioaudit.Recibo, error)
	Estresse func(context.Context, studioaudit.ConfigEstresse) (studioaudit.Recibo, error)
}

type flagsAudit struct {
	Dest, Slug, Zip, Recibos, Amostra, SemVuln, SemSQLite string
	Tier                                                  int
	EmJSON                                                bool
}

func cmdStudioAudit(ctx context.Context, args []string, d Deps) int {
	if len(args) == 0 || !slicesContem([]string{"uiux", "ciber", "estresse"}, args[0]) {
		fmt.Fprint(d.Stderr, usoStudioAudit)
		return 2
	}
	f, ok := parseFlagsAudit(args[0], args[1:], d)
	if !ok {
		return 2
	}
	sha, err := studioaudit.SHA256Arquivo(f.Zip)
	if err != nil {
		fmt.Fprintf(d.Stderr, "studio-audit %s: pacote ilegivel: %v\n", args[0], err)
		return 1
	}
	rec, err := executarAuditoria(ctx, args[0], f, sha, d.Audit)
	return emitirAuditoria(rec, err, args[0], f, d)
}

func slicesContem(lista []string, v string) bool {
	for _, x := range lista {
		if x == v {
			return true
		}
	}
	return false
}

func parseFlagsAudit(sub string, args []string, d Deps) (flagsAudit, bool) {
	fs := flag.NewFlagSet("studio-audit "+sub, flag.ContinueOnError)
	fs.SetOutput(d.Stderr)
	fs.Usage = func() { fmt.Fprint(d.Stderr, usoStudioAudit) }
	var f flagsAudit
	fs.StringVar(&f.Dest, "dest", "", "projeto extraído (padrão: --onda e --slug)")
	var onda string
	fs.StringVar(&onda, "onda", "", "nome da onda: os artefatos ficam em projetos/studio-apps/<onda>/<nó>")
	fs.StringVar(&f.Slug, "slug", "", "palavra do app")
	fs.StringVar(&f.Zip, "zip", "", "pacote .zip")
	fs.StringVar(&f.Recibos, "recibos", "", "pasta dos recibos")
	fs.StringVar(&f.Amostra, "amostra", "", "PNG da tela de impressão")
	fs.StringVar(&f.SemVuln, "sem-vuln", "", "motivo que dispensa o govulncheck")
	fs.StringVar(&f.SemSQLite, "sem-sqlite", "", "motivo que dispensa o sqlite3")
	fs.IntVar(&f.Tier, "tier", 0, "tier do app, de 1 a 3")
	fs.BoolVar(&f.EmJSON, "json", false, "saída JSON")
	if err := fs.Parse(args); err != nil {
		return f, false
	}
	if !regexp.MustCompile(`^[a-z]+$`).MatchString(f.Slug) {
		fmt.Fprintln(d.Stderr, "studio-audit "+sub+": informe --slug com letras de a a z")
		return f, false
	}
	if !destinosDaAuditoria(d, sub, onda, &f) {
		return f, false
	}
	if f.Tier < 0 || f.Tier > 3 {
		fmt.Fprintln(d.Stderr, "studio-audit "+sub+": --tier vai de 1 a 3")
		return f, false
	}
	if strings.TrimSpace(f.Zip) == "" {
		f.Zip = filepath.Join(f.Dest, "studio-"+f.Slug+".zip")
	}
	return f, true
}

func executarAuditoria(ctx context.Context, sub string, f flagsAudit, sha string, deps *StudioAuditDeps) (studioaudit.Recibo, error) {
	var real StudioAuditDeps
	if deps != nil {
		real = *deps
	}
	switch sub {
	case "uiux":
		cfg := studioaudit.ConfigUIUX{Dest: f.Dest, DirRecibos: f.Recibos, Slug: f.Slug, SHA256Pacote: sha, Amostra: f.Amostra}
		if real.UIUX != nil {
			return real.UIUX(ctx, cfg)
		}
		return studioaudit.RodarUIUX(ctx, cfg)
	case "ciber":
		cfg := studioaudit.ConfigCiber{Dest: f.Dest, DirRecibos: f.Recibos, Slug: f.Slug, SHA256Pacote: sha, Zip: f.Zip, SemVuln: f.SemVuln}
		if real.Ciber != nil {
			return real.Ciber(ctx, cfg)
		}
		return studioaudit.RodarCiber(ctx, cfg, studioaudit.DepsCiber{})
	}
	cfg := studioaudit.ConfigEstresse{Dest: f.Dest, DirRecibos: f.Recibos, Slug: f.Slug, SHA256Pacote: sha, Tier: f.Tier, SemSQLite: f.SemSQLite}
	if real.Estresse != nil {
		return real.Estresse(ctx, cfg)
	}
	return studioaudit.RodarEstresse(ctx, cfg, studioaudit.DepsEstresse{})
}

func emitirAuditoria(rec studioaudit.Recibo, err error, sub string, f flagsAudit, d Deps) int {
	if errors.Is(err, studioaudit.ErrAuditoriaReprovada) {
		return reportarReprovacao(rec, sub, f, d)
	}
	if err != nil {
		fmt.Fprintf(d.Stderr, "studio-audit %s: %v\n", sub, err)
		return 1
	}
	if f.EmJSON {
		enc := json.NewEncoder(d.Stdout)
		enc.SetIndent("", "  ")
		if errEnc := enc.Encode(rec); errEnc != nil {
			fmt.Fprintf(d.Stderr, "studio-audit %s: %v\n", sub, errEnc)
			return 1
		}
		return 0
	}
	fmt.Fprintf(d.Stdout, "studio-audit %s: %s (%d checks)\n", sub, rec.Status, len(rec.Checks))
	return 0
}

// reportarReprovacao lista os checks reprovados, grava CORRECOES_<slug>.md e sugere o anticorpo.
func reportarReprovacao(rec studioaudit.Recibo, sub string, f flagsAudit, d Deps) int {
	fmt.Fprintf(d.Stderr, "studio-audit %s: reprovada\n", sub)
	for _, c := range rec.Checks {
		if c.Status == studioaudit.StatusReprovado {
			fmt.Fprintf(d.Stderr, "  %s: %s\n", c.ID, c.Detalhe)
		}
	}
	dir := f.Recibos
	if strings.TrimSpace(dir) == "" {
		dir = filepath.Join(f.Dest, "auditoria")
	}
	cam, _, err := studioaudit.GerarCorrecoes(dir, f.Slug, []studioaudit.Recibo{rec})
	if err != nil {
		fmt.Fprintf(d.Stderr, "studio-audit %s: não gravou as correções: %v\n", sub, err)
		return 1
	}
	fmt.Fprintf(d.Stderr, "correções em %s; use studio-creator --correcoes %s\n", cam, cam)
	fmt.Fprintln(d.Stderr, studioaudit.SugestaoAnticorpo(f.Slug))
	return 1
}

// destinosDaAuditoria fecha projeto e recibos dentro da pasta única de artefatos. Com --onda, o projeto é o do
// architect (n02) e os recibos do app ficam juntos em <onda>/recibos/<slug>.
func destinosDaAuditoria(d Deps, sub, onda string, f *flagsAudit) bool {
	rotulo := "studio-audit " + sub
	if strings.TrimSpace(f.Dest) == "" && ondaValida(onda) {
		f.Dest = filepath.Join(dirDaOnda(onda, "n02_studio_architect"), "studio-"+f.Slug)
	}
	dest, ok := destinoSeguro(d, rotulo, f.Dest, onda, "n02_studio_architect")
	if !ok {
		return false
	}
	f.Dest = dest
	if strings.TrimSpace(f.Recibos) == "" && ondaValida(onda) {
		f.Recibos = recibosDaOnda(onda, f.Slug)
	}
	return jaulaFlags(rotulo, d, map[string]string{"recibos": f.Recibos, "zip": f.Zip})
}
