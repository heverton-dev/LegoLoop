package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"path/filepath"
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
	fs.StringVar(&cfg.Dest, "dest", "", "pasta do app (padrão: --onda e --slug)")
	var onda string
	fs.StringVar(&onda, "onda", "", "nome da onda: os artefatos ficam em projetos/studio-apps/<onda>/<nó>")
	fs.StringVar(&cfg.DirRecibos, "recibos", "", "pasta dos recibos")
	fs.StringVar(&cfg.Catalogo, "catalogo", raizArtefatos+"/CATALOGO_SUITE.json", "catálogo local (dentro da pasta única de artefatos)")
	fs.StringVar(&cfg.Manual, "manual", "", "manual do app")
	fs.BoolVar(&emJSON, "json", false, "saída JSON")
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	if !destinosDoCatalogo(d, onda, &cfg) {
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

// destinosDoCatalogo fecha app, recibos e catálogo dentro da pasta única de artefatos.
func destinosDoCatalogo(d Deps, onda string, cfg *studiocatalogo.Config) bool {
	rotulo := "studio-catalogo registrar"
	if strings.TrimSpace(cfg.Slug) == "" {
		fmt.Fprintln(d.Stderr, rotulo+": informe --slug")
		return false
	}
	if strings.TrimSpace(cfg.Dest) == "" && ondaValida(onda) {
		cfg.Dest = filepath.Join(dirDaOnda(onda, "n02_studio_architect"), "studio-"+cfg.Slug)
	}
	dest, ok := destinoSeguro(d, rotulo, cfg.Dest, onda, "n02_studio_architect")
	if !ok {
		return false
	}
	cfg.Dest = dest
	if strings.TrimSpace(cfg.DirRecibos) == "" && ondaValida(onda) {
		cfg.DirRecibos = recibosDaOnda(onda, cfg.Slug)
	}
	return jaulaFlags(rotulo, d, map[string]string{"recibos": cfg.DirRecibos, "catalogo": cfg.Catalogo})
}
