package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/studioapps"
	"github.com/heverton-dev/LegoLoop/internal/studiodiscovery"
)

// ondaNoDisco grava wave_manifest.json e as specs de 2 apps e devolve as flags comuns.
func ondaNoDisco(t *testing.T) (dest string, args []string) {
	t.Helper()
	raiz := t.TempDir()
	m := studiodiscovery.WaveManifest{SchemaVersion: studiodiscovery.SchemaWaveManifest}
	for i, s := range []string{"agenda", "clinica"} {
		spec := fmt.Sprintf("spec_%02d_%s.md", i+1, s)
		_ = os.WriteFile(filepath.Join(raiz, spec), []byte("# "+s+"\n"), 0o600)
		m.Apps = append(m.Apps, studiodiscovery.AppOnda{Ordem: i + 1, Nome: s, Slug: "studio-" + s, ArquivoSpec: spec})
	}
	raw, _ := json.Marshal(m)
	_ = os.WriteFile(filepath.Join(raiz, "wave_manifest.json"), raw, 0o600)
	_ = os.WriteFile(filepath.Join(raiz, "bastao.md"), []byte("# bastao\n"), 0o600)
	_ = os.WriteFile(filepath.Join(raiz, "v8.md"), []byte("# v8\n"), 0o600)
	dest = t.TempDir()
	return dest, []string{"harness", "--manifesto", filepath.Join(raiz, "wave_manifest.json"), "--dest", dest, "--bastao", filepath.Join(raiz, "bastao.md"), "--mestre", filepath.Join(raiz, "v8.md"), "--specs", raiz}
}

func depsHarness(falhaEm string, vistos *[]string) *studioapps.DepsHarness {
	return &studioapps.DepsHarness{Fabricar: func(_ context.Context, app studioapps.AppHarness) (string, error) {
		*vistos = append(*vistos, app.Slug)
		if app.Slug == falhaEm {
			return "", errors.New("gate reprovou")
		}
		zip := filepath.Join(app.Dir, "studio-"+app.Slug+".zip")
		return zip, os.WriteFile(zip, []byte("zip"), 0o600)
	}}
}

func TestStudioAppsHarnessRodaAOndaEGravaORecibo(t *testing.T) {
	dest, args := ondaNoDisco(t)
	var vistos []string
	var out, errBuf bytes.Buffer
	code := cmdStudioApps(context.Background(), args, Deps{Stdout: &out, Stderr: &errBuf, Harness: depsHarness("", &vistos)})
	if code != 0 || strings.Join(vistos, ",") != "agenda,clinica" || !strings.Contains(out.String(), studioapps.ArquivoHarnessReceipt) {
		t.Fatalf("harness: code=%d vistos=%v out=%s err=%s", code, vistos, out.String(), errBuf.String())
	}
	raw, err := os.ReadFile(filepath.Join(dest, studioapps.ArquivoHarnessReceipt))
	if err != nil || !strings.Contains(string(raw), `"status": "aprovado"`) {
		t.Fatalf("recibo: %v %s", err, raw)
	}
}

func TestStudioAppsHarnessAppReprovadoPausaAOndaComExit1(t *testing.T) {
	dest, args := ondaNoDisco(t)
	var vistos []string
	var errBuf bytes.Buffer
	code := cmdStudioApps(context.Background(), args, Deps{Stdout: &bytes.Buffer{}, Stderr: &errBuf, Harness: depsHarness("agenda", &vistos)})
	if code != 1 || len(vistos) != 1 || !strings.Contains(errBuf.String(), "gate reprovou") {
		t.Fatalf("pausa: code=%d vistos=%v err=%s", code, vistos, errBuf.String())
	}
	raw, _ := os.ReadFile(filepath.Join(dest, studioapps.ArquivoHarnessReceipt))
	if !strings.Contains(string(raw), "nao_executado") {
		t.Fatalf("o segundo app fica sem executar: %s", raw)
	}
}

