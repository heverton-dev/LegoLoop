package v5

import "fmt"

// regraOndas confere dependências, ondas, paralelismo e ciclo do grafo.
func regraOndas(c *ctx, raiz obj) {
	g := montarGrafo(raiz)
	ondas := map[string]int{}
	for _, n := range g.nos {
		if id, ok := texto(n.m, "id"); ok {
			if w, ok := inteiro(n.m, "wave"); ok {
				ondas[id] = w
			}
		}
	}
	for _, n := range g.nos {
		dependencias(c, n, ondas, g)
	}
	paralelismo(c, raiz, ondas)
	if g.ciclico() {
		c.falha(ErrV5Ciclo, "nodes", "o grafo de depends_on tem ciclo")
	}
}

// dependencias reporta dependência inexistente e onda menor ou igual à da dependência.
func dependencias(c *ctx, n noRef, ondas map[string]int, g grafo) {
	w, temOnda := inteiro(n.m, "wave")
	for i, dep := range textosDe(n.m, "depends_on") {
		cam := fmt.Sprintf("%s.depends_on[%d]", n.caminho, i)
		if _, existe := g.deps[dep]; !existe {
			c.falha(ErrV5Referencia, cam, "dependência %q não existe", dep)
			continue
		}
		if wd, ok := ondas[dep]; ok && temOnda && w <= wd {
			c.falha(ErrV5Onda, cam, "wave %d deve ser maior que a wave %d de %q", w, wd, dep)
		}
	}
}

// paralelismo exige max_parallel_workers >= 2 quando uma onda tem mais de um nó.
func paralelismo(c *ctx, raiz obj, ondas map[string]int) {
	por := map[int]int{}
	for _, w := range ondas {
		por[w]++
	}
	rt, _ := objeto(raiz, caminhoRT)
	trab, ok := inteiro(rt, "max_parallel_workers")
	if !ok || trab >= 2 {
		return
	}
	for w, qtd := range por {
		if qtd > 1 {
			c.falha(ErrV5Onda, caminhoRT+".max_parallel_workers", "a wave %d tem %d nós e exige max_parallel_workers >= 2", w, qtd)
			return
		}
	}
}

// ciclico aplica Kahn e informa se algum nó ficou sem ser processado.
func (g grafo) ciclico() bool {
	grau := map[string]int{}
	filhos := map[string][]string{}
	for id, ds := range g.deps {
		grau[id] += 0
		for _, d := range ds {
			if _, ok := g.deps[d]; ok {
				grau[id]++
				filhos[d] = append(filhos[d], id)
			}
		}
	}
	var fila []string
	for id, n := range grau {
		if n == 0 {
			fila = append(fila, id)
		}
	}
	processados := 0
	for len(fila) > 0 {
		id := fila[0]
		fila = fila[1:]
		processados++
		for _, f := range filhos[id] {
			grau[f]--
			if grau[f] == 0 {
				fila = append(fila, f)
			}
		}
	}
	return processados != len(grau)
}
