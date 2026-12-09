# Análise • processo `legoloop-auditoria-processos`

Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido, linha a linha:
- `processos/legoloop-auditoria-processos/`: `pipeline.dag.json` (249 linhas), `triagem.json`, `ANTICORPOS.md`. Não existem `anticorpos.json`, `memoria_execucao.json` nem `*.studio.json` nesta pasta (`ls` confirmou só 3 arquivos).
- `skills/legoloop-auditoria-processos/SKILL.md`, `comandos/legoloop-legoloop-auditoria-processos.md`, `modelos/caderno-auditoria.md`.
- `docs/sessions/2026-12-04_CADERNO_AUDITORIA_PROCESSOS.md` (origem do rito).
- Motor: `internal/orchestrix/orchestrix.go`, `prompt.go`, `backends.go` (`runScript`, `callClaude`), `harness.go`, `internal/runner/retry.go`, `artefatos_vars.go`, `internal/gate/builtins.go`, `internal/dag/provenance.go`, `parse.go`, `schema_v2.go`, `internal/artefato/trace.go`.

Comandos reais executados (leitura):
- `./bin/legoloop.exe validate processos/legoloop-auditoria-processos/pipeline.dag.json` → `✓ legoloop-auditoria-processos v1.0.0 — 4 nós válidos, sem ciclos` (camadas n01→n04).
- `./bin/legoloop.exe espinha verificar --json` → saída `[]`, exit 0 (o comando do n04, rodado como está).
- `./bin/legoloop.exe auditoria-processos --help` → `comando desconhecido "auditoria-processos"`.
- `cmp` Cofre × repositório da SKILL (`~/.aidd/canonical/skills/legoloop-auditoria-processos/SKILL.md`) → IGUAL (verificação passou).
- `grep -rl "AC-AP-0" processos docs/specs docs/sessions docs/templates internal` → só `pipeline.dag.json`.
- `ls docs/specs | grep -i processos` → nenhuma Spec deste processo.

Limite honesto: não executei o processo (usa modelo via 9Router/harness e exige `--allow-scripts` no n04). Evidência do motor vem de leitura de código e está marcada "por código".

## 1. Como o processo funciona hoje (resumo)

Quatro nós, sequenciais, DAG v2 (`pipeline.dag.json:2-5`).

- n01_visao_geral (`skill`): lê `docs/templates/TEMPLATE_DAG.json` e grava `docs/sessions/${DATA}_CADERNO_AUDITORIA_${TEMA}.md`.
- n02_auditoria_nos (`skill`): lê o caderno e grava `out/02_achados_nos.md`.
- n03_refatoracao_lote (`skill`): lê os achados e grava `out/03_lote_aplicado.md`.
- n04_gates_validacao (`script`): `legoloop espinha verificar --json`; o stdout vira `out/04_auditoria_processo_veredito.json`; gate `exit_code == 0`.

Quem chama: `fabricar-processos` usa este processo como etapa final (o artefato `out/04_auditoria_processo_veredito.json` é o contrato do pai). A SKILL descreve o rito real: auditoria humana, nó a nó, com pausas e caderno vivo. O DAG automatiza só uma versão em texto desse rito.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • O Processo auditado não entra em nenhum nó

O gap encontrado: o processo existe para auditar "um Processo", mas nenhum nó recebe o nome ou o caminho dele. `context_in` do n01 é só o template de DAG. A variável `${TEMA}` do artefato serve de nome, mas nada diz que ela aponta para um processo.

Onde está: `pipeline.dag.json:64-66` (`context_in` do n01), `:68-72` (artefato e gate com `${DATA}` e `${TEMA}`); `skills/legoloop-auditoria-processos/SKILL.md:15-21`.

