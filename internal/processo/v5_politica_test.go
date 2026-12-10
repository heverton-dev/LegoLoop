package processo

import (
	"strings"
	"testing"
	"time"
)

func exigeChaves(t *testing.T, nome string, m map[string]any, chaves ...string) {
	t.Helper()
	for _, k := range chaves {
		if _, ok := m[k]; !ok {
			t.Errorf("%s: falta a chave %q", nome, k)
		}
	}
}

func filho(t *testing.T, m map[string]any, k string) map[string]any {
	t.Helper()
	v, ok := m[k].(map[string]any)
	if !ok {
		t.Fatalf("%q não é objeto", k)
	}
	return v
}

func TestPoliticaV5(t *testing.T) {
	p := Processo{Nome: "legoloop-teste", Versao: "2.1.0", Natureza: "software", Nivel: "MICRO",
		CriadoEm: time.Date(2026, 12, 1, 9, 30, 0, 0, time.FixedZone("x", -3*3600))}
	pol := politicaExecV5([]string{"n08_final"})
	exigeChaves(t, "politica", pol, "engine_target", "max_parallel_workers", "max_parallel_subagents", "context_isolation_policy",
		"idempotency", "retry_and_recovery", "tdd_policy", "budget_governance", "trigger")
	if pol["max_parallel_workers"] != 4 {
		t.Errorf("max_parallel_workers = %v", pol["max_parallel_workers"])
	}
	if filho(t, pol, "trigger")["type"] != "manual" {
		t.Errorf("gatilho: %v", pol["trigger"])
	}
	iso := filho(t, pol, "context_isolation_policy")
	exigeChaves(t, "isolamento", iso, "mode", "inherit_parent_history", "allow_full_repo_scan", "prompt_caching", "allowed_context_sources")
	if iso["mode"] != "hermetic_ir_only" || iso["inherit_parent_history"] != false || iso["allow_full_repo_scan"] != false {
		t.Errorf("isolamento não é hermético: %v", iso)
	}
	exigeChaves(t, "idempotencia", filho(t, pol, "idempotency"), "enabled", "key_formula", "isolation_level")
	tdd := filho(t, pol, "tdd_policy")
	if tdd["enabled"] != true || len(tdd["enforce_on_stages"].([]string)) != 1 {
		t.Errorf("tdd: %v", tdd)
	}
	exigeChaves(t, "tdd", tdd, "enabled", "runner", "enforce_on_stages", "fail_fast_on_contract_violation")

	obs := observabilidadeV5()
	exigeChaves(t, "observabilidade", obs, "standard", "trace_propagation", "exporters", "mandatory_span_attributes")

	rot := roteamentoV5()
	exigeChaves(t, "roteamento", rot, "enabled", "workspace_template", "routes", "selection_rules")
	if !strings.Contains(rot["workspace_template"].(string), "{route_id}") {
		t.Errorf("workspace_template sem {route_id}")
	}

	meta := metadadosV5(p)
	exigeChaves(t, "metadata", meta, "organization", "domain", "created_at", "design_principles", "legacy_name", "legacy_version", "nivel_legoloop")
	if meta["created_at"] != "2026-12-01T12:30:00Z" || meta["legacy_name"] != "legoloop-teste" || meta["legacy_version"] != "2.1.0" {
		t.Errorf("metadata: %v", meta)
	}

	a := analiseV5(p, 8, 3, true)
	exigeChaves(t, "analise", a, "source_process_summary", "complexity_tier", "atomic_decomposition_rationale",
		"parallelism_opportunities_detected", "requires_human_approval_gates", "requires_independent_qa")
	if a["complexity_tier"] != "standard" || a["requires_human_approval_gates"] != true || a["requires_independent_qa"] != false {
		t.Errorf("análise: %v", a)
	}

	cl := clustersV5(map[string]bool{ExecDeterministico: true, ExecSubprocesso: true, ExecAgentico: true})
	if len(cl) != 2 {
		t.Errorf("esperava 2 clusters (determinístico e agêntico), obtive %d", len(cl))
	}
	for nome, c := range cl {
		exigeChaves(t, nome, c.(map[string]any), "role", "lead_agent", "subagents", "authorized_tools", "execution_mode", "runtime_integration")
	}
	if clusterDeV5(ExecHumano) != "cluster_human" || clusterDeV5(ExecBarreira) != "cluster_deterministic" || clusterDeV5(ExecSubprocesso) != "cluster_deterministic" {
		t.Error("clusterDeV5 mapeou errado")
	}
}
