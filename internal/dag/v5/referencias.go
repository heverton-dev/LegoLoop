package v5

import (
	"fmt"
	"strings"
)

// regraReferencias confere cluster, contratos, saída obrigatória e guardrail do eval.
func regraReferencias(c *ctx, raiz obj) {
	clusters, _ := objeto(raiz, "clusters")
	registro := contratosRegistrados(raiz)
	usados := map[string]bool{}
	for _, n := range nosObjetos(raiz) {
		if cid, ok := texto(n.m, "cluster_id"); ok {
			if _, existe := clusters[cid]; existe {
				usados[cid] = true
			} else {
				c.falha(ErrV5Referencia, n.caminho+".cluster_id", "cluster %q não está registrado", cid)
			}
		}
		contratosDoNo(c, n, registro)
		guardrailEval(c, n)
	}
	for _, nome := range chavesOrdenadas(clusters) {
		if !usados[nome] {
			c.falha(ErrV5Referencia, "clusters."+nome, "cluster %q não tem nenhum nó", nome)
		}
	}
}

// contratosDoNo exige ao menos uma saída e contratos registrados.
func contratosDoNo(c *ctx, n noRef, registro map[string]bool) {
	if len(textosDe(n.m, "output_contracts")) == 0 {
		c.falha(ErrV5Estrutura, n.caminho+".output_contracts", "o nó deve emitir ao menos um output_contract")
	}
	for _, k := range []string{"input_contracts", "output_contracts"} {
		for i, nome := range textosDe(n.m, k) {
			if !registro[nome] {
				c.falha(ErrV5Referencia, fmt.Sprintf("%s.%s[%d]", n.caminho, k, i), "contrato %q não está registrado", nome)
			}
		}
	}
}

// guardrailEval exige safety_guardrail com no_auto_mutation no nó de avaliação.
func guardrailEval(c *ctx, n noRef) {
	if textoOuVazio(n.m, "execution_type") != tipoAvaliacao {
		return
	}
	if !strings.Contains(textoOuVazio(n.m, "safety_guardrail"), "no_auto_mutation") {
		c.falha(ErrV5Estrutura, n.caminho+".safety_guardrail", "nó de avaliação exige safety_guardrail com no_auto_mutation")
	}
}
