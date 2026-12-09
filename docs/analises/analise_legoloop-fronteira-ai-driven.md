# Análise • processo `legoloop-fronteira-ai-driven`

Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido, linha a linha:
- `processos/legoloop-fronteira-ai-driven/`: `pipeline.dag.json` (159 linhas, 6 nós), `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`. Não há `*.studio.json`.
- `skills/legoloop-fronteira-ai-driven/SKILL.md` e `comandos/legoloop-legoloop-fronteira-ai-driven.md`.
- `docs/specs/2026-11-14_SPEC_FRONTEIRA_AI_DRIVEN.md` (REQ-01..06).
- Motor do nó `unit_no`: `internal/orchestrix/unit.go` (`allowedWrites`, `buildUnitPrompt`, `appendContext`), `unit_run.go` (`runUnitTask`, `unitInWorktree`, `unitCommand`), `unit_seed.go`, `internal/dag/parse.go` (`validateUnitPolicy`), `internal/dag/types.go`.

Comandos reais executados (leitura):
- `./bin/legoloop.exe validate processos/legoloop-fronteira-ai-driven/pipeline.dag.json` → `✓ legoloop-fronteira-ai-driven v1.0.0 — 6 nós válidos, sem ciclos` (camadas: T-01,T-02 → T-03,T-05 → T-04 → T-06).
- `ls -d` dos alvos: `internal/router`, `internal/cli/cli.go`, `internal/runner/isolated.go`, `internal/fechar`, `internal/orchestrix/prompt.go` → todos existem; `docs/reports/2026-11-14_FRONTEIRA_AI_DRIVEN.md` → não existe.
- `git log --oneline -- internal/orchestrix/prompt.go internal/router` → inclui `4e6c381 feat: arquitetura de fronteira AI-Driven (T-01 a T-06)`.
- `cmp` Cofre × repositório da SKILL → IGUAL.
- `grep -n "n.Command" internal/orchestrix/unit*.go` e leitura de `unitCommand` (`unit_run.go:275-278`).

Limite honesto: não executei o processo. Ele reescreveria código do próprio motor; rodar seria a própria falha G01.

## 1. Como o processo funciona hoje (resumo)

Seis nós `unit_no` (modelo com ferramenta de arquivo, em worktree git, exige `--allow-unit-no`), sem nome e sem `ref`.

- T-01 → `internal/orchestrix/prompt.go`; T-02 → `internal/router/` (sem dependência).
- T-03 (depende T-01) → `internal/runner/isolated.go`; T-05 (depende T-01) → `docs/reports/2026-11-14_FRONTEIRA_AI_DRIVEN.md`.
- T-04 (depende T-03) → `internal/fechar/`; T-06 (depende T-02, T-04, T-05) → `internal/cli/cli.go`.
- Todos: `routing: {mode: auto, combo: t-codigo-128k}`, gate `exit_code == 0`, `verification.command` com `go test ...`.

Por código, `runUnitTask` roda o modelo numa worktree, roda o `command` do nó (se houver), avalia o gate e, se passar, copia os arquivos alterados para o repositório (`unit_run.go:79-104`). O prompt traz só ID, `spec_ref`, gate, `command`, regras de higiene, arquivos permitidos e `context_in` (`unit.go:77-105`).

O processo é, na prática, o plano de implementação de uma feature já entregue (commit `4e6c381`), não um processo repetível.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • Os 6 nós declaram teste em `verification.command`, que o motor não executa; o gate `exit_code == 0` passa sem teste

O gap encontrado: cada nó traz `verification.command: "go test ..."` (texto), mas o executor de `unit_no` roda `n.Command` (lista) e ignora `verification.command`. Sem `command`, o código de saída é 0 por definição.

Onde está: `pipeline.dag.json:24-26, 47-49, 73-75, 99-101, 125-127, 153-155` (`verification.command`) e `:17, 40, 66, 92, 118, 146` (gate); `internal/orchestrix/unit_run.go:275-278`.

Evidência real:
- `unit_run.go:275-278`: `// Sem command o código de saída é 0.` → `if len(n.Command) == 0 { return nil, 0, nil }`.
- `grep -n "Verification" internal/orchestrix/*.go` → só `unit_retention.go:32-62`, que lê `diagnostic*`, nunca `command`.
- Nenhum nó do DAG tem a chave `command` no nível do nó (leitura do arquivo completo, linhas 5-156).

Como interfere no resultado final: o modelo edita um arquivo do motor, o motor roda zero testes, o gate `exit_code == 0` fecha verdadeiro e `w.Apply` copia a edição para o repositório. O que a SKILL chama de "gate" é aprovação automática.