Evidência real:
- `pipeline.dag.json:64-66`: `"context_in": ["docs/templates/TEMPLATE_DAG.json"]`. Não há `inputs`.
- `prompt.go:30-39` monta o prompt só com ID, artefato, gate, SKILL, `context_in` e `inputs`; nada traz o `pipeline.dag.json` do alvo.
- `SKILL.md:18` manda "Ler o grafo DAG, `triagem.json`, `anticorpos.json` e o `SKILL.md` do Processo auditado". Para o nó `skill` isso é impossível: o modelo roda em sandbox vazio, sem ferramentas (`backends.go:178-184`, `harness.go:53,105`).

Como interfere no resultado final: o caderno e os achados saem sobre um processo imaginado. O gate (`file_exists`) passa. O operador acredita que auditou o processo X sem que o modelo tenha lido uma linha dele.

Como eliminar, passo a passo:
1. No n01, acrescentar `"inputs": {"dag_alvo": "file('${ALVO_DAG}')", "triagem_alvo": "file('${ALVO_TRIAGEM}')", "anticorpos_alvo": "file('${ALVO_ANTICORPOS}')"}` ou, melhor, um nó `script` n00 que copia esses arquivos para `out/00_alvo/`.
2. Declarar `ALVO` (slug) como variável obrigatória; recusar a partida se faltar.
3. Repetir a entrada nos n02 e n03 via `context_in`.
4. Verificar: `legoloop exec legoloop-auditoria-processos --var ALVO=legoloop-web-qa ...` e conferir que o caderno cita nós reais do alvo.

### G02 • CRÍTICO • O n03 diz "aplicar correções em lote", mas o nó só gera texto

O gap encontrado: `n03_refatoracao_lote` é `type: skill` e se chama "Aplicação em lote de correções, anticorpos e documentação". Nó `skill` não edita arquivo: o modelo devolve um texto e o motor grava esse texto em `out/03_lote_aplicado.md`.

Onde está: `pipeline.dag.json:140-190`; `internal/orchestrix/orchestrix.go` (`buildSkillResult` → `writeArtifact`); `backends.go:184` (`--tools ""`).

Evidência real:
- `orchestrix.go`: `buildSkillResult` só chama `writeArtifact(root, n.Output.Artifact, []byte(text))`.
- `backends.go:184`: `"--tools", ""` (sem ferramentas) e `cwd` em `MkdirTemp` (`:178`).
- O gate do n03 (`:172`) é `file_exists('out/03_lote_aplicado.md')`.

Como interfere no resultado final: `03_lote_aplicado.md` pode dizer "corrigi a DAG, o triagem e os anticorpos" sem que nenhum arquivo do processo auditado tenha mudado. O n04 depois roda `espinha verificar` e passa (G03). Resultado: auditoria aprovada sem correção real.

Como eliminar, passo a passo:
1. Trocar o n03 por `type: unit_no` (existe no motor, roda modelo com ferramenta de arquivo em worktree git; exige `--allow-unit-no`) com `isolation.write_boundary: strict` (obrigatório pelo motor, `parse.go:215`).
2. Definir no nó quais caminhos o modelo pode alterar (`processos/<ALVO>/`, `skills/<ALVO>/`).
3. Gate: `has_pattern('out/03_lote_aplicado.md','^## Arquivos alterados')` e `git diff --stat` do worktree anexado ao artefato.
4. Verificar: rodar com um alvo de teste e conferir `git diff` no worktree.

### G03 • ALTO • O n04 valida o repositório inteiro, não o processo auditado, e grava `[]` como "veredito"

O gap encontrado: `legoloop espinha verificar --json` não recebe o alvo. Ele varre o repositório (`-raiz`, padrão `.`). O stdout vira o artefato `out/04_auditoria_processo_veredito.json`. Hoje esse stdout é `[]`.

Onde está: `pipeline.dag.json:195-200` (`command`), `:227-230` (artefato e gate); `backends.go:243-262` (`runScript`: "stdout vira o artefato").

