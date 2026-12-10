package v5

import "fmt"

// noRef é um nó lido como objeto, com o caminho nodes[i].
type noRef struct {
	idx     int
	caminho string
	m       obj
}

// nosObjetos devolve só os nós que são objetos, sem reportar erro.
func nosObjetos(raiz obj) []noRef {
	lst, _ := lista(raiz, "nodes")
	var nos []noRef
	for i, raw := range lst {
		if m, ok := raw.(map[string]any); ok {
			nos = append(nos, noRef{idx: i, caminho: fmt.Sprintf("nodes[%d]", i), m: m})
		}
	}
	return nos
}

func camposNo() []campo {
	return []campo{
		{"id", 's'}, {"wave", 'i'}, {"cluster_id", 's'}, {"execution_type", 's'},
		{"depends_on", 'l'}, {"input_contracts", 'l'}, {"output_contracts", 'l'}, {"context_budget", 'o'},
	}
}

func camposOrcamento() []campo {
	return []campo{{"llm_tokens_budget", 'i'}, {"max_input_tokens", 'i'}}
}

// regraNosEstrutura confere o tipo de cada nó e os campos obrigatórios dele.
func regraNosEstrutura(c *ctx, raiz obj) {
	lst, ok := lista(raiz, "nodes")
	if !ok {
		return
	}
	for i, raw := range lst {
		caminho := fmt.Sprintf("nodes[%d]", i)
		if m, ok := raw.(map[string]any); ok {
			estruturaNo(c, caminho, m)
		} else {
			c.falha(ErrV5Estrutura, caminho, "tipo errado: esperado objeto")
		}
	}
}

func estruturaNo(c *ctx, caminho string, m obj) {
	exigeCampos(c, caminho, m, camposNo())
	if cb, ok := objeto(m, "context_budget"); ok {
		exigeCampos(c, caminho+".context_budget", cb, camposOrcamento())
	}
	for _, k := range []string{"depends_on", "input_contracts", "output_contracts"} {
		exigeTextos(c, caminho, m, k)
	}
	if w, ok := inteiro(m, "wave"); ok && w < 0 {
		c.falha(ErrV5Estrutura, caminho+".wave", "wave deve ser maior ou igual a 0")
	}
	if out, ok := lista(m, "output_contracts"); ok && len(out) == 0 {
		c.falha(ErrV5Estrutura, caminho+".output_contracts", "o nó deve emitir ao menos 1 contrato")
	}
}

// exigeTextos confere que todo item da lista m[k] é texto.
func exigeTextos(c *ctx, caminho string, m obj, k string) {
	lst, ok := lista(m, k)
	if !ok {
		return
	}
	for i, v := range lst {
		if _, ok := v.(string); !ok {
			c.falha(ErrV5Estrutura, fmt.Sprintf("%s.%s[%d]", caminho, k, i), "tipo errado: esperado texto")
		}
	}
}
