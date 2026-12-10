package v5

import "fmt"

const maxCiclosRemediacao = 3

// regraGovernanca aplica os achados A1 (aprovação humana) e A2 (QA e remediação).
func regraGovernanca(c *ctx, raiz obj) {
	pca, _ := objeto(raiz, "process_conformation_analysis")
	nos := nosObjetos(raiz)
	regraHITL(c, pca, nos)
	regraRemediacao(c, pca, nos)
}

// regraHITL exige nó HITL quando há gate humano e hash_pinned em todo nó HITL.
func regraHITL(c *ctx, pca obj, nos []noRef) {
	tem := false
	for _, n := range nos {
		if textoOuVazio(n.m, "execution_type") != tipoHITL {
			continue
		}
		tem = true
		if v, ok := booleano(n.m, "hash_pinned"); !ok || !v {
			c.falha(ErrV5A1, n.caminho+".hash_pinned", "nó %s exige hash_pinned true", tipoHITL)
		}
	}
	if v, ok := booleano(pca, "requires_human_approval_gates"); ok && v && !tem {
		c.falha(ErrV5A1, "process_conformation_analysis.requires_human_approval_gates", "gate humano exige ao menos um nó %s", tipoHITL)
	}
}

// regraRemediacao exige remediação no QA independente e valida cada política.
func regraRemediacao(c *ctx, pca obj, nos []noRef) {
	ids := map[string]bool{}
	for _, n := range nos {
		if id, ok := texto(n.m, "id"); ok {
			ids[id] = true
		}
	}
	tem := false
	for _, n := range nos {
		bruto, existe := n.m["remediation_policy"]
		if !existe {
			continue
		}
		tem = true
		pol, ok := bruto.(map[string]any)
		if !ok {
			c.falha(ErrV5Estrutura, n.caminho+".remediation_policy", "tipo errado: esperado objeto")
			continue
		}
		politicaRemediacao(c, n.caminho+".remediation_policy", pol, ids)
	}
	if v, ok := booleano(pca, "requires_independent_qa"); ok && v && !tem {
		c.falha(ErrV5A2, "process_conformation_analysis.requires_independent_qa", "QA independente exige um nó com remediation_policy")
	}
}

// politicaRemediacao confere max_cycles e os destinos de uma política.
func politicaRemediacao(c *ctx, caminho string, pol obj, ids map[string]bool) {
	n, ok := inteiro(pol, "max_cycles")
	if !ok || n < 1 || n > maxCiclosRemediacao {
		c.falha(ErrV5A2, caminho+".max_cycles", "max_cycles deve ficar entre 1 e %d", maxCiclosRemediacao)
	}
	alvos, ok := lista(pol, "on_fail_route_to")
	if !ok || len(alvos) == 0 {
		c.falha(ErrV5A2, caminho+".on_fail_route_to", "on_fail_route_to exige lista com ao menos 1 destino")
		return
	}
	for i, a := range alvos {
		if s, ok := a.(string); !ok || !ids[s] {
			c.falha(ErrV5A2, fmt.Sprintf("%s.on_fail_route_to[%d]", caminho, i), "destino de remediação inexistente")
		}
	}
}