Evidência real:
- `./bin/legoloop.exe espinha verificar --json` → `[]`, exit 0. Flags do comando: `-json`, `-raiz` (nenhuma flag de alvo).
- `n04.context_in = [out/03_lote_aplicado.md]` (`:221-223`), mas o comando não lê esse arquivo.
- `backends.go` `runScript`: `if !artifactExists(root, n.Output.Artifact) { writeArtifact(root, ..., out) }`.

Como interfere no resultado final: o veredito do n04 é verdadeiro para o repositório inteiro e vazio para o processo. Se o repositório estiver limpo, qualquer processo "passa"; se um processo alheio quebrar, este processo falha sem culpa. O contrato com o pai (`fabricar-processos`) espera um veredito do processo e recebe `[]`.

Como eliminar, passo a passo:
1. Criar `legoloop espinha verificar --processo <slug> --json` (filtro por slug) e `legoloop validate` do DAG do alvo.
2. No n04, usar `command: ["legoloop","auditar-processo","--alvo","${ALVO}","--json"]` que devolve `{"slug":..., "violacoes":[...], "veredito":"APROVADO|REPROVADO"}`.
3. Gate: `exit_code == 0 && has_pattern('out/04_auditoria_processo_veredito.json','"veredito": "APROVADO"')`.
4. Verificar: teste Go com um processo propositalmente quebrado deve reprovar.

### G04 • ALTO • A SKILL exige pausa e autorização humana em cada nó; o DAG roda sem pausa

O gap encontrado: o rito manda "Pausar para autorização explícita" e "re-executar o mesmo nó até obter aprovação". O DAG tem 3 nós `skill` e 1 `script` em sequência, sem `stop_gate`.

Onde está: `SKILL.md:17-26` (Passo 0 e Etapa por Nó); `pipeline.dag.json` (nenhum `stop_gate`).

Evidência real: `grep -c stop_gate processos/legoloop-auditoria-processos/pipeline.dag.json` → 0. O tipo existe no motor (`orchestrix.go` `Execute`: `dag.TypeStopGate`, "Barreira humana").

Como interfere no resultado final: o que o `SKILL.md` define como rito humano vira cadeia automática de modelo. Não há registro de quem aprovou cada nó, e a regra `[BLOQUEANTE]` ("corrigir na hora") não existe no fluxo.

Como eliminar, passo a passo:
1. Decidir o produto: (a) rito humano interativo (skill de chat, sem DAG automático) ou (b) DAG com `stop_gate`.
2. Para (b), inserir `stop_gate` entre n01→n02 e n02→n03 com `prompt('...')` e `spec_ref` (em `trace.go:118` o `stop_gate` sem `spec_ref` fica fora do rastro; com `spec_ref` entra como nó rastreado).
3. Gravar `out/APROVACAO_<nó>.json` (quem, quando).
4. Verificar: `legoloop exec ... --non-interactive` deve recusar nos `stop_gate`.

### G05 • ALTO • Critérios de aceite `AC-AP-01..04` não existem e não casam com o formato

O gap encontrado: cada nó cita `spec_ref: AC-AP-0N`. Nenhuma Spec define esses ACs. O regex que reconhece AC na Spec é `AC-[A-Z0-9]+-\d+\.\d+` (exige `.N`), então `AC-AP-01` nem é um AC válido.

Onde está: `pipeline.dag.json:74, 123, 174, 231`; `internal/artefato/trace.go:25` (`acDef`), `:39-43`.

Evidência real:
- `grep -rl "AC-AP-0" processos docs/specs docs/sessions docs/templates internal` → só `processos/legoloop-auditoria-processos/pipeline.dag.json`.
- `ls docs/specs | grep -i processos` → nenhum arquivo para este processo.
- `trace.go:25`: `"^\\s*\\* \\[.\\]\\s+`(AC-[A-Z0-9]+-\\d+\\.\\d+)`"`.
- `execution_strategy.tdd_enforced: true` (`pipeline.dag.json:26`) sem nenhum teste do processo.

