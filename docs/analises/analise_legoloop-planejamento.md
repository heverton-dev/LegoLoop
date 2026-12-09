# Análise • processo `legoloop-planejamento`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-planejamento/` (`pipeline.dag.json`, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`). Não há `.processo.json` nem `README.md`.
- `skills/legoloop-planejamento/SKILL.md` e `comandos/legoloop-legoloop-planejamento.md`.
- Código: `internal/cli/fabricar_plano.go`, `internal/upstream/upstream.go`, `internal/runner/runner.go` (`postExecAndPromote`), `isolated.go` (`injectContextIn`, `promoteArtifact`, `createGitWorktree`), `internal/orchestrix/backends.go`, `orchestrix.go`, `subloop.go`, `internal/dag/provenance.go`, `internal/runner/artefatos_vars.go`, `retry.go`.
- Pai: `legoloop-ciclo` (ver `analise_legoloop-ciclo.md`). Antecessor: `legoloop-especificacao`.

Comandos executados (só leitura):
- `legoloop validate processos/legoloop-planejamento/pipeline.dag.json` → `✓ legoloop-planejamento v1.0.0 — 2 nós válidos, sem ciclos` (camada 1 `gerar_plano`, camada 2 `stop_gate_03`).
- `ls docs/plans/tickets.json` → `No such file or directory`.
- `grep -rn 'ContextOut' internal --include=*.go` (sem testes) → só `provenance.go:75`, `schema_v2.go:61`, `artefatos_vars.go:48,56`, `conflito.go:35`, `unit.go:18`; nenhuma cópia de `context_out` para o workspace principal.
- `grep -rln 'legoloop-planejamento' internal cmd --include=*_test.go` → `ciclo_contrato_test.go`, `internal/triagem/planejamento_test.go`.

Limite: não executei `fabricar plano` (precisa de SPEC aprovada, INTENT e tickets reais) nem o Stop-Gate. Casos que dependem de execução estão na seção 4.

## 1. Como o processo funciona hoje (resumo)

Dois nós, ambos `execution.mode: isolated`:
1. `gerar_plano` • `script` • `legoloop fabricar plano --spec docs/specs/${DATA}_SPEC_${TEMA}.md --tickets docs/plans/tickets.json` • `context_in` = SPEC e `tickets.json` • `context_out` = PLAN, ROUTE, DAG • `output.artifact` = PLAN • gate `exit_code == 0` • 300 s.
2. `stop_gate_03` • `stop_gate` • gate `prompt('Aprovar o plano ...?')` • artefato `docs/plans/${DATA}_PLAN_APROVADO_${TEMA}.md` • 3600 s.

`fabricar plano` (`fabricar_plano.go:48`) checa `upstream.VerificarSpec`, lê os tickets, gera PLAN, ROUTE, progresso e DAG e imprime `PLAN gravado em ...` (`fabricar_plano.go:197`).

```mermaid
flowchart LR
  S[SPEC] --> G[gerar_plano]
  T[tickets.json] --> G
  G --> P[PLAN + ROUTE + DAG]
  P --> A[stop_gate_03]
```

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • `docs/plans/tickets.json` não existe, não tem produtor e não tem data
O gap encontrado: o nó exige um arquivo de tickets que nenhum nó cria. A SKILL manda outro nome, datado.
Onde está: `pipeline.dag.json:46-54,73-76`; `skills/legoloop-planejamento/SKILL.md` (seções 1 e 2: `docs/plans/YYYY-MM-DD_TICKETS_<TEMA>.json`); `internal/cli/fabricar_plano.go:37-38`.
Evidência real:
- `ls docs/plans/tickets.json` → `No such file or directory`.
- `injectContextIn` (`isolated.go:229-246`) copia cada `context_in` do workspace principal para o isolado e devolve erro se o arquivo não existe. O nó falha antes de rodar (`falha ao injetar context_in`).
- `--tickets` é obrigatório (`fabricar_plano.go:37`).
- O nome `tickets.json` não tem data. A Lei de data ISO exige `YYYY-MM-DD_<TIPO>_<TEMA>`, e a SKILL cita `YYYY-MM-DD_TICKETS_<TEMA>.json`.
Como interfere no resultado final: o nó nunca começa. Quem decompõe a SPEC em tickets não é modelado.
Como eliminar, passo a passo:
1. Adicionar ao DAG o nó `decompor_tickets` (`skill`, com `rule_tags` e `output.schema`) que lê a SPEC e grava `docs/plans/${DATA}_TICKETS_${TEMA}.json`.
2. No `gerar_plano`, trocar `docs/plans/tickets.json` pelo nome datado no `command` e no `context_in`, com `depends_on: [decompor_tickets]`.
3. Gate do novo nó: `schema_valid('schemas/tickets.v1.json','docs/plans/${DATA}_TICKETS_${TEMA}.json') && has_acceptance_criteria(...)`.
4. Teste: o DAG não contém caminho sem data (`artefato.Datado`). `go test ./internal/artefato`.
5. Verificação: `legoloop validate` e `grep -n tickets.json processos/legoloop-planejamento/pipeline.dag.json` (vazio).

