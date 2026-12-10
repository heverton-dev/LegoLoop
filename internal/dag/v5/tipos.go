package v5

// Tipos de execução do contrato v5.3 (validate_dag_ir_v5.3.py, VALID_EXECUTION_TYPES).
const (
	tipoDeterministico = "deterministic"
	tipoRamoParalelo   = "parallel_branch"
	tipoBarreiraRota   = "barrier_router"
	tipoBarreiraDet    = "deterministic_barrier"
	tipoClusterAgente  = "agentic_cluster"
	tipoHITL           = "human_in_the_loop"
	tipoPortaCondicao  = "conditional_gate"
	tipoAvaliacao      = "async_sandbox_eval"
	tipoSubprocesso    = "subprocess_call"
	tipoMCP            = "mcp_call"
)

func tipoValido(t string) bool {
	switch t {
	case tipoDeterministico, tipoRamoParalelo, tipoBarreiraRota, tipoBarreiraDet,
		tipoClusterAgente, tipoHITL, tipoPortaCondicao, tipoAvaliacao,
		tipoSubprocesso, tipoMCP:
		return true
	}
	return false
}

// tipoZeroToken indica os tipos que exigem llm_tokens_budget igual a 0.
func tipoZeroToken(t string) bool {
	return t == tipoDeterministico || t == tipoBarreiraDet || t == tipoSubprocesso
}
