package v5

// regraChamadas confere identidade única dos nós (L10) e os dados de mcp_call (L11, decisão D8).
func regraChamadas(c *ctx, raiz obj) {
	vistos := map[string]string{}
	legados := map[string]string{}
	for _, n := range nosObjetos(raiz) {
		unico(c, vistos, n, "id", "id de nó duplicado")
		unico(c, legados, n, "legacy_id", "legacy_id duplicado")
		if textoOuVazio(n.m, "execution_type") == tipoMCP {
			chamadaMCP(c, n)
		}
	}
}

// unico registra o valor de n.m[k] e reporta repetição.
func unico(c *ctx, vistos map[string]string, n noRef, k, msg string) {
	v, ok := texto(n.m, k)
	if !ok || v == "" {
		return
	}
	if antes, dup := vistos[v]; dup {
		c.falha(ErrV5Duplicado, n.caminho+"."+k, "%s: %q já aparece em %s", msg, v, antes)
		return
	}
	vistos[v] = n.caminho
}

// chamadaMCP exige mcp_call com server e tool não vazios.
func chamadaMCP(c *ctx, n noRef) {
	caminho := n.caminho + ".mcp_call"
	m, ok := objeto(n.m, "mcp_call")
	if !ok {
		c.falha(ErrV5Chamada, caminho, "nó mcp_call exige o objeto mcp_call com server e tool")
		return
	}
	for _, k := range []string{"server", "tool"} {
		if s, ok := texto(m, k); !ok || s == "" {
			c.falha(ErrV5Chamada, juntar(caminho, k), "%s deve ser texto não vazio", k)
		}
	}
}