### G02 • CRÍTICO • Só o PLAN sobrevive; ROUTE, DAG e o progresso do plano são descartados
O gap encontrado: o motor promove só `output.artifact` do ambiente isolado para o workspace principal. `context_out` não move nada.
Onde está: `internal/runner/runner.go` (`postExecAndPromote`, chama `promoteArtifact(workdir, r.opts.Workdir, n.Output.Artifact)`); `internal/runner/isolated.go:298-317`; `pipeline.dag.json:77-81` (`context_out` lista 3 arquivos).
Evidência real:
- `promoteArtifact` recebe um único `artifactRel`.
- `grep -rn ContextOut internal` (sem testes) não acha cópia de saída: `provenance.go:75` só valida a cadeia, `conflito.go:35` só calcula conflito.
- `fabricar plano` grava `docs/routes/..._ROUTE_...json`, `docs/dags/..._DAG_...json` e o progresso (`fabricar_plano.go:197-199`) dentro do ambiente isolado. A worktree ou a cópia temporária é apagada no `cleanup` (`runner.go execNode`, `defer cleanup()`).
Como interfere no resultado final: o processo promete "PLAN, ROUTE e DAG" (SKILL, seção 1) e entrega só o PLAN. Sem ROUTE e DAG não há como executar o plano no `legoloop-forjar`.
Como eliminar, passo a passo:
1. Fazer `postExecAndPromote` promover também os arquivos de `context_out` (com a mesma checagem de jaula de `promoteArtifact`) quando o nó passa.
2. Alternativa mínima no DAG: um nó `promover_rota` e um nó `promover_dag` que declaram cada arquivo como `output.artifact`.
3. Teste: DAG de 1 nó isolado cujo script grava 3 arquivos e declara 3 `context_out`; esperar os 3 no principal. `go test ./internal/runner -run Isolated`.
4. Verificação: depois da correção, `ls docs/routes docs/dags` mostra os arquivos de uma execução de teste.

### G03 • CRÍTICO • `stop_gate_03` falha depois da aprovação: o artefato `PLAN_APROVADO` não existe
O gap encontrado: o nó declara `output.artifact` e `mode: isolated`, e o `stop_gate` não grava arquivo.
Onde está: `pipeline.dag.json:135-136,141`; `internal/orchestrix/orchestrix.go:116-118`; `isolated.go:323-325`.
Evidência real: `Execute` devolve `runner.Result{Model: "stop_gate/human"}` sem escrever. `promoteArtifact` falha com `artefato declarado ... não foi gerado no ambiente isolado`. Mesmo defeito do `stop_gate_01/02` (ver `analise_legoloop-concepcao.md` G04).
Como interfere no resultado final: a aprovação humana do plano termina em erro, e o recibo de aprovação não existe.
Como eliminar, passo a passo: 1. Gravar o recibo no `Execute` do `stop_gate` (com hash do PLAN) ou remover `output.artifact` do nó. 2. Teste de runner com `Prompter` fake. 3. `go test ./internal/runner`.

