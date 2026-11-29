package gate

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

const varTema = "TEMA"

// artefatoDatado implementa artefato_datado(pasta, tipo): verdadeiro se a pasta tem um arquivo no padrão
// YYYY-MM-DD_<TIPO>_<TEMA>.<ext>. Alias sem data (SPEC.md, PLAN.md) nunca vale. Com a variável TEMA definida,
// o nome precisa trazer esse tema. O tipo SPEC não casa com SPEC_APROVADA: cada um tem o seu tipo.
func artefatoDatado(env Env, args []value, _ *regexp.Regexp) (value, error) {
	pasta, tipo := expandGateVars(env, args[0].s), args[1].s
	f, err := env.Root.Open(filepath.FromSlash(pasta))
	if err != nil {
		return value{kind: kBool}, nil // pasta ausente ou fora do Root: o artefato não existe
	}
	defer f.Close()
	nomes, err := f.Readdirnames(-1)
	if err != nil {
		return value{}, fmt.Errorf("gate: artefato_datado(%q): %w", args[0].s, err)
	}
	re, err := regexp.Compile(`^\d{4}-\d{2}-\d{2}_` + regexp.QuoteMeta(tipo) + `_(.+)\.[A-Za-z0-9]+$`)
	if err != nil {
		return value{}, fmt.Errorf("gate: artefato_datado: tipo inválido %q: %w", tipo, err)
	}
	tema := env.Vars[varTema]
	for _, nome := range nomes {
		m := re.FindStringSubmatch(nome)
		if m == nil || (!strings.Contains(tipo, "APROVAD") && strings.HasPrefix(m[1], "APROVAD")) {
			continue
		}
		if tema == "" || strings.Contains(m[1], tema) {
			return value{kind: kBool, b: true}, nil
		}
	}
	return value{kind: kBool}, nil
}
