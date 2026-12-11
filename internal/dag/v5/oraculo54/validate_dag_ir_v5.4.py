#!/usr/bin/env python3
"""
Universal Dynamic IR-First Multi-Cluster DAG v5.4 Validator (Hardened Oracle)
Enforces all architectural, mathematical, transitive IR flow, tier sizing,
routing integrity, and Hermetic Sterile Context invariants.

Resolves findings A1-A6 and incorporates D4/D6 extensions (subprocess_call, mcp_call, trigger, legacy_id).
Adds finding A7 (v5.4): every agentic node declares >= 1 registered deterministic linter.

Usage:
  python validate_dag_ir_v5.4.py pipeline.dag.json
  python validate_dag_ir_v5.4.py pipeline.dag.ir.v5.4.template.json --allow-placeholders
"""

import argparse
import json
import re
import sys
from collections import defaultdict, deque
from pathlib import Path
from typing import Any, Dict, List, Set, Tuple


PLACEHOLDER_RE = re.compile(r"\{\{[^}]+\}\}")
CONTRACT_NAME_RE = re.compile(r"^[A-Za-z0-9_]+IR@[0-9]+\.[0-9]+\.[0-9]+$")
NODE_ID_RE = re.compile(r"^n[0-9]{2,3}_[a-z0-9_]+$")

VALID_EXECUTION_TYPES = {
    "deterministic", "parallel_branch", "barrier_router",
    "deterministic_barrier", "agentic_cluster",
    "human_in_the_loop", "conditional_gate", "async_sandbox_eval",
    "subprocess_call", "mcp_call"
}

ZERO_TOKEN_TYPES = {"deterministic", "deterministic_barrier", "subprocess_call"}

# Registered deterministic linters (mirror of internal/dag/v5/linters.go and of the schema enum).
LINTER_IDS = {"taxlinter", "funclen", "ticketgate", "skillgate", "verificar_dossie"}


def find_placeholders(obj: Any, path: str = "$") -> List[str]:
    hits: List[str] = []
    if isinstance(obj, dict):
        for k, v in obj.items():
            hits.extend(find_placeholders(v, f"{path}.{k}"))
    elif isinstance(obj, list):
        for i, v in enumerate(obj):
            hits.extend(find_placeholders(v, f"{path}[{i}]"))
    elif isinstance(obj, str) and PLACEHOLDER_RE.search(obj):
        hits.append(f"{path}: {obj}")
    return hits