func TestStudioAppsHarnessUsoIncorreto(t *testing.T) {
	_, args := ondaNoDisco(t)
	semBastao := slices.DeleteFunc(slices.Clone(args), func(string) bool { return false })
	i := slices.Index(semBastao, "--bastao")
	semBastao = append(semBastao[:i], semBastao[i+2:]...)
	var errBuf bytes.Buffer
	d := Deps{Stdout: &bytes.Buffer{}, Stderr: &errBuf, Harness: depsHarness("", new([]string))}
	if code := cmdStudioApps(context.Background(), semBastao, d); code != 2 || !strings.Contains(errBuf.String(), "--bastao") {
		t.Fatalf("sem --bastao: code=%d err=%s", code, errBuf.String())
	}
	if code := cmdStudioApps(context.Background(), []string{"harness", "--flag-x"}, d); code != 2 {
		t.Fatalf("flag desconhecida: %d", code)
	}
	manifestoAusente := append([]string{}, args...)
	manifestoAusente[slices.Index(manifestoAusente, "--manifesto")+1] = filepath.Join(t.TempDir(), "nao-existe.json")
	if code := cmdStudioApps(context.Background(), manifestoAusente, d); code != 1 {
		t.Fatalf("manifesto ausente: %d", code)
	}
}

func TestArgsDoArchitectLevaAsTresEntradasEmCaminhoAbsoluto(t *testing.T) {
	app := studioapps.AppHarness{Slug: "agenda", Dir: t.TempDir(), SpecApp: "spec.md", Bastao: "bastao.md", Mestre: "v8.md"}
	args := argsDoArchitect(app, "medio", opcoesHarness{semVuln: "sem govulncheck", semVisual: "harness sem navegador"})
	for _, quer := range []string{"exec", "legoloop-studio-architect", "SLUG=agenda", "PORTE=medio", "LEGADO=false", "SEM_VULN=sem govulncheck", "SEM_VISUAL=harness sem navegador", "--allow-scripts", "--allow-unit-no"} {
		if !slices.Contains(args, quer) {
			t.Fatalf("args sem %q: %v", quer, args)
		}
	}
	for _, pref := range []string{"SPEC_APP=", "BASTAO=", "SPEC_MESTRE="} {
		i := slices.IndexFunc(args, func(a string) bool { return strings.HasPrefix(a, pref) })
		if i < 0 || !filepath.IsAbs(strings.TrimPrefix(args[i], pref)) {
			t.Fatalf("%s deve ser caminho absoluto: %v", pref, args)
		}
	}
	if slices.Contains(args, "--yes") {
		t.Fatal("nunca usar --yes: ele aprova os Stop-Gates")
	}
}

func TestFlagsDoHarnessNaoDispensaVisualNemVulnPorPadrao(t *testing.T) {
	_, baseArgs := ondaNoDisco(t)
	_, op, ok := flagsDoHarness(baseArgs[1:], Deps{Stderr: &bytes.Buffer{}})
	if !ok {
		t.Fatal("flagsDoHarness deveria aceitar baseArgs")
	}
	if op.semVisual != "" || op.semVuln != "" {
		t.Fatalf("não deve dispensar visual nem vuln por padrão: %+v", op)
	}
	comFlags := append(append([]string{}, baseArgs[1:]...), "--sem-visual", "motivo-v", "--sem-vuln", "motivo-g")
	_, op2, ok := flagsDoHarness(comFlags, Deps{Stderr: &bytes.Buffer{}})
	if !ok || op2.semVisual != "motivo-v" || op2.semVuln != "motivo-g" {
		t.Fatalf("deveria respeitar flags explícitas: ok=%v op=%+v", ok, op2)
	}
}

// Processo auxiliar: o binário de teste faz o papel do legoloop e grava o zip no --workdir.
func TestProcessoAuxiliarDoArchitect(t *testing.T) {
	if os.Getenv("STUDIOAPPS_AUXILIAR") == "" {
		t.Skip("só roda como processo auxiliar")
	}
	args := os.Args
	dir := args[slices.Index(args, "--workdir")+1]
	if os.Getenv("STUDIOAPPS_AUXILIAR") == "falha" {
		fmt.Fprintln(os.Stderr, "gate do architect reprovou")
		os.Exit(3)
	}
	slug := filepath.Base(dir)
	_ = os.WriteFile(filepath.Join(dir, "studio-"+slug+".zip"), []byte("zip"), 0o600)
	os.Exit(0)
}

