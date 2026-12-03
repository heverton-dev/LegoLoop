package studioapps

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/studioarchitect"
	"github.com/heverton-dev/LegoLoop/internal/studiodiscovery"
)

// ArquivoHarnessReceipt e SchemaHarness descrevem o recibo agregado da onda no modo harness.
const (
	ArquivoHarnessReceipt = "HARNESS_RECEIPT.json"
	SchemaHarness         = "harness_receipt.v1"
)

// ErrOndaPausada indica que um app reprovou e a onda parou (rollback_on_failure: abort_and_pause).
var ErrOndaPausada = errors.New("studioapps: onda pausada")

// ItemHarness é o resultado de um app. Status: aprovado, reprovado ou nao_executado.
type ItemHarness struct {
	Slug   string `json:"slug"`
	Status string `json:"status"`
	Zip    string `json:"zip,omitempty"`
	Motivo string `json:"motivo,omitempty"`
	// SHA256 é o hash do zip aprovado: a retomada só reaproveita o app se o zip continuar igual.
	SHA256 string `json:"sha256,omitempty"`
	// Retomado marca o app reaproveitado de uma rodada anterior, sem nova chamada ao architect.
	Retomado bool `json:"retomado,omitempty"`
}

// ReciboHarness agrega um item por app da onda.
type ReciboHarness struct {
	SchemaVersion string        `json:"schema_version"`
	Status        string        `json:"status"` // aprovado | reprovado
	Itens         []ItemHarness `json:"itens"`
	CriadoEm      string        `json:"criado_em"`
}

// ConfigHarness reune a entrada de ExecutarOnda.
type ConfigHarness struct {
	Manifesto  string // wave_manifest.json
	Dest       string // recebe HARNESS_RECEIPT.json e uma pasta por app
	Bastao     string
	SpecMestre string // spec v8
	DirSpecs   string // base das specs dos apps com caminho relativo
	Porte      string // porte do architect; vazio usa micro
	// Refazer ignora a retomada e roda todos os apps de novo. Por padrão, app aprovado com o zip intacto é reaproveitado.
	Refazer bool
}

// AppHarness descreve a execução de um app no architect.
type AppHarness struct {
	Slug, Nome, Dir         string
	SpecApp, Bastao, Mestre string
	Porte                   string
}

// DepsHarness reune as bordas de ExecutarOnda. Classificar nulo usa o n01 real do architect.
// Fabricar roda o Processo do architect no app e devolve o caminho do zip.
type DepsHarness struct {
	Classificar func(studioarchitect.Config) (studioarchitect.Classificacao, error)
	Fabricar    func(ctx context.Context, app AppHarness) (zip string, err error)
	Agora       func() time.Time
}

// ExecutarOnda roda os apps de wave_manifest.json em sequência, um por vez, e grava HARNESS_RECEIPT.json
// com um item por app. O primeiro app reprovado pausa a onda: os demais ficam nao_executado.
func ExecutarOnda(ctx context.Context, cfg ConfigHarness, d DepsHarness) (ReciboHarness, error) {
	if d.Fabricar == nil {
		return ReciboHarness{}, errors.New("studioapps: sem executor do architect (Fabricar)")
	}
	if d.Classificar == nil {
		d.Classificar = studioarchitect.Classificar
	}
	if d.Agora == nil {
		d.Agora = time.Now
	}
	apps, err := appsDaOnda(cfg.Manifesto)
	if err != nil {
		return ReciboHarness{}, err
	}
	rec := ReciboHarness{SchemaVersion: SchemaHarness, Status: "aprovado", CriadoEm: d.Agora().UTC().Format(time.RFC3339)}
	parou, causa := percorrerOnda(ctx, cfg, d, apps, aprovadosAnteriores(cfg), &rec)
	if err := gravarJSON(cfg.Dest, ArquivoHarnessReceipt, rec); err != nil {
		return rec, err
	}
	if causa != nil {
		return rec, fmt.Errorf("%w: %s: %w", ErrOndaPausada, parou, causa)
	}
	return rec, nil
}

// appsDaOnda lê o manifesto e devolve os apps na ordem do campo Ordem.
func appsDaOnda(manifesto string) ([]studiodiscovery.AppOnda, error) {
	m, err := studiodiscovery.CarregarManifestoOnda(manifesto)
	if err != nil {
		return nil, err
	}
	if len(m.Apps) == 0 {
		return nil, fmt.Errorf("studioapps: %s sem apps", manifesto)
	}
	apps := append([]studiodiscovery.AppOnda(nil), m.Apps...)
	sort.SliceStable(apps, func(i, j int) bool { return apps[i].Ordem < apps[j].Ordem })
	return apps, nil
}

// percorrerOnda roda um app por vez. No primeiro que reprova, devolve o slug e a causa; os demais
// entram como nao_executado.
func percorrerOnda(ctx context.Context, cfg ConfigHarness, d DepsHarness, apps []studiodiscovery.AppOnda, anteriores map[string]ItemHarness, rec *ReciboHarness) (string, error) {
	var parou string
	var causa error
	for _, a := range apps {
		if parou != "" {
			rec.Itens = append(rec.Itens, ItemHarness{Slug: a.Slug, Status: "nao_executado", Motivo: "onda pausada: " + parou + " reprovou"})
			continue
		}
		if prev, ok := anteriores[a.Slug]; ok {
			prev.Retomado = true
			rec.Itens = append(rec.Itens, prev)
			continue
		}
		item, err := fabricarApp(ctx, cfg, d, a)
		rec.Itens = append(rec.Itens, item)
		if err != nil {
			parou, causa, rec.Status = a.Slug, err, "reprovado"
		}
	}
	return parou, causa
}