### G04 • ALTO • A INTENT referenciada pela SPEC não entra no ambiente isolado
O gap encontrado: `fabricar plano` chama `VerificarSpec`, que abre a INTENT apontada na SPEC. O `context_in` do nó não traz a INTENT.
Onde está: `pipeline.dag.json:73-76`; `internal/cli/fabricar_plano.go:60`; `internal/upstream/upstream.go:82-98`.
Evidência real: `VerificarSpec` lê a referência (`Referência da Intenção`), procura o arquivo em `baseDir` e na pasta da SPEC e devolve `ErrIntencaoAusente` quando não acha (`upstream.go:97`). O ambiente isolado é `git worktree` de `HEAD` (`isolated.go:73-81`); arquivo não versionado não entra, e só o `context_in` o injeta.
Como interfere no resultado final: com INTENT ainda não commitada, `gerar_plano` recusa a SPEC (exit 2) mesmo com tudo certo.
Como eliminar, passo a passo:
1. Acrescentar a INTENT ao `context_in` (`docs/intents/${DATA}_INTENT_${TEMA}.md`).
2. Teste de DAG: o `context_in` cobre a referência da SPEC.
3. Verificação: `legoloop validate` e teste com INTENT não versionada.

### G05 • ALTO • A trava só confere a INTENT; o Stop-Gate 02 não tem efeito mecânico
O gap encontrado: a SKILL diz "status APPROVED na INTENT e na SPEC". O código lê só o status da INTENT.
Onde está: `upstream.go:82-98` (`VerificarSpec`); `skills/legoloop-planejamento/SKILL.md` (passo 1 e Checklist).
Evidência real: `VerificarSpec` chama `IntencaoAprovada(c)` e não chama nenhuma checagem sobre o cabeçalho da própria SPEC. A INTENT, por sua vez, nunca vira `APPROVED` por este fluxo (ver `analise_legoloop-especificacao.md` G01).
Como interfere no resultado final: um plano nasce de SPEC não aprovada, desde que a INTENT esteja aprovada. O humano que não aprovou o Stop-Gate 02 não bloqueia nada.
Como eliminar, passo a passo:
1. Criar `upstream.SpecAprovada(caminho)` que exige `status: APPROVED` ou o recibo `..._SPEC_APROVADA_...`.
2. `VerificarSpec` chama as duas checagens.
3. Teste: SPEC `DRAFT` com INTENT aprovada é recusada. `go test ./internal/upstream`.

### G06 • ALTO • Gate `exit_code == 0` aceita stdout como PLAN e não confere ROUTE e DAG
O gap encontrado: se o PLAN não existir no nome esperado, o motor grava o stdout do comando nesse nome. Nada confere ROUTE e DAG.
Onde está: `pipeline.dag.json:83-84,97`; `internal/orchestrix/backends.go:261-263`; `fabricar_plano.go:197`.
Evidência real: `backends.go:261-263` grava `out` quando `!artifactExists`. O stdout do `fabricar plano` é `PLAN gravado em ...\nROUTE gravada em ...`. Se o PLAN sair com outro nome (o nome vem da SPEC, `derivarCaminhosPlanoERota`), o arquivo esperado passa a ter 3 linhas de log.
Como interfere no resultado final: o `stop_gate_03` pede aprovação de um arquivo de log como se fosse o plano.
Como eliminar, passo a passo:
1. Gate: `file_exists('docs/plans/${DATA}_PLAN_${TEMA}.md') && file_exists('docs/routes/${DATA}_ROUTE_${TEMA}.json') && file_exists('docs/dags/${DATA}_DAG_${TEMA}.json') && has_acceptance_criteria('docs/plans/${DATA}_PLAN_${TEMA}.md')`.
2. Acrescentar `--json` e gravar o resultado (`PlanMarkdownPath`, `RouteJSONPath`, `DagJSONPath`) em `out/`.
3. Adicionar um nó `validar_dag` (`legoloop validate docs/dags/${DATA}_DAG_${TEMA}.json`); a SKILL manda isso como passo manual (passo 3).
4. Teste: script fake que sai 0 e imprime texto reprova.

