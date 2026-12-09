# Análise arquitetural • criação, canonização, composição e execução de processos LegoLoop

Data: 2026-12-08.
Modo: somente leitura. Nenhum arquivo do repositório foi alterado, exceto este relatório.
Base de critério: `docs/manuals/2026-12-08_MANUAL_ARQUITETURA_COGNITIVA_LLMS_E_AIDD.md` (IR tipado, artefato dual, ancoragem, gate determinístico, sanduíche de atenção, 1 unidade por contexto, fail-fast, Stop-Gate humano real, evidência empírica).

## 0. Escopo, método e limites

Fontes lidas na íntegra: manual 2026-12-08; análises `analise_legoloop-cadeia-fabricacao.md`, `analise_legoloop-canonizar.md`, `analise_legoloop-ciclo.md`, `analise_legoloop-fabricar.md`, `analise_legoloop-especificacao.md`, `analise_legoloop-planejamento.md`, `analise_legoloop-triagem.md`, `analise_legoloop-fechar.md`, `analise_legoloop-matriz.md`, `analise_legoloop-forjar.md`, `analise_legoloop-auditoria-processos.md`, `analise_legoloop-auditoria-atomica.md`, `analise_legoloop-fabricar-pecas.md`, `analise_legoloop-fabricar-processos.md`, `analise_legoloop-fabricar-apps.md`, `2026-12-08_ANALISE_legoloop-fabricar-apps.md`, `analise_legoloop-studio-apps.md`, `analise_legoloop-studio-deploy.md`, `analise_legoloop-homologacao.md`. Conferência por inventário: os demais relatórios de `docs/analises/analise_legoloop-*.md` (60+ arquivos) seguem o mesmo padrão de achados; os gaps nucleares abaixo cobrem os processos usados pela cadeia de fabricação e pelos mecanismos compartilhados.

Código conferido por leitura: `internal/orchestrix/subloop.go`, `backends.go`, `orchestrix.go`, `prompt.go`, `unit_run.go`; `internal/runner/runner.go`, `retry.go`, `isolated.go`; `internal/gate/builtins.go`; `internal/studiodoc/hierarchy.go`, `ports.go`; `internal/specgen/specgen.go`; `internal/interview/intent_render.go`; `internal/upstream/upstream.go`; `internal/cli/commands.go`, `fabricar_plano.go`; `internal/fabricar/auditoria.go`; `internal/studiodeploy/runner.go`, `env_guia.go`; `internal/triagem/motor.go`.

Comandos de leitura executados (prova): `legoloop validate processos/legoloop-cadeia-fabricacao/pipeline.dag.json` → ✓ 5 nós válidos; `validate processos/legoloop-ciclo/pipeline.dag.json` → ✓; `validate processos/legoloop-canonizar/pipeline.dag.json` → ✓; `validate processos/legoloop-homologacao/pipeline.dag.json` → ✓ 15 nós; `validate processos/legoloop-auditoria-processos/pipeline.dag.json` → ✓; `validate processos/legoloop-auditoria-atomica/pipeline.dag.json` → ✓; `validate processos/legoloop-forjar/pipeline.dag.json` → ✓; `validate processos/legoloop-matriz/pipeline.dag.json` → ✓; `go test ./internal/cli -run Ciclo -count=1` → ok.

Limite: nenhum DAG foi executado (custam LLM, Chrome, VPS, gates humanos). Defeitos marcados "por código" têm evidência de linha; confirmação de runtime fica no plano de verificação.

## 1. Quadro executivo

| Camada | Achado | Efeito |
|---|---|---|
| Motor | Contrato pai→filho, inputs, stop-gate, retry, tipo de nó e retenção não são enforced | DAGs "válidos" falham ou aprovam falso |
| Criação/canonização | Cadeia fabrica sem corrente de dados; canoniza peça errada; fecha sem prova forte | Entrega não rastreável |
| Composição | `validate` não cruza pai×filho, upstream hash, existência de artefato real | Erro só aparece em runtime caro |
| Execução | Nós `skill` simulam comandos; nós `script` promovem stdout como artefato; gates `file_exists` | Evidência fabricada por LLM ou por arquivo velho |

Contagem consolidada (gaps únicos, sem dupla contagem entre pai/filho): CRÍTICO 16 • ALTO 11 • MÉDIO 8. (As análises individuais somam mais itens porque o mesmo defeito de motor aparece em vários processos.)

## 2. Gaps transversais (motor e arquitetura)

