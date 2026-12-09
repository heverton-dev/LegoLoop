# Análise • processo `legoloop-homologacao`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-homologacao/` (`pipeline.dag.json` com 15 nós `TICK-*`, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`). Não há `.processo.json` nem `README.md`.
- `skills/legoloop-homologacao/SKILL.md` e `comandos/legoloop-legoloop-homologacao.md`.
- Código: `internal/orchestrix/unit_run.go` (`unitCommand`, `runUnitTask`), `unit.go`, `internal/runner/isolated.go`, `runner.go`, `internal/dag/types.go`, `internal/artefato/cadeia_fabricacao_test.go`.
- Documentos citados pelo DAG e pela SKILL.

Comandos executados (só leitura):
- `legoloop validate processos/legoloop-homologacao/pipeline.dag.json` → `✓ legoloop-homologacao v1.0.0 — 15 nós válidos, sem ciclos` (7 camadas).
- Laço de `[ -e arquivo ]` nos 15 artefatos do DAG → 14 existem; `docs/reports/2026-11-14_REPORT_HOMOLOGACAO_ECOSISTEMA.md` está ausente.
- `ls` nos documentos upstream do DAG → `docs/intents/2026-11-14_INTENT_HOMOLOGACAO_ECOSISTEMA.md`, `docs/specs/2026-11-14_SPEC_...`, `docs/plans/2026-11-14_PLAN_...`, `docs/routes/2026-11-14_ROUTE_...` ausentes. Existem `docs/dags/2026-11-14_DAG_HOMOLOGACAO_ECOSISTEMA.json` e o manual `docs/manuals/2026-11-14_MANUAL_FUNCAO_HOMOLOGACAO_ECOSISTEMA_LEGOLOOP.md`; `docs/books/homologacao-ecosistema/livro.json` ausente.
- `grep -c '^        "command"'` → 15 (todos aninhados em `verification`); `grep -n '^      "command"'` → só a linha 1151 (nó `TICK-07.1`).
- `legoloop triagem --json legoloop-homologacao` → `ambiguidade` (colisão com `legoloop-cadeia-fabricacao`).

Limite: não executei o DAG (13 nós `unit_no` editam código Go com modelo; 1 roda `go test ./...`).

## 1. Como o processo funciona hoje (resumo)

O DAG é o plano de uma remediação específica de 2026-11-14 (`id: DAG-HOMOLOGACAO-ECOSISTEMA`). São 15 tickets em 7 camadas, `max_parallel_workers: 4`:
- 13 nós `unit_no` (`TICK-01.1` a `TICK-06.2`) cada um editando arquivos Go, testes ou estáticos do Studio, com `test_seam` e `verification.command` de `go test`.
- `TICK-07.1` • `script` • `go test ./...` • artefato `bin/legoloop.exe`.
- `TICK-07.2` • relatório `docs/reports/2026-11-14_REPORT_HOMOLOGACAO_ECOSISTEMA.md` e SKILL.

Quem chama: `legoloop exec legoloop-homologacao` e o nó `n05_homologacao` do `legoloop-cadeia-fabricacao` (`cadeia_fabricacao_test.go:22`).

```mermaid
flowchart LR
  C1[camada 1: TICK-01.1 01.3 02.2 04.2] --> C2[camada 2] --> C3[camada 3] --> C4[camada 4] --> C5[camada 5] --> C6[TICK-07.1 go test] --> C7[TICK-07.2 relatório]
```

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • O `go test` dos 14 tickets está em `verification.command` e nunca roda; o código de saída é sempre 0
O gap encontrado: o motor roda o `command` de nó `unit_no` só quando ele está no nível do nó. Nos tickets ele está dentro de `verification`.
Onde está: `pipeline.dag.json` (`verification.command` de TICK-01.1 a TICK-06.2 e `test_seam`); `internal/orchestrix/unit_run.go:275-284`; `internal/dag/types.go:169` (`Verification` é `map[string]any`).
Evidência real:
- `unit_run.go:275-278`: comentário "Sem command o código de saída é 0" e `if len(n.Command) == 0 { return nil, 0, nil }`.
- `grep -n '^      "command"' pipeline.dag.json` acha só a linha 1151 (nó `script`). Os 14 `unit_no` têm `command` só em `verification` (`grep -c '^        "command"'` → 15).
- `grep -n 'Verification' internal/orchestrix/*.go internal/runner/*.go` (sem testes) acha só `unit_retention.go:32-52` (`diagnostic_command`).
Como interfere no resultado final: o gate `exit_code == 0 && file_exists(...)` passa com exit 0 sem teste algum. A homologação aprova código que ninguém verificou. É o oposto do propósito ("verificação cega").
Como eliminar, passo a passo:
1. Mover cada `verification.command` para `command` no nível do nó (o `unitCommand` o roda na worktree e devolve o exit code).
2. Ou fazer `unitCommand` cair para `n.Verification["command"]` quando `n.Command` estiver vazio.
3. Teste em `internal/orchestrix/unit_test.go`: ticket com `verification.command: [false]` deve reprovar. `go test ./internal/orchestrix -run Unit`.
4. Verificação: rodar um ticket com executor fake e comando que sai com 1.

