# Análise • processo `legoloop-fechar`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-fechar/` (`pipeline.dag.json` v1.1.0 com 8 nós, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`). Não há `.processo.json` nem `README.md`.
- `skills/legoloop-fechar/SKILL.md` e `comandos/legoloop-legoloop-fechar.md`.
- Subprocesso do n02: `processos/legoloop-diagram-design/pipeline.dag.json` (6 nós `e01` a `e06`).
- Código: `internal/orchestrix/subloop.go`, `backends.go`, `internal/runner/isolated.go`, `runner.go`, `internal/fechar/` (pacote do comando), `internal/cli` (`fechar`, `instalar-skills`, `legopress`, `doctor`).

Comandos executados (só leitura):
- `legoloop validate processos/legoloop-fechar/pipeline.dag.json` → `✓ legoloop-fechar v1.1.0 — 8 nós válidos, sem ciclos` (8 camadas).
- `legoloop fechar legoloop-video-motion --dry-run --json --skip-build` → `sucesso: true`, 9 etapas, todas `status: ok`, `duracao_ms: 0`.
- `ls docs/templates/TEMPLATE_MANUAL.md docs/books/video-rea/livro.json docs/diagrams/fechar/src/fechar.html processos/legoloop-video-motion/dag.json docs/books/video-rea/2026-11-07_PROCESSO-VIDEO-REA.pdf` → todos `No such file or directory`.
- `ls processos/legoloop-video-motion` → `anticorpos.json ANTICORPOS.md memoria_execucao.json pipeline.dag.json triagem.json`.
- `ls docs/templates/TEMPLATE_REPORT.md docs/manuals/2026-11-07_MANUAL_FUNCAO_FECHAR_LEGOLOOP.md` → existem.
- `legoloop triagem --json legoloop-fechar` → `ambiguidade` (colisão com `legoloop-canonizar`).

Limite: não executei `exec legoloop-fechar` (`go build` sobre `bin/legoloop.exe` e escrita em `docs/`). Onde a prova é de código, o texto diz.

## 1. Como o processo funciona hoje (resumo)

Oito nós em fila, todos `execution.mode: isolated`:
1. `n01_manual_check` • `script` • `legoloop fechar legoloop-video-motion --dry-run --skip-build`.
2. `n02_diagram_design` • `subprocesso` `legoloop-diagram-design`.
3. `n03_book_legopress` • `script` • `legoloop legopress auditar docs/books/video-rea/2026-11-07_PROCESSO-VIDEO-REA.pdf`.
4. `n04_skill_harnesses` • `script` • `legoloop instalar-skills --dry-run`.
5. `n05_dag_validation` • `script` • `legoloop validate processos/legoloop-video-motion/dag.json`.
6. `n06_rebuild_binary` • `script` • `go build -o bin/legoloop.exe ./cmd/legoloop`.
7. `n07_governance_sync` • `script` • `legoloop doctor --json`.
8. `n08_report_telemetry` • `script` • `legoloop fechar legoloop-video-motion --dry-run`.

A SKILL descreve um fechamento universal de 9 etapas por `<slug>`. O comando real `legoloop fechar <slug>` já faz as 9 etapas (Manual, Livro, Skill, DAG, Binário, Governança, Reindexação, Portões e Commit, Relatório).

