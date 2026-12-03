package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/studioarchitect"
)

// usoStudioArchitect monta a ajuda. Os valores de porte vêm das constantes do motor.
func usoStudioArchitect() string {
	portes := strings.Join([]string{
		string(studioarchitect.PorteMicro), string(studioarchitect.PorteMedio), string(studioarchitect.PorteMacro),
	}, "|")
	return fmt.Sprintf(`uso: legoloop studio-architect <subcomando> [opções]

Subcomandos (um por nó do Processo legoloop-studio-architect):
  classificar    n01: grava porte.json           --slug PALAVRA --porte %s [--legado] [--edge] [--spec-app ARQ] [--bastao ARQ]
  especificacao  gate do n02: confere especificacao.md e a aprovação em especificacao.json  [--legado]
  fundacao       n03: grava o aprovo do operador e cria os templates e internal/platform/  --slug PALAVRA [--aprovado-por OPERADOR] [--dominio-base DOMINIO] [--force] [--legado]
  fatia          gate do n04: go vet, go test -race e arch_test de uma fatia  --fatia NOME
  gate           n05: Quality Gate  --slug PALAVRA [--sem-vuln MOTIVO] [--sem-visual MOTIVO] [--empacotar]
  empacotar      n05: grava studio-<slug>.zip  --slug PALAVRA

Todos aceitam --dest DIR ou --onda NOME (com --slug), dentro de projetos/studio-apps, e --json.
Saída 0 = ok, 1 = reprovado ou falha, 2 = uso incorreto.
`, portes)
}

// saEntrada reúne o que os subcomandos leem das flags.
type saEntrada struct {
	onda   string
	cfg    studioarchitect.Config
	emJSON bool
}

func cmdStudioArchitect(ctx context.Context, args []string, d Deps) int {
	if len(args) == 0 {
		fmt.Fprint(d.Stderr, usoStudioArchitect())
		return 2
	}
	resto := args[1:]
	switch args[0] {
	case "classificar":
		return saClassificar(resto, d)
	case "especificacao":
		return saEspecificacao(resto, d)
	case "fundacao":
		return saFundacao(resto, d)
	case "fatia":
		return saFatia(ctx, resto, d)
	case "gate":
		return saGate(ctx, resto, d)
	case "empacotar":
		return saEmpacotar(resto, d)
	}
	fmt.Fprintf(d.Stderr, "studio-architect: subcomando desconhecido %q\n%s", args[0], usoStudioArchitect())
	return 2
}

// saNovoFlagSet cria o conjunto de flags com as opções comuns --dest e --json.
func saNovoFlagSet(nome string, d Deps, e *saEntrada) *flag.FlagSet {
	fs := flag.NewFlagSet("studio-architect "+nome, flag.ContinueOnError)
	fs.SetOutput(d.Stderr)
	fs.Usage = func() { fmt.Fprint(d.Stderr, usoStudioArchitect()) }
	fs.StringVar(&e.cfg.Dest, "dest", "", "pasta do projeto (padrão: --onda e --slug)")
	fs.StringVar(&e.onda, "onda", "", "nome da onda: os artefatos ficam em projetos/studio-apps/<onda>/<nó>")
	fs.BoolVar(&e.emJSON, "json", false, "saída em JSON")
	return fs
}

// saDeps traduz a injeção de teste da CLI para a do motor (nil usa o ambiente real).
func saDeps(d Deps) studioarchitect.Deps {
	if d.Architect != nil {
		return *d.Architect
	}
	return studioarchitect.Deps{}
}

// saEmitir escreve o resultado em JSON ou em texto.
func saEmitir(d Deps, emJSON bool, v any, texto string) int {
	if !emJSON {
		fmt.Fprintln(d.Stdout, texto)
		return 0
	}
	enc := json.NewEncoder(d.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fmt.Fprintf(d.Stderr, "studio-architect: %v\n", err)
		return 1
	}
	return 0
}

// saErro escreve o erro e devolve 2 para entrada inválida ou 1 para o resto.
func saErro(d Deps, err error) int {
	fmt.Fprintf(d.Stderr, "studio-architect: %v\n", err)
	for _, alvo := range []error{studioarchitect.ErrPorteInvalido, studioarchitect.ErrSlugInvalido, studioarchitect.ErrDominioInvalido, studioarchitect.ErrFatiaInvalida, studioarchitect.ErrInsumoAusente} {
		if errors.Is(err, alvo) {
			return 2
		}
	}
	return 1
}

