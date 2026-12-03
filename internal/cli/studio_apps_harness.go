package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/studioapps"
)

// studioAppsHarness roda os apps da onda, um por vez, no Processo legoloop-studio-architect e grava
// HARNESS_RECEIPT.json. O primeiro app reprovado pausa a onda e o comando sai com 1.
func studioAppsHarness(ctx context.Context, args []string, d Deps) int {
	cfg, op, ok := flagsDoHarness(args, d)
	if !ok {
		return 2
	}
	deps := studioapps.DepsHarness{}
	if d.Harness != nil {
		deps = *d.Harness
	}
	if deps.Fabricar == nil {
		aprovar, code := aprovacaoDoLote(d, op.aprovarSpecs, stdinPodePerguntar(d.Stdin))
		if code != 0 {
			fmt.Fprintf(d.Stderr, "Comando: legoloop studio-apps harness %s\n", strings.Join(args, " "))
			return code
		}
		if !aprovar {
			fmt.Fprintln(d.Stdout, "cancelado: o operador não aprovou as especificações; nenhum app foi fabricado")
			return 0
		}
		deps.Fabricar = fabricarComArchitect(d, op, exeAtual(), nil)
	}
	rec, err := studioapps.ExecutarOnda(ctx, cfg, deps)
	if err != nil {
		fmt.Fprintf(d.Stderr, "studio-apps harness: %v\n", err)
		return 1
	}
	fmt.Fprintf(d.Stdout, "%s gravado em %s: %d apps aprovados\n", studioapps.ArquivoHarnessReceipt, cfg.Dest, len(rec.Itens))
	return 0
}

// flagsDoHarness lê as flags do comando. Sem --bastao ou com flag desconhecida, devolve ok falso (exit 2).
func flagsDoHarness(args []string, d Deps) (studioapps.ConfigHarness, opcoesHarness, bool) {
	fs := newFlags("studio-apps harness", d)
	manifesto := fs.String("manifesto", "", "wave_manifest.json da onda (padrão: n01_studio_discovery da --onda)")
	dest := fs.String("dest", "", "pasta do recibo e dos apps (padrão: n02_studio_architect da --onda)")
	onda := fs.String("onda", "", "nome da onda: os artefatos ficam em projetos/studio-apps/<onda>/<nó>")
	bastao := fs.String("bastao", "", "bastão do agente (obrigatório)")
	mestre := fs.String("mestre", mestrePadrao, "spec mestre (v8)")
	specs := fs.String("specs", "", "pasta das specs dos apps com caminho relativo (padrão: pasta do manifesto)")
	porte := fs.String("porte", "micro", "porte do architect para todos os apps da onda")
	timeout := fs.Duration("timeout", time.Hour, "tempo limite por app")
	aprovar := fs.Bool("aprovar-specs", false, "o operador já aprovou as especificações de todos os apps: o architect roda sem Stop-Gate")
	refazer := fs.Bool("refazer", false, "roda todos os apps de novo (padrão: app aprovado com o zip intacto é retomado, sem novo gasto)")
	semVuln := fs.String("sem-vuln", "", "motivo para dispensar govulncheck quando ausente")
	semVisual := fs.String("sem-visual", "", "motivo para dispensar validação visual no harness")
	if fs.Parse(args) != nil {
		return studioapps.ConfigHarness{}, opcoesHarness{}, false
	}
	destino, ok := destinoSeguro(d, "studio-apps harness", *dest, *onda, "n02_studio_architect")
	if !ok {
		return studioapps.ConfigHarness{}, opcoesHarness{}, false
	}
	if strings.TrimSpace(*manifesto) == "" {
		*manifesto = filepath.Join(dirDaOnda(*onda, "n01_studio_discovery"), "wave_manifest.json")
	}
	if strings.TrimSpace(*bastao) == "" {
		fmt.Fprintln(d.Stderr, "studio-apps harness: informe --bastao")
		return studioapps.ConfigHarness{}, opcoesHarness{}, false
	}
	base := *specs
	if base == "" {
		base = filepath.Dir(*manifesto)
	}
	op := resolverOpcoesHarness(*timeout, *aprovar, *semVuln, *semVisual)
	return studioapps.ConfigHarness{Manifesto: *manifesto, Dest: destino, Bastao: abs(*bastao), SpecMestre: abs(*mestre), DirSpecs: abs(base), Porte: *porte, Refazer: *refazer}, op, true
}