### G07 • MÉDIO • Sub-loop do ciclo: SPEC e tickets não entram; `Prompter` ausente; timeouts curtos
O gap encontrado: defeitos do motor e do pai.
Onde está: `internal/orchestrix/subloop.go:56-67,127-159`; `legoloop-ciclo/pipeline.dag.json:152` (`timeout_sec: 300`).
Evidência real: veja `analise_legoloop-ciclo.md` G01, G02, G04, G06. O pai não declara `inputs`; o sub-runner não recebe `Prompter`; o filho soma 3900 s (300 + 3600) e o pai dá 300 s.
Como interfere no resultado final: dentro do ciclo o planejamento não tem SPEC e estoura prazo no Stop-Gate.
Como eliminar, passo a passo: 1. `inputs` no pai. 2. `Prompter` no sub-runner. 3. `timeout_sec` do pai ≥ 4680.

### G08 • MÉDIO • `max_attempts: 3` não é lido e a recusa permanente é repetida
O gap encontrado: o motor repete o nó uma vez; `fabricar plano` sai com 2 quando a trava recusa.
Onde está: `retry.go:10-31`; `fabricar_plano.go:61-62`; `pipeline.dag.json:94-97`.
Evidência real: `MaxNodeRetries = 2`; `grep max_attempts internal --include=*.go` (sem testes) não acha leitura. `fabricar_plano.go:62` retorna `2` na recusa.
Como interfere no resultado final: segunda tentativa inútil e contagem enganosa.
Como eliminar, passo a passo: 1. Exit 2 vira `permanent`. 2. `ExecuteWithAndon` lê `n.Limits.MaxAttempts`. 3. `go test ./internal/runner -run Andon`.

### G09 • MÉDIO • Comandos, triagem e SKILL divergem do DAG
O gap encontrado: o comando `exec` não traz `--var`; os slash commands e a flag `--etapa` não existem; a SKILL cita `legoloop validate processos/legoloop-planejamento/*.dag.json`.
Onde está: `comandos/legoloop-legoloop-planejamento.md`; `triagem.json`; `SKILL.md` seção 4.
Evidência real: `expandirTexto` (`artefatos_vars.go:72-92`) recusa `${DATA}` sem valor. `ls skills/legoloop-planejamento/comandos` → só o arquivo de `exec`. Não existem `/legoloop-planejamento-gerar-plano` e `/legoloop-planejamento-stop-gate-03`. A SKILL fala em `Artifact:Spec` com status `APPROVED` ou Stop-Gate 02; o DAG não separa as duas formas (ver G05).
Como interfere no resultado final: comando documentado dá recusa; roteador aponta para vazio.
Como eliminar, passo a passo: 1. Atualizar o comando com `--var DATA=... --var TEMA=...`. 2. Remover os slash commands inexistentes. 3. Teste: todo `slash_command` tem arquivo.

### G10 • MÉDIO • Triagem ambígua para o slug e nenhum teste executa o DAG
O gap encontrado: `legoloop triagem --json legoloop-planejamento` dá `ambiguidade`; nenhum teste roda `gerar_plano`.
Onde está: `internal/triagem/motor.go:46-62`; `processos/legoloop-cadeia-fabricacao/triagem.json` e `legoloop-ciclo/triagem.json` (termo `planejamento`); testes `ciclo_contrato_test.go`, `planejamento_test.go`.
Evidência real: o slug está entre os 51 ambíguos do laço de 75 (`analise_legoloop-triagem.md` G01). `TestTriagemRoteiaPlanejamento` só testa o roteamento com catálogo fictício; `tdd_enforced: true` no DAG não tem teste de execução.
Como interfere no resultado final: G01-G06 passam no CI.
Como eliminar, passo a passo: 1. Corrigir a triagem (relatório irmão). 2. Teste com LLM e `Prompter` fakes rodando o DAG real e conferindo os 3 arquivos. 3. `go test ./internal/cli`.