// resumoChecks lista o título e cada check que não está aprovado.
func resumoChecks(titulo, status string, checks []studioarchitect.Check) string {
	var b strings.Builder
	fmt.Fprintf(&b, "studio-architect %s: %s", titulo, status)
	for _, c := range checks {
		if c.Status != "aprovado" {
			fmt.Fprintf(&b, "\n  %s %s %s", c.ID, c.Status, c.Detalhe)
		}
	}
	return b.String()
}

func saClassificar(args []string, d Deps) int {
	var e saEntrada
	var porte string
	fs := saNovoFlagSet("classificar", d, &e)
	fs.StringVar(&e.cfg.Slug, "slug", "", "palavra do app, em minúscula")
	fs.StringVar(&porte, "porte", "", "porte do app")
	fs.BoolVar(&e.cfg.Legado, "legado", false, "refatoração de sistema legado")
	fs.BoolVar(&e.cfg.Edge, "edge", false, "app PWA de mobilidade, hardware local ou offline")
	fs.StringVar(&e.cfg.SpecApp, "spec-app", "", "spec do app (spec_NN_*.md); grava caminho e SHA-256 em porte.json")
	fs.StringVar(&e.cfg.Bastao, "bastao", "", "bastão do app; grava caminho e SHA-256 em porte.json")
	fs.StringVar(&e.cfg.SpecMestre, "spec-mestre", "", "spec mestre (v8); grava caminho e SHA-256 em porte.json")
	if !e.analisar(fs, args, d) {
		return 2
	}
	e.cfg.Porte = studioarchitect.Porte(porte)
	c, err := studioarchitect.Classificar(e.cfg)
	if err != nil {
		return saErro(d, err)
	}
	return saEmitir(d, e.emJSON, c, fmt.Sprintf("studio-architect classificar: %s porte=%s tier=%d motor=%s", c.Slug, c.Porte, c.Tier, c.Motor))
}

func saEspecificacao(args []string, d Deps) int {
	var e saEntrada
	fs := saNovoFlagSet("especificacao", d, &e)
	fs.BoolVar(&e.cfg.Legado, "legado", false, "exige a Matriz de Rastreabilidade")
	harness := fs.Bool("harness", false, "modo harness: exige spec_app, bastao e spec_mestre em porte.json, com SHA-256 que confere")
	semAprovo := fs.Bool("sem-aprovo", false, "confere só a estrutura de especificacao.md (verificação do n02; o aprovo do operador entra no n03)")
	if !e.analisar(fs, args, d) {
		return 2
	}
	if *harness {
		if err := studioarchitect.ValidarEntradasHarness(e.cfg.Dest); err != nil {
			return saErro(d, err)
		}
	}
	if err := studioarchitect.ValidarEspecificacao(e.cfg.Dest, e.cfg.Legado); err != nil {
		return saErro(d, err)
	}
	if *semAprovo {
		return saEmitir(d, e.emJSON, map[string]bool{"valida": true}, "studio-architect especificacao: estrutura válida")
	}
	if err := studioarchitect.VerificarAprovacao(e.cfg.Dest); err != nil {
		return saErro(d, err)
	}
	return saEmitir(d, e.emJSON, map[string]bool{"valida": true, "aprovada": true}, "studio-architect especificacao: válida e aprovada")
}

func saFundacao(args []string, d Deps) int {
	var e saEntrada
	fs := saNovoFlagSet("fundacao", d, &e)
	fs.StringVar(&e.cfg.Slug, "slug", "", "palavra do app, em minúscula")
	fs.StringVar(&e.cfg.Dominio, "dominio-base", "", "domínio base que substitui o do template")
	fs.BoolVar(&e.cfg.Force, "force", false, "sobrescreve arquivos existentes")
	fs.BoolVar(&e.cfg.Legado, "legado", false, "exige a Matriz de Rastreabilidade")
	aprovadoPor := fs.String("aprovado-por", "", "operador que aprovou a especificação: grava o aprovo em especificacao.json (o n02 usa modelo e não aprova)")
	if !e.analisar(fs, args, d) {
		return 2
	}
	if err := studioarchitect.ValidarEspecificacao(e.cfg.Dest, e.cfg.Legado); err != nil {
		return saErro(d, err)
	}
	if strings.TrimSpace(*aprovadoPor) != "" {
		if err := studioarchitect.GravarAprovacao(e.cfg.Dest, *aprovadoPor, time.Now); err != nil {
			return saErro(d, err)
		}
	}
	f, err := studioarchitect.Fundar(e.cfg)
	if err != nil {
		return saErro(d, err)
	}
	return saEmitir(d, e.emJSON, f, fmt.Sprintf("studio-architect fundacao: %d arquivos em %s", len(f.Arquivos), e.cfg.Dest))
}