func resolverOpcoesHarness(timeout time.Duration, aprovar bool, semVuln, semVisual string) opcoesHarness {
	return opcoesHarness{
		timeout:      timeout,
		aprovarSpecs: aprovar,
		semVuln:      strings.TrimSpace(semVuln),
		semVisual:    strings.TrimSpace(semVisual),
	}
}

// exeAtual devolve o executável do legoloop em uso, com o nome de chamada como alternativa.
func exeAtual() string { return exeDe(os.Executable, os.Args[0]) }

// exeDe devolve o resultado de f ou, se f falha, o nome alternativo.
func exeDe(f func() (string, error), alternativo string) string {
	if e, err := f(); err == nil {
		return e
	}
	return alternativo
}

// abs devolve o caminho absoluto; sem ele o nó n01 do architect não acharia o arquivo no --workdir.
func abs(p string) string { return absDe(filepath.Abs, p) }

// absDe devolve f(p) ou, se f falha, o próprio p.
func absDe(f func(string) (string, error), p string) string {
	if a, err := f(p); err == nil {
		return a
	}
	return p
}

// argsDoArchitect monta os argumentos do `legoloop exec`. O architect não tem Stop-Gate: o n02 usa modelo e o
// aprovo do operador entra no n03 pela variável APROVADO_POR, que só vai com o aceite do operador (aprovar).
func argsDoArchitect(app studioapps.AppHarness, porte string, op opcoesHarness) []string {
	args := []string{"exec", "legoloop-studio-architect", "--workdir", app.Dir,
		"--var", "SLUG=" + app.Slug, "--var", "PORTE=" + porte, "--var", "LEGADO=false",
		"--var", "SPEC_APP=" + abs(app.SpecApp), "--var", "BASTAO=" + abs(app.Bastao), "--var", "SPEC_MESTRE=" + abs(app.Mestre),
		"--var", "DOMINIO_BASE=", "--var", "SEM_VULN=" + op.semVuln, "--var", "SEM_VISUAL=" + op.semVisual, "--allow-scripts", "--allow-unit-no"}
	if op.aprovarSpecs {
		args = append(args, "--var", "APROVADO_POR=operador")
	}
	return args
}

// rodarArchitect executa o Processo e devolve o caminho do zip que o n05 grava na pasta do app.
func rodarArchitect(ctx context.Context, exe string, prefixo []string, app studioapps.AppHarness, d Deps, op opcoesHarness) (string, error) {
	cmd := exec.CommandContext(ctx, exe, append(append([]string{}, prefixo...), argsDoArchitect(app, app.Porte, op)...)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = d.Stdin, d.Stdout, d.Stderr
	if os.Getenv("LEGOLOOP_ROOT") == "" {
		if cwd, err := os.Getwd(); err == nil {
			cmd.Env = append(os.Environ(), "LEGOLOOP_ROOT="+cwd)
		}
	}
	if err := cmd.Run(); err != nil {
		var saida *exec.ExitError
		if errors.As(err, &saida) {
			return "", fmt.Errorf("architect saiu com exit %d", saida.ExitCode())
		}
		return "", err
	}
	return filepath.Join(app.Dir, "studio-"+app.Slug+".zip"), nil
}

// fabricarComArchitect roda `legoloop exec legoloop-studio-architect` no app com o executável exe.
// Prefixo entra antes dos argumentos (os testes usam para chamar o processo auxiliar).
func fabricarComArchitect(d Deps, op opcoesHarness, exe string, prefixo []string) func(context.Context, studioapps.AppHarness) (string, error) {
	return func(ctx context.Context, app studioapps.AppHarness) (string, error) {
		ctx, cancel := context.WithTimeout(ctx, op.timeout)
		defer cancel()
		return rodarArchitect(ctx, exe, prefixo, app, d, op)
	}
}