Como eliminar, passo a passo:
1. Em cada nó, acrescentar `"command": ["go","test","-count=1","./internal/orchestrix/..."]` (lista, sem shell) com o mesmo pacote que hoje está em `verification.command`.
2. Apagar `verification.command` (campo morto) ou fazer o parser rejeitá-lo.
3. Teste Go em `internal/dag`: todo nó `unit_no` com `gate` contendo `exit_code` precisa de `command`.
4. Verificar: `legoloop validate` falha em nó `unit_no` sem `command`; `go test ./internal/dag`.

### G02 • CRÍTICO • Reexecutar o processo reescreve o código-fonte do próprio motor

O gap encontrado: os 5 alvos de código (`prompt.go`, `router/`, `isolated.go`, `fechar/`, `cli.go`) já existem e são código de produção do motor. O processo não diz "criar"; diz "escrever este arquivo". Rodar `legoloop exec legoloop-fronteira-ai-driven --allow-unit-no` pede ao modelo que refaça esses arquivos.

Onde está: `pipeline.dag.json:10-12, 33-35, 56-58, 82-84, 134-136` (`context_out` = código do motor); `unit_run.go:79-104` (`w.Apply`).

Evidência real:
- `ls -d` confirma os 5 alvos existentes; `git log` mostra o commit de entrega `4e6c381` e alterações posteriores (renome do módulo `0b31d4a`).
- `internal/orchestrix/unit.go:77-83`: o prompt só diz "edite só os arquivos permitidos"; não há instrução de não regredir. `git status` já mostra dezenas de arquivos modificados no repositório (`M internal/mcp/router.go`, etc.), então uma sobrescrita misturaria com trabalho não commitado de outras frentes.

Como interfere no resultado final: risco de regressão no próprio motor, sem teste (G01) que a detecte. Em caso extremo, o motor quebrado não consegue mais executar processos.

Como eliminar, passo a passo:
1. Arquivar este DAG como histórico (`docs/dags/2026-11-14_DAG_FRONTEIRA_AI_DRIVEN.json`) e retirar de `processos/`, ou transformá-lo em processo de verificação (G08).
2. Se for mantido executável, exigir um nó inicial `script` `git status --porcelain` que recuse partir com a árvore suja nos alvos.
3. Registrar o anticorpo "nunca reexecutar DAG de implementação sobre código já entregue".
4. Verificar: `ls processos/ | grep fronteira` e `legoloop exec` recusando com a árvore suja.

### G03 • ALTO • O modelo não recebe a descrição da tarefa (sem `name`, sem `ref`, sem `spec_ref`)

O gap encontrado: o prompt do `unit_no` não traz o texto da tarefa. Ele traz o ID (`T-01`), `spec_ref` (vazio), o gate, os arquivos permitidos e o conteúdo do `context_in` (a Spec inteira). Nenhum nó tem `name`, `description` ou `ref`. O "Prompt builder e orquestração estéril" só está na tabela do `SKILL.md`, que o `unit_no` não lê.

Onde está: `pipeline.dag.json:5-27` (T-01, sem `name`/`ref`/`spec_ref`); `internal/orchestrix/unit.go:77-105`; `skills/legoloop-fronteira-ai-driven/SKILL.md:14-19`.

Evidência real: `unit.go:82-83`: `if n.SpecRef != "" {...}`; o resto são campos fixos. O `SKILL.md` não é lido por `buildUnitPrompt` (a função não chama `readSkill`).

Como interfere no resultado final: o modelo recebe a Spec (REQ-01..06) e um nome de arquivo e precisa adivinhar qual REQ cada nó implementa. T-01 e T-03 podem implementar o mesmo REQ.

Como eliminar, passo a passo:
1. Em cada nó, acrescentar `spec_ref` com o REQ/AC correspondente (T-01→REQ-01/05, T-02→REQ-02, T-03→REQ-03, T-04→REQ-04, T-06→REQ-06).
2. Acrescentar `name` e uma descrição curta de entrega.
3. Acrescentar `test_seam` (`file` + `signature`) para o TDD Red-Green que o prompt já suporta (`unit.go:85-87`).
4. Verificar: `legoloop validate` e leitura do prompt gerado (`buildUnitPrompt`) por teste.

### G04 • ALTO • T-05 "relatório de homologação" é escrito pelo modelo, sem evidência dos testes

O gap encontrado: T-05 declara `context_out` = `docs/reports/2026-11-14_FRONTEIRA_AI_DRIVEN.md` e `depends_on: T-01`. O relatório só depende de T-01, não de T-02..T-04; o gate é `exit_code == 0` (G01); o relatório não recebe o resultado de teste nenhum.

Onde está: `pipeline.dag.json:103-128` (T-05); `docs/reports/2026-11-14_FRONTEIRA_AI_DRIVEN.md` (não existe).

