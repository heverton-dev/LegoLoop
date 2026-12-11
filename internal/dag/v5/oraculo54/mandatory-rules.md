# MANDATORY RULE: DAG GENERATION PROTOCOL (IR-FIRST v5.4 — HARDENED ORACLE)

Whenever asked to create, refactor, or conform a process (new or legacy) into a `pipeline.dag.json`:

1. ANALYZE & CONFORM DYNAMICALLY (NEVER HARDCODE TOPOLOGY):
   - Load `pipeline.dag.ir.v5.4.template.json` as the structural meta-template.
   - Decompose the process into nanometric (atomic) nodes: 1 node = 1 clear transformation or verification.
   - Size proportionally and enforce exact tier bounds in `process_conformation_analysis`: `micro` (3-7 nodes), `standard` (8-18 nodes), `enterprise` (19+ nodes).
   - Preserve legacy node IDs via optional `legacy_id` when migrating existing pipelines.

2. INSTANTIATE & CLEAN UP:
   - Replace every `{{PLACEHOLDER}}` with concrete domain values.
   - Remove `_harness_conformation_protocol` completely before saving.

3. ENFORCE ALL ARCHITECTURAL, MATHEMATICAL & TOKEN-ECONOMY INVARIANTS:
   - Hermetic Sterile Context: `context_isolation_policy` MUST set `mode: "hermetic_ir_only"`, `inherit_parent_history: false`, and `allow_full_repo_scan: false`.
   - Zero-Token Deterministic Core: `deterministic`, `deterministic_barrier`, and `subprocess_call` nodes MUST set `context_budget.llm_tokens_budget: 0`.
   - Bounded Agentic Nodes: Any node with `llm_tokens_budget > 0` MUST bound `max_input_tokens` between `1` and `32000`.
   - Deterministic Linters for Agentic Nodes (A7): Any node with `execution_type: agentic_cluster` or `llm_tokens_budget > 0` MUST declare `deterministic_linters` with >= 1 registered linter id (`taxlinter`, `funclen`, `ticketgate`, `skillgate`, `verificar_dossie`), without duplicates. The runtime executes each linter after the agent output and blocks the node when a linter fails. Zero-token nodes may omit the field.
   - Transitive IR Contract Flow: Every `input_contract` MUST be emitted by a transitive ancestor in the DAG and registered in `ir_contract_registry` (`<Name>IR@X.Y.Z`).
   - Zero Dead Bloat: Instantiate ONLY clusters actively referenced by at least one node.
   - Strict Acyclicity & Wave Math: Acyclic graph (Kahn) with `wave(node) > max(wave(depends_on))`.
   - Routing & TDD Integrity: Every `selection_rules` target MUST exist in `routes`; `workspace_template` MUST parameterize `{route_id}`; `tdd_policy.enforce_on_stages` MUST reference valid stages/nodes.
   - Conditional Governance: `requires_human_approval_gates: true` requires >= 1 HITL node with `hash_pinned: true`; `requires_independent_qa: true` requires >= 1 bounded `remediation_policy` (`max_cycles <= 3`); `async_sandbox_eval` requires `no_auto_mutation`.
   - Honest Runtime Bindings: Use `native_script_preserved` for existing scripts and `requires_runtime_adapter` for unimplemented runtime capabilities.

4. VALIDATE BEFORE RETURNING (MANDATORY EXIT GATE):
   - Run `python validate_dag_ir_v5.4.py pipeline.dag.json` (or the Go parity validator in `internal/dag/v5`).
   - If exit code != 0, fix every reported error and re-run until `"status": "PASS"`.