Como interfere no resultado final: o rastro Spec→DAG→teste existe só no papel. Ninguém define o que significa "auditado".

Como eliminar, passo a passo:
1. Escrever `docs/specs/2026-12-08_SPEC_AUDITORIA_PROCESSOS.md` com `* [ ] \`AC-AP-01.1\`` ... (formato aceito por `acDef`).
2. Atualizar `spec_ref` dos nós para `AC-AP-01.1` etc.
3. Criar o teste TDD (ver M01).
4. Verificar: `go test ./internal/artefato` e o relatório de órfãos de `trace.go`.

### G06 • ALTO • Contratos mortos: `limits`, `rollback_policy`, `write_boundary` e `n04.context_in`

O gap encontrado: o DAG declara `limits.max_attempts: 3/2` e `timeout_seconds`, `rollback_strategy: abort_and_pause`, `isolation.write_boundary: strict` e `context_in` no n04. O motor não honra a maioria.

Onde está: `pipeline.dag.json:79-83, 128-132, 179-183, 236-240` (limits); `:59,108,159,216` (write_boundary); `:221-223` (n04 context_in).

Evidência real:
- `grep -rn "max_attempts\|MaxAttempts\|timeout_seconds" internal --include=*.go` (sem testes) → 0 linhas. `runner/retry.go:11`: `const MaxNodeRetries = 2` fixo.
- `write_boundary` só é validado para `unit_no` (`parse.go:212-216`); para `skill` e `script` não faz nada.
- n04: o comando `legoloop espinha verificar --json` não lê `out/03_lote_aplicado.md`.

Como interfere no resultado final: o operador acha que há 3 tentativas e fronteira de escrita estrita; na prática são 2 tentativas e nenhuma fronteira. O n04 não depende de n03 de fato, só da ordem.

Como eliminar, passo a passo:
1. `retry.go`: ler `n.Limits.MaxAttempts` (padrão 2).
2. Remover `limits`/`write_boundary` dos nós que não os usam, ou implementar a leitura.
3. Fazer o n04 consumir `out/03_lote_aplicado.md` (G03) ou remover o `context_in`.
4. Verificar: teste `ExecuteWithAndon` com `max_attempts: 1`.

### G07 • MÉDIO • O modelo de caderno e o template não chegam ao prompt do n01

O gap encontrado: a SKILL manda abrir o caderno "a partir de `modelos/caderno-auditoria.md`". O motor lê só `SKILL.md` do `ref` (`readSkill`); a pasta `modelos/` não entra no prompt. O n01 recebe `TEMPLATE_DAG.json`, que é o modelo de um DAG, não de caderno.

Onde está: `internal/orchestrix/prompt.go:127-137` (`readSkill` abre `<ref>/SKILL.md`); `SKILL.md:12`; `pipeline.dag.json:64-66`.

Evidência real: `prompt.go` `readSkill` → `readLimited(root, filepath.Join(ref, "SKILL.md"))`. Nenhuma outra leitura sob `ref`. `ls skills/legoloop-auditoria-processos/modelos` → `caderno-auditoria.md`.

Como interfere no resultado final: o caderno sai com estrutura livre, diferente do modelo (seções 1-3 e checklist do lote).

Como eliminar, passo a passo:
1. No n01, acrescentar `"inputs": {"modelo_caderno": "file('skills/legoloop-auditoria-processos/modelos/caderno-auditoria.md')"}`.
2. Gate: `has_pattern(artefato,'^## 3\\. Lote de Fechamento')`.
3. Verificar: rodar o n01 e conferir as 3 seções.

### G08 • MÉDIO • Banco de anticorpos genérico e sem JSON estruturado

O gap encontrado: `ANTICORPOS.md` tem 1 regra sobre o pacote Go `internal/espinha`, que o processo não altera. Não existe `anticorpos.json`. A própria SKILL manda que os processos auditados tenham `anticorpos.json` e `memoria_execucao.json`, mas o processo não tem os seus.