### A01 — Contrato pai→filho quebrável em silêncio
- Nome: Sub-artefato do filho não casa com o artefato esperado pelo pai.
- Onde está: `internal/orchestrix/subloop.go:223-231` (`subArtifact` cai para `Output.Artifact` quando `sub_artifact` vazio) e `:243-267` (`finalizeSubloop` exige arquivo no sub-loop). Casos: `processos/legoloop-cadeia-fabricacao/pipeline.dag.json` n02/n03/n04 esperam `out/01_pecas_veredito.md`, `out/02_processos_veredito.md`, `out/03_apps_veredito.md`; filhos entregam `out/05_veredito.md` ou `out/04_auditoria_processo_veredito.json` (`analise_legoloop-cadeia-fabricacao.md` G01). `processos/legoloop-canonizar/pipeline.dag.json` n02 espera `out/fechamento_result.json`; `legoloop-fechar` termina em `docs/templates/TEMPLATE_REPORT.md` (`analise_legoloop-canonizar.md` G02; `analise_legoloop-fechar.md`). `processos/legoloop-ciclo/pipeline.dag.json` n01 espera `_INTENT_`; `legoloop-concepcao` grava `_INTERVIEW_` (`analise_legoloop-ciclo.md` G04).
- Impacto no resultado real: pai falha com "artefato final ... não produzido pelo sub-loop" após filho ter rodado; cadeia para antes da homologação; `validate` devolve ✓ porque não cruza contrato pai×filho.
- Plano de eliminação:
  1. Declarar `output.sub_artifact` = artefato final real do filho e `output.artifact` = nome promovido no pai.
  2. Em `internal/dag/contratos.go` (novo), carregar filho por `studiodoc.Store` e comparar `sub_artifact` com último `output.artifact` do filho (`studiodoc.DerivePorts`).
  3. Falhar `legoloop validate` em divergência (nome/extensão/ausência).
  4. Padronizar extensão JSON/MD por contrato.
  5. Teste de tabela em `internal/artefato`/`internal/dag` cobrindo cadeia, ciclo, canonizar.
- IR sugerido (etapa composição/execução de subprocesso):
```json
{"ir":"subprocess_contract.v1","parent_node":"n02","child_ref":"legoloop-fabricar-pecas","child_final_artifact":"out/05_veredito.md","promote_as":"out/01_pecas_veredito.md","inputs":[{"name":"plano","path":"docs/plans/${DATA}_PLAN_${TEMA}.md","required":true,"must_exist":true}],"vars_required":["DATA","TEMA"],"timeout_sec_parent":2160,"timeout_sec_child_sum":1800,"gate":{"type":"has_pattern","path":"out/01_pecas_veredito.md","pattern":"\"veredito\"\\s*:\\s*\"(APROVADO|REPROVADO)\""}}
```

### A02 — Corrente de dados inexistente entre subprocessos
- Nome: `context_in` não materializa dados no filho.
- Onde está: `internal/orchestrix/subloop.go:127-158` (`collectSubloopInputs` copia só `n.Inputs`; sem inputs usa `DerivePorts().Consumes` e descarta valores com `:` → `Artifact:Any`). `internal/runner/isolated.go` injeta `context_in` na cópia isolada do nó pai, não no filho. Evidência: `grep -c '"inputs"' processos/legoloop-cadeia-fabricacao/pipeline.dag.json` → 0; `processos/legoloop-ciclo/pipeline.dag.json` n02/n03 sem `inputs` (`analise_legoloop-ciclo.md` G01); `processos/legoloop-canonizar/pipeline.dag.json` usa mapa `file('...')` não interpretado (G02).
- Impacto no resultado real: filho roda em pasta temporária vazia; INTENT/SPEC/PLAN/vereditos não chegam; cadeia vira execuções independentes; `fabricar spec` falha por INTENT ausente.
- Plano de eliminação:
  1. Declarar `inputs` literais por nó `subprocesso`.
  2. Em `subloop.go:copySubloopInput`, erro explícito quando input declarado não existe (fail-fast).
  3. Aceitar forma `{nome:"caminho"}` e resolver `file('x')`.
  4. `validate`: rejeitar `subprocesso` cujo `context_in` semântico não está coberto por `inputs`/`vars`.
  5. Teste fake: afirmar arquivos presentes no `subWorkdir`.
- IR sugerido (etapa handoff):
```json
{"ir":"handoff.v1","from":"n01_concepcao","to":"n02_especificacao","artifacts":[{"name":"intent","path":"docs/intents/${DATA}_INTENT_${TEMA}.md","required":true,"must_match":"^status:\\s*APPROVED$"}],"missing_policy":"FAIL_FAST","copy_policy":"materialize_into_child_workdir"}
```

### A03 — Stop-Gate sem Prompter e sem recibo
- Nome: Aprovação humana não é humana nem auditável.
- Onde está: `internal/orchestrix/subloop.go:56-67` (`subRunnerOptions` sem `Prompter`); `internal/cli/commands.go:325-340` (Prompter só no runner raiz); `internal/gate/builtins.go:213-215` (sem prompter falha; auto aprova); `internal/orchestrix/orchestrix.go:116-118` (stop_gate não grava artefato); `internal/runner/runner.go` promove artefato declarado (stop_gate isolado falha pós-aprovação, `analise_legoloop-ciclo.md` G12).
- Impacto no resultado real: com `--yes` aprovação é falsa; sem prompter bloqueia; com aprovação real em isolado pode falhar por artefato ausente. Regras "NUNCA sem INTENT aprovada" ficam sem enforcement.
- Plano de eliminação:
  1. Repassar `Prompter` em `subRunnerOptions` e `Orchestrix`.
  2. Após gate aprovado, gravar recibo JSON (`gate_id`, `target_sha256`, `decision`, `actor`, `timestamp`).
  3. Recusa de gate = falha permanente (sem retry).
  4. Teste: sub-DAG com stop_gate + Prompter fake true/false.
- IR sugerido (etapa aprovação):
```json
{"ir":"approval_receipt.v1","gate_id":"stop_gate_01","target":"docs/intents/${DATA}_INTENT_${TEMA}.md","target_sha256":"<sha256>","decision":"APPROVED","decided_by":"human","decided_at":"<RFC3339>","evidence":["resumo_lido=true"],"on_reject":"FAIL_PERMANENT","on_approve":"WRITE_RECEIPT"}
```

