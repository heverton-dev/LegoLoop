package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/heverton-dev/LegoLoop/internal/processo"
	"github.com/heverton-dev/LegoLoop/internal/skills"
)

// gruposSkillsCusto devolve, por harness, as pastas que ele escaneia.
// agy-cli: as 3 pastas citadas no ~/.gemini/antigravity-cli/cli.log (linhas de "Failed to parse skill file").
// Os demais harnesses vêm de processo.NomesHarnesses, para nenhum ficar fora da medição.
func gruposSkillsCusto(home string) (map[string][]string, []string) {
	g := filepath.Join(home, ".gemini")
	grupos := map[string][]string{
		"agy-cli": {filepath.Join(g, "antigravity-cli", "skills"), filepath.Join(g, "config", "skills"), filepath.Join(g, "skills")},
		"agy-ide": {filepath.Join(g, "antigravity-ide", "skills")},
		"agents":  {filepath.Join(home, ".agents", "skills")},
	}
	ordem := []string{"agy-cli", "agy-ide", "agents"}
	for _, nome := range processo.NomesHarnesses() {
		if nome == "gemini" || nome == "antigravity" || nome == "antigravity-cli" || nome == "antigravity-ide" {
			continue // já somados em agy-cli ou agy-ide
		}
		grupos[nome] = []string{processo.PastaSkills(home, nome)}
		ordem = append(ordem, nome)
	}
	if plugins := pastasPluginsAgy(home); len(plugins) > 0 {
		grupos["agy-plugins"] = plugins
		ordem = append(ordem, "agy-plugins")
	}
	return grupos, ordem
}

func pastasPluginsAgy(home string) []string {
	dir := filepath.Join(home, ".gemini", "config", "plugins")
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	desligados := pluginsDesligadosAgy(filepath.Join(home, ".gemini", "config", "config.json"))
	var pastas []string
	for _, e := range ents {
		if e.IsDir() && !desligados[e.Name()] {
			pastas = append(pastas, filepath.Join(dir, e.Name(), "skills"))
		}
	}
	return pastas
}

func pluginsDesligadosAgy(cfgPath string) map[string]bool {
	out := map[string]bool{}
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		return out
	}
	var cfg struct {
		Plugins map[string]struct {
			Enabled *bool `json:"enabled"`
		} `json:"plugins"`
	}
	if json.Unmarshal(raw, &cfg) != nil {
		return out
	}
	for nome, p := range cfg.Plugins {
		if p.Enabled != nil && !*p.Enabled {
			out[nome] = true
		}
	}
	return out
}

type skillsCustoRel struct {
	Harnesses []skills.CustoHarness `json:"harnesses"`
}

func cmdSkillsCusto(_ context.Context, args []string, d Deps) int {
	fs := newFlags("skills-custo", d)
	asJSON := fs.Bool("json", false, "saída em JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	home := d.Home
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	grupos, ordem := gruposSkillsCusto(home)
	rel := skillsCustoRel{}
	for _, nome := range ordem {
		rel.Harnesses = append(rel.Harnesses, skills.CustoGrupo(nome, grupos[nome]))
	}
	if *asJSON {
		enc := json.NewEncoder(d.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(rel)
		return 0
	}
	imprimirSkillsCusto(d, rel)
	return 0
}

func imprimirSkillsCusto(d Deps, rel skillsCustoRel) {
	fmt.Fprintf(d.Stdout, "%-9s %7s %9s %9s %10s %9s\n", "harness", "skills", "tokens", "invalidas", "duplicadas", "disabled")
	for _, h := range rel.Harnesses {
		fmt.Fprintf(d.Stdout, "%-9s %7d %9d %9d %10d %9d\n", h.Harness, h.Skills, h.Tokens, h.Invalidas, h.Duplicadas, h.Disabled)
	}
	fmt.Fprintln(d.Stdout, "tokens = frontmatter + caminho por skill única, 4 bytes por token (estimativa)")
}
