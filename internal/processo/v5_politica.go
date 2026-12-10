package processo

import "time"

// analiseV5 é a seção process_conformation_analysis: o tier sai da contagem e o paralelismo sai das ondas.
func analiseV5(p Processo, n, ondas int, temHumano bool) map[string]any {
	tier := tierV5(n)
	return map[string]any{
		"source_process_summary":             limpo(p.Objetivo),
		"complexity_tier":                    tier,
		"atomic_decomposition_rationale":     racionalV5(n, tier, ondas),
		"parallelism_opportunities_detected": ondas < n,
		"requires_human_approval_gates":      temHumano,
		"requires_independent_qa":            false,
	}
}

// metadadosV5 não usa relógio: created_at vem do processo.
func metadadosV5(p Processo) map[string]any {
	return map[string]any{
		"organization": "legoloop",
		"domain":       limpo(p.Natureza),
		"created_at":   p.CriadoEm.UTC().Format(time.RFC3339),
		"design_principles": []string{
			"Dynamic Process-Adaptive Topology (No Fixed Node/Cluster Counts)",
			"Hermetic Sterile Context Isolation (Zero Context Forking)",
			"Zero-Token Deterministic Execution for Scripts",
			"IR-First Executable Contracts with Transitive Flow Verification",
			"Nanometric Atomic Node Decomposition",
			"Honest Runtime Adapter Declarations",
		},
		"legacy_name":    p.Nome,
		"legacy_version": p.Versao,
		"nivel_legoloop": string(p.Nivel),
	}
}

// politicaExecV5 é a runtime_execution_policy fixa: isolamento hermético, gatilho manual e o que o validador exige.
// O TDD vale no nó final, onde o gate da etapa confere o artefato entregue (o validador exige ao menos 1 nó).
func politicaExecV5(estagiosTDD []string) map[string]any {
	return map[string]any{
		"engine_target":           "legoloop-runtime-adapter",
		"orchestration_semantics": "state-machine-graph + durable-execution + sterile-agent-lambdas",
		"trigger":                 map[string]any{"type": "manual", "config": map[string]any{}},
		"max_parallel_workers":    4,
		"max_parallel_subagents":  8,
		"default_timeout_seconds": 300,
		"context_isolation_policy": map[string]any{
			"mode": "hermetic_ir_only", "inherit_parent_history": false, "allow_full_repo_scan": false, "prompt_caching": true,
			"allowed_context_sources": []string{"input_contracts", "authorized_tools", "node_minimal_system_prompt"},
			"ephemeral_lifecycle":     "destroy_context_immediately_after_output_ir",
		},
		"idempotency": map[string]any{
			"enabled": true, "cache_store": "local_run_cache", "isolation_level": "per_node_ephemeral_workspace",
			"key_formula": "sha256(run_id + ':' + node_id + ':' + contract_version + ':' + input_ir_digest)",
		},
		"retry_and_recovery": retentativaV5(),
		"tdd_policy":         map[string]any{"enabled": true, "runner": "legoloop_gate", "enforce_on_stages": estagiosTDD, "fail_fast_on_contract_violation": true},
		"budget_governance": map[string]any{
			"max_cost_usd_per_run": 3.0, "max_tokens_per_run": 200000, "default_max_input_tokens_per_agent_node": 16000,
			"alert_threshold_pct": 80, "hard_stop_action": "pause_and_escalate_hitl",
		},
	}
}

func retentativaV5() map[string]any {
	return map[string]any{
		"strategy": "exponential_backoff_with_jitter", "max_attempts": 3, "initial_delay_seconds": 5, "backoff_multiplier": 2.0,
		"circuit_breaker": map[string]any{
			"failure_threshold": 3, "cooldown_seconds": 60, "fallback_action": "route_to_deterministic_safe_profile_or_hitl",
		},
		"rollback_policy": "checkpoint_state_restore_not_abort",
	}
}

func observabilidadeV5() map[string]any {
	return map[string]any{
		"standard": "OpenTelemetry-1.x", "trace_propagation": "W3C-TraceContext",
		"exporters": []string{"structured_jsonl_audit_log", "otlp_grpc"},
		"mandatory_span_attributes": []string{"dag.id", "dag.version", "run.id", "node.id", "cluster.id", "ir.contract.in",
			"ir.contract.out", "ir.digest.sha256", "context.isolation.mode", "tokens.input", "tokens.output"},
	}
}

func roteamentoV5() map[string]any {
	return map[string]any{
		"enabled":            true,
		"workspace_template": "runs/{run_id}/routes/{route_id}/ir-v5",
		"routes": map[string]any{
			"route_a_primary":       map[string]any{"description": "Execução completa dos nós na ordem das ondas", "compiler_profile": "ir_v5_full"},
			"route_b_safe_fallback": map[string]any{"description": "Rota segura determinística", "compiler_profile": "ir_v5_safe"},
		},
		"selection_rules": []any{
			map[string]any{"if": "all_contracts_resolved", "select": "route_a_primary"},
			map[string]any{"default": "route_b_safe_fallback"},
		},
	}
}

// clusterDeV5 escolhe o cluster do nó pelo execution_type.
func clusterDeV5(execType string) string {
	switch execType {
	case ExecHumano:
		return "cluster_human"
	case ExecAgentico:
		return "cluster_agentic"
	}
	return "cluster_deterministic"
}

// clustersV5 cria só os clusters que têm nó (cluster sem nó é erro no validador).
func clustersV5(tipos map[string]bool) map[string]any {
	def := map[string]map[string]any{
		"cluster_deterministic": {"role": "Execução determinística sem LLM", "lead_agent": "deterministic_runner", "tools": "script_runner", "mode": "deterministic_only"},
		"cluster_agentic":       {"role": "Execução agêntica em contexto estéril", "lead_agent": "sterile_agent", "tools": "authorized_tools", "mode": "agentic_sterile"},
		"cluster_human":         {"role": "Aprovação humana com hash fixado", "lead_agent": "human_approver", "tools": "approval_console", "mode": "human_gated"},
	}
	out := map[string]any{}
	for tipo := range tipos {
		nome := clusterDeV5(tipo)
		d := def[nome]
		out[nome] = map[string]any{
			"role": d["role"], "lead_agent": d["lead_agent"], "subagents": []string{}, "authorized_tools": []string{d["tools"].(string)},
			"execution_mode": d["mode"], "runtime_integration": "requires_runtime_adapter",
		}
	}
	return out
}