### A04 — Estado APPROVED nunca é materializado
- Nome: Upstream exige aprovação que nenhum nó grava.
- Onde está: `internal/interview/intent_render.go:40-45,70` (gera `DRAFT`/`UNDER_REVIEW`); `internal/specgen/specgen.go:81` + `internal/upstream/upstream.go:59-67` exigem `status: APPROVED`; `internal/cli/fabricar_plano.go:60` verifica upstream. Nenhum código grava `APPROVED` em INTENT (`analise_legoloop-ciclo.md` G03).
- Impacto no resultado real: `fabricar spec` retorna `ErrIntencaoNaoAprovada`; cadeia para após concepção.
- Plano de eliminação:
  1. Criar comando `legoloop fabricar entrevista aprovar <arquivo|sessao>` (e equivalentes spec/plano).
  2. Nó `script` pós-stop_gate grava status + carimbo.
  3. Gate do nó seguinte: `has_pattern(...,'^status:\\s*APPROVED$')`.
  4. Teste em `internal/upstream`/`internal/specgen`.
- IR sugerido (etapa transição de estado):
```json
{"ir":"doc_status_transition.v1","document":"docs/intents/${DATA}_INTENT_${TEMA}.md","from":"UNDER_REVIEW","to":"APPROVED","actor":"human","command":["legoloop","fabricar","entrevista","aprovar","docs/intents/${DATA}_INTENT_${TEMA}.md"],"precondition":"approval_receipt.stop_gate_01.decision==APPROVED","post_gate":{"type":"has_pattern","path":"docs/intents/${DATA}_INTENT_${TEMA}.md","pattern":"^status:\\s*APPROVED$"}}
```

### A05 — Gates de existência aceitam lixo/velho/reprovado
- Nome: `file_exists` e `exit_code==0` não provam resultado.
- Onde está: `processos/legoloop-cadeia-fabricacao/pipeline.dag.json` (5 gates file_exists); `processos/legoloop-canonizar/pipeline.dag.json` e `out/upgrade_result.json`,`out/fechamento_result.json` versionados (`git ls-files out`); `internal/orchestrix/backends.go:261-262` grava stdout como artefato quando arquivo não existe; gates fracos em auditorias/studio-deploy/matriz (`analises` G05/G07/G02/G03).
- Impacto no resultado real: REPROVADO passa; JSON de outra peça passa; stdout de erro vira "artefato" válido; worktree isolado carrega lixo de HEAD.
- Plano de eliminação:
  1. Trocar para `has_pattern`/`schema_valid` sobre campos semânticos (`veredito`, `slug`, `is_gold`, `sucesso`, `status`).
  2. Saídas em `out/${RUN_ID}/${SLUG}/`.
  3. Remover arquivos de gate do versionamento.
  4. `runScript`: só promover stdout quando `output.capture=stdout` explícito e gate de schema passar.
  5. Testes com payload REPROVADO/slug errado.
- IR sugerido (etapa verificação):
```json
{"ir":"gate_contract.v1","artifact":"out/${RUN_ID}/${SLUG}/upgrade_result.json","checks":[{"type":"file_exists"},{"type":"json_schema","schema":"schemas/upgrade_result.v1.json"},{"type":"has_pattern","pattern":"\"is_gold\"\\s*:\\s*true"},{"type":"has_pattern","pattern":"\"peca\"\\s*:\\s*\"${SLUG}\""},{"type":"not_pattern","pattern":"\"status\"\\s*:\\s*\"(REJECTED|FAILED)\""}],"on_fail":"FAIL_FAST"}
```

### A06 — Limites declarados não são enforced
- Nome: retry/timeout/rollback/token são decorativos.
- Onde está: `internal/runner/retry.go:10-18` (`MaxNodeRetries = 2`, ignora `n.Limits.MaxAttempts`). Timeouts pai < soma filhos (cadeia G05; ciclo G06; studio-apps G08). `internal/dag/types.go` `Limits map[string]any`; `rollback_strategy: stash_changes`/`abort_processo` sem leitor (apenas `plangen`). Stop-gate recusado cai no retry.
- Impacto no resultado real: repete efeito colateral (deploy/publicação); corta gate humano/deploy; operador confia em limite inexistente.
- Plano de eliminação:
  1. Ler `Limits.MaxAttempts` (default 2).
  2. Classificar recusa de gate/schema/arg inválido como permanente.
  3. Validador: `timeout_pai >= soma(timeout_filho)*1.2`.
  4. Padronizar `abort_and_pause`; remover campos mortos ou implementar.
  5. Nós com efeito externo: `max_attempts:1` + idempotência.
- IR sugerido (etapa orçamento):
```json
{"ir":"execution_budget.v1","node":"n04_fabricar_apps","timeout_sec":7000,"timeout_child_sum_sec":6690,"max_attempts":1,"retry_on":["transient_io"],"no_retry_on":["gate_rejected","schema_invalid","nonzero_exit","missing_input"],"rollback":"abort_and_pause","side_effect":"external_deploy","idempotency_key":"${RUN_ID}/${SLUG}"}
```

