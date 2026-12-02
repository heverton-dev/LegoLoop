package studioapps

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/studioarchitect"
	"github.com/heverton-dev/LegoLoop/internal/studiodiscovery"
)

// ondaDeTeste grava wave_manifest.json com os slugs e as specs de cada app.
func ondaDeTeste(t *testing.T, slugs ...string) ConfigHarness {
	t.Helper()
	raiz := t.TempDir()
	m := studiodiscovery.WaveManifest{SchemaVersion: studiodiscovery.SchemaWaveManifest}
	for i := len(slugs) - 1; i >= 0; i-- { // ordem invertida de propósito: Ordem manda
		spec := fmt.Sprintf("spec_%02d_%s.md", i+1, slugs[i])
		if err := os.WriteFile(filepath.Join(raiz, spec), []byte("# spec "+slugs[i]+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		m.Apps = append(m.Apps, studiodiscovery.AppOnda{Ordem: i + 1, Nome: "Studio " + slugs[i], Slug: "studio-" + slugs[i], ArquivoSpec: spec})
	}
	raw, _ := json.Marshal(m)
	manifesto := filepath.Join(raiz, "wave_manifest.json")
	if err := os.WriteFile(manifesto, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	bastao, mestre := filepath.Join(raiz, "bastao.md"), filepath.Join(raiz, "spec_v8.md")
	_ = os.WriteFile(bastao, []byte("# bastao\n"), 0o600)
	_ = os.WriteFile(mestre, []byte("# v8\n"), 0o600)
	return ConfigHarness{Manifesto: manifesto, Dest: t.TempDir(), Bastao: bastao, SpecMestre: mestre, DirSpecs: raiz, Porte: "micro"}
}

type registroOnda struct {
	classificados []studioarchitect.Config
	fabricados    []string
}

func depsOnda(r *registroOnda, falhaEm string) DepsHarness {
	return DepsHarness{
		Agora: func() time.Time { return time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC) },
		Classificar: func(cfg studioarchitect.Config) (studioarchitect.Classificacao, error) {
			r.classificados = append(r.classificados, cfg)
			return studioarchitect.Classificacao{Slug: cfg.Slug}, nil
		},
		Fabricar: func(_ context.Context, app AppHarness) (string, error) {
			r.fabricados = append(r.fabricados, app.Slug)
			if app.Slug == falhaEm {
				return "", errors.New("gate do architect reprovou")
			}
			zip := filepath.Join(app.Dir, "studio-"+app.Slug+".zip")
			return zip, os.WriteFile(zip, []byte("zip"), 0o600)
		},
	}
}

func lerRecibo(t *testing.T, dest string) ReciboHarness {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dest, ArquivoHarnessReceipt))
	if err != nil {
		t.Fatal(err)
	}
	var r ReciboHarness
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		t.Fatal(err)
	}
	return r
}

// AC-E03.4: um app por vez, na ordem do manifesto, e um item por app no recibo.
func TestExecutarOndaRodaUmAppPorVezEAgregaORecibo(t *testing.T) {
	cfg := ondaDeTeste(t, "agenda", "clinica", "loja")
	var r registroOnda
	rec, err := ExecutarOnda(context.Background(), cfg, depsOnda(&r, ""))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(r.fabricados, ",") != "agenda,clinica,loja" || len(r.classificados) != 3 {
		t.Fatalf("ordem do manifesto: %v", r.fabricados)
	}
	got := lerRecibo(t, cfg.Dest)
	if got.SchemaVersion != SchemaHarness || got.Status != "aprovado" || len(got.Itens) != 3 || got.CriadoEm != "2026-12-02T10:00:00Z" || rec.Status != "aprovado" {
		t.Fatalf("recibo: %+v", got)
	}
	for i, it := range got.Itens {
		if it.Status != "aprovado" || it.Motivo != "" || !strings.HasSuffix(filepath.ToSlash(it.Zip), "studio-"+r.fabricados[i]+".zip") {
			t.Fatalf("item %d: %+v", i, it)
		}
	}
}

// AC-E03.3: cada app recebe spec_app, bastao e spec_mestre no n01 do architect.
func TestExecutarOndaPassaAsTresEntradasAoArchitect(t *testing.T) {
	cfg := ondaDeTeste(t, "agenda")
	var r registroOnda
	if _, err := ExecutarOnda(context.Background(), cfg, depsOnda(&r, "")); err != nil {
		t.Fatal(err)
	}
	c := r.classificados[0]
	if c.Slug != "agenda" || string(c.Porte) != "micro" || filepath.Base(c.SpecApp) != "spec_01_agenda.md" || c.Bastao != cfg.Bastao || c.SpecMestre != cfg.SpecMestre || !strings.HasSuffix(filepath.ToSlash(c.Dest), "/agenda") {
		t.Fatalf("entradas do architect: %+v", c)
	}
}

