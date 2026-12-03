package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/studioarchitect"
	"github.com/heverton-dev/LegoLoop/internal/studiocaderno"
)

const (
	timeoutCaderno = 15 * time.Minute
	reciboCaderno  = "CADERNO_RECEIPT.json"
)

const usoStudioCaderno = `uso: legoloop studio-caderno <gerar|validar> --slug SLUG [--onda NOME | --dest DIR] [opções]

Auditoria de pré-produção do macroprocesso legoloop-studio-apps (AC-REA-005 e AC-SEP-001).
Roda depois das três auditorias e antes do deploy: o caderno descreve o pacote que vai para produção.
Gera docs/caderno-auditoria.html dentro da pasta do app, com prints reais em Chrome headless (1280px e 390px),
métricas medidas, painel de auditoria e a aba Plano & Prompt. Só grava o caderno depois de validar o contrato.

Subcomandos:
  gerar     sobe o app, tira os prints, grava o caderno e o recibo CADERNO_RECEIPT.json
  validar   confere o caderno que já existe em docs/caderno-auditoria.html

Opções:
  --slug SLUG      Palavra do app
  --onda NOME      Onda: a pasta do app e a dos recibos vêm de projetos/studio-apps/<onda>
  --dest DIR       Pasta do app (padrão: a do app na onda)
  --recibos DIR    Pasta do recibo (padrão: a de recibos da onda, ou <dest>/auditoria)
  --rodada rN      Força a rodada (padrão: a seguinte à do caderno anterior; a primeira é r1)
  --json           Saída em JSON
`

type flagsCaderno struct {
	slug, onda, dest, recibos, rodada string
	emJSON                            bool
}

// reciboDoCaderno é o CADERNO_RECEIPT.json: o resultado da geração mais a identidade do app.
type reciboDoCaderno struct {
	Slug string `json:"slug"`
	Onda string `json:"onda,omitempty"`
	studiocaderno.Resultado
}

func cmdStudioCaderno(ctx context.Context, args []string, d Deps) int {
	if len(args) == 0 || (args[0] != "gerar" && args[0] != "validar") {
		fmt.Fprint(d.Stderr, usoStudioCaderno)
		return 2
	}
	f, ok := parseFlagsCaderno(args[0], args[1:], d)
	if !ok {
		return 2
	}
	if args[0] == "validar" {
		return validarCaderno(f, d)
	}
	return gerarCaderno(ctx, f, d)
}

func parseFlagsCaderno(sub string, args []string, d Deps) (flagsCaderno, bool) {
	rotulo := "studio-caderno " + sub
	var f flagsCaderno
	fs := flag.NewFlagSet(rotulo, flag.ContinueOnError)
	fs.SetOutput(d.Stderr)
	fs.Usage = func() { fmt.Fprint(d.Stderr, usoStudioCaderno) }
	fs.StringVar(&f.slug, "slug", "", "palavra do app")
	fs.StringVar(&f.onda, "onda", "", "nome da onda")
	fs.StringVar(&f.dest, "dest", "", "pasta do app")
	fs.StringVar(&f.recibos, "recibos", "", "pasta do recibo")
	fs.StringVar(&f.rodada, "rodada", "", "rodada (r1, r2, ...)")
	fs.BoolVar(&f.emJSON, "json", false, "saída JSON")
	if err := fs.Parse(args); err != nil {
		return f, false
	}
	if !regexp.MustCompile(`^[a-z][a-z0-9-]*$`).MatchString(f.slug) {
		fmt.Fprintln(d.Stderr, rotulo+": informe --slug com letras minúsculas, números e hífen")
		return f, false
	}
	return f, resolverPastasDoCaderno(rotulo, &f, d)
}

// resolverPastasDoCaderno fecha a pasta do app e a dos recibos dentro da pasta única de artefatos.
func resolverPastasDoCaderno(rotulo string, f *flagsCaderno, d Deps) bool {
	if strings.TrimSpace(f.dest) == "" && ondaValida(f.onda) {
		f.dest = appDaOndaParaCaderno(f.onda, f.slug)
	}
	dest, ok := destinoSeguro(d, rotulo, f.dest, f.onda, "n02_studio_architect")
	if !ok {
		return false
	}
	f.dest = dest
	if strings.TrimSpace(f.recibos) == "" {
		f.recibos = filepath.Join(dest, "auditoria")
		if ondaValida(f.onda) {
			f.recibos = recibosDaOnda(f.onda, f.slug)
		}
	}
	return jaulaFlags(rotulo, d, map[string]string{"recibos": f.recibos})
}