### G02 • CRÍTICO • Gates aprovam arquivos que já existem no repositório
O gap encontrado: cada `output.artifact` é um arquivo Go, teste ou estático já versionado, e o gate é `file_exists` desse arquivo.
Onde está: `pipeline.dag.json` (`output.artifact` e `output.gate` dos 14 tickets de código).
Evidência real: o laço `[ -e ]` mostrou `OK` para `internal/runner/isolated.go`, `internal/dag/parity_v2_test.go`, `docs/templates/templates_test.go`, `internal/studio/security_hardening_test.go`, `internal/motion/motion_real_test.go`, `internal/orchestrix/mcp_client.go`, `internal/fechar/fechar_real_test.go`, `internal/runner/n10_integration_test.go`, `internal/board/swarm_unified_test.go`, `internal/studio/swarm_security_test.go`, `internal/studio/studio_e2e_flow_test.go`, `internal/studio/static/style.css`, `internal/studio/static/palette.js`. O ambiente isolado é `git worktree` de `HEAD` (`isolated.go:73-81`), que tem todos.
Como interfere no resultado final: com G01, o ticket passa sem editar nem testar. Todo ticket pode terminar `passed` sem nenhuma mudança.
Como eliminar, passo a passo:
1. Gate com prova de mudança: o gate compara o hash antes/depois, ou o ticket grava um recibo `out/<TICK>.json` com resultado do teste e `git diff --stat`.
2. Gate: `has_pattern('out/${TICK}.json','"exit_code": 0')`.
3. Teste: ticket que não muda arquivo reprova.

### G03 • CRÍTICO • Os documentos que o DAG ancora não existem; a trava de assinatura não funciona
O gap encontrado: `upstream_signatures` aponta INTENT, SPEC, PLAN e ROUTE com SHA-256. Os 4 arquivos não estão no disco. Os tickets citam `spec_anchor: ...SPEC_HOMOLOGACAO_ECOSISTEMA.md#AC-E01.1`.
Onde está: `pipeline.dag.json:9-26` e `inputs.spec_anchor` dos tickets; `SKILL.md` (cabeçalho: Livro).
Evidência real: `ls docs/intents/2026-11-14_INTENT_HOMOLOGACAO_ECOSISTEMA.md docs/specs/2026-11-14_SPEC_HOMOLOGACAO_ECOSISTEMA.md docs/plans/2026-11-14_PLAN_HOMOLOGACAO_ECOSISTEMA.md docs/routes/2026-11-14_ROUTE_HOMOLOGACAO_ECOSISTEMA.json` → todos ausentes. `legoloop validate` passa mesmo assim. `docs/books/homologacao-ecosistema/livro.json` (citado na SKILL) também não existe.
Como interfere no resultado final: os critérios AC-E01.1 etc. não têm texto; ninguém sabe o que "homologado" significa. A trava `upstream` não detecta a falta.
Como eliminar, passo a passo:
1. Restaurar os 4 documentos de `git log` (`git log --all -- docs/intents/2026-11-14_INTENT_HOMOLOGACAO_ECOSISTEMA.md`) ou refazer a SPEC com AC reais.
2. Fazer `legoloop validate` falhar quando `upstream_signatures.*.path` não existe ou o hash difere (`internal/dag/provenance.go`).
3. Teste: `sha256sum` do arquivo = valor do DAG.