### A07 — Nó `skill` usado como `script` (evidência simulada)
- Nome: comando declarado é ignorado; LLM escreve o artefato.
- Onde está: `internal/orchestrix/orchestrix.go` (`runSkill`/`buildSkillResult` grava texto do modelo, sem exit code real). `internal/orchestrix/prompt.go:24-40` ("Responda SOMENTE com o conteúdo final..."). `internal/orchestrix/backends.go:178-184` (skill em sandbox, `--tools ""`). `backends.go:243-262` executa comando só em `runScript`. Casos: `processos/legoloop-forjar/pipeline.dag.json` 5 nós skill+command (`analise_legoloop-forjar.md` G01); `processos/legoloop-auditoria-processos/pipeline.dag.json` n01-n03 (G01/G02); `processos/legoloop-auditoria-atomica/pipeline.dag.json` (G01/G02/G04).
- Impacto no resultado real: CLI determinística não roda; modelo "aprova" sem ler alvo; `exit_code==0` passa; viola divisão neuro-simbólica do manual.
- Plano de eliminação:
  1. Validação: nó com `command` => tipo `script` ou `unit_no`; `skill` proibido.
  2. `skill` só para síntese com `inputs` materializados e schema de saída.
  3. Converter forjar/auditoria para `script` chamando CLI Go (`internal/fabricar/auditoria.go` já existe sem chamador de produção).
  4. Gate semântico (schema/campos), não contagem de palavras.
- IR sugerido (etapa execução determinística):
```json
{"ir":"node_kind_contract.v1","node":"e03","type":"script","model":"none","command":["legoloop","forjar","--apply","--perfil","${PERFIL}","--json"],"inputs":[{"path":"out/forja/simulacao.json","required":true}],"output":{"path":"out/forja/aplicacao.json","schema":"schemas/forja_aplicacao.v1.json"},"gate":{"type":"all","checks":[{"type":"exit_code","eq":0},{"type":"has_pattern","path":"out/forja/aplicacao.json","pattern":"\"veredito\"\\s*:\\s*\"OK\""}]}}
```

### A08 — Evidência apagada, sem run-id
- Nome: Sub-loop apaga prova; recibos se perdem em worktree.
- Onde está: `internal/orchestrix/subloop.go:26` (`defer os.RemoveAll(subWorkdir)`). `rollback_policy.preserve_artifacts`/`retain_artifacts` não honrado. `studio-deploy` grava recibo relativo em worktree isolado (`analise_legoloop-studio-deploy.md` G03; `internal/runner/isolated.go:46,81,298`). Saídas em `out/` fixo.
- Impacto no resultado real: sem recibo pós-falha/sucesso; homologação não cita prova; reexecução cara.
- Plano de eliminação:
  1. `run_id` por execução.
  2. Promover artefatos para `out/${run_id}/${node}/` antes do cleanup.
  3. Honrar `retain_artifacts`.
  4. Recibo final agregado com hashes.
- IR sugerido (etapa retenção):
```json
{"ir":"run_receipt.v1","run_id":"${RUN_ID}","process":"legoloop-cadeia-fabricacao","node_receipts":[{"node":"n01","status":"passed","artifact":"out/${RUN_ID}/n01/INTENT.md","sha256":"...","exit_code":0,"duration_ms":12345}],"final_verdict":"APROVADO","retain":true}
```

### A09 — Proveniência e roteamento decorativos
- Nome: `upstream_signatures`/`routing` não bloqueiam nem roteiam.
- Onde está: `routing` em nós script/subprocesso/stop_gate ignorado (`subloop.go`/`runScript`); `upstream_signatures` com `sha256: 000...` ou frase (`analise_legoloop-canonizar.md` G06, `analise_legoloop-matriz.md` G08); `legoloop validate` passa com upstream ausente (`analise_legoloop-homologacao.md` G03; `processos/legoloop-homologacao/pipeline.dag.json:9-26` aponta INTENT/SPEC/PLAN/ROUTE ausentes).
- Impacto no resultado real: falsa sensação de controle de custo/proveniência; documento upstream faltante não bloqueia.
- Plano de eliminação:
  1. `validate --strict-upstream`: calcular sha256 real e falhar em ausência/divergência.
  2. Remover `routing` de nós sem modelo.
  3. CI com strict.
- IR sugerido (etapa proveniência):
```json
{"ir":"upstream_signature.v1","path":"docs/specs/${DATA}_SPEC_${TEMA}.md","sha256":"<sha256-real>","required_status":"APPROVED","checked_by":"dag.validate --strict-upstream","on_missing":"FAIL_FAST"}
```

### A10 — Triagem/comandos/SKILL divergentes
- Nome: Entrada aponta para comando que não existe ou é ambíguo.
- Onde está: `internal/triagem/motor.go:46-62` (empate/ambiguidade: `legoloop-matriz`, `legoloop-homologacao`); triagens citam slash commands inexistentes (cadeia G12, ciclo G08, canonizar G07, forjar G08, matriz/homologacao/studio-deploy); `legoloop ciclo|canonizar|auditoria-processos` não existem como subcomando (provas nas análises).
- Impacto no resultado real: roteamento cai em comando morto; operador não descobre `--var` obrigatório.
- Plano de eliminação:
  1. Teste: todo `slash_command`/`comandos_cli` citado existe.
  2. Desempate determinístico: slug exato > prefixo > fuzzy.
  3. Gerar comando `exec` com vars obrigatórias.
  4. Remover entradas fantasmas.