// Um app reprovado para a onda (abort_and_pause) e registra o motivo; os demais ficam sem executar.
func TestExecutarOndaParaNoPrimeiroAppReprovado(t *testing.T) {
	cfg := ondaDeTeste(t, "agenda", "clinica", "loja")
	var r registroOnda
	rec, err := ExecutarOnda(context.Background(), cfg, depsOnda(&r, "clinica"))
	if !errors.Is(err, ErrOndaPausada) || !strings.Contains(err.Error(), "clinica") {
		t.Fatalf("esperava ErrOndaPausada citando o app: %v", err)
	}
	if strings.Join(r.fabricados, ",") != "agenda,clinica" {
		t.Fatalf("a onda para no app reprovado: %v", r.fabricados)
	}
	got := lerRecibo(t, cfg.Dest)
	if got.Status != "reprovado" || rec.Status != "reprovado" || got.Itens[0].Status != "aprovado" || got.Itens[1].Status != "reprovado" || !strings.Contains(got.Itens[1].Motivo, "gate do architect reprovou") {
		t.Fatalf("recibo: %+v", got)
	}
	if got.Itens[2].Status != "nao_executado" || !strings.Contains(got.Itens[2].Motivo, "clinica") {
		t.Fatalf("o terceiro não roda e cita o app que parou: %+v", got.Itens[2])
	}
}

// AC-E03.5: spec do app ausente reprova o app, não fabrica e não deixa porte.json.
func TestExecutarOndaComSpecAusenteNaoFabricaENaoGravaPorte(t *testing.T) {
	cfg := ondaDeTeste(t, "agenda")
	if err := os.Remove(filepath.Join(cfg.DirSpecs, "spec_01_agenda.md")); err != nil {
		t.Fatal(err)
	}
	var fabricou bool
	d := DepsHarness{Fabricar: func(context.Context, AppHarness) (string, error) { fabricou = true; return "", nil }}
	_, err := ExecutarOnda(context.Background(), cfg, d)
	if !errors.Is(err, ErrOndaPausada) || !errors.Is(err, studioarchitect.ErrInsumoAusente) || fabricou {
		t.Fatalf("spec ausente: %v fabricou=%v", err, fabricou)
	}
	if _, e := os.Stat(filepath.Join(cfg.Dest, "agenda", "porte.json")); !os.IsNotExist(e) {
		t.Fatalf("porte.json não pode existir: %v", e)
	}
	if got := lerRecibo(t, cfg.Dest); got.Itens[0].Status != "reprovado" {
		t.Fatalf("recibo: %+v", got)
	}
}

func TestExecutarOndaComClassificarRealGravaAsTresEntradasEmPorteJSON(t *testing.T) {
	cfg := ondaDeTeste(t, "agenda")
	d := DepsHarness{Fabricar: func(_ context.Context, app AppHarness) (string, error) {
		if err := studioarchitect.ValidarEntradasHarness(app.Dir); err != nil {
			return "", err
		}
		zip := filepath.Join(app.Dir, "studio-agenda.zip")
		return zip, os.WriteFile(zip, []byte("zip"), 0o600)
	}}
	if _, err := ExecutarOnda(context.Background(), cfg, d); err != nil {
		t.Fatalf("com o Classificar real: %v", err)
	}
}

func TestExecutarOndaRecusaSlugEZipInvalidos(t *testing.T) {
	cfg := ondaDeTeste(t, "minha-agenda")
	var r registroOnda
	if _, err := ExecutarOnda(context.Background(), cfg, depsOnda(&r, "")); !errors.Is(err, ErrOndaPausada) || len(r.fabricados) != 0 {
		t.Fatalf("slug com hifen não serve ao architect: %v", err)
	}
	cfg2 := ondaDeTeste(t, "agenda")
	d := depsOnda(&r, "")
	d.Fabricar = func(context.Context, AppHarness) (string, error) {
		return filepath.Join(t.TempDir(), "nao-existe.zip"), nil
	}
	if _, err := ExecutarOnda(context.Background(), cfg2, d); !errors.Is(err, ErrOndaPausada) || !strings.Contains(err.Error(), "zip") {
		t.Fatalf("zip ausente: %v", err)
	}
}