### G04 • CRÍTICO • O processo é um plano único de remediação, não uma homologação repetível; reexecutar edita o código
O gap encontrado: os 13 tickets descrevem correções específicas (Path Jail, CORS/CSRF, stubs de mídia, MCP STDIO, XSS, layout). Quando a homologação roda de novo, os mesmos tickets mandam um modelo reeditar `internal/runner/isolated.go`, `internal/orchestrix/mcp_client.go` e o Studio.
Onde está: `pipeline.dag.json` (nomes dos nós `TICK-*`); `skills/legoloop-homologacao/SKILL.md` seção 2; `internal/artefato/cadeia_fabricacao_test.go:22` (a cadeia chama a homologação como etapa final).
Evidência real: o nó `TICK-01.1` tem `output.artifact: internal/runner/isolated.go` e `write_boundary: strict`; o título é "Desbloqueio de suite Go, DAGs e remocao de segredos trackeados". O SKILL manda "Stop-Gate humano entre planejamento e edições de código (Etapa 4)"; o DAG não tem `stop_gate`.
Como interfere no resultado final: ao fim de `legoloop-cadeia-fabricacao`, a homologação pode reescrever código de produção por LLM sem aprovação humana, e não verifica o que acabou de ser fabricado (peça, processo, app).
Como eliminar, passo a passo:
1. Separar em dois processos: `legoloop-homologacao` (somente verifica: `go test ./...`, `go vet ./...`, `gofmt -l`, `funclen`, `taxlinter`, `git diff --exit-code go.mod go.sum`, recibo) e `legoloop-remediacao-2026-11-14` (os tickets atuais, arquivados).
2. Antes de qualquer nó que edita código, `stop_gate` humano.
3. A homologação recebe `${SLUG}` do que foi fabricado e verifica esse alvo.
4. Teste de contrato: não há nó `unit_no` no processo de verificação.

### G05 • ALTO • O `TICK-07.1` roda `go test ./...` uma vez e não cobre os gates da SKILL
O gap encontrado: a SKILL exige `go test -tags e2e`, `go vet`, `funclen`, `taxlinter`, `gofmt -l .` e `git diff --exit-code go.mod go.sum`. O DAG tem um único nó de verificação, `go test ./...`.
Onde está: `pipeline.dag.json:1151-1230` (`TICK-07.1`); `SKILL.md` seção 3.
Evidência real: o nó declara `command: [go, test, ..., ./...]` (linhas 1151-1155) e artefato `bin/legoloop.exe`. Não há nó para `go vet`, `funclen`, `taxlinter` ou `gofmt`. O `bin/legoloop.exe` fica no `.gitignore` e o nó não o compila (o comando é `go test`); o gate `file_exists('bin/legoloop.exe')` passa se o arquivo já existe no workdir principal.
Como interfere no resultado final: a regra 4 da SKILL ("bloqueie entrega que viole taxlinter, funclen, gofmt") não é imposta.
Como eliminar, passo a passo:
1. Nós `script` separados: `go vet ./...`, `go run ./tools/funclen internal cmd tools` (trocar por binário compilado), `go run ./tools/taxlinter ...`, `gofmt -l .`, `git diff --exit-code -- go.mod go.sum`.
2. Gate de `gofmt -l`: saída vazia (`word_count(...) == 0`).
3. Compilar o binário num nó `go build` e conferir `--version`.
4. Teste de contrato SKILL × DAG.

### G06 • ALTO • A SKILL manda escrever "Não verificado", e o próprio anticorpo registra esse erro
O gap encontrado: a regra 2 da SKILL diz "declare 'Não verificado' quando faltar prova". O anticorpo `internal/ste` registra "resposta com Nao verificado ou pendencia" como erro e "regra mandava escrever Nao verificado" como causa.
Onde está: `skills/legoloop-homologacao/SKILL.md` (Regras inegociáveis, item 2); `processos/legoloop-homologacao/ANTICORPOS.md:9-12`.
Evidência real: as duas frases estão no texto. A memória do projeto (`feedback-lei-da-prova`) veta a expressão. O anticorpo diz que a causa foi corrigida, mas a SKILL ainda a contém.
Como interfere no resultado final: o modelo segue a SKILL e emite a frase vetada; o gancho Stop bloqueia a resposta.
Como eliminar, passo a passo: 1. Trocar o item 2 por "nunca invente notas, tempos, hashes ou tokens; rode o comando e registre o resultado". 2. `grep -n 'Não verificado' skills/legoloop-homologacao/SKILL.md` deve ser vazio. 3. Teste do linter STE sobre as SKILLs.