func saFatia(ctx context.Context, args []string, d Deps) int {
	var e saEntrada
	var fatia string
	fs := saNovoFlagSet("fatia", d, &e)
	fs.StringVar(&fatia, "fatia", "", "nome da fatia em internal/<nome>")
	if !e.analisar(fs, args, d) {
		return 2
	}
	reg, err := studioarchitect.ValidarFatia(ctx, e.cfg.Dest, fatia, saDeps(d))
	if err != nil && !errors.Is(err, studioarchitect.ErrFatiaReprovada) {
		return saErro(d, err)
	}
	code := saEmitir(d, e.emJSON, reg, resumoChecks("fatia "+reg.Dominio, reg.Status, reg.Checks))
	if err != nil {
		fmt.Fprintf(d.Stderr, "studio-architect: %v\n", err)
		return 1
	}
	return code
}

func saGate(ctx context.Context, args []string, d Deps) int {
	var e saEntrada
	var op studioarchitect.OpcoesGate
	var empacotar bool
	fs := saNovoFlagSet("gate", d, &e)
	fs.StringVar(&e.cfg.Slug, "slug", "", "palavra do app, em minúscula")
	fs.StringVar(&op.SemVuln, "sem-vuln", "", "motivo para dispensar o govulncheck ausente")
	fs.StringVar(&op.SemVisual, "sem-visual", "", "motivo para dispensar a validação visual")
	fs.BoolVar(&op.ComVisual, "com-visual", false, "executa web-qa antes do gate para gerar visual.json")
	fs.BoolVar(&empacotar, "empacotar", false, "grava studio-<slug>.zip se o gate aprovar")
	if !e.analisar(fs, args, d) {
		return 2
	}
	res, err := studioarchitect.RodarGate(ctx, e.cfg, op, saDeps(d))
	if err != nil && !errors.Is(err, studioarchitect.ErrGateReprovado) {
		return saErro(d, err)
	}
	if err == nil && empacotar {
		nome, perr := studioarchitect.Empacotar(e.cfg)
		if perr != nil {
			return saErro(d, perr)
		}
		res.Pacote = nome
	}
	code := saEmitir(d, e.emJSON, res, resumoChecks("gate", res.Status, res.Checks))
	if err != nil {
		fmt.Fprintf(d.Stderr, "studio-architect: %v\n", err)
		return 1
	}
	return code
}

func saEmpacotar(args []string, d Deps) int {
	var e saEntrada
	fs := saNovoFlagSet("empacotar", d, &e)
	fs.StringVar(&e.cfg.Slug, "slug", "", "palavra do app, em minúscula")
	if !e.analisar(fs, args, d) {
		return 2
	}
	nome, err := studioarchitect.Empacotar(e.cfg)
	if err != nil {
		return saErro(d, err)
	}
	return saEmitir(d, e.emJSON, map[string]string{"pacote": nome}, "studio-architect empacotar: "+nome)
}

// analisar lê as flags e fecha a pasta do projeto: --dest explícito, ou --onda com --slug
// (projetos/studio-apps/<onda>/n02_studio_architect/studio-<slug>). Nada grava na raiz do repositório.
func (e *saEntrada) analisar(fs *flag.FlagSet, args []string, d Deps) bool {
	if fs.Parse(args) != nil {
		return false
	}
	no := "n02_studio_architect"
	derivado := strings.TrimSpace(e.cfg.Dest) == "" && ondaValida(e.onda) && e.cfg.Slug != ""
	if derivado {
		e.cfg.Dest = filepath.Join(dirDaOnda(e.onda, no), "studio-"+e.cfg.Slug)
	}
	dest, ok := destinoSeguro(d, "studio-architect", e.cfg.Dest, e.onda, no)
	e.cfg.Dest = dest
	if ok && derivado {
		if err := os.MkdirAll(dest, 0o755); err != nil {
			fmt.Fprintf(d.Stderr, "studio-architect: não criou %s: %v\n", dest, err)
			return false
		}
	}
	return ok
}