```mermaid
flowchart LR
  n01 --> n02 --> n03 --> n04 --> n05 --> n06 --> n07 --> n08
```

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • O DAG é fixo para `legoloop-video-motion` e `video-rea`; não fecha nenhum outro processo
O gap encontrado: o slug, os caminhos de livro e de DAG estão escritos no JSON. Não existe `${SLUG}`.
Onde está: `processos/legoloop-fechar/pipeline.dag.json` (n01 `command`, n03 `command` e `context_out`, n05 `command`, `context_*` e `artifact`, n08 `command`).
Evidência real:
- n01 e n08: `legoloop fechar legoloop-video-motion ...`.
- n03: `docs/books/video-rea/2026-11-07_PROCESSO-VIDEO-REA.pdf` (outro processo, outra data).
- n05: `processos/legoloop-video-motion/dag.json`.
- A SKILL, seção 3, diz `legoloop fechar <slug>` e o consumo `Artifact:ProcessSlug`. O DAG não declara variável para o slug.
Como interfere no resultado final: quem roda `legoloop exec legoloop-fechar` para fechar o processo X recebe uma verificação do `video-motion`. O fechamento de X não ocorre, e o resultado parece certo.
Como eliminar, passo a passo:
1. Trocar os literais por `${SLUG}` em `command`, `context_in`, `context_out`, `output.artifact` e gates (o motor expande `${VAR}` nesses campos, `internal/runner/artefatos_vars.go:51-58`). `command` não é expandido aqui, mas `runScript` usa `expandArgs` (`backends.go:284`), que troca `$SLUG`/`${SLUG}` nos argumentos.
2. Aceitar `--var SLUG=<slug>` no comando `exec` documentado em `comandos/`.
3. Teste: DAG não contém o texto `video-motion` nem `video-rea`. `go test ./internal/cli -run Fechar`.
4. Verificação: `grep -n 'video-motion\|video-rea' processos/legoloop-fechar/pipeline.dag.json` deve ser vazio.

### G02 • CRÍTICO • O n01 falha na partida: o `context_in` aponta um template que não existe
O gap encontrado: `docs/templates/TEMPLATE_MANUAL.md` não existe. Outros caminhos do DAG também não existem.
Onde está: `pipeline.dag.json` (n01 `context_in`; n03 `command`; n05 `command`); `internal/runner/isolated.go:229-246`.
Evidência real:
- `ls docs/templates/TEMPLATE_MANUAL.md` → `No such file or directory`. A pasta tem `MANUAL_TEMPLATES_LEGOLOOP.typ` e `TEMPLATE_REPORT.md`, mas não `TEMPLATE_MANUAL.md`.
- `injectContextIn` abre o arquivo origem e devolve erro se não existir (`copyPath` → `os.Lstat`), com a mensagem `falha ao injetar context_in`. O n01 vira `StatusError` antes de rodar.
- `ls docs/books/video-rea/2026-11-07_PROCESSO-VIDEO-REA.pdf` → não existe; `legoloop legopress auditar` exige um PDF existente (`uso: legoloop legopress auditar <caminho-do-pdf>`).
- `ls processos/legoloop-video-motion/dag.json` → não existe; o arquivo real é `pipeline.dag.json`.
Como interfere no resultado final: o processo para no primeiro nó. Mesmo corrigindo o n01, o n03 e o n05 falham por arquivo ausente.
Como eliminar, passo a passo:
1. Corrigir `context_in` do n01 para um arquivo existente (ou criar `docs/templates/TEMPLATE_MANUAL.md`).
2. n03: gerar o PDF no nó anterior (`legoloop legopress ...`) ou usar o caminho que o `fechar` cria (`docs/books/<slug>/`).
3. n05: `legoloop validate processos/${SLUG}/pipeline.dag.json`.
4. Teste de contrato: todo caminho de `context_in` de nó sem `depends_on` produtor existe no disco. `go test ./internal/cli`.