// appDaOndaParaCaderno acha a pasta do app em n02_studio_architect: prefere a que já tem o zip studio-<slug>.zip,
// depois a que existe (com ou sem o prefixo studio-, pois o harness cria sem ele).
func appDaOndaParaCaderno(onda, slug string) string {
	base := dirDaOnda(onda, "n02_studio_architect")
	candidatos := []string{filepath.Join(base, "studio-"+slug), filepath.Join(base, slug)}
	for _, c := range candidatos {
		if st, err := os.Stat(filepath.Join(c, "studio-"+slug+".zip")); err == nil && !st.IsDir() {
			return c
		}
	}
	for _, c := range candidatos {
		if st, err := os.Stat(c); err == nil && st.IsDir() {
			return c
		}
	}
	return candidatos[0]
}

// depsDoCaderno usa a injeção de teste ou o ambiente real: o servidor do architect e o Chrome headless.
func depsDoCaderno(d Deps) (studiocaderno.Deps, error) {
	if d.Caderno != nil {
		return *d.Caderno, nil
	}
	exe, err := studiocaderno.NavegadorReal()
	if err != nil {
		return studiocaderno.Deps{}, err
	}
	return studiocaderno.Deps{
		Servir:   studioarchitect.ServirRealComDados(studioarchitect.ExecutorGo),
		Capturar: studiocaderno.ChromeHeadless(exe),
	}, nil
}

func gerarCaderno(ctx context.Context, f flagsCaderno, d Deps) int {
	deps, err := depsDoCaderno(d)
	if err != nil {
		fmt.Fprintf(d.Stderr, "studio-caderno gerar: %v\n", err)
		return 1
	}
	ctx, cancel := context.WithTimeout(ctx, timeoutCaderno)
	defer cancel()
	res, err := studiocaderno.Gerar(ctx, studiocaderno.Config{Dest: f.dest, Slug: f.slug, Onda: f.onda, Rodada: f.rodada}, deps)
	if err != nil {
		fmt.Fprintf(d.Stderr, "studio-caderno gerar: %v\n", err)
		return 1
	}
	recibo := reciboDoCaderno{Slug: f.slug, Onda: f.onda, Resultado: res}
	if err := gravarReciboDoCaderno(f.recibos, recibo); err != nil {
		fmt.Fprintf(d.Stderr, "studio-caderno gerar: o caderno foi gravado, mas o recibo falhou: %v\n", err)
		return 1
	}
	return emitirCaderno(recibo, filepath.Join(f.dest, filepath.FromSlash(res.Arquivo)), f.emJSON, d)
}

func gravarReciboDoCaderno(pasta string, r reciboDoCaderno) error {
	raw, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(pasta, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(pasta, reciboCaderno), append(raw, '\n'), 0o600)
}

func emitirCaderno(r reciboDoCaderno, caminho string, emJSON bool, d Deps) int {
	if emJSON {
		enc := json.NewEncoder(d.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(r); err != nil {
			fmt.Fprintf(d.Stderr, "studio-caderno gerar: %v\n", err)
			return 1
		}
		return 0
	}
	fmt.Fprintf(d.Stdout, "studio-caderno: %s gravado em %s (rodada %s, %d folhas, %d prints, %d pendências técnicas)\n",
		r.Slug, caminho, r.Rodada, r.Folhas, r.Prints, r.Pendencias)
	return 0
}

func validarCaderno(f flagsCaderno, d Deps) int {
	falhas, err := studiocaderno.ValidarArquivo(f.dest)
	if err != nil {
		fmt.Fprintf(d.Stderr, "studio-caderno validar: %v\n", err)
		return 1
	}
	if f.emJSON {
		enc := json.NewEncoder(d.Stdout)
		enc.SetIndent("", "  ")
		if falhas == nil {
			falhas = []string{}
		}
		if err := enc.Encode(struct {
			Valido bool     `json:"valido"`
			Falhas []string `json:"falhas"`
		}{len(falhas) == 0, falhas}); err != nil {
			fmt.Fprintf(d.Stderr, "studio-caderno validar: %v\n", err)
			return 1
		}
	} else if len(falhas) == 0 {
		fmt.Fprintln(d.Stdout, "studio-caderno: caderno válido")
	} else {
		for _, falha := range falhas {
			fmt.Fprintln(d.Stderr, "studio-caderno validar: "+falha)
		}
	}
	if len(falhas) > 0 {
		return 1
	}
	return 0
}
