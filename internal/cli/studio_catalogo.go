package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/studiocatalogo"
)

const usoStudioCatalogo = `uso: legoloop studio-catalogo registrar --slug SLUG --dest DIR [opções]

Registra o app em pacotes/CATALOGO_SUITE.json depois do smoke test aprovado.
Sem tocar no catálogo de produção do Launcher. Rodar de novo com o mesmo slug atualiza o item.

Opções:
  --slug SLUG       Palavra do app (a a z)
  --dest DIR        Pasta do app: studio-<slug>.zip, studio-app.json, COMO_INSTALAR.md e MANUAL.md
  --recibos DIR     Pasta dos 5 recibos (padrão: --dest)
  --catalogo ARQ    Catálogo local (padrão: pacotes/CATALOGO_SUITE.json)
  --manual ARQ      Manual do app (padrão: MANUAL.md ou docs/MANUAL.md em --dest)
  --json            Saída em JSON
`

func cmdStudioCatalogo(_ context.Context, args []string, d Deps) int {
	if len(args) == 0 || args[0] != "registrar" {
		fmt.Fprint(d.Stderr, usoStudioCatalogo)
		return 2
	}
	fs := flag.NewFlagSet("studio-catalogo registrar", flag.ContinueOnError)
	fs.SetOutput(d.Stderr)
	fs.Usage = func() { fmt.Fprint(d.Stderr, usoStudioCatalogo) }
	var cfg studiocatalogo.Config
	var emJSON bool
	fs.StringVar(&cfg.Slug, "slug", "", "slug do app")
	fs.StringVar(&cfg.Dest, "dest", "", "pasta do app")
	fs.StringVar(&cfg.DirRecibos, "recibos", "", "pasta dos recibos")
	fs.StringVar(&cfg.Catalogo, "catalogo", "pacotes/CATALOGO_SUITE.json", "catálogo local")
	fs.StringVar(&cfg.Manual, "manual", "", "manual do app")
	fs.BoolVar(&emJSON, "json", false, "saída JSON")
	if err := fs.Parse(args[1:]); err != nil || !jaulaFlags("studio-catalogo registrar", d, map[string]string{"dest": cfg.Dest, "recibos": cfg.DirRecibos, "catalogo": cfg.Catalogo}) {
		return 2
	}
	if strings.TrimSpace(cfg.Slug) == "" || strings.TrimSpace(cfg.Dest) == "" {
		fmt.Fprintln(d.Stderr, "studio-catalogo registrar: informe --slug e --dest")
		return 2
	}
	item, atualizado, err := studiocatalogo.Registrar(cfg)
	if err != nil {
		fmt.Fprintf(d.Stderr, "studio-catalogo registrar: %v\n", err)
		return 1
	}
	return emitirCatalogo(item, atualizado, cfg.Catalogo, emJSON, d)
}

func emitirCatalogo(item studiocatalogo.Item, atualizado bool, caminho string, emJSON bool, d Deps) int {
	if emJSON {
		enc := json.NewEncoder(d.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(struct {
			Atualizado bool                `json:"atualizado"`
			Catalogo   string              `json:"catalogo"`
			Item       studiocatalogo.Item `json:"item"`
		}{atualizado, caminho, item}); err != nil {
			fmt.Fprintf(d.Stderr, "studio-catalogo registrar: %v\n", err)
			return 1
		}
		return 0
	}
	estado := "registrado"
	if atualizado {
		estado = "atualizado"
	}
	fmt.Fprintf(d.Stdout, "studio-catalogo: %s %s em %s\n", item.Slug, estado, caminho)
	return 0
}
