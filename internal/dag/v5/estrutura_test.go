package v5

import "testing"

func TestChaveAusente(t *testing.T) {
	for _, nome := range []string{"sem_observability", "sem_dynamic_routing"} {
		exigeCodigo(t, nome, Validar(casoPorNome(t, nome), Opcoes{}), ErrV5Estrutura)
	}
	casos := []struct {
		nome string
		f    func(raiz map[string]any)
	}{
		{"tdd sem runner", func(r map[string]any) { delete(sub(sub(r, "runtime_execution_policy"), "tdd_policy"), "runner") }},
		{"registro sem contracts", func(r map[string]any) { delete(sub(r, "ir_contract_registry"), "contracts") }},
		{"cluster sem role", func(r map[string]any) { delete(sub(sub(r, "clusters"), "cluster_orchestrator"), "role") }},
		{"no sem depends_on", func(r map[string]any) { delete(no(r, 1), "depends_on") }},
		{"orcamento sem max", func(r map[string]any) { delete(sub(no(r, 1), "context_budget"), "max_input_tokens") }},
		{"analise sem tier", func(r map[string]any) { delete(sub(r, "process_conformation_analysis"), "complexity_tier") }},
	}
	for _, c := range casos {
		exigeCodigo(t, c.nome, Validar(mutar(t, c.f), Opcoes{}), ErrV5Estrutura)
	}
}

func TestTipoErrado(t *testing.T) {
	for _, nome := range []string{"nos_nao_objeto", "wave_string", "agentico_max_string", "depends_on_string"} {
		exigeCodigo(t, nome, Validar(casoPorNome(t, nome), Opcoes{}), ErrV5Estrutura)
	}
	casos := []struct {
		nome string
		f    func(raiz map[string]any)
	}{
		{"workers string", func(r map[string]any) { sub(r, "runtime_execution_policy")["max_parallel_workers"] = "4" }},
		{"wave fracionada", func(r map[string]any) { no(r, 1)["wave"] = 1.5 }},
		{"wave negativa", func(r map[string]any) { no(r, 1)["wave"] = -1 }},
		{"clusters lista", func(r map[string]any) { r["clusters"] = []any{} }},
		{"no nulo", func(r map[string]any) { r["nodes"].([]any)[0] = nil }},
		{"depends_on com numero", func(r map[string]any) { no(r, 1)["depends_on"] = []any{1} }},
		{"output vazio", func(r map[string]any) { no(r, 1)["output_contracts"] = []any{} }},
		{"cluster vazio", func(r map[string]any) { r["clusters"] = map[string]any{} }},
	}
	for _, c := range casos {
		exigeCodigo(t, c.nome, Validar(mutar(t, c.f), Opcoes{}), ErrV5Estrutura)
	}
}

func TestBasePassaEstrutura(t *testing.T) {
	exigeAprovado(t, "base", Validar(casoPorNome(t, "base_resolvido"), Opcoes{}))
}
