package v5

import "testing"

func TestTierOrcamento(t *testing.T) {
	for _, nome := range []string{"A3_tier_standard_3nos", "A3_tier_enterprise_3nos"} {
		exigeCodigo(t, nome, Validar(casoPorNome(t, nome), Opcoes{}), ErrV5A3)
	}
	exigeCodigo(t, "A3_tier_invalido", Validar(casoPorNome(t, "A3_tier_invalido"), Opcoes{}), ErrV5Estrutura)
	for _, nome := range []string{"zero_token_com_llm", "agentico_max_40000", "agentico_max_zero", "subprocess_com_llm"} {
		exigeCodigo(t, nome, Validar(casoPorNome(t, nome), Opcoes{}), ErrV5A4)
	}
}

func TestTierMicroPoucosNos(t *testing.T) {
	cortar := func(r map[string]any) {
		r["nodes"] = r["nodes"].([]any)[:2]
	}
	exigeCodigo(t, "micro com 2 nós", Validar(mutar(t, cortar), Opcoes{}), ErrV5A3)
}

func TestFaixaTier(t *testing.T) {
	casos := []struct {
		tier     string
		min, max int
	}{{"micro", 3, 7}, {"standard", 8, 18}, {"enterprise", 19, 0}, {"x", 0, 0}}
	for _, c := range casos {
		min, max := faixaTier(c.tier)
		if min != c.min || max != c.max {
			t.Errorf("%s: obtive %d,%d", c.tier, min, max)
		}
	}
}