### G03 • CRÍTICO • Gates `file_exists` de arquivos que já existem, e três nós rodam `--dry-run`
O gap encontrado: os gates dos n01, n04, n07 e n08 conferem arquivos que existem no repositório antes do nó rodar. Os n01, n04 e n08 usam `--dry-run`. (O n06 é a exceção: `bin/` está no `.gitignore`, então o `go build` produz o arquivo de fato.)
Onde está: `pipeline.dag.json` (`output.gate` dos nós: n01 manual de 2026-11-07; n04 `skills/legoloop-fechar/SKILL.md`; n07 `AGENTS.md`; n08 `docs/templates/TEMPLATE_REPORT.md`).
Evidência real:
- `git ls-files AGENTS.md skills/legoloop-fechar/SKILL.md docs/templates/TEMPLATE_REPORT.md docs/manuals/2026-11-07_MANUAL_FUNCAO_FECHAR_LEGOLOOP.md` → os 4 estão versionados. `git check-ignore -v bin/legoloop.exe` → `.gitignore:2:bin/`.
- O ambiente isolado é `git worktree` de `HEAD` (`isolated.go:73-81`), que já contém os arquivos versionados. `file_exists` passa sem o nó produzir nada nos n01, n04, n07 e n08.
- `legoloop fechar ... --dry-run` não grava nada (`duracao_ms: 0` em todas as etapas na execução de leitura).
- O n08 deveria emitir `docs/reports/YYYY-MM-DD_REPORT_<SLUG>.md` (SKILL, seção 1); o `artifact` do DAG é `docs/templates/TEMPLATE_REPORT.md`, um molde.
- O n05 declara o mesmo arquivo como `context_in`, `context_out` e `artifact`: ele "produz" o que consome.
Como interfere no resultado final: o processo pode terminar `passed` sem manual novo, sem skill instalada, sem governança atualizada e sem relatório. É a aprovação por inércia que o próprio anticorpo quer evitar.
Como eliminar, passo a passo:
1. Remover `--dry-run` dos nós que devem gravar e deixar um nó `--dry-run` só como simulação antes de um `stop_gate`.
2. Trocar cada `artifact` por um arquivo novo, datado e por slug: `docs/manuals/${DATA}_MANUAL_FUNCAO_${SLUG}_LEGOLOOP.md`, `docs/reports/${DATA}_REPORT_${SLUG}.md`.
3. Usar `artefato_datado` (builtin em `internal/gate/builtins.go:38`) e `has_pattern` com o `${SLUG}` no gate.
4. n05: o artefato passa a ser `out/${SLUG}_validate.json` (resultado do `validate`).
5. Teste: gate de cada nó reprova quando o arquivo não foi tocado na execução (comparar mtime ou usar caminho novo).

### G04 • CRÍTICO • O n02 (`subprocesso`) não recebe o manual e devolve o artefato errado
O gap encontrado: o nó `n02_diagram_design` usa `ref: legoloop-diagram-design`. O pai não declara `inputs` nem `sub_artifact`, e o artefato final do filho é outro.
Onde está: `pipeline.dag.json` (n02, campos `ref`, `output`); `internal/orchestrix/subloop.go:127-159,225-267`; `processos/legoloop-diagram-design/pipeline.dag.json` (nó `e06`).
Evidência real:
- O pai espera `docs/diagrams/fechar/src/fechar.html`. O filho termina em `docs/reports/2026-11-18_REPORT_DIAGRAM_DESIGN.md` (`e06`) e grava `docs/diagrams/legoloop-diagram-design/src/2026-11-18_LEGOLOOP_DIAGRAM_DESIGN.html` (`e03`).
- `grep -c sub_artifact processos/legoloop-fechar/pipeline.dag.json` → 0. `subArtifact(n)` cai no `output.artifact` do pai (`subloop.go:225-231`) e `finalizeSubloop` dá `artefato final ... não produzido pelo sub-loop`.
- Nenhum `inputs` no nó, então o manual do n01 não entra na pasta estéril (`subloop.go:127-159`; ver `analise_legoloop-ciclo.md` G01).
Como interfere no resultado final: o n02 falha; o diagrama do processo não é gerado e os nós 3 a 8 nem rodam. O diagrama é do processo `legoloop-diagram-design`, não do processo que está sendo fechado.
Como eliminar, passo a passo:
1. `inputs: ["docs/manuals/${DATA}_MANUAL_FUNCAO_${SLUG}_LEGOLOOP.md"]` no n02 (e fazer `Inputs` expandir variáveis, ver relatório do ciclo G01).
2. `sub_artifact: docs/diagrams/legoloop-diagram-design/src/<arquivo do e03>` e `artifact` do pai `docs/diagrams/${SLUG}/src/${SLUG}.html`.
3. Parametrizar o `legoloop-diagram-design` por `${SLUG}` (hoje o filho é fixo: `legoloop-diagram-design`).
4. Teste com executor fake. `go test ./internal/orchestrix -run Subloop`.