- IR sugerido (etapa resolução de entrada):
```json
{"ir":"entrypoint_contract.v1","slug":"legoloop-ciclo","required_vars":["DATA","TEMA"],"canonical_command":["legoloop","exec","legoloop-ciclo","--var","DATA=${DATA}","--var","TEMA=${TEMA}"],"reject_unknown":true,"reject_ambiguous":true}
```

## 3. Gaps por processo consolidado

Legenda: C=Crítico, A=Alto, M=Médio, B=Baixo.

| Processo | Sev | Nome do gap | Onde (exato) | Impacto real | Plano de eliminação | IR de etapa (cluster) |
|---|---|---|---|---|---|---|
| legoloop-cadeia-fabricacao | C | Artefato final n02/n03/n04 não casa com filho | `processos/legoloop-cadeia-fabricacao/pipeline.dag.json` n02-n04; `internal/orchestrix/subloop.go:223-251`; `analise_legoloop-cadeia-fabricacao.md` G01 | Para no n02; n05 nunca roda | `sub_artifact` real + promoção; `validate` cruza pai×filho; teste fake | `subprocess_contract.v1` (A01), cluster orquestração determinística |
| legoloop-cadeia-fabricacao | C | n05 é plano de remediação do motor | `processos/legoloop-homologacao/pipeline.dag.json` (14 `unit_no`; artefato final `docs/reports/2026-11-14_REPORT_HOMOLOGACAO_ECOSISTEMA.md`); `legoloop-cadeia-fabricacao/pipeline.dag.json` n05; análise G02 | Reescreve código-fonte em vez de homologar entrega | Criar `legoloop-homologacao-fabricacao` (leitura/verificação) e mover plano 2026-11-14 para `remediacao-*` | `verification_plan.v1`, cluster QA determinístico (sem edição) |
| legoloop-cadeia-fabricacao | C | Sem inputs; sem corrente | `processos/legoloop-cadeia-fabricacao/pipeline.dag.json` (0 inputs); `subloop.go:127-158`; G03 | Etapas cegas/independentes | Inputs por nó; ausência=falha; teste de corrente | `handoff.v1` (A02), cluster integração de pipeline |
| legoloop-cadeia-fabricacao | A | Timeout/vars/cleanup/retry inválidos | `pipeline.dag.json` timeouts 900/1800/3600/1800; `subloop.go:26`; `retry.go:11`; G05-G08 | Corta deploy; repete efeito colateral; perde prova | Timeout >= soma filho*1,2; vars obrigatórias; run-id+retain; `max_attempts` real | `execution_budget.v1` + `run_receipt.v1` |
| legoloop-ciclo | C | INTENT/SPEC não chegam aos filhos | `processos/legoloop-ciclo/pipeline.dag.json:111-113,162-164`; `subloop.go:127-159`; G01 | SPEC/PLAN não nascem | `inputs` com INTENT/SPEC; copy ausente=erro | `handoff.v1` com `must_match status APPROVED` |
| legoloop-ciclo | C | Stop-Gate sem Prompter/sem recibo | `subloop.go:56-67`; `gate/builtins.go:213-215`; `orchestrix.go:116-118`; G02/G12 | Aprovação falsa ou bloqueio pós-aprovação | Repassar Prompter; gravar recibo; falha permanente | `approval_receipt.v1` (A03), cluster governança humana |
| legoloop-ciclo | C | APPROVED nunca gravado | `internal/interview/intent_render.go:40-45,70`; `internal/specgen/specgen.go:81`; `internal/upstream/upstream.go:59-67`; G03 | `ErrIntencaoNaoAprovada` bloqueia spec | Comando/nó de aprovação; gate `has_pattern APPROVED` | `doc_status_transition.v1` (A04) |
| legoloop-ciclo | C | Planejamento exige tickets inexistentes | `processos/legoloop-planejamento/pipeline.dag.json:46-54,73-76`; `internal/cli/fabricar_plano.go:37-38,60`; `docs/plans/tickets.json` ausente; G04 | PLAN/ROUTE/DAG não nascem | Nó `decompor_tickets` com schema antes de `fabricar plano`; copiar INTENT+SPEC | `ticket_decomposition.v1`, cluster decomposição técnica |
| legoloop-ciclo | A | Só PLAN promovido; ROUTE/DAG perdidos | `subloop.go:225-267`; `processos/legoloop-planejamento/pipeline.dag.json:77-81`; G05 | Sem ROUTE/DAG não executa | `promote` lista/context_out; gate em PLAN_APROVADO | `promotion_manifest.v1`, cluster gestão de artefatos |
| legoloop-ciclo | A | Timeout/retry mentem | `processos/legoloop-ciclo/pipeline.dag.json` 1800/300/300; `retry.go:10`; G06/G07 | Corta revisão; repete stop_gate | Timeout pai >= soma filho; max_attempts real; recusa permanente | `execution_budget.v1` |
| legoloop-fabricar | C | n07 valida/projeta arquivo inexistente e sobrescreveria fábrica | `processos/legoloop-fabricar/pipeline.dag.json` n07 (`processos/legoloop-fabricar/dag.json`); `backends.go:261-262`; G01/G02 | Etapa final falha ou passa com stdout; risco ao próprio fabricar | Projetar para `processos/legoloop-${TEMA}/pipeline.dag.json`; gate schema_version; copiar DAG aprovado | `projection_contract.v1`, cluster release de processo |
| legoloop-fabricar | A | Comando/contrato de nós quebrado | `processos/legoloop-fabricar/pipeline.dag.json` n03 (upgrade --diagnose sem alvo), n06; G03 | Etapa 3 falha; aprovação sem efeito | Passar alvo; recibo aprovação | `command_contract.v1`, cluster execução de CLI |
| legoloop-canonizar | C | Sem ALVO/SLUG; inputs opacos; gate velho | `processos/legoloop-canonizar/pipeline.dag.json`; `processos/legoloop-piece-upgrader/pipeline.dag.json:45-51,153-159`; `backends.go:284-298`; `subloop.go:127-159`; G01-G03 | Eleva peça errada/nenhuma; fecha slug errado; passa com resultado velho | Vars ALVO/SLUG obrigatórias; inputs literais; gate por slug+is_gold+sucesso; remover out versionado | `target_binding.v1` + `gate_contract.v1`, cluster canonização controlada |
| legoloop-canonizar | M | Anticorpo/definição duplicada | `processos/legoloop-canonizar/anticorpos.json` vazio; `.processo.json` + `pipeline.dag.json`; hash zero; G04/G06 | Regra não injeta; drift | Registrar AC-CAN-001; fonte única DAG; hash real | `provenance_contract.v1` |
| legoloop-forjar | C | Nó `skill` ignora `command` | `processos/legoloop-forjar/pipeline.dag.json` 5 nós skill+command; `orchestrix.go`; `prompt.go:31`; `backends.go:243-251`; G01 | "Forja" sem executar CLI; JSON fabricado | Trocar para `script`; gates por conteúdo real | `node_kind_contract.v1` (A07), cluster automação determinística |
| legoloop-forjar | C | `--apply` sem Stop-Gate | `processos/legoloop-forjar/pipeline.dag.json` e02→e03; `skills/legoloop-forjar/SKILL.md`; G02 | Altera HOME real sem confirmação | Stop-Gate entre simulação e apply; recibo | `approval_receipt.v1` + `execution_budget.v1` |
| legoloop-forjar | A | Relatório/rollback/forja raiz | `pipeline.dag.json` e01/e05; `ANTICORPOS.md`; G03-G06 | Relatório não reflete apply; desfazer manual; vaza estado local | Nó relatório agregado; desfazer condicional; `out/forja/`; gate idempotência | `report_aggregation.v1`, cluster auditoria de mudança |
| legoloop-auditoria-processos | C | Alvo não entra; n03 não edita | `processos/legoloop-auditoria-processos/pipeline.dag.json:64-66,140-190`; `prompt.go:30-39`; `backends.go:178-184`; G01/G02 | Auditoria de processo imaginado; "correções" só texto | Inputs alvo (DAG/triagem/SKILL/anticorpos); n03 `unit_no` strict ou script de patch | `audit_target.v1`, cluster auditoria baseada em evidência |
| legoloop-auditoria-processos | A | Veredito é `espinha verificar` global (`[]`) | `pipeline.dag.json:195-230`; `backends.go:243-262`; saída real `[]`; G03 | Aprova qualquer processo quando repo limpo | Comando `auditar-processo --alvo` com veredito por slug; gate no campo veredito | `audit_verdict.v1`, cluster verificação determinística |
| legoloop-auditoria-processos | A | Sem pausa humana; AC-AP inexistente | `skills/legoloop-auditoria-processos/SKILL.md:17-26`; pipeline sem stop_gate; `internal/artefato/trace.go:25`; G04/G05 | Autoaprovação sem rastro | Definir produto (rito humano ou DAG com stop_gate+recibo); criar SPEC AC-AP-xx.x | `approval_receipt.v1` + `spec_anchor.v1` |
| legoloop-auditoria-atomica | C | Alvo ausente; 5 nós mesmo prompt | `processos/legoloop-auditoria-atomica/pipeline.dag.json:7-41,24,68,112,156,200`; `prompt.go:30-39`; G01/G02 | Relatório genérico sem objeto | Inputs ALVO/TIPO_ALVO; modelo por etapa; gate por cabeçalho | `audit_target.v1` + `stage_template.v1`, cluster auditoria estruturada |
| legoloop-auditoria-atomica | A | Motor determinístico existe e não é usado | `internal/fabricar/auditoria.go:101,121,408` (sem chamador de produção); DAG só skill; G03 | Veredito por prosa sem teste/hash | Expor `legoloop auditar`; nó script para dissecação/veredito; LLM só refatoração | `deterministic_audit.v1`, cluster análise estática/evidência |
| legoloop-auditoria-atomica | A | Gate frouxo (30 palavras) | `processos/legoloop-auditoria-atomica/pipeline.dag.json:22,66,110,154,198`; G05 | "Parece bom" passa | `has_pattern` de `VEREDITO: APROVADO|REPROVADO`, lacunas/tickets | `audit_verdict.v1` |
| legoloop-homologacao | C | `unit_no` sem comando real; gate em arquivo pré-existente | `processos/legoloop-homologacao/pipeline.dag.json` (14 `unit_no` com `verification.command`); `internal/orchestrix/unit_run.go:275-284`; G01/G02 | Exit 0 sem teste; aprova sem mudança | Mover comando para nível do nó ou ler `verification.command`; gate por recibo/diff | `unit_verification.v1`, cluster execução/teste |
| legoloop-homologacao | C | Upstream ausente; processo é remediação única | `pipeline.dag.json:9-26` (INTENT/SPEC/PLAN/ROUTE ausentes); `docs/books/homologacao-ecosistema/livro.json` ausente; G03/G04 | Critérios AC sem texto; reexecução edita código | Restaurar/refazer SPEC com AC reais; separar `homologacao-verificacao` de `remediacao-2026-11-14`; stop_gate antes de edição | `verification_plan.v1` (sem edição) vs `remediation_plan.v1` (com stop_gate) |
| legoloop-homologacao | A | Gates da SKILL não executados; "Não verificado" na SKILL | `pipeline.dag.json:1151-1230` (só go test); `skills/legoloop-homologacao/SKILL.md` regra 2; G05/G06 | Entrega sem vet/funclen/taxlinter/gofmt; viola Lei da Prova | Nós script para cada gate; remover "Não verificado" | `quality_gate_bundle.v1`, cluster qualidade Go |
| legoloop-matriz | C | `perfil confirmar` sem peça; geração em massa sem confirmação | `processos/legoloop-matriz/pipeline.dag.json` nós perfil/gerar; G01/G03/G04 | Exit 2 ou alteração em massa do cofre | Exigir `${PECA}`; stop_gate antes de gerar; diff/recibo | `bulk_mutation_receipt.v1` + `approval_receipt.v1` |
| legoloop-matriz | C | Artefato JSON é stdout texto | `processos/legoloop-matriz/pipeline.dag.json`; `backends.go:261-262`; G02 | "JSON" inválido aceito | `--json` real; `schema_valid` | `json_artifact.v1` |
| legoloop-studio-deploy | C | Publicação sem idempotência; recibo não bloqueia republicação | `internal/studiodeploy/runner.go:60-102`; `processos/legoloop-studio-deploy/pipeline.dag.json`; G01 | Republica app já no ar | Recibo pré-publicação como gate; idempotência por SHA do zip | `deploy_receipt.v1`, cluster deploy seguro |
| legoloop-studio-deploy | C | Move para `em-producao` antes de prova HTTP | `internal/studiodeploy/runner.go:108-160`; G02 | Zip marcado produção sem serviço saudável | Mover só após probe 200; rollback automático | `deploy_state_machine.v1`, cluster SRE/deploy |
| legoloop-studio-deploy | A | Isolado perde recibo; DNS padrão fixo | `internal/runner/isolated.go:46,81,298`; `internal/studiodeploy/env_guia.go:88-89`; G03/G06 | Recibo some; CNAME/domínio fixo vaza regra | Execução inline ou caminho absoluto seguro; remover default fixo; erro se faltar config | `deploy_config.v1`, cluster configuração segura |
| legoloop-fechar | A | Fecha slug errado/sem alvo e com evidência fraca | `processos/legoloop-fechar/pipeline.dag.json` (slug fixo citado em canonizar G01; gates file_exists); `internal/fechar/*`; `analise_legoloop-fechar.md` G01-G04 | Fecha processo errado; prova incompleta | Parametrizar `${SLUG}`; recibo com checks reais; has_pattern/schema | `closure_receipt.v1`, cluster release governance |
| legoloop-fabricar-pecas/processos/apps | C | Herda A01-A08 da cadeia de fabricação | `processos/legoloop-fabricar-pecas/pipeline.dag.json`; `processos/legoloop-fabricar-processos/pipeline.dag.json`; `processos/legoloop-fabricar-apps/pipeline.dag.json`; análises G01-G05 | Subciclos quebram por contrato, timeout, gate fraco | Aplicar A01-A08; validar contratos recursivamente | `subprocess_contract.v1` + `handoff.v1` + `gate_contract.v1` |
| legoloop-studio-apps | A | Artefatos/recibos fora do workdir e gates fracos | `processos/legoloop-studio-apps/pipeline.dag.json`; `internal/runner/isolated.go`; `analise_legoloop-studio-apps.md` G02,G08 | Prova perdida; timeout curto para 4890s de filhos | Run-id/retenção; timeout pai >= soma; gates semânticos | `execution_budget.v1` + `run_receipt.v1` |
| legoloop-triagem | M | Resolução ambígua | `internal/triagem/motor.go:46-62`; `processos/*/triagem.json`; `analise_legoloop-triagem.md` G01 | Roteia para processo errado ou ambiguidade | Desempate por slug exato > prefixo > fuzzy; teste de colisão | `entrypoint_contract.v1`, cluster roteamento determinístico |

