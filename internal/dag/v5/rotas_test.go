package v5

import "testing"

func TestRotasEstagios(t *testing.T) {
	for _, nome := range []string{"A6_rota_inexistente", "A6_default_inexistente", "A6_tdd_estagio_inexistente"} {
		exigeCodigo(t, nome, Validar(casoPorNome(t, nome), Opcoes{}), ErrV5A6)
	}
}

func TestRotasExtras(t *testing.T) {
	regraNaoObjeto := func(r map[string]any) {
		sub(r, "dynamic_routing_engine")["selection_rules"] = []any{"x"}
	}
	exigeCodigo(t, "regra não objeto", Validar(mutar(t, regraNaoObjeto), Opcoes{}), ErrV5Estrutura)
	estagioNumero := func(r map[string]any) {
		sub(sub(r, "runtime_execution_policy"), "tdd_policy")["enforce_on_stages"] = []any{1}
	}
	exigeCodigo(t, "etapa número", Validar(mutar(t, estagioNumero), Opcoes{}), ErrV5A6)
	valido := func(r map[string]any) {
		sub(sub(r, "runtime_execution_policy"), "tdd_policy")["enforce_on_stages"] = []any{"n01_ingress_normalize"}
	}
	exigeAprovado(t, "etapa válida", Validar(mutar(t, valido), Opcoes{}))
}
