package v5

// grafo guarda as dependências declaradas, indexadas pelo id do nó.
type grafo struct {
	nos  []noRef
	deps map[string][]string
}

// montarGrafo lê id e depends_on de cada nó objeto, ignorando valores de tipo errado.
func montarGrafo(raiz obj) grafo {
	g := grafo{nos: nosObjetos(raiz), deps: map[string][]string{}}
	for _, n := range g.nos {
		id, ok := texto(n.m, "id")
		if !ok {
			continue
		}
		g.deps[id] = textosDe(n.m, "depends_on")
	}
	return g
}

// textosDe devolve os itens de texto de uma lista, ignorando os demais.
func textosDe(m obj, k string) []string {
	lst, _ := lista(m, k)
	var out []string
	for _, v := range lst {
		if s, ok := v.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// ancestrais devolve todos os nós alcançáveis por depends_on, sem repetição e sem recursão.
func (g grafo) ancestrais(id string) map[string]bool {
	vistos := map[string]bool{}
	pilha := append([]string(nil), g.deps[id]...)
	for len(pilha) > 0 {
		atual := pilha[len(pilha)-1]
		pilha = pilha[:len(pilha)-1]
		if vistos[atual] {
			continue
		}
		vistos[atual] = true
		pilha = append(pilha, g.deps[atual]...)
	}
	return vistos
}
