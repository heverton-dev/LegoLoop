package v5

import "testing"

func TestGovernanca(t *testing.T) {
	for _, nome := range []string{"A1_hitl_ausente", "hitl_sem_hash"} {
		exigeCodigo(t, nome, Validar(casoPorNome(t, nome), Opcoes{}), ErrV5A1)
	}
	for _, nome := range []string{"A2_qa_sem_remediacao", "remediacao_ciclos_5", "remediacao_destino_ruim"} {
		exigeCodigo(t, nome, Validar(casoPorNome(t, nome), Opcoes{}), ErrV5A2)
	}
	for _, nome := range []string{"hitl_com_hash", "remediacao_ok_com_qa"} {
		exigeAprovado(t, nome, Validar(casoPorNome(t, nome), Opcoes{}))
	}
}

func TestGovernancaExtras(t *testing.T) {
	semCiclos := func(r map[string]any) {
		no(r, 1)["remediation_policy"] = map[string]any{"on_fail_route_to": []any{"n01_ingress_normalize"}}
	}
	exigeCodigo(t, "sem max_cycles", Validar(mutar(t, semCiclos), Opcoes{}), ErrV5A2)
	naoObjeto := func(r map[string]any) { no(r, 1)["remediation_policy"] = "x" }
	exigeCodigo(t, "remediation não objeto", Validar(mutar(t, naoObjeto), Opcoes{}), ErrV5Estrutura)
	hitlComGate := func(r map[string]any) {
		sub(r, "process_conformation_analysis")["requires_human_approval_gates"] = true
		no(r, 0)["execution_type"] = tipoHITL
		no(r, 0)["hash_pinned"] = true
	}
	exigeAprovado(t, "gate com HITL", Validar(mutar(t, hitlComGate), Opcoes{}))
	pinFalso := func(r map[string]any) {
		no(r, 0)["execution_type"] = tipoHITL
		no(r, 0)["hash_pinned"] = false
	}
	exigeCodigo(t, "hash_pinned false", Validar(mutar(t, pinFalso), Opcoes{}), ErrV5A1)
}