### G05 • ALTO • A SKILL promete 9 etapas, o DAG tem 8 e o comando já faz as 9
O gap encontrado: o DAG reescreve em nós o que `legoloop fechar <slug>` faz. As etapas Reindexação do grafo, Portões Mecânicos e Commit não têm nó.
Onde está: `skills/legoloop-fechar/SKILL.md` (seção 1: "nove etapas"); `pipeline.dag.json` (n01 a n08); saída do `legoloop fechar ... --dry-run --json`.
Evidência real: o comando devolve as etapas `Manual Operacional`, `Livro Didático LegoPress`, `Skill Canônica Universal`, `Processo & Grafo DAG`, `Recompilação Fresca do Binário`, `Governança Viva (AGENTS e MEMORY)`, `Reindexação do Grafo Semântico`, `Portões Mecânicos & Commit`, `Relatório de Conclusão & Telemetria`. O DAG não tem reindexação nem portões. O n07 "Sincronização da Governança" roda `legoloop doctor --json`, que imprime inventário do roteador (`inventory.router_url`, `router_models`) e não atualiza `AGENTS.md`, `MEMORY.md` nem `README.md`.
Como interfere no resultado final: o processo não cumpre a regra inviolável 1 ("NUNCA declarar concluído sem executar as 9 etapas"). A governança viva não é sincronizada.
Como eliminar, passo a passo:
1. Decidir entre duas formas: (a) o DAG tem um único nó `script` `legoloop fechar ${SLUG} --json` (as 9 etapas ficam no motor) e uma verificação por etapa no gate; (b) o DAG tem 9 nós, um por etapa, chamando um subcomando por etapa.
2. Na forma (a), gate `has_pattern('out/${SLUG}_fechamento.json','"sucesso": true')` e `has_pattern(..., '"etapa": 9')`.
3. Atualizar a SKILL (tabela de nós) e o teste de contrato.
4. Verificação: `legoloop fechar <slug> --dry-run --json` devolve 9 etapas `ok`.

### G06 • ALTO • Nenhum Stop-Gate antes do commit e da reescrita do binário
O gap encontrado: a SKILL, regra 2, exige autorização humana antes de qualquer commit. O DAG não tem `stop_gate`. Ele sobrescreve `bin/legoloop.exe`.
Onde está: `pipeline.dag.json` (n06 `go build -o bin/legoloop.exe`); `SKILL.md` regra 2.
Evidência real: nenhum nó tem `type: stop_gate`. O n06 recompila o executável que o próprio `legoloop exec` usa; no Windows, o arquivo em uso não pode ser sobrescrito (H1). O comando real `fechar` tem a etapa `Portões Mecânicos & Commit`, que o DAG não cobre.
Como interfere no resultado final: a regra de segurança é letra morta; o n06 pode falhar por arquivo travado ou deixar um binário parcial.
Como eliminar, passo a passo:
1. Inserir `stop_gate_commit` antes da etapa de commit; resolver G12 do relatório do ciclo (`stop_gate` isolado) antes.
2. n06: compilar em `bin/legoloop.new.exe` e trocar o arquivo ao final (ou usar `go install`, como diz a SKILL).
3. Teste: DAG tem `stop_gate` antes de `commit`.

### G07 • ALTO • `file_exists` do n04 e n07 não prova instalação nem sincronização
O gap encontrado: `instalar-skills --dry-run` apenas planeja; o gate olha `skills/legoloop-fechar/SKILL.md`. A SKILL manda vincular a skill do processo fechado em todos os harnesses.
Onde está: `pipeline.dag.json` (n04, n07); `skills/legoloop-fechar/SKILL.md` regra 3.
Evidência real: `legoloop instalar-skills --help` → flags `-dry-run` ("apenas planeja sem gravar") e `-eager`. O n04 passa `--dry-run`. Nenhum gate confere o `HOME` dos harnesses.
Como interfere no resultado final: skill desvinculada passa como vinculada (viola a regra 3).
Como eliminar, passo a passo: 1. Remover `--dry-run` depois do `stop_gate`. 2. Gate `has_pattern('out/${SLUG}_skills.json','"vinculada": true')` ou comando `legoloop forjar --verificar`. 3. Teste com `HOME` falso.

