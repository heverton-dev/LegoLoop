package v5

import "fmt"

// regraRotas aplica o achado A6: regras de seleção e etapas do TDD apontam para itens reais.
func regraRotas(c *ctx, raiz obj) {
	regrasSelecao(c, raiz)
	estagiosTDD(c, raiz)
}

func regrasSelecao(c *ctx, raiz obj) {
	dre, ok := objeto(raiz, "dynamic_routing_engine")
	regras, okRegras := lista(dre, "selection_rules")
	if !ok || !okRegras {
		return
	}
	rotas, _ := objeto(dre, "routes")
	for i, bruta := range regras {
		cam := fmt.Sprintf("dynamic_routing_engine.selection_rules[%d]", i)
		regra, ok := bruta.(map[string]any)
		if !ok {
			c.falha(ErrV5Estrutura, cam, "tipo errado: esperado objeto")
			continue
		}
		for _, k := range []string{"select", "default"} {
			if destino, existe := texto(regra, k); existe {
				if _, achou := rotas[destino]; !achou {
					c.falha(ErrV5A6, juntar(cam, k), "rota %q não existe em routes", destino)
				}
			}
		}
	}
}

func estagiosTDD(c *ctx, raiz obj) {
	tdd, ok := alvo(raiz, []string{caminhoRT, "tdd_policy"})
	if !ok {
		return
	}
	lst, _ := lista(tdd, "enforce_on_stages")
	ids := map[string]bool{}
	for _, n := range nosObjetos(raiz) {
		if id, ok := texto(n.m, "id"); ok {
			ids[id] = true
		}
	}
	for i, v := range lst {
		if s, ok := v.(string); !ok || !ids[s] {
			c.falha(ErrV5A6, fmt.Sprintf("%s.tdd_policy.enforce_on_stages[%d]", caminhoRT, i), "etapa não aponta para um nó real")
		}
	}
}