### G11 • BAIXO • Anticorpos curtos e memória vazia
O gap encontrado: 2 anticorpos (trava upstream; tipos ROUTE/DAG) e `"sessoes": {}`.
Onde está: `processos/legoloop-planejamento/anticorpos.json`, `memoria_execucao.json`.
Evidência real: `atualizado_em: 2026-11-23T00:00:00Z`; nenhum anticorpo cobre `tickets.json` sem produtor (G01) nem perda de ROUTE/DAG (G02).
Como interfere no resultado final: o motor injeta regras que não previnem os erros reais do processo.
Como eliminar, passo a passo: 1. Registrar anticorpos para G01 e G02. 2. `legoloop anticorpos sync legoloop-planejamento`. 3. Conferir `ANTICORPOS.md`.

## 3. Melhorias e sugestões

### M01 • Tickets por nó de LLM com schema
Qual é a melhoria/sugestão: nó `decompor_tickets` com `output.schema` e um ticket por critério da SPEC.
Onde deve ser implementada: DAG e `schemas/tickets.v1.json`.
Como vai interferir no resultado final: o motor `--estrito` deixa de reprovar plano por critério sem ticket.
Plano passo a passo: 1. Escrever o schema. 2. Nó com `skill`. 3. Teste com SPEC de 5 critérios.

### M02 • Promoção de `context_out` no motor
Qual é a melhoria/sugestão: o runner promove todos os `context_out` de nó isolado (ver G02).
Onde deve ser implementada: `internal/runner/runner.go` e `isolated.go`.
Como vai interferir no resultado final: serve a todo processo com mais de 1 saída (`concepcao`, `fechar`, `matriz`).
Plano passo a passo: 1. Promover lista. 2. Manter a jaula. 3. Testes de runner.

### M03 • `legoloop validate` do DAG gerado como nó
Qual é a melhoria/sugestão: nó `validar_dag` após `gerar_plano`.
Onde deve ser implementada: `pipeline.dag.json`.
Como vai interferir no resultado final: o humano aprova um plano com DAG válido.
Plano passo a passo: 1. Nó `script`. 2. Gate `exit_code == 0`. 3. Depência do `stop_gate_03`.

## 4. Hipóteses a verificar

H1 • O nó `gerar_plano` falha por `context_in` ausente antes de rodar. Provar: executar o DAG com executor fake sem `tickets.json`.
H2 • Em modo estrito (`--estrito` padrão), o plano aborta com critério sem ticket e limpa os artefatos (`abortarPlanoEstrito`). Provar: teste com SPEC de 2 critérios e 1 ticket.
H3 • Windows: `git worktree add` do repositório inteiro (`isolated.go:73`) custa segundos por nó. Provar: medir com `time` num nó fake.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | `tickets.json` sem produtor e sem data | `pipeline.dag.json:46,73` |
| G02 | CRÍTICO | Só o PLAN é promovido; ROUTE/DAG perdidos | `isolated.go:298`, `runner.go` |
| G03 | CRÍTICO | `stop_gate_03` falha após aprovação | `isolated.go:323` |
| G04 | ALTO | INTENT ausente do `context_in` | `pipeline.dag.json:73` |
| G05 | ALTO | Trava ignora a aprovação da SPEC | `upstream.go:82` |
| G06 | ALTO | Gate aceita stdout como PLAN | `backends.go:261` |
| G07 | MÉDIO | Sub-loop sem entradas/`Prompter`; timeout curto | `subloop.go:56,127` |
| G08 | MÉDIO | `max_attempts` não lido; recusa repetida | `retry.go:10` |
| G09 | MÉDIO | Comandos e triagem divergentes | `comandos/`, `triagem.json` |
| G10 | MÉDIO | Triagem ambígua; sem teste de execução | `motor.go:46` |
| G11 | BAIXO | Anticorpos curtos, memória vazia | `anticorpos.json` |

Contagem: CRÍTICO 3 • ALTO 3 • MÉDIO 4 • BAIXO 1 • Melhorias 3 (M01-M03).
