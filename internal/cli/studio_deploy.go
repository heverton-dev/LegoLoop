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

const usoStudioDeploy = `uso: legoloop studio-deploy --env ARQ --zip PACOTE.zip [opções]
       legoloop studio-deploy --guia cloudflare|github|vps|launcher|tudo [--env ARQ]
       legoloop studio-deploy smoke --slug SLUG --url https://HOST/ [--servico SVC] [--saida DIR] [--dry-run] [--json]
       legoloop studio-deploy reverter --slug SLUG --zip NOME.zip --em-producao DIR --para-deploy DIR [--saida DIR] [--dry-run]

Opções:
  --env ARQ              Caminho do arquivo .env local
  --perfil NOME          Perfil do .env (PESSOAL ou EMPRESARIAL; padrão: PESSOAL)
  --nicho NOME           Nicho/estúdio do projeto (ex.: analistas, marketing)
  --modo launcher|swarm  Publicar via Launcher (cookie) ou Swarm direto via SSH (padrão: launcher)
  --zip PACOTE.zip       Pacote .zip contendo Dockerfile e docker-stack.yml
  --em-producao DIR      Pasta destino após gates verdes (ex.: pacotes/em-producao)
  --repo-satelite NOME   Repositório satélite privado no GitHub (ex.: studio-apps-analistas)
  --launcher URL         URL explícita do Launcher (opcional; deriva do .env + nicho)
  --subdominio SUB       Subdomínio da app (padrão: slug do pacote)
  --criar-launcher       Provisiona novo serviço Launcher via Cloudflare + Swarm antes do deploy
  --criar-dns            Solicita criação do CNAME no Launcher (padrão: true)
  --saida DIR            Pasta para gravar DEPLOY_RECEIPT.json
  --guia PROVEDOR        Imprime passo a passo para editar o .env manualmente sem colar segredos no chat
  --conferir             Mostra o resumo seguro do .env sem expor segredos
  --dry-run              Valida .env e .zip sem alterar VPS, DNS ou GitHub
  --auditoria DIR        Pasta dos recibos AUDITORIA_UIUX, _CIBER e _ESTRESSE (padrão: <pasta do zip>/auditoria/<slug>)
  --sem-auditoria MOTIVO Dispensa a trava dos 3 recibos aprovados com o SHA-256 do zip; o motivo vai ao stderr
  --sem-caderno MOTIVO   Dispensa a trava do caderno de auditoria aprovado pelo operador (legoloop studio-caderno aprovar); o motivo vai ao stderr
  --json                 Emite saída estruturada em JSON
`

func cmdStudioDeploy(ctx context.Context, args []string, d Deps) int {
	if subcomandoDeploy(args) {
		return cmdStudioDeploySub(ctx, args, d)
	}
	cfg, guia, conferir, emJSON, ok := parseFlagsStudioDeploy(args, d)
	if !ok {
		return 2
	}
	if guia != "" {
		return executarGuiaStudioDeploy(guia, cfg.EnvPath, d)
	}
	if conferir {
		return executarConferenciaEnv(cfg, emJSON, d)
	}
	if strings.TrimSpace(cfg.ZipPath) == "" {
		fmt.Fprintln(d.Stderr, "studio-deploy: informe --zip ou use --conferir / --guia")
		return 2
	}
	rec, err := studiodeploy.Executar(cfg, studiodeploy.Deps{})
	if err != nil {
		fmt.Fprintf(d.Stderr, "studio-deploy: %v\n", err)
		return 1
	}
	return emitirSaidaStudioDeploy(rec, emJSON, d)
}

func parseFlagsStudioDeploy(args []string, d Deps) (studiodeploy.Config, string, bool, bool, bool) {
	fs := flag.NewFlagSet("studio-deploy", flag.ContinueOnError)
	fs.SetOutput(d.Stderr)
	fs.Usage = func() { fmt.Fprint(d.Stderr, usoStudioDeploy) }
	var cfg studiodeploy.Config
	var modoStr, guia string
	var conferir, emJSON bool
	fs.StringVar(&cfg.EnvPath, "env", ".env", "caminho do .env local")
	fs.StringVar(&cfg.Perfil, "perfil", "PESSOAL", "perfil: PESSOAL ou EMPRESARIAL")
	fs.StringVar(&cfg.Nicho, "nicho", "", "nicho/estudio do projeto")
	fs.StringVar(&modoStr, "modo", string(studiodeploy.ModoLauncher), "modo: launcher ou swarm")
	fs.StringVar(&cfg.ZipPath, "zip", "", "caminho do pacote .zip")
	fs.StringVar(&cfg.EmProducao, "em-producao", "", "pasta em-producao")
	fs.StringVar(&cfg.RepoSatelite, "repo-satelite", "", "repositorio satelite no GitHub")
	fs.StringVar(&cfg.LauncherURL, "launcher", "", "URL do Launcher")
	fs.StringVar(&cfg.Subdominio, "subdominio", "", "subdominio da aplicacao")
	fs.BoolVar(&cfg.CriarLauncher, "criar-launcher", false, "provisionar novo Launcher se necessario")
	fs.BoolVar(&cfg.CriarDNS, "criar-dns", true, "criar CNAME na Cloudflare")
	fs.StringVar(&cfg.DirSaida, "saida", "", "pasta do DEPLOY_RECEIPT.json")
	fs.StringVar(&guia, "guia", "", "guia passo a passo: cloudflare, github, vps, launcher ou tudo")
	fs.BoolVar(&conferir, "conferir", false, "mostra resumo seguro do .env")
	fs.BoolVar(&cfg.DryRun, "dry-run", false, "valida sem publicar")
	fs.StringVar(&cfg.DirAuditoria, "auditoria", "", "pasta dos 3 recibos de auditoria (padrão: <pasta do zip>/auditoria/<slug>)")
	var onda string
	fs.StringVar(&onda, "onda", "", "nome da onda: recibo em <onda>/recibos/<slug> e pacote movido para <onda>/n08_studio_deploy/em-producao")
	semAuditoria := fs.String("sem-auditoria", "", "MOTIVO que dispensa a trava dos 3 recibos de auditoria (fica registrado no stderr)")
	semCaderno := fs.String("sem-caderno", "", "MOTIVO que dispensa a trava do caderno de auditoria aprovado (fica registrado no stderr)")
	fs.BoolVar(&emJSON, "json", false, "saida JSON")
	if err := fs.Parse(args); err != nil {
		return cfg, "", false, false, false
	}
	if !pastasDoDeploy(d, onda, &cfg) {
		return cfg, "", false, false, false
	}
	aplicarModoEAuditoria(d, &cfg, modoStr, *semAuditoria, *semCaderno)
	return cfg, strings.TrimSpace(guia), conferir, emJSON, true
}