### G07 • ALTO • Timeouts e paralelismo: 4 trabalhadores `unit_no` isolados no mesmo repositório
O gap encontrado: `max_parallel_workers: 4` com tickets que tocam os mesmos pacotes (`internal/studio` em TICK-02.1, 05.1, 05.2, 06.1, 06.2; `internal/runner` em 01.1, 04.1). Cada ticket tem 300 a 360 s.
Onde está: `pipeline.dag.json:35-37` e `timeout_sec` dos tickets; `internal/runner/conflito.go`.
Evidência real: camada 1 roda `TICK-01.1`, `01.3`, `02.2`, `04.2` ao mesmo tempo; camada 3 roda `03.1`, `03.2`, `05.1`, `05.2`. Cada unit_no cria `git worktree` do repositório e depois um segundo (`unit_run.go:97`), e roda `go test` de pacotes amplos.
Como interfere no resultado final: estouro de tempo e conflito de escrita ao promover arquivos; custo de disco e CPU (4 worktrees simultâneas).
Como eliminar, passo a passo: 1. `max_parallel_workers: 2` ou serializar por pacote com `depends_on`. 2. `timeout_sec` ≥ 900 nos tickets com `go test` amplo. 3. Teste de conflito (`conflito_test.go`) com os arquivos reais do DAG.

### G08 • MÉDIO • SKILL lista 10 dos 15 nós e aponta o DAG por outro arquivo
O gap encontrado: a tabela da SKILL tem `TICK-01.2` a `TICK-06.1` (10 linhas). Faltam `TICK-01.1`, `01.3`, `06.2`, `07.1`, `07.2`. O DAG citado é `docs/dags/2026-11-14_DAG_HOMOLOGACAO_ECOSISTEMA.json`.
Onde está: `SKILL.md` seção 4 e cabeçalho.
Evidência real: contagem das linhas da tabela contra os 15 ids do `legoloop validate`. O arquivo `docs/dags/2026-11-14_DAG_HOMOLOGACAO_ECOSISTEMA.json` existe e duplica o DAG de `processos/`. O `memoria_execucao.json` tem `sessao_id: ""` e `pid: 0`.
Como interfere no resultado final: duas fontes do mesmo DAG; a SKILL não descreve o que o DAG faz.
Como eliminar, passo a passo: 1. Gerar a tabela da SKILL a partir do DAG. 2. Remover a cópia ou torná-la derivada (`sha256sum` dos dois). 3. Teste de paridade SKILL × DAG.

### G09 • MÉDIO • Triagem ambígua, comandos inexistentes e anticorpo único
O gap encontrado: `legoloop triagem --json legoloop-homologacao` dá ambiguidade (colisão com `legoloop-cadeia-fabricacao`). Os slash commands por etapa não têm arquivo. O banco tem 1 anticorpo.
Onde está: `triagem.json`; `internal/triagem/motor.go:46-62`; `anticorpos.json`.
Evidência real: veja `analise_legoloop-triagem.md` G01. `ls skills/legoloop-homologacao/comandos` → só o arquivo de `exec`. Nenhum anticorpo cobre G01 a G04 (comando em `verification`, gate de arquivo pré-existente).
Como interfere no resultado final: roteador não acha o processo; sem imunização dos defeitos reais.
Como eliminar, passo a passo: 1. Corrigir a triagem. 2. Registrar anticorpos de G01 a G04. 3. Remover comandos inexistentes.

