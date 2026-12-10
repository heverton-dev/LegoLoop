package v5

import "strings"

const caminhoRT = "runtime_execution_policy"

// regraContexto confere o contexto hermético, a execução, a observabilidade, as rotas e o registro.
func regraContexto(c *ctx, raiz obj) {
	regraHermetico(c, raiz)
	regraExecucao(c, raiz)
	regraObservabilidade(c, raiz)
	regraRoteamento(c, raiz)
	regraRegistro(c, raiz)
}

func regraHermetico(c *ctx, raiz obj) {
	cip, ok := alvo(raiz, []string{caminhoRT, "context_isolation_policy"})
	if !ok {
		return
	}
	cam := caminhoRT + ".context_isolation_policy"
	if v, e := texto(cip, "mode"); e && v != "hermetic_ir_only" {
		c.falha(ErrV5Contexto, cam+".mode", "mode deve ser hermetic_ir_only")
	}
	for _, k := range []string{"inherit_parent_history", "allow_full_repo_scan"} {
		if v, e := booleano(cip, k); e && v {
			c.falha(ErrV5Contexto, cam+"."+k, "%s deve ser false", k)
		}
	}
	minimoItens(c, cam, cip, "allowed_context_sources", 2)
}

// minimoItens exige uma lista com ao menos n itens, quando ela existe.
func minimoItens(c *ctx, caminho string, m obj, k string, n int) {
	if l, ok := lista(m, k); ok && len(l) < n {
		c.falha(ErrV5Estrutura, juntar(caminho, k), "a lista exige ao menos %d itens", n)
	}
}

// exigeVerdadeiro reporta a chave booleana que não é true.
func exigeVerdadeiro(c *ctx, caminho string, m obj, k string) {
	if v, ok := booleano(m, k); ok && !v {
		c.falha(ErrV5Estrutura, juntar(caminho, k), "%s deve ser true", k)
	}
}

func regraExecucao(c *ctx, raiz obj) {
	rt, ok := objeto(raiz, caminhoRT)
	if !ok {
		return
	}
	for _, k := range []string{"max_parallel_workers", "max_parallel_subagents"} {
		if n, ok := inteiro(rt, k); ok && n < 1 {
			c.falha(ErrV5Estrutura, juntar(caminhoRT, k), "%s deve ser maior ou igual a 1", k)
		}
	}
	if idem, ok := objeto(rt, "idempotency"); ok {
		exigeVerdadeiro(c, caminhoRT+".idempotency", idem, "enabled")
	}
	if tdd, ok := objeto(rt, "tdd_policy"); ok {
		cam := caminhoRT + ".tdd_policy"
		exigeVerdadeiro(c, cam, tdd, "enabled")
		exigeVerdadeiro(c, cam, tdd, "fail_fast_on_contract_violation")
		minimoItens(c, cam, tdd, "enforce_on_stages", 1)
	}
}

func regraObservabilidade(c *ctx, raiz obj) {
	obs, ok := objeto(raiz, "observability")
	if !ok {
		return
	}
	if v, e := texto(obs, "standard"); e && !strings.HasPrefix(v, "OpenTelemetry") {
		c.falha(ErrV5Estrutura, "observability.standard", "standard deve começar com OpenTelemetry")
	}
	if v, e := texto(obs, "trace_propagation"); e && v != "W3C-TraceContext" {
		c.falha(ErrV5Estrutura, "observability.trace_propagation", "trace_propagation deve ser W3C-TraceContext")
	}
}

func regraRoteamento(c *ctx, raiz obj) {
	dre, ok := objeto(raiz, "dynamic_routing_engine")
	if !ok {
		return
	}
	exigeVerdadeiro(c, "dynamic_routing_engine", dre, "enabled")
	if v, e := texto(dre, "workspace_template"); e && !strings.Contains(v, "{route_id}") {
		c.falha(ErrV5Estrutura, "dynamic_routing_engine.workspace_template", "workspace_template deve conter {route_id}")
	}
	if rotas, e := objeto(dre, "routes"); e && len(rotas) < 1 {
		c.falha(ErrV5Estrutura, "dynamic_routing_engine.routes", "ao menos 1 rota é obrigatória")
	}
}

func regraRegistro(c *ctx, raiz obj) {
	reg, ok := objeto(raiz, "ir_contract_registry")
	if !ok {
		return
	}
	igual := func(k, esperado string) {
		if v, e := texto(reg, k); e && v != esperado {
			c.falha(ErrV5Estrutura, "ir_contract_registry."+k, "%s deve ser %s", k, esperado)
		}
	}
	igual("enforcement_mode", "strict_executable_boundary")
	igual("hash_algorithm", "sha256")
	if cs, e := objeto(reg, "contracts"); e {
		regraContratos(c, cs)
	}
}

func regraContratos(c *ctx, cs obj) {
	if len(cs) < 2 {
		c.falha(ErrV5Estrutura, "ir_contract_registry.contracts", "ao menos 2 contratos versionados são obrigatórios")
	}
	for _, nome := range chavesOrdenadas(cs) {
		cam := "ir_contract_registry.contracts." + nome
		if !contratoNomeValido(nome) {
			c.falha(ErrV5Estrutura, cam, "nome de contrato deve seguir <Nome>IR@X.Y.Z")
		}
		if def, ok := cs[nome].(map[string]any); ok {
			exigeCampos(c, cam, def, []campo{{"required_fields", 'l'}, {"preconditions", 'l'},
				{"postconditions", 'l'}, {"failure_policy", 's'}})
		} else {
			c.falha(ErrV5Estrutura, cam, "tipo errado: esperado objeto")
		}
	}
}

// contratoNomeValido confere ^[A-Za-z0-9_]+IR@[0-9]+\.[0-9]+\.[0-9]+$.
func contratoNomeValido(s string) bool {
	nome, versao, ok := strings.Cut(s, "@")
	if !ok || len(nome) < 3 || !strings.HasSuffix(nome, "IR") {
		return false
	}
	for i := 0; i < len(nome); i++ {
		r := nome[i]
		if !ehMinuscula(r) && !ehDigito(r) && r != '_' && (r < 'A' || r > 'Z') {
			return false
		}
	}
	partes := strings.Split(versao, ".")
	if len(partes) != 3 {
		return false
	}
	return soDigitos(partes[0]) && soDigitos(partes[1]) && soDigitos(partes[2])
}
