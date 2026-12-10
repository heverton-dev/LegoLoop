package v5

import "testing"

func TestContextoExecucao(t *testing.T) {
	for _, nome := range []string{"ctx_mode_aberto", "ctx_herda_historico", "ctx_scan_repo"} {
		exigeCodigo(t, nome, Validar(casoPorNome(t, nome), Opcoes{}), ErrV5Contexto)
	}
	for _, nome := range []string{"idempotencia_off", "tdd_off", "otel_ausente", "w3c_ausente", "um_contrato_so"} {
		exigeCodigo(t, nome, Validar(casoPorNome(t, nome), Opcoes{}), ErrV5Estrutura)
	}
}

func rt(r map[string]any) map[string]any { return sub(r, "runtime_execution_policy") }

func TestContextoExtras(t *testing.T) {
	casos := []struct {
		nome string
		f    func(raiz map[string]any)
	}{
		{"fail_fast off", func(r map[string]any) { sub(rt(r), "tdd_policy")["fail_fast_on_contract_violation"] = false }},
		{"stages vazio", func(r map[string]any) { sub(rt(r), "tdd_policy")["enforce_on_stages"] = []any{} }},
		{"fontes de contexto 1", func(r map[string]any) { sub(rt(r), "context_isolation_policy")["allowed_context_sources"] = []any{"a"} }},
		{"workers 0", func(r map[string]any) { rt(r)["max_parallel_workers"] = 0 }},
		{"subagentes 0", func(r map[string]any) { rt(r)["max_parallel_subagents"] = 0 }},
		{"roteamento off", func(r map[string]any) { sub(r, "dynamic_routing_engine")["enabled"] = false }},
		{"workspace sem route_id", func(r map[string]any) { sub(r, "dynamic_routing_engine")["workspace_template"] = "runs/x" }},
		{"rotas vazias", func(r map[string]any) { sub(r, "dynamic_routing_engine")["routes"] = map[string]any{} }},
		{"enforcement errado", func(r map[string]any) { sub(r, "ir_contract_registry")["enforcement_mode"] = "lax" }},
		{"hash errado", func(r map[string]any) { sub(r, "ir_contract_registry")["hash_algorithm"] = "md5" }},
		{"nome de contrato ruim", func(r map[string]any) {
			cs := sub(sub(r, "ir_contract_registry"), "contracts")
			cs["ruim"] = cs["IngressIR@5.3.0"]
		}},
		{"contrato sem failure_policy", func(r map[string]any) {
			delete(sub(sub(sub(r, "ir_contract_registry"), "contracts"), "IngressIR@5.3.0"), "failure_policy")
		}},
	}
	for _, c := range casos {
		cod := ErrV5Estrutura
		exigeCodigo(t, c.nome, Validar(mutar(t, c.f), Opcoes{}), cod)
	}
}

func TestNomeContrato(t *testing.T) {
	casos := map[string]bool{
		"IngressIR@5.3.0": true, "A_1IR@1.22.3": true, "IR@1.0.0": false, "XIR@1.0": false,
		"XIR@a.b.c": false, "XIR1.0.0": false, "X-IR@1.0.0": false, "XIR@1.0.0.1": false,
	}
	for nome, queria := range casos {
		if got := contratoNomeValido(nome); got != queria {
			t.Errorf("%q: obtive %v, queria %v", nome, got, queria)
		}
	}
}
