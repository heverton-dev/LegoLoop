package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/studiodeploy"
)

// subcomandoDeploy diz se o primeiro argumento do studio-deploy escolhe smoke ou reverter.
func subcomandoDeploy(args []string) bool {
	return len(args) > 0 && (args[0] == "smoke" || args[0] == "reverter")
}

type flagsSmoke struct {
	Env, Perfil, Nicho, Servico string
	EmJSON                      bool
	Smoke                       studiodeploy.ConfigSmoke
	Reverter                    studiodeploy.ConfigReverter
}

func cmdStudioDeploySub(ctx context.Context, args []string, d Deps) int {
	f, ok := parseFlagsSmoke(args[0], args[1:], d)
	if !ok {
		return 2
	}
	dry := f.Smoke.DryRun
	deps := studiodeploy.DepsSmoke{Destino: "<usuario>@<vps>"}
	switch {
	case d.DeploySmoke != nil:
		deps = *d.DeploySmoke
	case !dry:
		real, err := studiodeploy.DepsSmokeReais(f.Env, f.Perfil, f.Nicho)
		if err != nil {
			fmt.Fprintf(d.Stderr, "studio-deploy %s: %v\n", args[0], err)
			return 1
		}
		deps = real
	}
	if args[0] == "smoke" {
		rec, err := studiodeploy.Smoke(ctx, f.Smoke, deps)
		return emitirSmoke(rec, err, "smoke", f.EmJSON, d)
	}
	rec, err := studiodeploy.Reverter(ctx, f.Reverter, deps)
	return emitirSmoke(rec, err, "reverter", f.EmJSON, d)
}

func parseFlagsSmoke(sub string, args []string, d Deps) (flagsSmoke, bool) {
	fs := flag.NewFlagSet("studio-deploy "+sub, flag.ContinueOnError)
	fs.SetOutput(d.Stderr)
	fs.Usage = func() { fmt.Fprint(d.Stderr, usoStudioDeploy) }
	var f flagsSmoke
	var slug, saida, zip, em, para, url string
	var dry bool
	fs.StringVar(&f.Env, "env", ".env", "caminho do .env local")
	fs.StringVar(&f.Perfil, "perfil", "PESSOAL", "perfil: PESSOAL ou EMPRESARIAL")
	fs.StringVar(&f.Nicho, "nicho", "", "nicho/estudio do projeto")
	fs.StringVar(&slug, "slug", "", "slug do app")
	fs.StringVar(&f.Servico, "servico", "", "serviço Swarm (padrão: <slug>_<slug>)")
	fs.StringVar(&saida, "saida", "", "pasta do SMOKE_RECEIPT.json")
	fs.StringVar(&url, "url", "", "URL pública HTTPS do app (smoke)")
	fs.StringVar(&zip, "zip", "", "nome do zip em em-producao (reverter)")
	fs.StringVar(&em, "em-producao", "", "pasta em-producao (reverter)")
	fs.StringVar(&para, "para-deploy", "", "pasta para-deploy (reverter)")
	fs.IntVar(&f.Smoke.MinDiasCert, "min-dias", 7, "dias mínimos de validade do certificado (smoke)")
	fs.BoolVar(&dry, "dry-run", false, "lista as ações sem executar")
	fs.BoolVar(&f.EmJSON, "json", false, "saída JSON")
	var onda string
	fs.StringVar(&onda, "onda", "", "nome da onda: recibo em <onda>/recibos/<slug>, pacotes em <onda>/n03 e n08")
	if err := fs.Parse(args); err != nil {
		return f, false
	}
	if strings.TrimSpace(slug) == "" || (sub == "smoke" && strings.TrimSpace(url) == "") {
		fmt.Fprintf(d.Stderr, "studio-deploy %s: informe --slug%s\n", sub, map[bool]string{true: " e --url"}[sub == "smoke"])
		return f, false
	}
	if !pastasDoSmoke(d, sub, onda, slug, &saida, &em, &para) {
		return f, false
	}
	montarConfigsSmoke(&f, slug, url, saida, zip, em, para, dry)
	return f, true
}

// montarConfigsSmoke preenche as configs do smoke e do reverter. Serviço vazio vira <slug>_<slug>.
func montarConfigsSmoke(f *flagsSmoke, slug, url, saida, zip, em, para string, dry bool) {
	servico := strings.TrimSpace(f.Servico)
	if servico == "" {
		servico = slug + "_" + slug
	}
	f.Smoke = studiodeploy.ConfigSmoke{Slug: slug, URL: url, Servico: servico, DirSaida: saida, MinDiasCert: f.Smoke.MinDiasCert, DryRun: dry}
	f.Reverter = studiodeploy.ConfigReverter{Slug: slug, Servico: servico, Zip: zip, EmProducao: em, ParaDeploy: para, DirSaida: saida, DryRun: dry}
}

func emitirSmoke(rec studiodeploy.ReciboSmoke, err error, sub string, emJSON bool, d Deps) int {
	if err != nil {
		fmt.Fprintf(d.Stderr, "studio-deploy %s: %v\n", sub, err)
		if sub == "smoke" && rec.Status == studiodeploy.StatusSmokeReprovado {
			fmt.Fprintln(d.Stderr, "Recomendação: legoloop studio-deploy reverter --slug "+rec.Slug+" --zip ARQ --em-producao DIR --para-deploy DIR")
		}
		return 1
	}
	if emJSON {
		enc := json.NewEncoder(d.Stdout)
		enc.SetIndent("", "  ")
		if errEnc := enc.Encode(rec); errEnc != nil {
			fmt.Fprintf(d.Stderr, "studio-deploy %s: %v\n", sub, errEnc)
			return 1
		}
		return 0
	}
	fmt.Fprintf(d.Stdout, "studio-deploy %s: %s (%s)\n", sub, rec.Status, rec.Slug)
	for _, a := range rec.Acoes {
		fmt.Fprintln(d.Stdout, "  ação: "+a)
	}
	for _, c := range rec.Checks {
		fmt.Fprintf(d.Stdout, "  %s: %s %s\n", c.ID, c.Status, c.Detalhe)
	}
	return 0
}

// pastasDoSmoke completa as pastas pela --onda e as confere na jaula. Sem --onda, valor vazio segue vazio.
func pastasDoSmoke(d Deps, sub, onda, slug string, saida, em, para *string) bool {
	if ondaValida(onda) {
		if strings.TrimSpace(*saida) == "" {
			*saida = recibosDaOnda(onda, slug)
		}
		if strings.TrimSpace(*em) == "" {
			*em = filepath.Join(dirDaOnda(onda, "n08_studio_deploy"), "em-producao")
		}
		if strings.TrimSpace(*para) == "" {
			*para = dirDaOnda(onda, "n03_studio_creator")
		}
	}
	return jaulaFlags("studio-deploy "+sub, d, map[string]string{"saida": *saida, "em-producao": *em, "para-deploy": *para})
}
