package v5

import "unicode/utf8"

// regraCampos aplica os padrões, enums e campos de nó do schema v5.3 (lacunas L2, L3, L4 e L9).
func regraCampos(c *ctx, raiz obj) {
	regraPadroesTopo(c, raiz)
	regraTrigger(c, raiz)
	for _, n := range nosObjetos(raiz) {
		regraCamposNo(c, n)
	}
}

// padraoDe confere o texto de uma chave, quando ela existe como texto.
func padraoDe(c *ctx, caminho string, m obj, k string, ok func(string) bool, msg string) {
	s, e := texto(m, k)
	if e && c.op.PermitirMarcadores && temMarcador(s) {
		return
	}
	if e && !ok(s) {
		c.falha(ErrV5Estrutura, juntar(caminho, k), "%s", msg)
	}
}

func minimoRunas(n int) func(string) bool {
	return func(s string) bool { return utf8.RuneCountInString(s) >= n }
}

func regraPadroesTopo(c *ctx, raiz obj) {
	padraoDe(c, "", raiz, "dag_id", dagIDValido, "dag_id deve casar com ^[a-z0-9][a-z0-9-]*$ (mínimo 3)")
	padraoDe(c, "", raiz, "version", versaoValida, "version deve casar com ^5\\.[3-9]\\.[0-9]+$")
	padraoDe(c, "", raiz, "architecture_pattern", minimoRunas(10), "architecture_pattern exige 10 caracteres")
	padraoDe(c, "", raiz, "status", minimoRunas(3), "status exige 3 caracteres")
	if pca, ok := objeto(raiz, "process_conformation_analysis"); ok {
		padraoDe(c, "process_conformation_analysis", pca, "complexity_tier", tierValido,
			"complexity_tier deve ser micro, standard ou enterprise")
	}
}

func tierValido(s string) bool {
	return s == "micro" || s == "standard" || s == "enterprise"
}

func triggerValido(s string) bool {
	switch s {
	case "manual", "cron", "file_change", "processo_fim", "webhook":
		return true
	}
	return false
}

// regraTrigger confere o trigger opcional da política de execução (extensão D4).
func regraTrigger(c *ctx, raiz obj) {
	rt, ok := objeto(raiz, "runtime_execution_policy")
	if !ok {
		return
	}
	v, existe := rt["trigger"]
	if !existe {
		return
	}
	caminho := "runtime_execution_policy.trigger"
	tg, ok := v.(map[string]any)
	if !ok {
		c.falha(ErrV5Estrutura, caminho, "tipo errado: esperado objeto")
		return
	}
	exigeCampos(c, caminho, tg, []campo{{"type", 's'}})
	padraoDe(c, caminho, tg, "type", triggerValido, "trigger.type fora do enum (manual, cron, file_change, processo_fim, webhook)")
	if cfg, existe := tg["config"]; existe && !tipoConfere(cfg, 'o') {
		c.falha(ErrV5Estrutura, caminho+".config", "tipo errado: esperado objeto")
	}
}

func regraCamposNo(c *ctx, n noRef) {
	exigeCampos(c, n.caminho, n.m, []campo{{"name", 's'}, {"quality_gate", 'o'}, {"runtime_binding", 'o'}})
	padraoDe(c, n.caminho, n.m, "id", idNoValido, "id deve casar com ^n[0-9]{2,3}_[a-z0-9_]+$")
	padraoDe(c, n.caminho, n.m, "execution_type", tipoValido, "execution_type fora do enum do schema")
	if v, existe := n.m["legacy_id"]; existe {
		if s, ok := v.(string); !ok || s == "" {
			c.falha(ErrV5Estrutura, n.caminho+".legacy_id", "legacy_id deve ser texto não vazio")
		}
	}
}