### G08 • MÉDIO • SKILL cita arquivos e tabelas que o DAG não tem
O gap encontrado: a SKILL cita `processos/<slug>/processo.dag.json`, uma tabela "Processo Legado / Variável `fechar`" com 5 nós (`etapa-manual`, `etapa-skill`, `etapa-dag`, `etapa-rebuild`, `etapa-governanca`) e o artefato `docs/books/<slug>/<slug>.pdf`.
Onde está: `skills/legoloop-fechar/SKILL.md` (seções 1 e 4, cabeçalho `artifact`).
Evidência real: `ls processos/legoloop-video-motion` → `pipeline.dag.json` (não `processo.dag.json`). O DAG de `legoloop-fechar` não tem nós `etapa-*`. O cabeçalho `artifact:` é o PDF do livro, mas o último nó do DAG entrega `docs/templates/TEMPLATE_REPORT.md`.
Como interfere no resultado final: documentação não orienta a execução.
Como eliminar, passo a passo: 1. Remover a tabela legada ou criar o DAG legado. 2. Corrigir `processo.dag.json` para `pipeline.dag.json`. 3. Alinhar `artifact:` com o nó final.

### G09 • MÉDIO • O único anticorpo contradiz a Lei da prova do projeto
O gap encontrado: o antídoto manda "escrever 'Não verificado' e rodar o teste antes de concluir". A memória do projeto veta a expressão.
Onde está: `processos/legoloop-fechar/anticorpos.json` e `ANTICORPOS.md:9-10` (pacote `fechar/prova-de-afirmacao`).
Evidência real: o texto do antídoto contém `'Não verificado'`. O índice de memória do projeto registra a regra `feedback-lei-da-prova`: "proibido 'Nao verificado'/pendencia; verificar ou corrigir na mesma resposta; gancho Stop bloqueia" (`MEMORY.md`). O anticorpo trata de afirmação em resposta de chat, não de etapa de fechamento, e o pacote `fechar/prova-de-afirmacao` não é pacote Go.
Como interfere no resultado final: o prompt dos nós `skill` receberia uma ordem que o gancho Stop do projeto bloqueia; o banco não cobre G01 a G07.
Como eliminar, passo a passo: 1. Reescrever o antídoto: "rodar o comando e registrar o resultado; sem resultado, não concluir". 2. Registrar anticorpos para G01 a G04 (literais de outro processo; template ausente; gate de arquivo pré-existente; sub_artifact). 3. `legoloop anticorpos sync legoloop-fechar`.

### G10 • MÉDIO • Triagem ambígua para este slug; comandos inexistentes
O gap encontrado: `legoloop triagem --json legoloop-fechar` dá ambiguidade. A triagem lista `/legoloop-legoloop-fechar` e slash commands sem arquivo.
Onde está: `internal/triagem/motor.go:46-62`; `processos/legoloop-canonizar/triagem.json` (contém o termo `fechar`); `processos/legoloop-fechar/triagem.json`.
Evidência real: veja `analise_legoloop-triagem.md` G01 (laço de 75 slugs; `fechar` está entre os 51 ambiguos). `ls skills/legoloop-fechar/comandos` → só o arquivo de `exec`.
Como interfere no resultado final: o roteador não aponta este processo.
Como eliminar, passo a passo: 1. Corrigir o motor da triagem. 2. Remover os slash commands inexistentes. 3. Repetir o laço.

### G11 • MÉDIO • Nenhum teste executa este DAG
O gap encontrado: os testes citam `legoloop-fechar` em listas de nomes, não executam os nós.
Onde está: `internal/artefato/cadeia_fabricacao_test.go`, `internal/caminhos/caminhos_test.go`, `internal/cli/legado_test.go`, `internal/espinha/nomes_test.go`.
Evidência real: `grep -rln 'legoloop-fechar' internal cmd --include=*_test.go` devolve esses 4; o DAG declara `tdd_enforced: true`.
Como interfere no resultado final: G01 a G04 não são pegos no CI.
Como eliminar, passo a passo: 1. Teste que lê o DAG e confere que todo `context_in` sem produtor existe no disco. 2. Teste do subprocesso n02 com executor fake. 3. `go test ./internal/cli ./internal/orchestrix`.

