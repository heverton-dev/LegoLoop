package main

import (
	"path/filepath"
	"strings"
)

// allowedExceptions define exceções pontuais de vocabulário para contratos externos
// invioláveis (ferramentas CLI de terceiros, tipos de nós em DAGs estáveis e schemas JSON).
var allowedExceptions = map[string]map[string]bool{
	// Oráculo DAG IR-First v5.3: cópias byte a byte de contrato externo; o hash fixado impede editar o vocabulário.
	"internal/dag/v5/oraculo/pipeline.dag.ir.v5.3.template.json": {
		"pipeline": true, "task": true,
	},
	"internal/dag/v5/oraculo/mandatory-rules.md": {
		"pipeline": true,
	},
	"internal/dag/v5/oraculo/dag-ir-v5.3.schema.json": {
		"loop": true,
	},
	// Valor `human_in_the_loop` de execution_type: nome de tipo de nó do contrato v5.3, não vocabulário do repositório.
	"internal/dag/v5/testdata/casos/20_hitl_sem_hash.json": {
		"loop": true,
	},
	"internal/dag/v5/testdata/casos/21_hitl_com_hash.json": {
		"loop": true,
	},
	"internal/dag/v5/tipos.go": {
		"loop": true,
	},
	// Templates v5 gerados por processo.GerarDAGV5 e GerarCadeiaV5: carregam o valor de execution_type e o nome do DAG em disco.
	"docs/templates/TEMPLATE_DAG_V5.json": {
		"loop": true,
	},
	"docs/templates/TEMPLATE_ROUTE_V3.json": {
		"loop": true, "pipeline": true,
	},
	// Inventário do acervo legado: os caminhos são nomes reais de arquivos em disco, que o relatório não pode renomear.
	"docs/reports/2026-12-10_INVENTARIO_DAG_V5.json": {
		"pipeline": true, "fase": true, "fluxo": true,
	},
	// Mesmo valor de execution_type no gerador de DAG v5 a partir do Processo.
	"internal/processo/v5_execucao.go": {
		"loop": true,
	},
	// Nome do teste TestFluxoContrato, fixado no plano aprovado (TICK-03.3) e nos comandos de validação.
	"internal/dag/v5/fluxo_test.go": {
		"fluxo": true,
	},
	// Nome do arquivo do template do oráculo (contrato externo) aparece como literal no teste.
	"internal/dag/v5/marcadores_test.go": {
		"pipeline": true,
	},
	// Nome do arquivo do oráculo (contrato externo) aparece como literal em Esperado.
	"internal/dag/v5/oraculo/oraculo.go": {
		"pipeline": true,
	},
	"internal/cli/rota.go": {
		"task": true,
	},
	"internal/roteamento/classe.go": {
		"macro": true,
	},
	// Porte "macro" do Studio Apps (Macro App): valor de entrada do contrato externo.
	"internal/studioarchitect/types.go": {
		"macro": true,
	},
	"internal/studioarchitect/classificar.go": {
		"macro": true,
	},
	"internal/studioarchitect/classificar_test.go": {
		"macro": true,
	},
	// API depreciada do pacote internal/kraften (ExecutePipeline, PipelineDeps): contrato interno que o alias consome.
	"internal/cli/kraften_deploy.go": {
		"pipeline": true,
	},
	// Perfil gemini: rótulos do botão do modo executor na interface do Gemini (contrato externo).
	"internal/geminicreator/perfil_gemini.json": {
		"task":   true,
		"tarefa": true,
	},
	// Nome do token --kf-surface-card (contrato do design system da Suíte).
	"internal/studioaudit/uiux.go": {
		"card": true,
	},
	"internal/studioaudit/uiux_extra_test.go": {
		"card": true,
	},
	"internal/studioaudit/uiux_test.go": {
		"card": true,
	},
	"internal/studioarchitect/fundar_test.go": {
		"macro": true,
	},
	"internal/cli/studio_architect.go": {
		"macro": true,
	},
	"internal/cli/studio_architect_extra_test.go": {
		"macro": true,
	},
	// Skill studio-architect: o porte "macro" é valor de entrada. As referências são cópia fiel
	// da skill externa studio-apps-go-architect e mantêm o vocabulário original.
	"skills/legoloop-studio-architect/SKILL.md": {
		"macro": true,
	},
	"processos/legoloop-studio-architect/ANTICORPOS.md": {
		"macro": true,
	},
	"processos/legoloop-studio-architect/anticorpos.json": {
		"macro": true,
	},
	"skills/legoloop-studio-architect/references/antibodies-and-gates.md": {
		"componente": true, "macro": true, "loop": true, "storage": true, "tarefa": true,
	},
	"skills/legoloop-studio-architect/references/design-system-pwa.md": {
		"componente": true, "card": true, "capacidade": true, "loop": true, "macro": true, "storage": true,
	},
	"skills/legoloop-studio-architect/references/go-vsa-architecture.md": {
		"macro": true, "loop": true,
	},
	"skills/legoloop-studio-architect/references/legacy-refactoring-rea.md": {
		"componente": true, "macro": true,
	},
	"skills/legoloop-studio-architect/references/platform-sso-deploy.md": {
		"macro": true, "pipeline": true,
	},
	"internal/orchestrix/unit_claude.go": {
		"task": true,
	},
	"internal/orchestrix/orchestrix.go": {
		"task": true,
		"loop": true,
	},
	"internal/orchestrix/subloop.go": {
		"loop": true,
	},
	"internal/orchestrix/subloop_test.go": {
		"loop": true,
	},
	"internal/orchestrix/subloop_artefato_test.go": {
		"loop": true,
	},
	"internal/orchestrix/unit.go": {
		"task": true,
	},
	"internal/orchestrix/prompt.go": {
		"tarefa": true,
	},
	"internal/orchestrix/unit_run.go": {
		"task": true,
	},
	"internal/orchestrix/unit_run_test.go": {
		"task": true,
	},
	"internal/orchestrix/unit_claude_test.go": {
		"task":  true,
		"macro": true,
	},
	"internal/orchestrix/unit_test.go": {
		"task": true,
	},
	"internal/legopress/auditor_test.go": {
		"pipeline": true,
	},
	"internal/golden/testdata/processos/legoloop-video-motion.dag.json": {
		"card":     true,
		"pipeline": true,
	},
	"internal/interview/intent_render.go": {
		"task": true,
	},
	"docs/templates/TEMPLATE_DAG.json": {
		"pipeline": true,
		"loop":     true,
	},
	"skills/legoloop-loop-map/SKILL.md": {
		"loop": true,
	},
	"skills/legoloop-mega-pipeline/SKILL.md": {
		"pipeline": true,
	},
	"internal/caminhos/nomes.go": {
		"loop":     true,
		"pipeline": true,
	},
	"internal/caminhos/nomes_test.go": {
		"loop": true,
	},
	"internal/caminhos/constantes_test.go": {
		"loop":     true,
		"pipeline": true,
	},
	"internal/cli/commands.go": {
		"task": true,
		"loop": true,
	},
	"internal/cli/run_flags_unit_test.go": {
		"task": true,
	},
	"internal/studio/swarm_api.go": {
		"card": true,
	},
	"internal/studio/ui_logic_test.go": {
		"loop": true,
	},
	"internal/studio/static_test.go": {
		"loop": true,
	},
	"internal/studio/loops_api.go": {
		"loop": true,
	},
	"internal/studio/loops_api_test.go": {
		"loop": true,
	},
	"internal/studio/processos_test.go": {
		"loop": true,
	},
	"internal/studio/processos_rest_test.go": {
		"loop": true,
	},
	"internal/studio/pieces.go": {
		"loop": true,
	},
	"internal/studio/pieces_test.go": {
		"loop": true,
	},
	"internal/studio/materialize_test.go": {
		"loop": true,
	},
	"internal/studio/fabricar_plot_test.go": {
		"loop": true,
	},
	"internal/studio/triagem_api_test.go": {
		"loop": true,
	},
	"internal/studio/run_api.go": {
		"loop": true,
	},
	"internal/studio/server_test.go": {
		"tarefa": true,
		"card":   true,
	},
	"internal/assets/loops.go": {
		"loop": true,
	},
	"internal/assets/skills.go": {
		"pipeline": true,
	},
	"internal/assets/types.go": {
		"loop": true,
	},
	// Contratos externos nos testes: variável CSS --kf-surface-card, rota #/tarefas e o arquivo pipeline.dag.json.
	"internal/cli/studio_caderno_test.go": {
		"card": true, "tarefa": true,
	},
	"internal/cli/video_rea_test.go": {
		"pipeline": true,
	},
	"internal/cli/cartao_test.go": {
		"fluxo": true,
	},
	"internal/cli/compor_binary_test.go": {
		"loop": true,
	},
	"internal/cli/compor_real_binary_test.go": {
		"tarefa": true,
		"loop":   true,
	},
	"internal/cli/fabricar_report_texto_test.go": {
		"loop": true,
	},
	"internal/cli/fabricar_test.go": {
		"loop":     true,
		"pipeline": true,
	},
	"internal/cli/listar_test.go": {
		"loop": true,
	},
	"internal/cli/processo_real_binary_test.go": {
		"loop":     true,
		"pipeline": true,
	},
	"internal/cli/remover_test.go": {
		"loop": true,
	},
	"internal/cli/upgrade.go": {
		"loop": true,
	},
	"internal/cli/upgrade_hint_test.go": {
		"fluxo": true,
		"loop":  true,
	},
	"internal/compor/compor.go": {
		"loop": true,
	},
	"internal/compor/compor_test.go": {
		"loop": true,
	},
	"internal/dag/dialetos_test.go": {
		"loop": true,
	},
	"internal/dag/parse.go": {
		"task": true,
	},
	"internal/dag/parse_dual_test.go": {
		"loop": true,
	},
	"internal/dag/types.go": {
		"loop": true,
		"task": true,
	},
	"internal/dag/v2_test.go": {
		"loop": true,
	},
	"internal/fabricar/camada4.go": {
		"loop": true,
	},
	"internal/fabricar/curadoria_fronteira.go": {
		"loop":     true,
		"pipeline": true,
	},
	"internal/fabricar/pieces.go": {
		"loop": true,
	},
	"internal/fabricar/prompts_test.go": {
		"fluxo":  true,
		"loop":   true,
		"tarefa": true,
	},
	"internal/fechar/fechar.go": {
		"loop": true,
	},
	"internal/fechar/fechar_test.go": {
		"loop": true,
	},
	"internal/matriz/registro.go": {
		"loop": true,
	},
	"internal/matriz/vocab.default.json": {
		"pipeline": true,
		"tarefa":   true,
		"esteira":  true,
	},
	"internal/migrar/migrar.go": {
		"loop":     true,
		"pipeline": true,
	},
	"internal/migrar/migrar_test.go": {
		"loop":     true,
		"pipeline": true,
	},
	"internal/orchestrix/hygiene_test.go": {
		"loop": true,
	},
	"internal/processo/cofre_test.go": {
		"loop": true,
	},
	"internal/processo/origem_test.go": {
		"loop": true,
	},
	"internal/processo/persistencia.go": {
		"loop": true,
	},
	"internal/processo/projecoes.go": {
		"loop":     true,
		"pipeline": true,
	},
	"internal/processo/projecoes_test.go": {
		"loop": true,
	},
	"internal/processo/store_test.go": {
		"loop": true,
	},
	"internal/refinar/refinar.go": {
		"loop": true,
	},
	"internal/refinar/refinar_test.go": {
		"loop": true,
	},
	"internal/remover/remover.go": {
		"loop": true,
	},
	"internal/runner/n10_test.go": {
		"pipeline": true,
	},
	"internal/runner/telemetry.go": {
		"pipeline": true,
	},
	"internal/runner/triggers.go": {
		"loop": true,
	},
	"internal/ste/glossario.json": {
		"esteira":    true,
		"fluxo":      true,
		"componente": true,
		"estágio":    true,
	},
	"internal/ste/bloco.go": {
		"bloco": true,
	},
	"internal/ste/bloco_test.go": {
		"bloco": true,
	},
	"internal/forja/ssot.go": {
		"bloco": true,
	},
	"internal/forja/settings_claude.go": {
		"task": true,
	},
	"internal/forja/settings_claude_test.go": {
		"task": true,
	},
	"internal/ste/prompt_prova.go": {
		"bloco": true,
	},
	"internal/ste/ste_test.go": {
		"esteira": true,
	},
	"internal/studio/assets_api.go": {
		"loop": true,
	},
	"internal/studio/compose.go": {
		"loop": true,
	},
	"internal/studio/dissecar_handler.go": {
		"pipeline": true,
	},
	"internal/studio/dissecar_handler_test.go": {
		"pipeline": true,
	},
	// Rename do caminho legado para processos (AC-E06): o literal antigo aparece so
	// como deteccao/allowlist do caminho antigo, nunca como termo de dominio.
	"internal/caminhos/caminhos_test.go": {
		"loop": true,
	},
	"internal/cli/legado.go": {
		"loop": true,
	},
	"internal/cli/legado_test.go": {
		"loop": true, "pipeline": true,
	},
	"internal/fechar/quarteto_test.go": {
		"loop": true,
	},
	// Divida herdada do Quinteto migrado (AC-E05.2): documentacao historica migrada para docs/ raiz.
	"docs/intents/2026-11-09_INTENT_AI_MOTION_GRAPHICS.md":      {"bloco": true, "esteira": true, "fluxo": true, "loop": true, "módulo": true, "pipeline": true, "task": true},
	"docs/plans/2026-11-09_PLAN_AI_MOTION_GRAPHICS.md":          {"bloco": true, "loop": true, "macro": true, "pipeline": true, "task": true},
	"docs/routes/2026-11-09_ROUTE_AI_MOTION_GRAPHICS.json":      {"loop": true, "macro": true, "pipeline": true, "task": true},
	"docs/specs/2026-11-09_SPEC_AI_MOTION_GRAPHICS.md":          {"fase": true, "fluxo": true, "loop": true, "módulo": true, "pipeline": true},
	"docs/intents/2026-11-14_INTENT_FRONTEIRA_AI_DRIVEN.md":     {"capacidade": true},
	"docs/intents/2026-11-07_INTENT_CANAL_REDC.md":              {"bloco": true, "capacidade": true, "esteira": true, "loop": true, "módulo": true, "pipeline": true, "task": true},
	"docs/plans/2026-11-07_PLAN_CANAL_REDC.md":                  {"bloco": true, "loop": true, "pipeline": true, "task": true},
	"docs/routes/2026-11-07_ROUTE_CANAL_REDC.json":              {"loop": true, "pipeline": true, "task": true},
	"docs/specs/2026-11-07_SPEC_CANAL_REDC.md":                  {"bloco": true, "esteira": true, "loop": true, "pipeline": true, "task": true},
	"docs/intents/2026-11-09_INTENT_LEGOLOOP_CARTOON_SHORTS.md": {"bloco": true, "esteira": true, "fluxo": true, "loop": true, "módulo": true, "pipeline": true, "task": true},
	"docs/plans/2026-11-09_PLAN_LEGOLOOP_CARTOON_SHORTS.md":     {"bloco": true, "macro": true, "pipeline": true, "task": true},
	"docs/routes/2026-11-09_ROUTE_LEGOLOOP_CARTOON_SHORTS.json": {"macro": true, "pipeline": true, "task": true},
	"docs/specs/2026-11-09_SPEC_LEGOLOOP_CARTOON_SHORTS.md":     {"card": true, "estágio": true, "esteira": true, "fluxo": true, "loop": true, "pipeline": true},
	"docs/intents/2026-11-14_INTENT_DESIGN_UI.md":               {"task": true},
	"docs/plans/2026-11-14_PLAN_DESIGN_UI.md":                   {"loop": true, "pipeline": true, "task": true},
	"docs/routes/2026-11-14_ROUTE_DESIGN_UI.json":               {"loop": true, "pipeline": true, "task": true},
	"docs/specs/2026-11-14_SPEC_DESIGN_UI.md":                   {"loop": true},
	"docs/intents/2026-11-10_INTENT_DISSECAR.md":                {"bloco": true, "card": true, "esteira": true, "fluxo": true, "loop": true, "pipeline": true, "task": true},
	"docs/plans/2026-11-10_PLAN_DISSECAR.md":                    {"bloco": true, "card": true, "componente": true, "fluxo": true, "loop": true, "pipeline": true, "task": true},
	"docs/routes/2026-11-10_ROUTE_DISSECAR.json":                {"loop": true, "pipeline": true, "task": true},
	"docs/specs/2026-11-10_SPEC_DISSECAR.md":                    {"bloco": true, "card": true, "componente": true, "pipeline": true},
	"docs/intents/2026-11-15_INTENT_FABRICAR_PECA_UNICA.md":     {"task": true},
	"docs/plans/2026-11-15_PLAN_FABRICAR_PECA_UNICA.md":         {"loop": true, "pipeline": true},
	"docs/routes/2026-11-15_ROUTE_FABRICAR_PECA_UNICA.json":     {"loop": true, "pipeline": true},
	"docs/specs/2026-11-15_SPEC_FABRICAR_PECA_UNICA.md":         {"loop": true, "pipeline": true},
	"docs/intents/2026-11-14_INTENT_SWARM.md":                   {"loop": true, "pipeline": true, "task": true},
	"docs/plans/2026-11-14_PLAN_SWARM.md":                       {"loop": true, "pipeline": true},
	"docs/routes/2026-11-14_ROUTE_SWARM.json":                   {"loop": true, "task": true},
	"docs/specs/2026-11-14_SPEC_SWARM.md":                       {"loop": true, "pipeline": true},
	"processos/legoloop-swarm/pipeline.dag.json":                {"loop": true},
	"docs/intents/2026-11-07_INTENT_VIDEO_MASTER.md":            {"bloco": true, "esteira": true, "fluxo": true, "loop": true, "módulo": true, "pipeline": true, "task": true},
	"docs/plans/2026-11-07_PLAN_VIDEO_MASTER.md":                {"bloco": true, "loop": true, "pipeline": true, "task": true},
	"docs/routes/2026-11-07_ROUTE_VIDEO_MASTER.json":            {"loop": true, "pipeline": true, "task": true},
	"docs/specs/2026-11-07_SPEC_VIDEO_MASTER.md":                {"esteira": true, "fluxo": true, "loop": true, "pipeline": true, "task": true},
	"docs/intents/2026-11-07_INTENT_LEGOLOOP_VIDEO_REA.md":      {"bloco": true, "esteira": true, "loop": true, "módulo": true, "pipeline": true, "task": true},
	"docs/plans/2026-11-07_PLAN_LEGOLOOP_VIDEO_REA.md":          {"bloco": true, "loop": true, "macro": true, "pipeline": true},
	"docs/routes/2026-11-07_ROUTE_LEGOLOOP_VIDEO_REA.json":      {"loop": true, "macro": true, "pipeline": true, "task": true},
	"docs/specs/2026-11-07_SPEC_LEGOLOOP_VIDEO_REA.md":          {"capacidade": true, "esteira": true, "loop": true, "módulo": true, "pipeline": true},
	"docs/intents/2026-11-15_INTENT_VIDEO_REA_RELATORIO.md":     {"task": true},
	"docs/plans/2026-11-15_PLAN_VIDEO_REA_RELATORIO.md":         {"loop": true, "pipeline": true},
	"docs/routes/2026-11-15_ROUTE_VIDEO_REA_RELATORIO.json":     {"loop": true, "pipeline": true},
	"docs/specs/2026-11-15_SPEC_VIDEO_REA_RELATORIO.md":         {"loop": true, "pipeline": true},
	"docs/intents/2026-11-15_INTENT_VIDEO_REA_TRANSCREVER.md":   {"task": true},
	"docs/plans/2026-11-15_PLAN_VIDEO_REA_TRANSCREVER.md":       {"loop": true, "pipeline": true},
	"docs/routes/2026-11-15_ROUTE_VIDEO_REA_TRANSCREVER.json":   {"loop": true, "pipeline": true},
	"docs/specs/2026-11-15_SPEC_VIDEO_REA_TRANSCREVER.md":       {"loop": true, "pipeline": true},
	"docs/intents/2026-11-15_INTENT_WEB_QA.md":                  {"fluxo": true, "storage": true, "task": true},
	"docs/specs/2026-11-15_SPEC_WEB_QA.md":                      {"loop": true, "pipeline": true, "storage": true},

	// Vocabulario de dominio de diagramas (referencias da skill legoloop-diagram-design): card, loop, task, storage, secrets,
	// pipeline e issue nomeiam elementos e tipos de diagrama (barra de tarefa do Gantt, camada de armazenamento, cofre de segredos),
	// nao Ticket, Processo, Nó, Cofre nem Cofre de Segredos do LegoLoop.
	"skills/legoloop-diagram-design/references/animation.md":               {"loop": true},
	"skills/legoloop-diagram-design/references/export-registry.md":         {"card": true},
	"skills/legoloop-diagram-design/references/export.md":                  {"card": true, "loop": true},
	"skills/legoloop-diagram-design/references/import-drawio.md":           {"loop": true},
	"skills/legoloop-diagram-design/references/import-excalidraw.md":       {"loop": true, "pipeline": true},
	"skills/legoloop-diagram-design/references/import-mermaid.md":          {"loop": true},
	"skills/legoloop-diagram-design/references/import-plantuml.md":         {"loop": true, "macro": true},
	"skills/legoloop-diagram-design/references/layout-budget.md":           {"card": true, "loop": true, "task": true},
	"skills/legoloop-diagram-design/references/onboarding.md":              {"card": true, "task": true},
	"skills/legoloop-diagram-design/references/output-spec.md":             {"card": true, "pipeline": true, "secrets": true},
	"skills/legoloop-diagram-design/references/primitive-icons.md":         {"card": true, "loop": true, "pipeline": true, "storage": true},
	"skills/legoloop-diagram-design/references/primitive-terminal.md":      {"card": true, "loop": true},
	"skills/legoloop-diagram-design/references/primitives-core.md":         {"card": true, "loop": true},
	"skills/legoloop-diagram-design/references/profiles.md":                {"storage": true},
	"skills/legoloop-diagram-design/references/semantic-patterns.md":       {"loop": true, "pipeline": true, "secrets": true},
	"skills/legoloop-diagram-design/references/style-guide.md":             {"card": true},
	"skills/legoloop-diagram-design/references/type-axonometric-plan.md":   {"storage": true},
	"skills/legoloop-diagram-design/references/type-ciclo.md":              {"card": true, "loop": true},
	"skills/legoloop-diagram-design/references/type-data-flow.md":          {"card": true, "pipeline": true},
	"skills/legoloop-diagram-design/references/type-dp-integration.md":     {"card": true, "secrets": true, "storage": true},
	"skills/legoloop-diagram-design/references/type-dp-security-matrix.md": {"card": true, "storage": true},
	"skills/legoloop-diagram-design/references/type-exploded.md":           {"card": true, "secrets": true},
	"skills/legoloop-diagram-design/references/type-fishbone.md":           {"card": true, "issue": true},
	"skills/legoloop-diagram-design/references/type-gantt.md":              {"task": true},
	"skills/legoloop-diagram-design/references/type-high-level.md":         {"card": true, "secrets": true, "storage": true},
	"skills/legoloop-diagram-design/references/type-it-state.md":           {"card": true, "pipeline": true, "storage": true},
	"skills/legoloop-diagram-design/references/type-journey.md":            {"card": true},
	"skills/legoloop-diagram-design/references/type-kanban.md":             {"card": true},
	"skills/legoloop-diagram-design/references/type-line.md":               {"card": true, "pipeline": true},
	"skills/legoloop-diagram-design/references/type-loop.md":               {"card": true, "loop": true},
	"skills/legoloop-diagram-design/references/type-medallion.md":          {"card": true, "storage": true},
	"skills/legoloop-diagram-design/references/type-org-chart.md":          {"card": true, "issue": true},
	"skills/legoloop-diagram-design/references/type-polar.md":              {"card": true},
	"skills/legoloop-diagram-design/references/type-process.md":            {"card": true, "loop": true, "task": true},
	"skills/legoloop-diagram-design/references/type-radar.md":              {"card": true, "storage": true},
	"skills/legoloop-diagram-design/references/type-sankey.md":             {"card": true},
	"skills/legoloop-diagram-design/references/type-sequence.md":           {"loop": true},
	"skills/legoloop-diagram-design/references/type-service-blueprint.md":  {"card": true},
	"skills/legoloop-diagram-design/references/type-state.md":              {"loop": true},
	"skills/legoloop-diagram-design/references/type-steps.md":              {"loop": true, "task": true},
	"skills/legoloop-diagram-design/references/type-story-map.md":          {"card": true},
	"skills/legoloop-diagram-design/references/type-treemap.md":            {"pipeline": true},
	"skills/legoloop-diagram-design/references/type-unit-grid.md":          {"card": true},
	"skills/legoloop-diagram-design/references/type-wardley.md":            {"card": true},
	// Nome proprio do Processo legoloop-mega-pipeline: o slug e o comando `legoloop exec legoloop-mega-pipeline` sao contrato e nao se renomeiam sem quebra.
	"skills/mega-pipeline/SKILL.md":                           {"pipeline": true},
	"skills/mega-pipeline/comandos/legoloop-mega-pipeline.md": {"pipeline": true},
	// Divida herdada: texto historico dos anticorpos (erros ja ocorridos, com bloco HTML, grade visual e rotulos de badge); o espelho ANTICORPOS.md e gerado do anticorpos.json.
	"processos/legoloop-diagram-design/ANTICORPOS.md":   {"bloco": true, "card": true, "fluxo": true, "grade": true, "pipeline": true},
	"processos/legoloop-diagram-design/anticorpos.json": {"bloco": true, "card": true, "fluxo": true, "grade": true, "pipeline": true},
	"processos/legoloop-dissecar/ANTICORPOS.md":         {"bloco": true, "card": true},
	"processos/legoloop-dissecar/anticorpos.json":       {"bloco": true, "card": true},
}