Onde está: `processos/legoloop-auditoria-processos/ANTICORPOS.md:8-19`; `SKILL.md:37`.

Evidência real: `ls processos/legoloop-auditoria-processos/` → `ANTICORPOS.md pipeline.dag.json triagem.json`. `SKILL.md:37`: "Memória viva: Conferir se o nó grava estado e `proximo_passo` em `memoria_execucao.json`".

Como interfere no resultado final: o processo que cobra anticorpos e memória dos outros não os tem; as lições do caderno `2026-12-04` (por exemplo "nunca montar PSD antes da aprovação visual") não são reaproveitadas.

Como eliminar, passo a passo:
1. Criar `anticorpos.json` com os `[ANTICORPO]` do caderno de 2026-12-04 e os de G01..G04 deste relatório.
2. Espelhar em `ANTICORPOS.md` e criar `memoria_execucao.json` no formato dos irmãos.
3. Verificar: `legoloop validate` e `ls processos/legoloop-auditoria-processos`.

### G09 • MÉDIO • Triagem e comandos apontam para o que não existe

O gap encontrado: `triagem.json` cita `legoloop auditoria-processos`, 4 slash commands e 4 flags `--etapa`. Só existe `/legoloop-legoloop-auditoria-processos` (nome com prefixo duplicado), e `exec` não tem `--etapa`.

Onde está: `triagem.json:8-9, 32-33, 42-43, 52-53, 62-63`; `skills/legoloop-auditoria-processos/comandos/`.

Evidência real: `legoloop auditoria-processos --help` → `comando desconhecido "auditoria-processos"`. `ls comandos` → 1 arquivo. `legoloop exec --help` → sem `--etapa`.

Como interfere no resultado final: o roteador de triagem leva o operador a comandos que falham.

Como eliminar, passo a passo:
1. Remover ou implementar os 4 slash commands e a flag `--etapa`.
2. Corrigir `legoloop-legoloop-` para `legoloop-`.
3. Teste: cada `slash_command` da triagem tem arquivo em `comandos/`.

### G10 • BAIXO • Divergência de variáveis entre SKILL e DAG

O gap encontrado: a SKILL usa `AAAA-MM-DD_CADERNO_AUDITORIA_<SLUG>.md`; o DAG usa `${DATA}_CADERNO_AUDITORIA_${TEMA}`. Nenhum documento diz que `DATA` e `TEMA` são obrigatórias.

Onde está: `SKILL.md:12`; `pipeline.dag.json:68-72`.

Evidência real: `runner/artefatos_vars.go` `expandirTexto` devolve erro para variável sem valor (bom: falha na partida). Mas `exec` só falha ao rodar; o `validate` não avisa.

Como interfere no resultado final: a primeira execução falha com mensagem de variável ausente, sem orientação na SKILL.

Como eliminar, passo a passo:
1. Padronizar a SKILL para `${DATA}_CADERNO_AUDITORIA_${TEMA}` e listar as variáveis exigidas.
2. Teste: `validate` acusa variável sem declaração (ver M02).

## 3. Melhorias e sugestões

### M01 • Teste de contrato do processo

Qual é a melhoria/sugestão: um teste Go que carrega o DAG e confere G01..G09 (alvo declarado, `stop_gate` ou justificativa, AC existente na Spec, comandos da triagem).

Onde deve ser implementada: `internal/artefato/auditoria_processos_test.go`, no estilo de `cadeia_fabricacao_test.go`.

Como vai interferir no resultado final: os defeitos viram falha de teste antes da execução.

Plano passo a passo:
1. Reaproveitar o carregador de DAG do teste da cadeia.
2. Escrever uma asserção por gap.
3. `go test ./internal/artefato -run AuditoriaProcessos`.

### M02 • Variáveis declaradas no DAG

Qual é a melhoria/sugestão: bloco `variaveis` no DAG (nome, obrigatória, exemplo) e `legoloop exec` recusando a partida sem elas.

