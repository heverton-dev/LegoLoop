package v5

import "fmt"

// regraTransitivo aplica o achado A5: todo input_contract existe no registro
// e sai de um ancestral transitivo do nó.
func regraTransitivo(c *ctx, raiz obj) {
	g := montarGrafo(raiz)
	registro := contratosRegistrados(raiz)
	for _, n := range g.nos {
		id, ok := texto(n.m, "id")
		if !ok {
			continue
		}
		disponiveis := g.saidasDe(id)
		for i, nome := range textosDe(n.m, "input_contracts") {
			cam := fmt.Sprintf("%s.input_contracts[%d]", n.caminho, i)
			if !registro[nome] {
				c.falha(ErrV5A5, cam, "contrato %q não está registrado", nome)
			} else if !disponiveis[nome] {
				c.falha(ErrV5A5, cam, "contrato %q não sai de nenhum ancestral", nome)
			}
		}
	}
}

// saidasDe reúne os output_contracts de todos os ancestrais do nó.
func (g grafo) saidasDe(id string) map[string]bool {
	por := map[string]obj{}
	for _, n := range g.nos {
		if s, ok := texto(n.m, "id"); ok {
			por[s] = n.m
		}
	}
	saidas := map[string]bool{}
	for anc := range g.ancestrais(id) {
		for _, nome := range textosDe(por[anc], "output_contracts") {
			saidas[nome] = true
		}
	}
	return saidas
}

// contratosRegistrados devolve os nomes de ir_contract_registry.contracts.
func contratosRegistrados(raiz obj) map[string]bool {
	out := map[string]bool{}
	reg, _ := objeto(raiz, "ir_contract_registry")
	cs, _ := objeto(reg, "contracts")
	for nome := range cs {
		out[nome] = true
	}
	return out
}
