package processo

import "strings"

// nosV5 liga o id de cada etapa ao id do nó v5, na ordem recebida (a ordem topológica de Ordem).
func nosV5(es []Etapa) map[string]string {
	nos := make(map[string]string, len(es))
	for i, e := range es {
		nos[e.ID] = idV5(i+1, len(es), e.ID)
	}
	return nos
}

// pascalV5 troca nome_com_sublinhado por NomeComSublinhado.
func pascalV5(id string) string {
	var b strings.Builder
	for _, parte := range strings.Split(id, "_") {
		if parte != "" {
			b.WriteString(strings.ToUpper(parte[:1]) + parte[1:])
		}
	}
	return b.String()
}

// saidasV5 dá o nome do contrato de saída de cada etapa: N<NN><Pascal>IR@<versão do processo>.
func saidasV5(es []Etapa, nos map[string]string, versao string) map[string]string {
	saida := make(map[string]string, len(es))
	for _, e := range es {
		saida[e.ID] = pascalV5(nos[e.ID]) + "IR@" + versao
	}
	return saida
}

// registroV5 cria um contrato de saída por nó. Devolve o registro (nome para corpo) e o nome da saída de cada etapa.
func registroV5(es []Etapa, nos map[string]string, versao string) (map[string]any, map[string]string) {
	saida := saidasV5(es, nos, versao)
	contratos := make(map[string]any, len(es))
	for _, e := range es {
		contratos[saida[e.ID]] = corpoContratoV5(e, entradasV5(e, saida))
	}
	return contratos, saida
}

// entradasV5 são as saídas das dependências diretas da etapa.
func entradasV5(e Etapa, saida map[string]string) []string {
	in := make([]string, 0, len(e.Depende))
	for _, d := range e.Depende {
		in = append(in, saida[d])
	}
	return in
}

func corpoContratoV5(e Etapa, entradas []string) map[string]any {
	pre := []string{"input_accessible"}
	if len(entradas) > 0 {
		pre = make([]string, 0, len(entradas))
		for _, in := range entradas {
			pre = append(pre, in+".valid")
		}
	}
	c := map[string]any{
		"required_fields": []string{"artifact_path", "checksum_sha256"},
		"preconditions":   pre,
		"postconditions":  []string{"integrity_verified"},
		"failure_policy":  "retry_then_escalate",
	}
	if e.Produz.Esquema != "" {
		c["schema_ref"] = e.Produz.Esquema
	} else {
		c["provisional"] = true
	}
	return c
}