Evidência real: `ls docs/reports/2026-11-14_FRONTEIRA_AI_DRIVEN.md` → `No such file or directory`. `pipeline.dag.json:111-113`: `depends_on: [T-01]`.

Como interfere no resultado final: o "relatório de homologação" pode ser emitido antes de T-03/T-04 existirem e sem números. A homologação fica sem prova.

Como eliminar, passo a passo:
1. T-05 passa a depender de T-01..T-04 (`depends_on`).
2. Trocar T-05 por nó `script` que grava a saída real de `go test ./... -json` em `docs/reports/...md` (ou um nó `script` + gate `has_pattern(..., 'PASS')`).
3. Verificar: depois da execução, o relatório cita comando, exit e contagem de testes.

### G05 • ALTO • T-06 pede `go test -count=1 ./...` (repositório inteiro) como verificação de um único arquivo

O gap encontrado: o nó final altera `internal/cli/cli.go` e declara verificação no repositório inteiro. Com a árvore suja de outras frentes, falhas alheias bloqueariam este nó, e o modelo (G03) não sabe disso.

Onde está: `pipeline.dag.json:142-155`.

Evidência real: `pipeline.dag.json:154`: `"command": "go test -count=1 ./..."`. `git status --short` lista dezenas de arquivos `M` fora deste processo (`internal/studioapps/*`, `internal/mcp/*`, `go.mod`, `go.sum`).

Como interfere no resultado final: o gate depende de código que o nó não controla; falhas intermitentes e a regra de 2 tentativas (`retry.go:11`) queimam custo de modelo.

Como eliminar, passo a passo:
1. Limitar o `command` ao pacote tocado (`go test -count=1 ./internal/cli/...`).
2. Deixar o `./...` para um nó final `script` separado, sem modelo.
3. Verificar: `go vet ./internal/cli/...` e o `go test` do pacote.

### G06 • MÉDIO • Contrato do DAG: formato v1 sem `spec_ref`, sem limites e `id` diferente da pasta

O gap encontrado: o DAG não declara `$schema`, `spec_ref`, `limits`, `execution_strategy` nem `isolation.write_boundary`. O `id` é `fronteira-ai-driven-2026-11-14`, a pasta e a skill se chamam `legoloop-fronteira-ai-driven` e o `ANTICORPOS.md` cita `processo: fronteira-ai-driven`.

Onde está: `pipeline.dag.json:2-3`; `ANTICORPOS.md:3`; `skills/.../SKILL.md:2`.

Evidência real: `pipeline.dag.json:2`: `"id": "fronteira-ai-driven-2026-11-14"`; `:3`: `"name": "legoloop-fronteira-ai-driven"`; `ANTICORPOS.md:3`: `processo: fronteira-ai-driven`.

Como interfere no resultado final: três nomes para o mesmo processo; ferramentas que cruzam por `id` (rastro, registro, catálogo) não fecham. A regra de `write_boundary` do motor só é validada se o campo existir (`parse.go:215`), então aqui não há fronteira explícita.

Como eliminar, passo a passo:
1. Padronizar `id` e `name` para `legoloop-fronteira-ai-driven` (e o `processo:` do `ANTICORPOS.md`).
2. Acrescentar `isolation.write_boundary: "strict"` em cada `unit_no`.
3. Verificar: `grep -rn fronteira-ai-driven processos/legoloop-fronteira-ai-driven` com nome único.

### G07 • MÉDIO • Triagem aponta slash commands e flags que não existem

O gap encontrado: a triagem lista 6 `slash_command` (`/fronteira-ai-driven-T-01`...) e 6 `--etapa`. `comandos/` tem 1 arquivo (nome com prefixo duplicado) e `exec` não aceita `--etapa`.

Onde está: `triagem.json:15-66, 78`; `skills/legoloop-fronteira-ai-driven/comandos/`.

Evidência real: `grep -n "slash_command\|flag_cli" triagem.json` → 12 linhas; `ls comandos` → 1 arquivo; `legoloop exec --help` não lista `--etapa`.

Como interfere no resultado final: o roteador de triagem sugere comandos que falham.

Como eliminar, passo a passo:
1. Remover `slash_command`/`flag_cli` sem arquivo ou implementá-los.
2. Corrigir `legoloop-legoloop-` no nome do comando.
3. Teste: cada `slash_command` tem arquivo em `comandos/`.

### G08 • MÉDIO • SKILL mínima, sem contrato, sem anticorpos e sem teste do processo

O gap encontrado: o `SKILL.md` tem cabeçalho de 2 campos (`name`, `description: Skill universal de fronteira-ai-driven`), duas regras negativas genéricas e a tabela de nós. Não há `consumes`/`produces`/`gate`. `anticorpos.json` tem listas vazias; `ANTICORPOS.md` `total_anticorpos: 0`. A SPEC tem REQ-01..06 sem teste do processo que os ligue aos nós.

