package v5

import "encoding/json"

// Document espelha o schema DAG IR-First v5.3. Os nomes JSON seguem o schema.
type Document struct {
	Schema              string             `json:"$schema,omitempty"`
	DagID               string             `json:"dag_id"`
	Version             string             `json:"version"`
	ArchitecturePattern string             `json:"architecture_pattern"`
	Status              string             `json:"status"`
	Analise             Analise            `json:"process_conformation_analysis"`
	Metadata            map[string]any     `json:"metadata"`
	Politica            Politica           `json:"runtime_execution_policy"`
	Observabilidade     Observabilidade    `json:"observability"`
	Roteamento          Roteamento         `json:"dynamic_routing_engine"`
	Registro            Registro           `json:"ir_contract_registry"`
	Clusters            map[string]Cluster `json:"clusters"`
	Nodes               []Node             `json:"nodes"`
}

// Analise traz a conformação do processo de origem.
type Analise struct {
	ComplexityTier               string `json:"complexity_tier"`
	RequiresHumanApprovalGates   bool   `json:"requires_human_approval_gates"`
	RequiresIndependentQA        bool   `json:"requires_independent_qa"`
	ParallelismOpportunities     bool   `json:"parallelism_opportunities_detected"`
	SourceProcessSummary         string `json:"source_process_summary,omitempty"`
	AtomicDecompositionRationale string `json:"atomic_decomposition_rationale,omitempty"`
}

// Trigger é o gatilho do documento (extensão D4).
type Trigger struct {
	Type   string         `json:"type"`
	Config map[string]any `json:"config,omitempty"`
}

// Politica é o runtime_execution_policy.
type Politica struct {
	EngineTarget       string       `json:"engine_target,omitempty"`
	Trigger            *Trigger     `json:"trigger,omitempty"`
	MaxParallelWorkers int          `json:"max_parallel_workers"`
	Contexto           ContextoHerm `json:"context_isolation_policy"`
	Idempotency        Habilitado   `json:"idempotency"`
	TDD                PoliticaTDD  `json:"tdd_policy"`
}

// ContextoHerm é a política de isolamento de contexto.
type ContextoHerm struct {
	Mode                 string `json:"mode"`
	InheritParentHistory bool   `json:"inherit_parent_history"`
	AllowFullRepoScan    bool   `json:"allow_full_repo_scan"`
}

// Habilitado guarda uma chave enabled.
type Habilitado struct {
	Enabled bool `json:"enabled"`
}

// PoliticaTDD é a tdd_policy.
type PoliticaTDD struct {
	Enabled         bool     `json:"enabled"`
	Runner          string   `json:"runner,omitempty"`
	EnforceOnStages []string `json:"enforce_on_stages"`
}

// Observabilidade é a seção observability.
type Observabilidade struct {
	Standard         string   `json:"standard"`
	TracePropagation string   `json:"trace_propagation"`
	Exporters        []string `json:"exporters,omitempty"`
}

// Rota é uma rota do dynamic_routing_engine.
type Rota struct {
	Description     string `json:"description,omitempty"`
	CompilerProfile string `json:"compiler_profile,omitempty"`
}

// Regra é uma entrada de selection_rules.
type Regra struct {
	If      string `json:"if,omitempty"`
	Select  string `json:"select,omitempty"`
	Default string `json:"default,omitempty"`
}

// Roteamento é o dynamic_routing_engine.
type Roteamento struct {
	Enabled           bool            `json:"enabled"`
	WorkspaceTemplate string          `json:"workspace_template"`
	Routes            map[string]Rota `json:"routes"`
	SelectionRules    []Regra         `json:"selection_rules"`
}

// Contract é um contrato IR versionado.
type Contract struct {
	RequiredFields []string `json:"required_fields"`
	Preconditions  []string `json:"preconditions"`
	Postconditions []string `json:"postconditions"`
	FailurePolicy  string   `json:"failure_policy"`
}

// Registro é o ir_contract_registry.
type Registro struct {
	RegistryVersion string              `json:"registry_version,omitempty"`
	EnforcementMode string              `json:"enforcement_mode"`
	HashAlgorithm   string              `json:"hash_algorithm"`
	Contracts       map[string]Contract `json:"contracts"`
}

// Cluster agrupa agentes e ferramentas autorizadas.
type Cluster struct {
	Role            string   `json:"role"`
	LeadAgent       string   `json:"lead_agent"`
	Subagents       []string `json:"subagents"`
	AuthorizedTools []string `json:"authorized_tools"`
	ExecutionMode   string   `json:"execution_mode"`
}

// Orcamento é o context_budget do nó.
type Orcamento struct {
	LLMTokensBudget int `json:"llm_tokens_budget"`
	MaxInputTokens  int `json:"max_input_tokens"`
}

// Remediacao é a remediation_policy do nó.
type Remediacao struct {
	MaxCycles     int      `json:"max_cycles"`
	OnFailRouteTo []string `json:"on_fail_route_to"`
}

// ChamadaMCP identifica a chamada de um servidor MCP (decisão D8).
type ChamadaMCP struct {
	Server string `json:"server"`
	Tool   string `json:"tool"`
}

// Node é um nó do grafo.
type Node struct {
	ID              string          `json:"id"`
	LegacyID        string          `json:"legacy_id,omitempty"`
	Name            string          `json:"name"`
	Wave            int             `json:"wave"`
	ClusterID       string          `json:"cluster_id"`
	ExecutionType   string          `json:"execution_type"`
	DependsOn       []string        `json:"depends_on"`
	InputContracts  []string        `json:"input_contracts"`
	OutputContracts []string        `json:"output_contracts"`
	ContextBudget   Orcamento       `json:"context_budget"`
	QualityGate     map[string]any  `json:"quality_gate"`
	RuntimeBinding  map[string]any  `json:"runtime_binding"`
	Linters         []string        `json:"deterministic_linters,omitempty"`
	HashPinned      bool            `json:"hash_pinned,omitempty"`
	SafetyGuardrail string          `json:"safety_guardrail,omitempty"`
	Remediation     *Remediacao     `json:"remediation_policy,omitempty"`
	McpCall         *ChamadaMCP     `json:"mcp_call,omitempty"`
	Command         json.RawMessage `json:"command,omitempty"`
}
