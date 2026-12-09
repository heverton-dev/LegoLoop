# Análise • processo `legoloop-swarm`

Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido: `processos/legoloop-swarm/` (`pipeline.dag.json`, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`), `skills/legoloop-swarm/SKILL.md` (14 linhas) e `skills/legoloop-swarm/comandos/legoloop-legoloop-swarm.md`.
Lido do motor: `internal/dag/provenance.go`, `internal/orchestrix/unit.go:77-106`, `unit_run.go`, `internal/orchestrix/orchestrix.go:116-118`, `internal/runner/runner.go:112-135 e 218`, `internal/cli/commands.go:199-222`.
Comandos executados (leitura): `bin/legoloop.exe validate processos/legoloop-swarm/pipeline.dag.json` (✓ 6 nós válidos), `bin/legoloop.exe swarm --help`, `sha256sum docs/routes/2026-11-14_ROUTE_SWARM.json`, `ls` de 9 caminhos e 3 skills, `grep`.
Limite: não executei o processo (5 nós `unit_no` com LLM e worktree; `swarm spawn` cria processos reais). Provas de execução vêm de código e estão em "Hipóteses".

## 1. Como o processo funciona hoje (resumo)

Seis nós em linha. TICK-01.1 a TICK-01.5 são `unit_no` (LLM com ferramentas de arquivo em worktree) e cada um grava um markdown em `out/`: `01_niveis.md`, `02_workers.md`, `03_spawn.md`, `04_coordenacao.md`, `05_encerramento.md`. SG-FINAL é um `stop_gate` com artefato `bin/legoloop.exe`.
Os gates procuram palavras nesses markdowns: `nivel 0`, `worktree`, `pid`, `concluid`, `killed`. O processo descreve o ciclo do comando `legoloop swarm` (`add`, `spawn`, `run`, `post`, `wait`, `kill`), mas nenhum nó chama esse comando.
A skill do mesmo nome (`skills/legoloop-swarm`) só manda rodar `legoloop exec legoloop-swarm`. O nó `l3b-swarm` de `legoloop-mega-pipeline` usa essa skill (`ref: skills/legoloop-swarm`).

## 2. Gaps, erros, bugs e defeitos

### G01 • CRÍTICO • Quatro nós declaram entrada com nome que nenhum nó produz: a partida aborta por "arquivo fantasma"

O gap encontrado: TICK-01.2 lê `out/01_etapa.md`, TICK-01.3 lê `out/02_etapa.md`, TICK-01.4 lê `out/03_etapa.md`, TICK-01.5 lê `out/04_etapa.md`. Os nós anteriores gravam `out/01_niveis.md`, `out/02_workers.md`, `out/03_spawn.md` e `out/04_coordenacao.md`.
Onde está: `pipeline.dag.json` nós TICK-01.2..01.5 (`context_in`, `inputs`); `internal/dag/provenance.go:21-34`; `internal/runner/runner.go:129`.
Evidência real: `ls out/01_etapa.md out/02_etapa.md out/03_etapa.md out/04_etapa.md` → 4 × `No such file or directory`. `provenance.go:30` devolve `arquivo fantasma` quando o `context_in` não existe e nenhum ancestral o produz (`nodeProduces` compara `output.artifact` e `context_out`). `grep -rn ValidateProvenance internal/cli/*.go` não acha nada: `legoloop validate` não roda essa checagem, por isso deu ✓.
Como interfere no resultado final: `legoloop run`/`exec` aborta antes do primeiro nó. O swarm nunca roda.
Como eliminar:
1. Em TICK-01.2: `context_in: ["out/01_niveis.md"]` e `inputs: {"niveis": "file('out/01_niveis.md')"}`.
2. Em TICK-01.3: `out/02_workers.md`; em TICK-01.4: `out/03_spawn.md`; em TICK-01.5: `out/04_coordenacao.md`.
3. Fazer `legoloop validate` chamar `ValidateProvenance` (relatório `analise_legoloop-mega-pipeline.md` G01 e M01).
4. Verificação: `bin/legoloop.exe validate processos/legoloop-swarm/pipeline.dag.json` passa a falhar no DAG antigo e passar no novo.

### G02 • CRÍTICO • Três nós referenciam a skill `skills/legoloop-swarm-cli`, que não existe

O gap encontrado: TICK-01.3, 01.4 e 01.5 declaram `ref: skills/legoloop-swarm-cli`.
Onde está: `pipeline.dag.json` nós TICK-01.3, TICK-01.4, TICK-01.5 (`ref`).
Evidência real: `ls -d skills/legoloop-swarm-cli` → `No such file or directory`. `skills/legoloop-loop-map` e `skills/legoloop-matriz` existem. Por código, `buildUnitPrompt` (`unit.go:77-106`) não usa `n.Ref`; `grep -n '\.Ref' internal/orchestrix/unit*.go` (sem testes) não acha uso. O `ref` não carrega nenhuma skill nos nós `unit_no`.
Como interfere: o contrato aponta para uma peça que não existe e que, de qualquer modo, o motor não leria. Os 3 nós mais importantes (spawn, coordenação, encerramento) não têm instrução nenhuma além do nome do nó.
Como eliminar:
1. Criar `skills/legoloop-swarm-cli/SKILL.md` com o procedimento de `legoloop swarm spawn/post/wait/kill`, ou trocar o `ref` por peça existente.
2. Trocar os nós por `script` com `command` real (G03).
3. Teste: todo `ref` de nó existe no acervo de skills.
4. Verificação: `ls skills/legoloop-swarm-cli/SKILL.md` e `legoloop validate`.

### G03 • CRÍTICO • O processo não chama `legoloop swarm`; o LLM escreve um markdown que cita "pid" e "killed" e o gate aprova

O gap encontrado: os nós `unit_no` não têm `command`. Os gates só procuram palavras no markdown (`has_pattern(..., 'pid')`, `'killed'`, `'worktree'`, `'concluid'`, `'nivel 0'`).
Onde está: `pipeline.dag.json` nós TICK-01.1..01.5 (`verification.gate`, `output.gate`); `internal/orchestrix/unit_run.go:276-279`.
Evidência real: `bin/legoloop.exe swarm --help` lista `add`, `spawn`, `run`, `post`, `wait`, `kill`, `status`: o DAG não usa nenhum. `unit_run.go:276-279`: sem `command`, `unitCommand` devolve código 0. `unit.go:89-93`: o texto "Você trabalha sem shell" só aparece com `command`; sem ele, o prompt não orienta sobre o que fazer.
Como interfere: nenhum worker é criado, nenhum processo sobe, nenhuma limpeza é conferida. O relatório `out/03_spawn.md` é prosa. O Motor de Swarm (`internal/board`, `swarm spawn/kill`) fica fora da prova, e o anticorpo "worker encerrado continuava ocupado" não é exercitado.
Como eliminar:
1. TICK-01.1: nó `script` `legoloop validate $DAG` e `legoloop swarm run -dir $DIR -- ...` (ou `legoloop run --niveis` conforme CLI), gravando `out/01_niveis.md` pelo stdout.
2. TICK-01.2..01.5: nós `script` com `legoloop swarm add`, `spawn`, `post/wait`, `kill` e `status`; gates por `exit_code == 0` e leitura de `swarm status` (`has_pattern('"estado": "killed"')`).
3. Teste com `httptest`/`exec.CommandContext` e timeout (processo-filho trivial), sem servidor persistente.
4. Verificação: `go test -count=1 ./internal/board ./internal/runner -run Swarm`.

### G04 • ALTO • SG-FINAL é `stop_gate` sem `prompt()`: aprova sozinho se `bin/legoloop.exe` existir

O gap encontrado: o gate do nó é `exit_code == 0 && file_exists('bin/legoloop.exe')`. O `stop_gate` não executa nada (`Execute` devolve `Model: "stop_gate/human"`); `exit_code` fica 0; o binário existe.
Onde está: `pipeline.dag.json` nó `SG-FINAL` (`verification.gate`, `output.gate`); `internal/orchestrix/orchestrix.go:116-118`.
Evidência real: `ls bin/legoloop.exe` → existe. `grep -c "prompt(" processos/legoloop-swarm/pipeline.dag.json` → 0. O nó tem `context_in: ["cmd/legoloop/main.go"]` (existe) e `output.artifact: bin/legoloop.exe`, que nenhum nó do processo compila.
Como interfere: a "homologação final" aprova sem humano e sem compilar. O binário testado pode ser de qualquer data.
Como eliminar:
1. SG-FINAL com gate `prompt('Aprovar a homologação do swarm?')`.
2. Acrescentar nó `script` `go build -o bin/legoloop.exe ./cmd/legoloop` antes, com gate `exit_code == 0`.
3. Teste: `stop_gate` sem `prompt(` falha na validação.

### G05 • ALTO • `upstream_signatures.route.sha256` não bate com o arquivo da rota

O gap encontrado: o hash do DAG é `89a3c4da…adee`; o sha256 real do arquivo é `9b466b2b…12f12`.
Onde está: `pipeline.dag.json` `upstream_signatures.route`.
Evidência real: `sha256sum docs/routes/2026-11-14_ROUTE_SWARM.json` → `9b466b2b6e5c581e7d5faeceb08f779d41a24c4dae874d5f7e452a9539a12f12`; o DAG diz `89a3c4da482e77edda5effd2a747266ec12b3a568bde3fa1d37ad1524efbadee`.
Como interfere: a assinatura registrada não corresponde à rota atual. O rastro de integridade é falso ou a rota mudou sem atualizar o DAG.
Como eliminar:
1. Decidir qual é a fonte (rota ou DAG) e regenerar o outro (`legoloop fabricar plano` ou recalcular o hash).
2. Fazer a checagem de assinatura rodar na partida e no `validate`.
3. Verificação: `sha256sum` igual ao DAG.

### G06 • ALTO • A SKILL é um esqueleto de 14 linhas: cita `legoloop exec` e regras sem aplicação

O gap encontrado: a skill diz "Execute o Processo legoloop-swarm com `legoloop exec legoloop-swarm`" e três regras ("Respeitar a topologia", "Proibido polling contínuo sem reactive wakeup", "contexto estéril e escrita estrita"). Sem frontmatter `consumes/produces/artifact/gate`. O nó `l3b-swarm` do `legoloop-mega-pipeline` usa esta skill como instrução de um nó `skill` que deve produzir `docs/reports/SWARM_RUN_REPORT.json`.
Onde está: `skills/legoloop-swarm/SKILL.md`; `processos/legoloop-mega-pipeline/pipeline.dag.json` nó `l3b-swarm`.
Evidência real: `cat skills/legoloop-swarm/SKILL.md` (14 linhas). Nenhuma menção a `--allow-unit-no` (exigida pelos 5 nós `unit_no`, `commands.go:221`), nem à SPEC de entrada, nem ao JSON de saída.
Como interfere: o mega processo recebe, em l3b, uma skill que só manda rodar outro processo; o relatório `SWARM_RUN_REPORT.json` fica sem instrução de formato. A regra "proibido polling" não é verificada em nó nenhum.
Como eliminar: reescrever a SKILL com procedimento (`legoloop swarm run`, flags, formato de `SWARM_RUN_REPORT.json`, `--allow-unit-no`), e adicionar frontmatter completo; teste de contrato SKILL × DAG.

### G07 • ALTO • Nós `unit_no` rodam em worktree sobre repositório vivo com `write_boundary` nos `out/`

O gap encontrado: o processo é um swarm de 1 nó por nível; os 5 `unit_no` são sequenciais (cada um `depends_on` o anterior), logo `max_parallel_workers: 2` não gera paralelismo. O DAG usa LLM com ferramentas de arquivo para algo que o CLI já faz.
Onde está: `pipeline.dag.json` `execution_strategy.max_parallel_workers` e `depends_on` dos nós; `internal/orchestrix/unit_run.go:44-77` (worktree).
Evidência real: `depends_on` TICK-01.2 → 01.1, 01.3 → 01.2, 01.4 → 01.3, 01.5 → 01.4, SG-FINAL → 01.5. Camadas do `validate`: 6 camadas com 1 nó cada.
Como interfere: custo de 5 chamadas LLM (`effort: high`, `t-codigo-128k`) para gerar texto; zero paralelismo demonstrado; "swarm por nível topológico" não é provado.
Como eliminar: um nó `script` `legoloop swarm run` sobre um DAG de exemplo com 2 nós por nível, e gate pelo `SWARM_RUN_REPORT.json` (níveis, workers, status).

### G08 • MÉDIO • `routing` aponta para `9router` e `t-codigo-128k` em nós que, por código, ignoram `ref` e nao têm instrução

O gap encontrado: os 5 nós usam `harness: 9router`, `combo: t-codigo-128k`, `effort: high`, `fallback: t-agente-128k`.
Onde está: `pipeline.dag.json` `routing`.
Evidência real: leitura; o motor valida a disponibilidade do modelo em `prepareUnit` (`unit_run.go:52-65`). Em máquina sem 9router, nano/micro trocam de harness e as demais classes falham.
Como interfere: dependência de provedor externo para tarefa mecânica.
Como eliminar: usar `script` sem roteamento (G03).

### G09 • MÉDIO • `role` e `papel` duplicados; `limits.max_output_tokens: 600` e `token_budget` duplicam

O gap encontrado: cada nó declara `role: engenheiro-backend` e `papel: engenheiro-backend`; `limits.max_output_tokens: 600` e `token_budget.max_completion_tokens: 600`.
Onde está: `pipeline.dag.json` nós TICK-*.
Evidência real: leitura; `swarm.add -role` aceita um nome de papel.
Como interfere: dois nomes para a mesma coisa; o motor lê um deles (hipótese H3).
Como eliminar: manter o campo lido pelo motor e remover o outro; teste de schema.

### G10 • MÉDIO • Triagem com slashes que não existem e nome duplicado

O gap encontrado: a triagem cita `/legoloop-swarm-TICK-01.1` .. `-05`, `/legoloop-swarm-SG-FINAL`, `legoloop legoloop-swarm` e `/legoloop-legoloop-swarm`. Os comandos têm pontos e maiúsculas (inválidos como nome de slash). Só existe `comandos/legoloop-legoloop-swarm.md`.
Onde está: `triagem.json`; `skills/legoloop-swarm/comandos/`.
Evidência real: `ls skills/legoloop-swarm/comandos` → `legoloop-legoloop-swarm.md`.
Como interfere: roteador sugere comandos que não existem.
Como eliminar: renomear etapas com IDs sem ponto (`e01_niveis`...), criar ou remover slashes.

### G11 • MÉDIO • `memoria_execucao.json` em 2026-11-17; falta manifesto `.processo.json` e `.studio.json`

O gap encontrado: memória parada em 2026-11-17; faltam o manifesto e o documento do Studio.
Onde está: `processos/legoloop-swarm/`.
Evidência real: `ls processos/legoloop-swarm` → 5 arquivos; `ls processos/legoloop-swarm.processo.json` não existe. `grep -n legoloop-swarm espinha/registro.json` → linha 513 (o registro existe).
Como interfere: o Studio não lista o processo pelo manifesto.
Como eliminar: gerar o manifesto `processos/legoloop-swarm.processo.json` e o `.studio.json`; verificação: `ls processos/legoloop-swarm.processo.json`.

### G12 • BAIXO • `date`, `spec_ref` repetido e `AC-E01.5` usado em dois nós

O gap encontrado: TICK-01.5 e SG-FINAL usam o mesmo `spec_ref: AC-E01.5`.
Onde está: `pipeline.dag.json` nós TICK-01.5 e SG-FINAL.
Evidência real: leitura.
Como interfere: rastro ambíguo.
Como eliminar: `AC-E01.6` para SG-FINAL e SPEC real em `docs/specs/2026-11-14_SPEC_SWARM.md` (existe; conferir AC).

## 3. Melhorias e sugestões

### M01 • `legoloop validate` rodar proveniência e checar `ref`, assinatura e `stop_gate`
Qual é a melhoria/sugestão: `validate` chama `ValidateProvenance`, confere que cada `ref` de skill existe, que `upstream_signatures` batem e que `stop_gate` tem `prompt(`.
Onde deve ser implementada: `internal/cli/validate*.go` e `internal/dag/`.
Como vai interferir: pega G01, G02, G04, G05 sem rodar nada.
Plano: 1. chamar `d.ValidateProvenance(".")`; 2. `os.Stat` do `ref`; 3. `sha256` de `upstream_signatures`; 4. teste.

### M02 • Teste de swarm real sem servidor, com processo-filho temporário
Qual é a melhoria/sugestão: teste Go que usa `exec.CommandContext` com timeout para `legoloop swarm add/spawn/kill` com um executável trivial, e confere o quadro em disco.
Onde deve ser implementada: `internal/board/` ou `internal/cli/swarm_e2e_test.go`.
Como vai interferir: dá a prova que o DAG hoje só simula; respeita a regra de não subir servidor pelo shell.
Plano: 1. processo-filho `go test` helper; 2. `spawn`; 3. `kill`; 4. conferir `status`.

### M03 • Relatório `SWARM_RUN_REPORT.json` padronizado
Qual é a melhoria/sugestão: schema único para o relatório (níveis, workers, duração, falhas) usado pelo `l3b-swarm` do mega processo.
Onde deve ser implementada: `schemas/swarm-run-report.v1.json` e `output.schema`.
Como vai interferir: troca gates por palavra por gate de schema.
Plano: 1. schema; 2. nó final grava o relatório; 3. teste.

### M04 • Unificar a skill e o processo
Qual é a melhoria/sugestão: a skill `legoloop-swarm` (instrução) e o processo `legoloop-swarm` (DAG) deveriam ter o mesmo procedimento; hoje diferem.
Onde deve ser implementada: `skills/legoloop-swarm/SKILL.md` e DAG.
Como vai interferir: o `l3b-swarm` do mega processo passa a fazer o que o processo faz.
Plano: 1. decidir fonte; 2. gerar a outra; 3. teste de contrato.

## 4. Hipóteses a verificar

H1: `legoloop exec legoloop-swarm` aborta com `arquivo fantasma` no TICK-01.2. Provar com `legoloop exec` e executor fake em pasta temporária (sem LLM).
H2: um nó `unit_no` sem `command` aprova ao só escrever as palavras do gate. Provar com modelo fake em `unit_run_test.go`.
H3: o motor lê `role` e ignora `papel` (ou o contrário). Provar com `grep -rn '\.Papel\|\.Role' internal --include=*.go`.
H4: `swarm run` suporta o DAG deste processo (níveis de 1 nó). Provar com `legoloop swarm run -dir <tmp> -- <comando trivial>`.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | 4 entradas fantasma (`*_etapa.md`) | pipeline.dag.json TICK-01.2..01.5 |
| G02 | CRÍTICO | skill `legoloop-swarm-cli` inexistente | pipeline.dag.json TICK-01.3..01.5 |
| G03 | CRÍTICO | nenhum nó chama `legoloop swarm`; gates por palavra | pipeline.dag.json; unit_run.go:276-279 |
| G04 | ALTO | stop-gate sem `prompt()` aprova sozinho | pipeline.dag.json SG-FINAL |
| G05 | ALTO | sha256 da rota não bate | pipeline.dag.json |
| G06 | ALTO | SKILL é esqueleto de 14 linhas | skills/legoloop-swarm/SKILL.md |
| G07 | ALTO | 5 `unit_no` sequenciais, zero paralelismo | pipeline.dag.json |
| G08 | MÉDIO | roteamento 9router em tarefa mecânica | pipeline.dag.json |
| G09 | MÉDIO | `role`/`papel` e limites duplicados | pipeline.dag.json |
| G10 | MÉDIO | slashes inexistentes e inválidos | triagem.json |
| G11 | MÉDIO | memória antiga; faltam manifesto e Studio | processos/legoloop-swarm/ |
| G12 | BAIXO | `spec_ref` repetido | pipeline.dag.json |

Contagem: CRÍTICO 3 • ALTO 4 • MÉDIO 4 • BAIXO 1 • Melhorias 4.
