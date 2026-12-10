package processo

// Modos de execução que a etapa declara e que o DAG v5 recebe como tipo de nó.
const (
	ExecDeterministico = "deterministic"
	ExecBarreira       = "deterministic_barrier"
	ExecHumano         = "human_in_the_loop"
	ExecAgentico       = "agentic_cluster"
	// ExecSubprocesso nunca é declarado: a etapa com Compoe recebe este modo.
	ExecSubprocesso = "subprocess_call"
)

// execucaoDeclaravel diz se o valor pode aparecer em Etapa.Execucao. Vazio vale agentic_cluster.
func execucaoDeclaravel(v string) bool {
	switch v {
	case "", ExecDeterministico, ExecBarreira, ExecHumano, ExecAgentico:
		return true
	}
	return false
}

// ClassificarEtapa devolve o execution_type da etapa no DAG v5. Compoe vale subprocess_call, Execucao vazia vale
// agentic_cluster. Valor que a etapa não pode declarar devolve vazio (Validate já o recusa).
func ClassificarEtapa(e Etapa) string {
	switch {
	case e.Compoe != "":
		return ExecSubprocesso
	case e.Execucao == "":
		return ExecAgentico
	case execucaoDeclaravel(e.Execucao):
		return e.Execucao
	}
	return ""
}

// validarExecucao recusa modo fora da lista declarável e modo declarado numa etapa composta.
func (e Etapa) validarExecucao() error {
	switch {
	case !execucaoDeclaravel(e.Execucao):
		return invalido("etapa %q: execução %q (use deterministic, deterministic_barrier, human_in_the_loop ou agentic_cluster)", e.ID, e.Execucao)
	case e.Execucao != "" && e.Compoe != "":
		return invalido("etapa %q: a etapa que compõe %q recebe subprocess_call e não aceita execução", e.ID, e.Compoe)
	}
	return nil
}