### G12 • BAIXO • Campos copiados do gerador sem efeito
O gap encontrado: `routing` sonnet e `token_budget` em nós `script`; `rollback_on_failure: abort_processo`.
Onde está: `pipeline.dag.json:15` e os nós `script`.
Evidência real: `runScript` não usa `routing`. `abort_processo` só aparece em `plangen/route.go:19` (gerador). Os outros DAGs usam `abort_and_pause`.
Como interfere no resultado final: ruído e falsa expectativa de custo.
Como eliminar, passo a passo: 1. Remover `routing` e `token_budget` dos `script`. 2. Usar `abort_and_pause`. 3. `legoloop validate`.

## 3. Melhorias e sugestões

### M01 • `legoloop fechar <slug> --json` como único nó de efeito
Qual é a melhoria/sugestão: o DAG vira nó de simulação, `stop_gate` e nó de aplicação. As 9 etapas ficam no motor Go.
Onde deve ser implementada: `pipeline.dag.json` e `internal/fechar`.
Como vai interferir no resultado final: um único caminho de verdade, testável por `go test`.
Plano passo a passo: 1. Nó `simular` (`--dry-run --json`). 2. `stop_gate`. 3. Nó `aplicar` (`--json`). 4. Gate sobre o JSON.

### M02 • Recibo de fechamento por slug e data
Qual é a melhoria/sugestão: `out/${DATA}_FECHAMENTO_${SLUG}.json` com cada etapa, hash do artefato e tempo.
Onde deve ser implementada: `internal/fechar` e o gate.
Como vai interferir no resultado final: resolve a colisão de `out/fechamento_result.json` (arquivo de 2026-11-20 que descreve `matriz`) entre processos.
Plano passo a passo: 1. Nome datado por slug. 2. Gate confere o `slug`. 3. Teste.

### M03 • Fechamento idempotente e retomável
Qual é a melhoria/sugestão: `--a-partir <etapa>` para recomeçar na etapa que falhou.
Onde deve ser implementada: `internal/fechar`.
Como vai interferir no resultado final: não refaz livro e diagrama por falha do binary build.
Plano passo a passo: 1. Gravar o estado por etapa. 2. Flag. 3. Teste de retomada.

## 4. Hipóteses a verificar

H1 • `go build -o bin/legoloop.exe` falha no Windows quando o binário está em uso pelo `exec`. Provar: rodar o n06 isolado com o binário ativo, em clone descartável.
H2 • `legoloop fechar <slug>` real (sem `--dry-run`) é idempotente. Provar: duas execuções em clone, comparando `git status`.
H3 • `instalar-skills` sem `--dry-run` vincula nos harnesses do `HOME`. Provar: `HOME` falso e `legoloop forjar --verificar`.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | DAG fixo para `video-motion`/`video-rea` | `pipeline.dag.json` (n01, n03, n05, n08) |
| G02 | CRÍTICO | n01 falha: template e arquivos inexistentes | `pipeline.dag.json` n01 `context_in`, `isolated.go:229` |
| G03 | CRÍTICO | Gates de arquivos pré-existentes; 3 nós `--dry-run` | `pipeline.dag.json` (gates) |
| G04 | CRÍTICO | n02 sem `inputs` e com artefato errado | `subloop.go:127,225`, `diagram-design` `e06` |
| G05 | ALTO | 8 nós vs 9 etapas; n07 não sincroniza | `SKILL.md`, `pipeline.dag.json` n07 |
| G06 | ALTO | Sem Stop-Gate antes de commit/binário | `pipeline.dag.json` n06 |
| G07 | ALTO | `instalar-skills --dry-run` não prova vínculo | `pipeline.dag.json` n04 |
| G08 | MÉDIO | SKILL cita arquivos e tabela inexistentes | `SKILL.md` |
| G09 | MÉDIO | Anticorpo contradiz a Lei da prova | `ANTICORPOS.md:9` |
| G10 | MÉDIO | Triagem ambígua; comandos inexistentes | `motor.go:46` |
| G11 | MÉDIO | Nenhum teste executa o DAG | `cadeia_fabricacao_test.go` |
| G12 | BAIXO | Campos do gerador sem efeito | `pipeline.dag.json:15` |

Contagem: CRÍTICO 4 • ALTO 3 • MÉDIO 4 • BAIXO 1 • Melhorias 3 (M01-M03).
