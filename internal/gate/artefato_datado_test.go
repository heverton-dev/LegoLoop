package gate

import "testing"

func TestArtefatoDatado(t *testing.T) {
	arquivos := map[string]string{
		"docs/specs/2026-11-28_SPEC_TEMA_A.md":          "x",
		"docs/specs/2026-11-28_SPEC_APROVADA_TEMA_B.md": "x",
		"docs/specs/SPEC.md":                            "x",
		"docs/plans/PLAN.md":                            "x",
	}
	casos := []struct {
		nome string
		expr string
		vars map[string]string
		quer bool
	}{
		{"spec datada existe", "artefato_datado('docs/specs', 'SPEC')", nil, true},
		{"aprovada tem tipo proprio", "artefato_datado('docs/specs', 'SPEC_APROVADA')", nil, true},
		{"alias sem data nao vale", "artefato_datado('docs/plans', 'PLAN')", nil, false},
		{"pasta ausente", "artefato_datado('docs/intents', 'INTENT')", nil, false},
		{"tema certo", "artefato_datado('docs/specs', 'SPEC')", map[string]string{"TEMA": "TEMA_A"}, true},
		{"tema errado", "artefato_datado('docs/specs', 'SPEC')", map[string]string{"TEMA": "OUTRO"}, false},
	}
	for _, c := range casos {
		env := newEnv(t, arquivos, 0)
		env.Vars = c.vars
		if got := evalExpr(t, c.expr, env); got != c.quer {
			t.Errorf("%s: %s = %v, quer %v", c.nome, c.expr, got, c.quer)
		}
	}
}

func TestArtefatoDatadoPastaForaDoRootFalha(t *testing.T) {
	env := newEnv(t, map[string]string{"a.md": "x"}, 0)
	e, err := Compile("artefato_datado('../fora', 'SPEC')")
	if err != nil {
		return // o Compile já recusa caminho fora do workdir
	}
	if ok, err := e.Eval(env); err == nil && ok {
		t.Error("pasta fora do Root nao pode passar")
	}
}
