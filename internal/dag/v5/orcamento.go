package v5

const maxEntradaAgentica = 32000

// faixaTier devolve o intervalo de nós do tier; max 0 significa sem teto.
func faixaTier(tier string) (min, max int) {
	switch tier {
	case "micro":
		return 3, 7
	case "standard":
		return 8, 18
	case "enterprise":
		return 19, 0
	}
	return 0, 0
}

// regraTier aplica o achado A3: a contagem de nós deve caber no complexity_tier.
func regraTier(c *ctx, raiz obj) {
	pca, ok := objeto(raiz, "process_conformation_analysis")
	lst, okNos := lista(raiz, "nodes")
	tier, okTier := texto(pca, "complexity_tier")
	if !ok || !okNos || !okTier || !tierValido(tier) {
		return
	}
	min, max := faixaTier(tier)
	n := len(lst)
	if n < min || (max > 0 && n > max) {
		c.falha(ErrV5A3, "process_conformation_analysis.complexity_tier",
			"tier %s não comporta %d nós (faixa %d a %d)", tier, n, min, max)
	}
}

// regraOrcamento aplica o achado A4 a cada nó.
func regraOrcamento(c *ctx, raiz obj) {
	for _, n := range nosObjetos(raiz) {
		orc, ok := objeto(n.m, "context_budget")
		if !ok {
			continue
		}
		tipo := textoOuVazio(n.m, "execution_type")
		cam := n.caminho + ".context_budget"
		if tipoZeroToken(tipo) {
			if v, ok := inteiro(orc, "llm_tokens_budget"); ok && v != 0 {
				c.falha(ErrV5A4, cam+".llm_tokens_budget", "tipo %s exige llm_tokens_budget 0", tipo)
			}
		}
		if tipo == tipoClusterAgente {
			if v, ok := inteiro(orc, "max_input_tokens"); !ok || v < 1 || v > maxEntradaAgentica {
				c.falha(ErrV5A4, cam+".max_input_tokens", "max_input_tokens deve ficar entre 1 e %d", maxEntradaAgentica)
			}
		}
	}
}