Onde está: `skills/legoloop-fronteira-ai-driven/SKILL.md:1-19`; `processos/legoloop-fronteira-ai-driven/anticorpos.json:1-5`, `ANTICORPOS.md:4`; `memoria_execucao.json:1-5` (`atualizado_em: 2026-11-14`).

Evidência real: leitura integral dos três arquivos (todos citados acima); `grep -rln "fronteira-ai-driven" internal --include=*_test.go` não aponta teste de contrato do processo.

Como interfere no resultado final: o roteador semântico não sabe o que a skill consome e produz; nenhuma barreira preventiva é injetada; nada garante que REQ-01..06 sigam cobertos.

Como eliminar, passo a passo:
1. Completar o cabeçalho (`consumes: Artifact:Spec`, `produces: Artifact:Report`, `artifact:`, `gate:`).
2. Registrar anticorpos de G01 e G02.
3. Criar teste de contrato (M01).
4. Verificar: `legoloop validate` e `go test ./internal/artefato`.

## 3. Melhorias e sugestões

### M01 • Transformar o DAG em processo de verificação de REQ

Qual é a melhoria/sugestão: em vez de reescrever código, cada nó roda o teste do pacote que prova o REQ e grava a evidência.

Onde deve ser implementada: `processos/legoloop-fronteira-ai-driven/pipeline.dag.json` (nós `script` `go test ... -run <REQ>`).

Como vai interferir no resultado final: o processo vira auditoria repetível e sem risco (G02 desaparece).

Plano passo a passo:
1. Mapear REQ-01..06 → teste Go existente (`internal/orchestrix/prompt_test.go` etc.).
2. Criar 6 nós `script` com `command` e gate `exit_code == 0`.
3. Nó final consolida `docs/reports/..._FRONTEIRA_AI_DRIVEN.md` com a saída real.

### M02 • Teste de contrato dos nós `unit_no`

Qual é a melhoria/sugestão: o parser exige `command` para todo `unit_no` cujo gate use `exit_code`.

Onde deve ser implementada: `internal/dag/parse.go` (`validateUnitPolicy`).

Como vai interferir no resultado final: elimina a classe de erro G01 em todos os processos com `unit_no`.

Plano passo a passo:
1. Acrescentar a regra.
2. Rodar `legoloop validate` em todos os `processos/*/pipeline.dag.json` e listar os que quebram.
3. Corrigir os DAGs.

### M03 • Recusa de execução com árvore suja nos alvos

Qual é a melhoria/sugestão: `unit_no` verifica se os `context_out` têm mudanças não commitadas antes de rodar.

Onde deve ser implementada: `internal/orchestrix/unit_run.go` (`prepareUnit`).

Como vai interferir no resultado final: o modelo não sobrescreve trabalho em andamento.

Plano passo a passo:
1. Rodar `git status --porcelain -- <context_out>` na raiz.
2. Recusar se houver linhas.
3. Teste com repositório temporário.

## 4. Hipóteses a verificar

- H1 • O combo `t-codigo-128k` existe no inventário do 9Router desta máquina. Prova: `legoloop doctor --json` e conferir o combo.
- H2 • `unit_no` com `command` ausente passa o gate com `exit_code == 0` mesmo se o modelo não editar nada. Prova: teste com executor fake (`unit_run_test.go` tem helpers) e nó sem `command`.
- H3 • T-01 e T-02 rodam em paralelo (camada 1) em worktrees separadas; `w.Apply` de ambos no mesmo repositório pode colidir se tocarem o mesmo arquivo. Prova: execução com executor fake que edita o mesmo arquivo nos dois nós.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
| :--- | :--- | :--- | :--- |
| G01 | CRÍTICO | `verification.command` não executa; gate passa sem teste | `pipeline.dag.json`, `unit_run.go` |
| G02 | CRÍTICO | Reexecução reescreve código já entregue do motor | `pipeline.dag.json` |
| G03 | ALTO | Modelo não recebe a descrição da tarefa | `pipeline.dag.json`, `unit.go` |
| G04 | ALTO | Relatório T-05 sem dependência nem evidência | `pipeline.dag.json` |
| G05 | ALTO | T-06 verifica o repositório inteiro | `pipeline.dag.json` |
| G06 | MÉDIO | `id`, `name` e pasta divergem; sem fronteira declarada | `pipeline.dag.json`, `ANTICORPOS.md` |
| G07 | MÉDIO | Triagem aponta comandos e flags inexistentes | `triagem.json` |
| G08 | MÉDIO | SKILL mínima, anticorpos vazios, sem teste | `SKILL.md`, `anticorpos.json` |

Contagem: CRÍTICO 2 • ALTO 3 • MÉDIO 3 • BAIXO 0 • Melhorias 3.