## 4. Contratos IR sugeridos por etapa (catálogo mínimo)

Os IRs abaixo são a representação intermediária de máquina recomendada. Cada IR deve ter schema JSON versionado em `schemas/` e validação no `validate`/gate. O campo `cluster_objetivo` indica a especialização a ativar no modelo.

| Etapa | IR | Campos mínimos obrigatórios | Gate determinístico | Cluster objetivo |
|---|---|---|---|---|
| Entrada/criação | `creation_intake.v1` | tema,data,pedido_bruto,fonte_da_verdade,fora_de_escopo,risco,vars_required | `file_exists` da ideia + campos não vazios | Elicitação de requisitos / produto |
| Concepção | `intent_contract.v1` | path,status,objetivo,atores,nao_objetivos,criterios_sucesso,approval_receipt | `has_pattern ^status: APPROVED$` + recibo | Produto/escopo |
| Especificação | `spec_contract.v1` | upstream_intent.path+sha256+status,acs[].id/given/when/then,nao_fazer,arquivos_alvo | schema_valid + IDs AC únicos + upstream APPROVED | Engenharia de requisitos/testabilidade |
| Planejamento | `plan_contract.v1` | upstream_spec.sha256,tickets[].id/ac/files/test/done_when,route.path,dag.path | tickets schema + dag.validate + route.validate | Decomposição técnica |
| Composição | `composition_contract.v1` | process,nodes[].id/type/inputs/output/gate/timeout/max_attempts,subprocess_edges[] | validate --strict-contracts --strict-upstream | Arquitetura DAG/governança |
| Handoff | `handoff.v1` | from,to,artifacts[].path/required/must_match,missing_policy | arquivo existe + padrão/hash | Integração de pipeline |
| Subprocesso | `subprocess_contract.v1` | parent_node,child_ref,child_final_artifact,promote_as,inputs,vars_required,timeouts | filho final existe + gate semântico | Orquestração determinística |
| Aprovação humana | `approval_receipt.v1` | gate_id,target,target_sha256,decision,decided_by,decided_at | decisão=APPROVED + hash confere | Governança humana |
| Execução de nó | `node_execution.v1` | run_id,node,type,command,exit_code,artifact.path+sha256,duration_ms,side_effect | exit_code esperado + artefato existe + schema | Execução verificável |
| Verificação | `verification_plan.v1` | target_slug,checks[].name/cmd/expect,verdict,evidence | todos checks verdes; stdout vazio quando exigido | QA determinístico |
| Auditoria | `audit_target.v1` + `audit_verdict.v1` | slug,alvo,tipo_alvo,evidencias[],lacunas[],veredito | veredito binário + evidência citada | Auditoria baseada em evidência |
| Deploy | `deploy_receipt.v1` + `deploy_state_machine.v1` | slug,zip_sha256,status,http_code,probe_url,run_id,state | probe 200 + recibo assinado + idempotência | SRE/deploy seguro |
| Fechamento | `closure_receipt.v1` | slug,run_id,checks{},artifacts[].sha256,status,approved_by,timestamp | schema + checks verdes + slug correto | Release governance |