### G10 • MÉDIO • Nenhum teste executa o DAG
O gap encontrado: os testes que citam `legoloop-homologacao` são de lista de nomes.
Onde está: `internal/artefato/cadeia_fabricacao_test.go`, `internal/cli/instalar_skills_test.go`.
Evidência real: `grep -rln legoloop-homologacao internal --include=*_test.go` → esses 2.
Como interfere no resultado final: G01 e G02 passam no CI.
Como eliminar, passo a passo: 1. Teste que lê o DAG e exige `command` no nível do nó para todo `unit_no` com `verification`. 2. Teste de gate que reprova ticket sem mudança. 3. `go test ./internal/orchestrix ./internal/cli`.

### G11 • BAIXO • `rollback_on_failure: abort_processo`, `dependencies` e roteamento por combo
O gap encontrado: campos do gerador (`abort_processo`, `dependencies` duplicando `depends_on`, `routing.model: t-codigo-128k`).
Onde está: `pipeline.dag.json:35-40` e nós.
Evidência real: `abort_processo` só aparece em `plangen/route.go:19` (gerador); os DAGs canônicos usam `abort_and_pause`.
Como interfere no resultado final: ruído.
Como eliminar, passo a passo: 1. `abort_and_pause`. 2. Remover `dependencies`. 3. `legoloop validate`.

## 3. Melhorias e sugestões

### M01 • Recibo por ticket
Qual é a melhoria/sugestão: cada ticket grava `out/<TICK>.json` com comando, exit code, diff e hash.
Onde deve ser implementada: `internal/orchestrix/unit_run.go` (`writeReportIfMissing`, `unitReport`).
Como vai interferir no resultado final: prova mecânica por ticket.
Plano passo a passo: 1. Sempre gravar o relatório. 2. Gate lê o recibo. 3. Teste.

### M02 • Homologação por alvo
Qual é a melhoria/sugestão: `legoloop exec legoloop-homologacao --var SLUG=<alvo>` verifica só os pacotes tocados pelo alvo (`go test` por pacote, via `git diff --name-only`).
Onde deve ser implementada: DAG de verificação (G04 passo 1).
Como vai interferir no resultado final: homologação rápida e relevante dentro da `cadeia-fabricacao`.
Plano passo a passo: 1. Calcular pacotes. 2. Nó de teste. 3. Recibo.

### M03 • Nota por frente com evidência
Qual é a melhoria/sugestão: a regra "nota mínima 9.5/10 por frente" vira schema com notas e evidências.
Onde deve ser implementada: `schemas/homologacao.v1.json` e o nó final.
Como vai interferir no resultado final: gate verificável em vez de prosa.
Plano passo a passo: 1. Schema. 2. `schema_valid`. 3. Teste.

## 4. Hipóteses a verificar

H1 • `go test ./...` completo passa hoje no repositório. Provar: `timeout 900s go test -count=1 ./...` em clone (não executei por custo).
H2 • `unit_no` sem `command` falha por "não encerre sem editar" quando não há mudança. Provar: executar um ticket com harness fake.
H3 • Quatro `unit_no` em paralelo no Windows esgotam o `git worktree`. Provar: medir com executor fake.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | `go test` em `verification.command` nunca roda | `unit_run.go:275`, `pipeline.dag.json` |
| G02 | CRÍTICO | Gates aprovam arquivos pré-existentes | `pipeline.dag.json` gates |
| G03 | CRÍTICO | Documentos ancorados não existem | `pipeline.dag.json:9-26` |
| G04 | CRÍTICO | Plano único de remediação; reexecutar edita código | `pipeline.dag.json`, `SKILL.md` |
| G05 | ALTO | `TICK-07.1` não cobre os gates da SKILL | `pipeline.dag.json:1151` |
| G06 | ALTO | SKILL manda "Não verificado" | `SKILL.md` regra 2 |
| G07 | ALTO | 4 `unit_no` paralelos; timeouts curtos | `pipeline.dag.json:35` |
| G08 | MÉDIO | SKILL lista 10 de 15 nós; DAG duplicado | `SKILL.md` |
| G09 | MÉDIO | Triagem ambígua; anticorpo único | `motor.go:46` |
| G10 | MÉDIO | Nenhum teste executa o DAG | `cadeia_fabricacao_test.go` |
| G11 | BAIXO | Campos do gerador | `pipeline.dag.json:35` |

Contagem: CRÍTICO 4 • ALTO 3 • MÉDIO 3 • BAIXO 1 • Melhorias 3 (M01-M03).
