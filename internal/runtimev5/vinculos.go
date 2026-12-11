package runtimev5

// Vinculo descreve um contrato do runtime v5, o status e o teste que o prova.
// O status implemented exige um teste de contrato existente e verde.
type Vinculo struct {
	Nome   string
	Status string
	Teste  string
}

// Vinculos lista o status de cada contrato do runtime. O gerador do DAG segue emitindo
// requires_runtime_adapter até que o runner use este pacote.
func Vinculos() []Vinculo {
	return []Vinculo{
		{Nome: "wave_camada_real", Status: "implemented", Teste: "TestConferirOndas"},
		{Nome: "llm_tokens_budget", Status: "implemented", Teste: "TestOrcamentoZero"},
		{Nome: "andon_max_input_tokens", Status: "implemented", Teste: "TestOrcamentoAndon"},
		{Nome: "contexto_hermetico", Status: "implemented", Teste: "TestPromptHermetico"},
		{Nome: "contexto_hermetico_recusa", Status: "implemented", Teste: "TestPromptRecusa"},
		{Nome: "idempotencia_sqlite_wal", Status: "implemented", Teste: "TestArmazem"},
		{Nome: "hash_pinned_hitl", Status: "implemented", Teste: "TestAprovacaoHash"},
		{Nome: "circuit_breaker", Status: "implemented", Teste: "TestDisjuntor"},
		{Nome: "retry_jitter", Status: "implemented", Teste: "TestEspera"},
		{Nome: "structured_jsonl_audit_log", Status: "implemented", Teste: "TestAuditoria"},
		{Nome: "deterministic_linters", Status: "implemented", Teste: "TestLintersBloqueiaNoPrimeiroErro"},
		{Nome: "otel_exporter", Status: "deferred"},
	}
}