### Exemplo de IR de nó (padrão a aplicar)

```json
{
  "ir": "node_execution.v1",
  "cluster_objetivo": "execucao_deterministica_go",
  "run_id": "${RUN_ID}",
  "node_id": "n07_validacao",
  "intent": "Validar o DAG gerado sem alterar estado externo",
  "inputs": [{"path": "docs/dags/${DATA}_DAG_${TEMA}.json", "sha256": "${DAG_SHA256}", "required": true}],
  "command": ["legoloop", "validate", "docs/dags/${DATA}_DAG_${TEMA}.json"],
  "constraints": {"no_network": true, "no_write_outside": ["out/${RUN_ID}/"], "max_attempts": 1},
  "expected": {"exit_code": 0, "stdout_has_pattern": "^✓"},
  "output": {"path": "out/${RUN_ID}/n07/validate.json", "schema": "schemas/command_receipt.v1.json"},
  "gate": {"type": "all", "checks": [{"type": "exit_code", "eq": 0}, {"type": "json_schema", "schema": "schemas/command_receipt.v1.json"}]}
}
```

## 5. Ordem recomendada de correção

1. Motor (bloqueia tudo): A01, A02, A03, A06, A07, A08.
2. Cadeia canônica: A04, B5-B12 (ciclo + fabricar).
3. Cadeia-fabricação: B1-B4.
4. Efeito externo/estado real: B15-B17 (forjar), B24-B26 (homologacao), B27-B29-B31 (matriz/deploy).
5. Auditorias: B18-B23 (alvo explícito + verificação determinística).
6. Higiene: A09, A10, B14, B35, out versionado, triagens/comandos mortos.