func slugDoArchitect(slug string) (string, bool) {
	s := strings.TrimPrefix(slug, "studio-")
	return s, regexp.MustCompile(`^[a-z]+$`).MatchString(s)
}

// fabricarApp prepara a pasta do app, grava as três entradas em porte.json (n01) e roda o architect.
func fabricarApp(ctx context.Context, cfg ConfigHarness, d DepsHarness, a studiodiscovery.AppOnda) (ItemHarness, error) {
	item := ItemHarness{Slug: a.Slug, Status: "reprovado"}
	app, err := prepararApp(ctx, cfg, d, a)
	if err == nil {
		var zip string
		if zip, err = d.Fabricar(ctx, app); err == nil {
			if _, errZip := os.Stat(zip); errZip != nil {
				err = fmt.Errorf("zip do app ausente: %s", zip)
			} else if hash, errHash := hashDoArquivo(zip); errHash != nil {
				err = errHash
			} else {
				item.Status, item.Zip, item.SHA256 = "aprovado", filepath.ToSlash(zip), hash
			}
		}
	}
	if err != nil {
		item.Motivo = err.Error()
	}
	return item, err
}

// prepararApp valida o slug, cria a pasta, assegura repo git e roda o n01 (Classificar) com spec_app, bastao e spec_mestre.
func prepararApp(ctx context.Context, cfg ConfigHarness, d DepsHarness, a studiodiscovery.AppOnda) (AppHarness, error) {
	if err := ctx.Err(); err != nil {
		return AppHarness{}, err
	}
	slug, ok := slugDoArchitect(a.Slug)
	if !ok {
		return AppHarness{}, fmt.Errorf("slug %q não serve ao architect (uma palavra de a a z)", a.Slug)
	}
	dir := filepath.Join(cfg.Dest, slug)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return AppHarness{}, err
	}
	if err := limparPastaSemGit(dir); err != nil {
		return AppHarness{}, err
	}
	if err := garantirRepoGit(ctx, dir); err != nil {
		return AppHarness{}, err
	}
	spec := a.ArquivoSpec
	if !filepath.IsAbs(spec) && cfg.DirSpecs != "" {
		spec = filepath.Join(cfg.DirSpecs, spec)
	}
	porte := studioarchitect.Porte(cfg.Porte)
	if porte == "" {
		porte = studioarchitect.PorteMicro
	}
	if _, err := d.Classificar(studioarchitect.Config{Slug: slug, Porte: porte, SpecApp: spec, Bastao: cfg.Bastao, SpecMestre: cfg.SpecMestre, Dest: dir}); err != nil {
		return AppHarness{}, err
	}
	return AppHarness{Slug: slug, Nome: a.Nome, Dir: dir, SpecApp: spec, Bastao: cfg.Bastao, Mestre: cfg.SpecMestre, Porte: string(porte)}, nil
}

// limparPastaSemGit remove artefatos parciais de tentativas anteriores sem apagar o .git.
func limparPastaSemGit(dir string) error {
	entradas, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entradas {
		if e.Name() == ".git" {
			continue
		}
		if err := os.RemoveAll(filepath.Join(dir, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

// garantirRepoGit assegura que dir seja a raiz de um repositório git com HEAD válido para a worktree do Orchestrix.
func garantirRepoGit(ctx context.Context, dir string) error {
	if _, err := os.Stat(filepath.Join(dir, ".git")); errors.Is(err, os.ErrNotExist) {
		if err := rodarGit(ctx, dir, "init", "-q"); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	if rodarGit(ctx, dir, "rev-parse", "--verify", "HEAD") != nil {
		return rodarGit(ctx, dir, "-c", "user.name=LegoLoop", "-c", "user.email=legoloop@local", "-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", "init")
	}
	return nil
}

// rodarGit executa git em dir isolado de hooks e configurações globais do usuário.
func rodarGit(ctx context.Context, dir string, args ...string) error {
	full := append([]string{"-c", "core.hooksPath=" + os.DevNull, "-c", "core.fsmonitor=false"}, args...)
	cmd := exec.CommandContext(ctx, "git", full...)
	cmd.Dir = dir
	cmd.Env = envGitLimpo()
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("studioapps: git %s: %w: %s", args[0], err, strings.TrimSpace(string(out)))
	}
	return nil
}

// envGitLimpo devolve o ambiente sem variáveis que desviem o repositório de cmd.Dir.
func envGitLimpo() []string {
	env := make([]string, 0, len(os.Environ())+2)
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		u := strings.ToUpper(k)
		if u == "GIT_DIR" || u == "GIT_WORK_TREE" || u == "GIT_INDEX_FILE" {
			continue
		}
		env = append(env, kv)
	}
	return append(env, "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
}

// gravarJSON grava v em dest/nome como JSON indentado, de forma atômica (temporário e Rename).
func gravarJSON(dest, nome string, v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dest, ".tmp-harness-*")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(append(raw, '\n')); err != nil {
		return errors.Join(err, tmp.Close(), os.Remove(tmp.Name()))
	}
	if err := tmp.Close(); err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	if err := os.Rename(tmp.Name(), filepath.Join(dest, nome)); err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	return nil
}
