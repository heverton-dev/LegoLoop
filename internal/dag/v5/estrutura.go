package v5

import (
	"sort"
	"strings"
)

// campo descreve uma chave obrigatória e o tipo JSON esperado:
// s texto, i inteiro, b booleano, o objeto, l lista.
type campo struct {
	nome string
	tipo byte
}

// secao liga um caminho de objetos aos campos obrigatórios dele.
type secao struct {
	caminho []string
	campos  []campo
}

func nomeTipo(t byte) string {
	switch t {
	case 's':
		return "texto"
	case 'i':
		return "inteiro"
	case 'b':
		return "booleano"
	case 'o':
		return "objeto"
	}
	return "lista"
}

func tipoConfere(v any, t byte) bool {
	switch t {
	case 's':
		_, ok := v.(string)
		return ok
	case 'i':
		_, ok := inteiro(obj{"v": v}, "v")
		return ok
	case 'b':
		_, ok := v.(bool)
		return ok
	case 'o':
		_, ok := v.(map[string]any)
		return ok
	}
	_, ok := v.([]any)
	return ok
}

func juntar(caminho, nome string) string {
	if caminho == "" {
		return nome
	}
	return caminho + "." + nome
}

// exigeCampos reporta chave ausente e tipo errado de cada campo.
func exigeCampos(c *ctx, caminho string, m obj, campos []campo) {
	for _, f := range campos {
		v, ok := m[f.nome]
		switch {
		case !ok:
			c.falha(ErrV5Estrutura, juntar(caminho, f.nome), "chave obrigatória ausente")
		case !tipoConfere(v, f.tipo):
			c.falha(ErrV5Estrutura, juntar(caminho, f.nome), "tipo errado: esperado %s", nomeTipo(f.tipo))
		}
	}
}

// alvo desce por uma sequência de objetos.
func alvo(raiz obj, caminho []string) (obj, bool) {
	m := raiz
	for _, k := range caminho {
		filho, ok := objeto(m, k)
		if !ok {
			return nil, false
		}
		m = filho
	}
	return m, true
}

func camposTopo() []campo {
	return []campo{
		{"dag_id", 's'}, {"version", 's'}, {"architecture_pattern", 's'}, {"status", 's'},
		{"process_conformation_analysis", 'o'}, {"metadata", 'o'}, {"runtime_execution_policy", 'o'},
		{"observability", 'o'}, {"dynamic_routing_engine", 'o'}, {"ir_contract_registry", 'o'},
		{"clusters", 'o'}, {"nodes", 'l'},
	}
}

func secoes() []secao {
	rt := "runtime_execution_policy"
	return []secao{
		{[]string{"process_conformation_analysis"}, []campo{{"source_process_summary", 's'}, {"complexity_tier", 's'},
			{"atomic_decomposition_rationale", 's'}, {"parallelism_opportunities_detected", 'b'},
			{"requires_human_approval_gates", 'b'}, {"requires_independent_qa", 'b'}}},
		{[]string{"metadata"}, []campo{{"organization", 's'}, {"domain", 's'}, {"created_at", 's'}, {"design_principles", 'l'}}},
		{[]string{rt}, []campo{{"engine_target", 's'}, {"max_parallel_workers", 'i'}, {"max_parallel_subagents", 'i'},
			{"context_isolation_policy", 'o'}, {"idempotency", 'o'}, {"retry_and_recovery", 'o'},
			{"tdd_policy", 'o'}, {"budget_governance", 'o'}}},
		{[]string{rt, "context_isolation_policy"}, []campo{{"mode", 's'}, {"inherit_parent_history", 'b'},
			{"allow_full_repo_scan", 'b'}, {"prompt_caching", 'b'}, {"allowed_context_sources", 'l'}}},
		{[]string{rt, "idempotency"}, []campo{{"enabled", 'b'}, {"key_formula", 's'}, {"isolation_level", 's'}}},
		{[]string{rt, "tdd_policy"}, []campo{{"enabled", 'b'}, {"runner", 's'}, {"enforce_on_stages", 'l'},
			{"fail_fast_on_contract_violation", 'b'}}},
		{[]string{"observability"}, []campo{{"standard", 's'}, {"trace_propagation", 's'}, {"exporters", 'l'},
			{"mandatory_span_attributes", 'l'}}},
		{[]string{"dynamic_routing_engine"}, []campo{{"enabled", 'b'}, {"workspace_template", 's'}, {"routes", 'o'},
			{"selection_rules", 'l'}}},
		{[]string{"ir_contract_registry"}, []campo{{"registry_version", 's'}, {"enforcement_mode", 's'},
			{"hash_algorithm", 's'}, {"contracts", 'o'}}},
	}
}

// regraSecoes confere as chaves de topo e as seções de objeto fixo.
func regraSecoes(c *ctx, raiz obj) {
	exigeCampos(c, "", raiz, camposTopo())
	for _, s := range secoes() {
		if m, ok := alvo(raiz, s.caminho); ok {
			exigeCampos(c, strings.Join(s.caminho, "."), m, s.campos)
		}
	}
}

func camposCluster() []campo {
	return []campo{{"role", 's'}, {"lead_agent", 's'}, {"subagents", 'l'}, {"authorized_tools", 'l'}, {"execution_mode", 's'}}
}

// chavesOrdenadas devolve as chaves do objeto em ordem alfabética.
func chavesOrdenadas(m obj) []string {
	chaves := make([]string, 0, len(m))
	for k := range m {
		chaves = append(chaves, k)
	}
	sort.Strings(chaves)
	return chaves
}

// regraClusters exige ao menos 1 cluster e os campos de cada um.
func regraClusters(c *ctx, raiz obj) {
	cl, ok := objeto(raiz, "clusters")
	if !ok {
		return
	}
	if len(cl) < 1 {
		c.falha(ErrV5Estrutura, "clusters", "ao menos 1 cluster é obrigatório")
	}
	for _, id := range chavesOrdenadas(cl) {
		caminho := "clusters." + id
		if m, ok := cl[id].(map[string]any); ok {
			exigeCampos(c, caminho, m, camposCluster())
		} else {
			c.falha(ErrV5Estrutura, caminho, "tipo errado: esperado objeto")
		}
	}
}
