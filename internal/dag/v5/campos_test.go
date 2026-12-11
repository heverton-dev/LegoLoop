package v5

import "testing"

func TestCamposSchema(t *testing.T) {
	for _, nome := range []string{
		"versao_5_2_0", "dag_id_invalido", "sem_quality_gate", "sem_runtime_binding",
		"sem_name_no", "trigger_invalido", "id_no_invalido", "A3_tier_invalido",
	} {
		exigeCodigo(t, nome, Validar(casoPorNome(t, nome), Opcoes{}), ErrV5Estrutura)
	}
	casos := []struct {
		nome string
		f    func(raiz map[string]any)
	}{
		{"tipo de execução inválido", func(r map[string]any) { no(r, 1)["execution_type"] = "magic" }},
		{"legacy_id vazio", func(r map[string]any) { no(r, 1)["legacy_id"] = "" }},
		{"legacy_id número", func(r map[string]any) { no(r, 1)["legacy_id"] = 7 }},
		{"trigger não objeto", func(r map[string]any) { sub(r, "runtime_execution_policy")["trigger"] = "manual" }},
		{"trigger sem type", func(r map[string]any) { sub(r, "runtime_execution_policy")["trigger"] = map[string]any{} }},
		{"padrão curto", func(r map[string]any) { r["architecture_pattern"] = "curto" }},
		{"status curto", func(r map[string]any) { r["status"] = "ab" }},
		{"quality_gate não objeto", func(r map[string]any) { no(r, 1)["quality_gate"] = "x" }},
	}
	for _, c := range casos {
		exigeCodigo(t, c.nome, Validar(mutar(t, c.f), Opcoes{}), ErrV5Estrutura)
	}
}

func TestCamposAceitos(t *testing.T) {
	casos := []struct {
		nome string
		f    func(raiz map[string]any)
	}{
		{"versão 5.9.12", func(r map[string]any) {
			r["version"] = "5.9.12"
			no(r, 1)["deterministic_linters"] = []any{"taxlinter"} // 5.4 ou maior exige o linter (A7)
		}},
		{"legacy_id texto", func(r map[string]any) { no(r, 1)["legacy_id"] = "TICK-1.1" }},
		{"trigger cron", func(r map[string]any) { sub(r, "runtime_execution_policy")["trigger"] = map[string]any{"type": "cron"} }},
		{"id de 3 dígitos", func(r map[string]any) {
			no(r, 1)["id"] = "n102_x"
			no(r, 2)["depends_on"] = []any{"n102_x"}
			sub(sub(r, "runtime_execution_policy"), "tdd_policy")["enforce_on_stages"] = []any{"n102_x"}
		}},
	}
	for _, c := range casos {
		exigeAprovado(t, c.nome, Validar(mutar(t, c.f), Opcoes{}))
	}
}

func TestPadroes(t *testing.T) {
	casos := []struct {
		valor  string
		f      func(string) bool
		queria bool
	}{
		{"abc", dagIDValido, true}, {"a-b-c1", dagIDValido, true}, {"ab", dagIDValido, false},
		{"-abc", dagIDValido, false}, {"ABC_def", dagIDValido, false},
		{"5.3.0", versaoValida, true}, {"5.9.1", versaoValida, true}, {"5.2.0", versaoValida, false},
		{"6.3.0", versaoValida, false}, {"5.3", versaoValida, false}, {"5.3.x", versaoValida, false},
		{"n01_a", idNoValido, true}, {"n123_a_b", idNoValido, true}, {"n1_a", idNoValido, false},
		{"n1234_a", idNoValido, false}, {"n01_", idNoValido, false}, {"n01_A", idNoValido, false}, {"bad", idNoValido, false},
	}
	for _, c := range casos {
		if got := c.f(c.valor); got != c.queria {
			t.Errorf("%q: obtive %v, queria %v", c.valor, got, c.queria)
		}
	}
}