Onde deve ser implementada: `internal/dag/types.go` e `internal/cli/exec`.

Como vai interferir no resultado final: erro na partida em vez de no meio da execução.

Plano passo a passo:
1. Acrescentar o campo e o parse.
2. Checar em `exec` antes de `runner.Run`.
3. Teste com `--var` incompleto.

### M03 • Caderno como artefato estruturado

Qual é a melhoria/sugestão: além do `.md`, gravar `caderno.json` com as tags `[CORRECAO]`, `[ANTICORPO]`, `[DECISAO]`, `[BLOQUEANTE]` para o lote final consumir sem releitura.

Onde deve ser implementada: modelo em `skills/legoloop-auditoria-processos/modelos/` e n02/n03.

Como vai interferir no resultado final: o n03 aplica só o que está marcado, com rastreio.

Plano passo a passo:
1. Definir o esquema `caderno.v1`.
2. Fazer o n02 gravar o JSON.
3. Fazer o n03 ler o JSON e checar `aplicado: true` em cada item.

### M04 • Fundir com `legoloop-auditoria-atomica`

Qual é a melhoria/sugestão: as duas auditorias têm veredito e tickets. Reusar o motor `internal/fabricar/auditoria.go` (alvo tipo `processo`) para o n04 (ver o relatório irmão `analise_legoloop-auditoria-atomica`).

Onde deve ser implementada: n04 e `internal/cli`.

Como vai interferir no resultado final: um único veredito determinístico para processo.

Plano passo a passo:
1. Criar o comando `legoloop auditar --tipo processo --alvo ...`.
2. Usar no n04.
3. Teste com processo íntegro e processo quebrado.

## 4. Hipóteses a verificar

- H1 • O n01 sem o alvo produz caderno genérico. Prova: `legoloop exec legoloop-auditoria-processos --allow-scripts --var DATA=2026-12-08 --var TEMA=teste` numa pasta vazia e ler o caderno.
- H2 • O n04 passa mesmo com o n03 vazio. Prova: apagar `out/03_lote_aplicado.md` entre n03 e n04 (executor fake) e ver se o n04 reclama.
- H3 • `routing.harness: claude` com `via: 9router` e `fallback: opus` pode não ser combinação homologada. Prova: `legoloop doctor --json` e `legoloop homologar --json`.
- H4 • `--allow-scripts` é obrigatório para o n04 (`backends.go:244`). Prova: `legoloop exec` sem a flag e ver o erro.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
| :--- | :--- | :--- | :--- |
| G01 | CRÍTICO | O Processo auditado não entra em nenhum nó | `pipeline.dag.json` |
| G02 | CRÍTICO | n03 "aplica" correções, mas só gera texto | `pipeline.dag.json`, `backends.go` |
| G03 | ALTO | n04 valida o repositório, não o processo; veredito `[]` | `pipeline.dag.json` |
| G04 | ALTO | SKILL exige pausas humanas; DAG não tem `stop_gate` | `SKILL.md`, `pipeline.dag.json` |
| G05 | ALTO | AC-AP-01..04 inexistentes e fora do formato | `pipeline.dag.json`, `trace.go` |
| G06 | ALTO | Contratos mortos (`limits`, `write_boundary`, `context_in` do n04) | `pipeline.dag.json` |
| G07 | MÉDIO | Modelo de caderno não chega ao prompt | `prompt.go`, `SKILL.md` |
| G08 | MÉDIO | Anticorpos genéricos; faltam `anticorpos.json` e memória | `ANTICORPOS.md` |
| G09 | MÉDIO | Triagem aponta comandos inexistentes | `triagem.json` |
| G10 | BAIXO | Variáveis divergentes entre SKILL e DAG | `SKILL.md` |

Contagem: CRÍTICO 2 • ALTO 4 • MÉDIO 3 • BAIXO 1 • Melhorias 4.