def validate_dag(dag: Dict[str, Any], allow_placeholders: bool = False) -> Tuple[bool, List[str], Dict[str, Any]]:
    errors: List[str] = []

    # 1. Placeholder & protocol cleanup check
    if not allow_placeholders:
        if "_harness_conformation_protocol" in dag:
            errors.append("Meta block '_harness_conformation_protocol' MUST be removed in finalized DAGs.")
        ph_hits = find_placeholders(dag)
        if ph_hits:
            errors.append(f"Unresolved template placeholders found ({len(ph_hits)}). First: {ph_hits[0]}")

    # 2. Required top-level sections
    required_top = [
        "dag_id", "version", "architecture_pattern", "status",
        "process_conformation_analysis", "metadata", "runtime_execution_policy",
        "observability", "dynamic_routing_engine", "ir_contract_registry",
        "clusters", "nodes"
    ]
    for key in required_top:
        if key not in dag:
            errors.append(f"Missing required top-level key: '{key}'")

    if not all(k in dag for k in ("process_conformation_analysis", "runtime_execution_policy", "ir_contract_registry", "clusters", "nodes")):
        return False, errors, {}

    pca = dag["process_conformation_analysis"]
    rt = dag["runtime_execution_policy"]
    obs = dag["observability"]
    dre = dag["dynamic_routing_engine"]
    reg = dag["ir_contract_registry"]
    clusters = dag["clusters"]
    nodes = dag["nodes"]

    # 3. Process Conformation Analysis & Tier Sizing (A3)
    tier = pca.get("complexity_tier")
    node_count = len(nodes)
    if tier not in ("micro", "standard", "enterprise"):
        errors.append(f"Invalid complexity_tier '{tier}' (must be 'micro', 'standard', or 'enterprise').")
    else:
        if tier == "micro" and not (3 <= node_count <= 7):
            errors.append(f"Tier sizing violation (A3): complexity_tier='micro' requires 3-7 nodes, found {node_count}.")
        elif tier == "standard" and not (8 <= node_count <= 18):
            errors.append(f"Tier sizing violation (A3): complexity_tier='standard' requires 8-18 nodes, found {node_count}.")
        elif tier == "enterprise" and node_count < 19:
            errors.append(f"Tier sizing violation (A3): complexity_tier='enterprise' requires >= 19 nodes, found {node_count}.")

    # 4. Hermetic Sterile Context Isolation (v5.2+)
    cip = rt.get("context_isolation_policy")
    if not isinstance(cip, dict):
        errors.append("Hermetic Context invariant violated: missing 'context_isolation_policy'.")
    else:
        if cip.get("mode") != "hermetic_ir_only":
            errors.append("Hermetic Context invariant violated: mode MUST be 'hermetic_ir_only'.")
        if cip.get("inherit_parent_history") is not False:
            errors.append("Hermetic Context invariant violated: inherit_parent_history MUST be false.")
        if cip.get("allow_full_repo_scan") is not False:
            errors.append("Hermetic Context invariant violated: allow_full_repo_scan MUST be false.")

    # 5. Runtime, Observability & Dynamic Routing Integrity (A6)
    if not rt.get("idempotency", {}).get("enabled", False):
        errors.append("Idempotency invariant violated: idempotency.enabled must be true.")
    tdd = rt.get("tdd_policy", {})
    if not tdd.get("enabled", False):
        errors.append("TDD invariant violated: tdd_policy.enabled must be true.")
    if not str(obs.get("standard", "")).startswith("OpenTelemetry"):
        errors.append("Observability invariant violated: standard must start with 'OpenTelemetry'.")
    if obs.get("trace_propagation") != "W3C-TraceContext":
        errors.append("Observability invariant violated: trace_propagation must be 'W3C-TraceContext'.")

    routes = dre.get("routes", {})
    if not dre.get("enabled", False) or "{route_id}" not in str(dre.get("workspace_template", "")):
        errors.append("Dynamic routing invariant violated: enabled=true and '{route_id}' in workspace_template required.")
    for idx, rule in enumerate(dre.get("selection_rules", [])):
        target_route = rule.get("select") or rule.get("default")
        if target_route and target_route not in routes:
            errors.append(f"Routing integrity violation (A6): selection_rules[{idx}] targets unknown route '{target_route}'.")

    # 6. IR Contract Registry
    if reg.get("enforcement_mode") != "strict_executable_boundary":
        errors.append("IR Registry invariant violated: enforcement_mode must be 'strict_executable_boundary'.")
    if reg.get("hash_algorithm") != "sha256":
        errors.append("IR Registry invariant violated: hash_algorithm must be 'sha256'.")
    contracts = reg.get("contracts", {})
    if len(contracts) < 2:
        errors.append("IR Registry invariant violated: at least 2 versioned IR contracts required.")
    for cname, cdef in contracts.items():
        if not CONTRACT_NAME_RE.match(cname):
            errors.append(f"Invalid IR contract name '{cname}' (expected <Name>IR@X.Y.Z).")
        for req_c in ("required_fields", "preconditions", "postconditions", "failure_policy"):
            if req_c not in cdef:
                errors.append(f"IR contract '{cname}' missing '{req_c}'.")

    # 7. Clusters
    if len(clusters) < 1:
        errors.append("Cluster invariant violated: at least 1 specialized cluster required.")
    for cid, cobj in clusters.items():
        for req_cl in ("role", "lead_agent", "subagents", "authorized_tools", "execution_mode"):
            if req_cl not in cobj:
                errors.append(f"Cluster '{cid}' missing '{req_cl}'.")

    # 8. Nodes, Referential Integrity, Acyclicity, Wave Math & Budgets
    node_map: Dict[str, Dict[str, Any]] = {}
    for n in nodes:
        nid = n.get("id", "")
        if not NODE_ID_RE.match(nid):
            errors.append(f"Invalid node id '{nid}' (expected nXX_snake_case).")
        if nid in node_map:
            errors.append(f"Duplicate node id '{nid}'.")
        if n.get("execution_type") not in VALID_EXECUTION_TYPES:
            errors.append(f"Node '{nid}' has invalid execution_type '{n.get('execution_type')}'.")
        node_map[nid] = n

    # Check tdd_policy.enforce_on_stages references (A6)
    for stage_ref in tdd.get("enforce_on_stages", []):
        if stage_ref.startswith("n") and "_" in stage_ref and stage_ref not in node_map:
            errors.append(f"TDD stage reference violation (A6): enforce_on_stages references unknown node '{stage_ref}'.")

    in_degree = {nid: 0 for nid in node_map}
    adj = defaultdict(list)
    waves = defaultdict(list)
    hitl_nodes = []
    remediation_nodes = []
    used_clusters = set()
    zero_token_nodes = 0
    agentic_nodes = 0

    for n in nodes:
        nid = n["id"]
        n_wave = n.get("wave", -1)
        waves[n_wave].append(nid)

        cid = n.get("cluster_id")
        if cid not in clusters:
            errors.append(f"Node '{nid}' references unregistered cluster '{cid}'.")
        else:
            used_clusters.add(cid)

        cb = n.get("context_budget")
        if not isinstance(cb, dict) or "llm_tokens_budget" not in cb or "max_input_tokens" not in cb:
            errors.append(f"Node '{nid}' missing required 'context_budget'.")
        else:
            llm_budget = cb["llm_tokens_budget"]
            max_in = cb["max_input_tokens"]
            if n.get("execution_type") in ZERO_TOKEN_TYPES:
                if llm_budget != 0:
                    errors.append(f"Zero-Token Deterministic invariant violated on '{nid}': MUST have llm_tokens_budget=0.")
                zero_token_nodes += 1
            else:
                if llm_budget == 0:
                    zero_token_nodes += 1
                else:
                    agentic_nodes += 1
                    if max_in <= 0 or max_in > 32000:
                        errors.append(f"Node '{nid}' agentic max_input_tokens ({max_in}) MUST be between 1 and 32000.")

        linters = n.get("deterministic_linters")
        is_agentic = n.get("execution_type") == "agentic_cluster" or (
            isinstance(cb, dict) and isinstance(cb.get("llm_tokens_budget"), int) and cb["llm_tokens_budget"] > 0
        )
        if linters is None:
            if is_agentic:
                errors.append(f"Agentic node '{nid}' MUST declare at least 1 'deterministic_linters' (A7).")
        elif not isinstance(linters, list) or not linters:
            errors.append(f"Node '{nid}' deterministic_linters MUST be a non-empty list (A7).")
        else:
            if len(set(map(str, linters))) != len(linters):
                errors.append(f"Node '{nid}' deterministic_linters has duplicate ids (A7).")
            for lid in linters:
                if lid not in LINTER_IDS:
                    errors.append(f"Node '{nid}' references unknown deterministic linter '{lid}' (A7).")

        for dep in n.get("depends_on", []):
            if dep not in node_map:
                errors.append(f"Node '{nid}' depends on unknown node '{dep}'.")
            else:
                adj[dep].append(nid)
                in_degree[nid] += 1
                dep_wave = node_map[dep].get("wave", -1)
                if n_wave <= dep_wave:
                    errors.append(f"Wave math violation: '{nid}' (wave {n_wave}) depends on '{dep}' (wave {dep_wave}).")

        if not n.get("output_contracts"):
            errors.append(f"Node '{nid}' must emit at least one output_contract.")
        for c in n.get("input_contracts", []) + n.get("output_contracts", []):
            if c not in contracts:
                errors.append(f"Node '{nid}' references unregistered IR contract '{c}'.")

        if n.get("execution_type") == "human_in_the_loop":
            hitl_nodes.append(nid)
            if not n.get("hash_pinned", False):
                errors.append(f"HITL node '{nid}' MUST set 'hash_pinned': true.")

        if "remediation_policy" in n:
            remediation_nodes.append(nid)
            rp = n["remediation_policy"]
            if rp.get("max_cycles", 99) > 3:
                errors.append(f"Remediation node '{nid}' max_cycles must be bounded (<= 3).")
            for target in rp.get("on_fail_route_to", []):
                if target not in node_map:
                    errors.append(f"Remediation node '{nid}' routes to unknown node '{target}'.")

        if n.get("execution_type") == "async_sandbox_eval":
            if "no_auto_mutation" not in str(n.get("safety_guardrail", "")):
                errors.append(f"Eval node '{nid}' MUST declare read-only 'no_auto_mutation' safety_guardrail.")

    # Dead cluster bloat check
    unused_clusters = sorted(set(clusters.keys()) - used_clusters)
    if unused_clusters:
        errors.append(f"Dead cluster bloat detected: {unused_clusters}")

    # Kahn topological sort (Acyclicity) + Transitive IR Contract Flow (A5)
    queue = deque([nid for nid, deg in in_degree.items() if deg == 0])
    topo = []
    available_contracts: Dict[str, Set[str]] = {nid: set() for nid in node_map}

    while queue:
        curr = queue.popleft()
        topo.append(curr)
        curr_node = node_map[curr]

        # Verify every input_contract is available from transitive ancestors (A5)
        for ic in curr_node.get("input_contracts", []):
            if ic not in available_contracts[curr]:
                errors.append(
                    f"Transitive IR Flow violation (A5): node '{curr}' consumes '{ic}', "
                    "which is not emitted by any transitive ancestor."
                )

        emitted = available_contracts[curr] | set(curr_node.get("output_contracts", []))
        for nxt in adj[curr]:
            available_contracts[nxt].update(emitted)
            in_degree[nxt] -= 1
            if in_degree[nxt] == 0:
                queue.append(nxt)

    is_acyclic = len(topo) == len(node_map)
    if not is_acyclic:
        errors.append("Cycle detected in DAG! Kahn topological sort failed.")

    # Conditional governance checks (A1, A2)
    parallel_waves = {w: len(nids) for w, nids in sorted(waves.items()) if len(nids) > 1}
    if parallel_waves and rt.get("max_parallel_workers", 1) < 2:
        errors.append("Parallel waves exist, so max_parallel_workers MUST be >= 2.")
    if pca.get("requires_human_approval_gates") and not hitl_nodes:
        errors.append("Governance violation (A1): requires_human_approval_gates=true, but 0 HITL nodes were defined.")
    if pca.get("requires_independent_qa") and not remediation_nodes:
        errors.append("Governance violation (A2): requires_independent_qa=true, but 0 remediation_policy controllers were defined.")

    summary = {
        "dag_id": dag.get("dag_id"),
        "version": dag.get("version"),
        "complexity_tier": tier,
        "context_isolation": cip.get("mode") if isinstance(cip, dict) else "MISSING",
        "nodes": node_count,
        "zero_token_deterministic_nodes": zero_token_nodes,
        "bounded_agentic_nodes": agentic_nodes,
        "clusters": len(clusters),
        "ir_contracts": len(contracts),
        "execution_waves": len(waves),
        "parallel_waves": parallel_waves,
        "is_acyclic": is_acyclic
    }
    return len(errors) == 0, errors, summary


def main() -> int:
    parser = argparse.ArgumentParser(description="Validate any dynamic IR-First v5.4 DAG (Hardened Oracle).")
    parser.add_argument("dag_file", type=Path, help="Path to DAG JSON")
    parser.add_argument("--allow-placeholders", action="store_true", help="Allow {{...}} placeholders")
    args = parser.parse_args()

    try:
        data = json.loads(args.dag_file.read_text(encoding="utf-8"))
    except Exception as exc:
        print(f"FAIL: JSON parse error: {exc}", file=sys.stderr)
        return 1

    ok, errors, summary = validate_dag(data, allow_placeholders=args.allow_placeholders)
    print(json.dumps({"status": "PASS" if ok else "FAIL", "summary": summary, "errors": errors}, indent=2))
    return 0 if ok else 1


if __name__ == "__main__":
    sys.exit(main())