func TestExecutarOndaFalhasDeEntrada(t *testing.T) {
	cfg := ondaDeTeste(t, "agenda")
	cfg.Manifesto = filepath.Join(t.TempDir(), "nao-existe.json")
	var r registroOnda
	if _, err := ExecutarOnda(context.Background(), cfg, depsOnda(&r, "")); err == nil || errors.Is(err, ErrOndaPausada) {
		t.Fatalf("manifesto ausente: %v", err)
	}
	vazia := ondaDeTeste(t)
	if _, err := ExecutarOnda(context.Background(), vazia, depsOnda(&r, "")); err == nil {
		t.Fatal("onda sem apps deve falhar")
	}
	arq := filepath.Join(t.TempDir(), "arquivo")
	_ = os.WriteFile(arq, []byte("x"), 0o600)
	sob := ondaDeTeste(t, "agenda")
	sob.Dest = filepath.Join(arq, "dest")
	if _, err := ExecutarOnda(context.Background(), sob, depsOnda(&r, "")); err == nil {
		t.Fatal("gravar sob um arquivo deve falhar")
	}
	semDeps := ondaDeTeste(t, "agenda")
	if _, err := ExecutarOnda(context.Background(), semDeps, DepsHarness{}); err == nil {
		t.Fatal("sem Fabricar deve falhar")
	}
}

func TestExecutarOndaRespeitaContextoCancelado(t *testing.T) {
	cfg := ondaDeTeste(t, "agenda", "clinica")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var r registroOnda
	if _, err := ExecutarOnda(ctx, cfg, depsOnda(&r, "")); !errors.Is(err, ErrOndaPausada) || len(r.fabricados) != 0 {
		t.Fatalf("contexto cancelado pausa a onda: %v %v", err, r.fabricados)
	}
}

func gitTeste(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v em %s: %v\n%s", args, dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

func validarRepoGitWorktree(t *testing.T, dir string) {
	t.Helper()
	top := gitTeste(t, dir, "rev-parse", "--show-toplevel")
	a, errA := os.Stat(filepath.FromSlash(top))
	b, errB := os.Stat(dir)
	if errA != nil || errB != nil || !os.SameFile(a, b) {
		t.Fatalf("workdir %q não é a raiz git (%q)", dir, top)
	}
	_ = gitTeste(t, dir, "rev-parse", "--verify", "HEAD")
	wt := filepath.Join(t.TempDir(), "wt")
	_ = gitTeste(t, dir, "worktree", "add", "--detach", wt, "HEAD")
	_ = gitTeste(t, dir, "worktree", "remove", "--force", wt)
}

func TestExecutarOndaInicializaRepoGitComHEADNaPastaDoApp(t *testing.T) {
	t.Run("fora de repo pai", func(t *testing.T) {
		cfg := ondaDeTeste(t, "agenda")
		var r registroOnda
		d := depsOnda(&r, "")
		baseFab := d.Fabricar
		d.Fabricar = func(ctx context.Context, app AppHarness) (string, error) {
			validarRepoGitWorktree(t, app.Dir)
			return baseFab(ctx, app)
		}
		if _, err := ExecutarOnda(context.Background(), cfg, d); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("dentro de repo pai", func(t *testing.T) {
		pai := t.TempDir()
		_ = gitTeste(t, pai, "init", "-q")
		cfg := ondaDeTeste(t, "agenda")
		cfg.Dest = filepath.Join(pai, "harness_out")
		var r registroOnda
		d := depsOnda(&r, "")
		baseFab := d.Fabricar
		d.Fabricar = func(ctx context.Context, app AppHarness) (string, error) {
			validarRepoGitWorktree(t, app.Dir)
			return baseFab(ctx, app)
		}
		if _, err := ExecutarOnda(context.Background(), cfg, d); err != nil {
			t.Fatal(err)
		}
	})
}

func TestExecutarOndaIdempotenteQuandoPastaJaERepoGit(t *testing.T) {
	cfg := ondaDeTeste(t, "agenda")
	var r registroOnda
	if _, err := ExecutarOnda(context.Background(), cfg, depsOnda(&r, "")); err != nil {
		t.Fatal(err)
	}
	dirApp := filepath.Join(cfg.Dest, "agenda")
	head1 := gitTeste(t, dirApp, "rev-parse", "--verify", "HEAD")
	if _, err := ExecutarOnda(context.Background(), cfg, depsOnda(&r, "")); err != nil {
		t.Fatal(err)
	}
	head2 := gitTeste(t, dirApp, "rev-parse", "--verify", "HEAD")
	if head1 != head2 {
		t.Fatalf("HEAD mudou na reexecução: %s != %s", head1, head2)
	}
}