// ehDagV5Gravado reconhece o v5 gravado ao lado do DAG legado: processos/<slug>/<nome>.dag.v5.json.
// Esse arquivo carrega o valor `human_in_the_loop` de execution_type, nome de tipo do contrato v5.3.
func ehDagV5Gravado(norm string) bool {
	partes := strings.Split(norm, "/")
	n := len(partes)
	return n >= 3 && partes[n-3] == "processos" && strings.HasSuffix(partes[n-1], ".dag.v5.json")
}

// termoDoV5Gravado lista os termos que o v5 gravado traz por contrato ou por cópia fiel do legado:
// o valor de execution_type do v5.3 e o texto dos campos de metadata.legacy.
func termoDoV5Gravado(termo string) bool {
	return termo == "loop" || termo == "pipe"+"line"
}

// isAllowedException confere se o par (arquivo, termo) é uma exceção de contrato externo.
func isAllowedException(filePath, term string) bool {
	norm := filepath.ToSlash(filePath)
	norm = strings.TrimPrefix(norm, "./")
	lowerTerm := strings.ToLower(term)
	if termoDoV5Gravado(lowerTerm) && ehDagV5Gravado(norm) {
		return true
	}
	for pathKey, terms := range allowedExceptions {
		if norm == pathKey || strings.HasSuffix(norm, "/"+pathKey) {
			if terms[lowerTerm] {
				return true
			}
		}
	}
	return false
}