func TestRodarArchitectExecutaOProcessoEDevolveOZip(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "agenda")
	_ = os.MkdirAll(dir, 0o755)
	app := studioapps.AppHarness{Slug: "agenda", Dir: dir, SpecApp: "s.md", Bastao: "b.md", Mestre: "m.md"}
	t.Setenv("STUDIOAPPS_AUXILIAR", "ok")
	var out, errBuf bytes.Buffer
	zip, err := rodarArchitect(context.Background(), exe, []string{"-test.run=^TestProcessoAuxiliarDoArchitect$"}, app, Deps{Stdout: &out, Stderr: &errBuf}, opcoesHarness{})
	if err != nil || filepath.Base(zip) != "studio-agenda.zip" {
		t.Fatalf("zip: %q %v %s", zip, err, errBuf.String())
	}
	t.Setenv("STUDIOAPPS_AUXILIAR", "falha")
	if _, err := rodarArchitect(context.Background(), exe, []string{"-test.run=^TestProcessoAuxiliarDoArchitect$"}, app, Deps{Stdout: &out, Stderr: &errBuf}, opcoesHarness{}); err == nil || !strings.Contains(err.Error(), "exit") {
		t.Fatalf("falha do processo: %v", err)
	}
	if _, err := rodarArchitect(context.Background(), filepath.Join(t.TempDir(), "nao-existe"), nil, app, Deps{Stdout: &out, Stderr: &errBuf}, opcoesHarness{}); err == nil {
		t.Fatal("executável ausente deve falhar")
	}
}

func TestFabricarComArchitectUsaOExecutavelEOTempoLimite(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "clinica")
	_ = os.MkdirAll(dir, 0o755)
	t.Setenv("STUDIOAPPS_AUXILIAR", "ok")
	fab := fabricarComArchitect(Deps{Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}}, opcoesHarness{timeout: time.Minute}, exe, []string{"-test.run=^TestProcessoAuxiliarDoArchitect$"})
	zip, err := fab(context.Background(), studioapps.AppHarness{Slug: "clinica", Dir: dir})
	if err != nil || filepath.Base(zip) != "studio-clinica.zip" {
		t.Fatalf("zip: %q %v", zip, err)
	}
}

func TestStudioAppsHarnessSemExecutorInjetadoUsaOBinarioAtual(t *testing.T) {
	_, args := ondaNoDisco(t)
	i := slices.Index(args, "--manifesto")
	args[i+1] = filepath.Join(t.TempDir(), "nao-existe.json")
	args = append(args, "--aprovar-specs")
	var errBuf bytes.Buffer
	if code := cmdStudioApps(context.Background(), args, Deps{Stdout: &bytes.Buffer{}, Stderr: &errBuf}); code != 1 || !strings.Contains(errBuf.String(), "nao-existe.json") {
		t.Fatalf("sem Harness injetado: code=%d err=%s", code, errBuf.String())
	}
}

func TestAlternativasQuandoOSistemaNaoResolve(t *testing.T) {
	falha := func() (string, error) { return "", errors.New("sem executável") }
	if got := exeDe(falha, "legoloop"); got != "legoloop" {
		t.Fatalf("alternativo: %q", got)
	}
	if got := exeDe(func() (string, error) { return "/bin/x", nil }, "legoloop"); got != "/bin/x" {
		t.Fatalf("resolvido: %q", got)
	}
	semCwd := func(string) (string, error) { return "", errors.New("sem cwd") }
	if got := absDe(semCwd, "rel/x.md"); got != "rel/x.md" {
		t.Fatalf("sem cwd devolve o próprio caminho: %q", got)
	}
	if exeAtual() == "" || !filepath.IsAbs(abs("x.md")) {
		t.Fatal("executável atual e caminho absoluto")
	}
}