// aplicarModoEAuditoria fixa o modo e liga a trava dos três recibos e a do caderno aprovado, salvo dispensa com
// motivo (o motivo vai ao stderr). Cada trava se dispensa sozinha.
func aplicarModoEAuditoria(d Deps, cfg *studiodeploy.Config, modoStr, semAuditoria, semCaderno string) {
	cfg.Modo = studiodeploy.ModoDeploy(strings.TrimSpace(modoStr))
	cfg.ExigirAuditoria = strings.TrimSpace(semAuditoria) == ""
	if !cfg.ExigirAuditoria {
		fmt.Fprintf(d.Stderr, "studio-deploy: aviso: trava de auditoria dispensada: %s\n", strings.TrimSpace(semAuditoria))
	}
	cfg.ExigirCaderno = strings.TrimSpace(semCaderno) == ""
	if !cfg.ExigirCaderno {
		fmt.Fprintf(d.Stderr, "studio-deploy: aviso: trava do caderno dispensada: %s\n", strings.TrimSpace(semCaderno))
	}
}

func executarGuiaStudioDeploy(guia, envPath string, d Deps) int {
	txt, err := studiodeploy.GerarGuiaEdicao(studiodeploy.ProvedorGuia(guia), envPath)
	if err != nil {
		fmt.Fprintf(d.Stderr, "studio-deploy: %v\n", err)
		return 2
	}
	fmt.Fprintln(d.Stdout, txt)
	return 0
}

func executarConferenciaEnv(cfg studiodeploy.Config, emJSON bool, d Deps) int {
	p, err := studiodeploy.CarregarPerfilEnv(cfg.EnvPath, cfg.Perfil, cfg.Nicho)
	if err != nil {
		fmt.Fprintf(d.Stderr, "studio-deploy: %v\n", err)
		return 1
	}
	if emJSON {
		enc := json.NewEncoder(d.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(p); err != nil {
			fmt.Fprintf(d.Stderr, "studio-deploy: %v\n", err)
			return 1
		}
		return 0
	}
	fmt.Fprintln(d.Stdout, p.ResumoSeguro())
	return 0
}

func emitirSaidaStudioDeploy(rec studiodeploy.ReciboDeploy, emJSON bool, d Deps) int {
	if emJSON {
		enc := json.NewEncoder(d.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(rec); err != nil {
			fmt.Fprintf(d.Stderr, "studio-deploy: %v\n", err)
			return 1
		}
		return 0
	}
	fmt.Fprintf(d.Stdout, "studio-deploy (%s/%s): %s -> %s [%s]\n", rec.Modo, rec.Perfil, rec.AppSlug, rec.URLPublica, rec.Status)
	return 0
}

// pastasDoDeploy fecha as pastas do deploy dentro da pasta única de artefatos. Com --onda, o recibo vai para
// <onda>/recibos/<slug> (slug do zip) e os recibos de auditoria e o caderno são lidos da mesma pasta, onde
// studio-audit e studio-caderno os gravam. Sem --em-producao, o pacote vai para <onda>/n08_studio_deploy/em-producao.
// --saida e --auditoria explícitas valem mais. Sem --onda, nada muda: pasta vazia continua sem gravar.
func pastasDoDeploy(d Deps, onda string, cfg *studiodeploy.Config) bool {
	if ondaValida(onda) {
		if strings.TrimSpace(cfg.ZipPath) != "" {
			slug := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(cfg.ZipPath), "studio-"), ".zip")
			if strings.TrimSpace(cfg.DirSaida) == "" {
				cfg.DirSaida = recibosDaOnda(onda, slug)
			}
			if strings.TrimSpace(cfg.DirAuditoria) == "" {
				cfg.DirAuditoria = recibosDaOnda(onda, slug)
			}
		}
		if strings.TrimSpace(cfg.EmProducao) == "" {
			cfg.EmProducao = filepath.Join(dirDaOnda(onda, "n08_studio_deploy"), "em-producao")
		}
	}
	return jaulaFlags("studio-deploy", d, map[string]string{"saida": cfg.DirSaida, "em-producao": cfg.EmProducao})
}