## 6. Verificação mínima após correção (não executada aqui)

```bat
go test -count=1 ./internal/orchestrix ./internal/runner ./internal/gate ./internal/dag ./internal/upstream ./internal/cli ./internal/studiodeploy
go test -count=1 ./internal/artefato ./internal/studiodoc
legoloop validate --strict-upstream --strict-contracts processos/legoloop-ciclo/pipeline.dag.json
legoloop validate --strict-upstream --strict-contracts processos/legoloop-cadeia-fabricacao/pipeline.dag.json
go run ./tools/funclen internal cmd tools
go run ./tools/taxlinter internal cmd loops skills docs/templates
```

Critério de aceite da correção: nenhum nó com `command` pode ser `skill`; nenhum `subprocesso` sem `inputs`/`sub_artifact` validados; nenhum gate de sucesso apenas por `file_exists` em artefato semântico; stop_gate produz recibo; retry respeita `max_attempts`; run_id retém prova.

## 7. Lacunas desta análise

- DAGs não executados; confirmação runtime depende de testes fake/integração (há hipóteses H1-H4 nas análises-fonte).
- Não foram lidos na íntegra todos os 60+ relatórios de `docs/analises/`; a cobertura veio dos processos nucleares da cadeia de fabricação + mecanismos compartilhados + inventário completo dos relatórios.
- Os IRs são especificação recomendada (`*.v1`); só viram enforcement com schema JSON em `schemas/` e validador no código.
- Não houve implementação nem correção de código (pedido explícito do usuário).
