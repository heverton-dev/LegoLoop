# Análise • processo `legoloop-forjar`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-forjar/` (`pipeline.dag.json` com 5 nós, `README.md`, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`). Não há `.processo.json`.
- `skills/legoloop-forjar/SKILL.md` e `comandos/`.
- Código: `internal/orchestrix/orchestrix.go` (`runSkill`, `buildSkillResult`), `prompt.go` (`buildPrompt`, `readSkill`), `backends.go` (`runScript`), `internal/forja/*.go`, `internal/cli` (comando `forjar`), `internal/instalar/instalar.go`.

Comandos executados (só leitura):
- `legoloop validate processos/legoloop-forjar/pipeline.dag.json` → `✓ legoloop-forjar v1.0.0 — 5 nós válidos, sem ciclos`.
- `legoloop forjar --help` → flags `-apply -dry-run -desfazer -verificar -orcamento -perfil -sem -home -cofre -corrigir -json`.
- `legoloop forjar --dry-run --json` → JSON com `veredito: OK` e etapas `forjar:claude`, `forjar:codex`, `forjar:gemini` (`estado: pendente`, `mensagem: simulação`), sem gravar nada.
- `legoloop forjar --verificar --orcamento docs/governanca/orcamento_tokens.json --json` → `{"aprovado": true}`.
- `ls forja` → `No such file or directory`; `git check-ignore -v forja/x.json` → sem regra.
- `legoloop triagem --json legoloop-forjar` → roteia (deterministica).

Limite: não rodei `forjar --apply` nem `exec legoloop-forjar` (alteram o `HOME` real). O efeito sobre o `HOME` vem de leitura do código e da SKILL.

## 1. Como o processo funciona hoje (resumo)

Cinco nós em fila, todos `type: skill`, `ref: skills/legoloop-forjar`, com campo `command` e gate `exit_code == 0`:
1. `e01` detectar-harnesses • `legoloop forjar --dry-run --json` • haiku.
2. `e02` simular-forja • `legoloop forjar --dry-run --perfil padrao --json` • haiku.
3. `e03` aplicar-forja • `legoloop forjar --apply --perfil padrao --json` • sonnet.
4. `e04` verificar-orcamento • `legoloop forjar --verificar --orcamento docs/governanca/orcamento_tokens.json --json` • haiku.
5. `e05` emitir-relatorio • `legoloop forjar --dry-run --json` • haiku.

O motor real está em `internal/forja` e a CLI `legoloop forjar` já faz tudo de forma determinística. O DAG deveria apenas chamá-la.

```mermaid
flowchart LR
  e01 --> e02 --> e03 --> e04 --> e05
```

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • Nós `skill` ignoram o `command`; um modelo escreve o artefato e o gate passa sempre
O gap encontrado: os 5 nós têm `type: skill` e `command: [legoloop, forjar, ...]`. O motor só executa `command` em nó `script`. Em nó `skill` ele manda um LLM "responder SOMENTE com o conteúdo final do artefato".
Onde está: `processos/legoloop-forjar/pipeline.dag.json` (`type` e `command` dos 5 nós); `internal/orchestrix/orchestrix.go:114-150` (`runSkill`); `internal/orchestrix/prompt.go:24-40`; `internal/orchestrix/backends.go:243-251`.
Evidência real:
- `grep -n 'Command' internal/orchestrix/orchestrix.go internal/orchestrix/prompt.go internal/orchestrix/backends.go` acha uso de `n.Command` só em `backends.go:245-251,264` (`runScript`).
- `prompt.go:31`: `Responda SOMENTE com o conteúdo final do artefato \`%s\`, sem comentários extras.`
- `buildSkillResult` (`orchestrix.go`) grava o texto do modelo no artefato e devolve `runner.Result` sem `ExitCode`, ou seja, 0. O gate `exit_code == 0` sempre passa.
Como interfere no resultado final: o `legoloop exec legoloop-forjar` não chama `legoloop forjar` nenhuma vez. Os arquivos `forja/deteccao.json`, `simulacao.json`, `aplicacao.json`, `orcamento.json` e `RELATORIO.json` são texto de modelo (haiku ou sonnet), sem prova. O relatório pode dizer `veredito: OK` sem que nada tenha sido detectado ou aplicado.
Como eliminar, passo a passo:
1. Trocar `type: skill` por `type: script` nos 5 nós e remover `ref` e `routing`.
2. Gate real do e01: `has_pattern('forja/deteccao.json','"harness"')`; do e03: `has_pattern('forja/aplicacao.json','"veredito": "OK"')`; do e04: `has_pattern('forja/orcamento.json','"aprovado": true')`.
3. Fazer o `runScript` gravar o stdout no artefato (já faz quando o arquivo não existe, `backends.go:261-263`).
4. Teste: `legoloop validate` e teste em `internal/forja` que lê `pipeline.dag.json` e exige `type == "script"` quando há `command`.
5. Verificação: `legoloop exec legoloop-forjar --allow-scripts --home <pasta de teste>` num `HOME` descartável.

### G02 • CRÍTICO • O DAG não tem Stop-Gate antes do `--apply`, contra a regra inviolável da SKILL
O gap encontrado: a SKILL diz "NUNCA execute `--apply` sem antes mostrar a simulação e obter autorização no Stop-Gate". O DAG liga `e02` diretamente a `e03`.
Onde está: `pipeline.dag.json` (`e03.depends_on: [e02]`); `skills/legoloop-forjar/SKILL.md` (Procedimento e regra negativa 1).
Evidência real: nenhum dos 5 nós tem `type: stop_gate`. A SKILL manda no passo 2: "Apresente o resumo ao usuário no Stop-Gate antes de aplicar". O comando `--apply` altera arquivos no `HOME` (cria `.claude/legoloop_forja.cfg`, `.codex/...`, `.gemini/...`, por `forja.go:142`, e muda `AGENTS.md` e `settings.json` segundo a SKILL, passo 3).
Como interfere no resultado final: ao corrigir G01 (nó `script`), o `e03` passa a alterar a configuração real do usuário sem confirmação humana. Hoje isso não acontece só porque o nó não executa nada.
Como eliminar, passo a passo:
1. Inserir `stop_gate_aprovar` (`type: stop_gate`, gate `prompt('Aplicar a Forja com o perfil padrao? Revise forja/simulacao.json')`) entre `e02` e `e03`; `e03.depends_on: [stop_gate_aprovar]`.
2. Resolver o defeito de gravação do artefato de `stop_gate` (`analise_legoloop-ciclo.md` G12) antes.
3. Perfil `padrao` fixo: declarar `${PERFIL}` com valor obrigatório.
4. Teste: DAG com `Prompter` fake `false` não executa `e03`.

### G03 • ALTO • `e01` e `e05` repetem `--dry-run`; o relatório prometido não é emitido por este caminho
O gap encontrado: `e01` "detecta" rodando a simulação inteira; `e05` "emite relatório" rodando a simulação outra vez, depois do `--apply`. Não consolida `aplicacao.json` e `orcamento.json`.
Onde está: `pipeline.dag.json` (`e01.command`, `e05.command`); `README.md` (tabela de etapas); `internal/forja`.
Evidência real: `e05.command` = `legoloop forjar --dry-run --json`. A saída dessa chamada é a lista de etapas `pendente` com `mensagem: simulação`, e não um relatório do que foi aplicado. `grep -rln 'RELATORIO.json\|RELATORIO.md' internal cmd --include=*.go` acha `internal/instalar/instalar.go` e `internal/mcp/instalar_tool.go` (caminho de instalação), mas nenhum arquivo de `internal/forja/*.go` fora de teste grava `RELATORIO.*`. O `README.md` promete "emite o par RELATORIO.md e RELATORIO.json".
Como interfere no resultado final: o usuário recebe uma foto do estado anterior ao apply (ou texto de modelo, G01), não do estado final. O gate não confere segredos nem veredito.
Como eliminar, passo a passo:
1. `e01`: `legoloop forjar --dry-run --json --sem <nenhum>` só para detecção, gravando em `forja/deteccao.json`; filtrar os harnesses com `has_pattern`.
2. `e05`: nó `script` que lê `forja/aplicacao.json` e `forja/orcamento.json` e monta o relatório (comando novo `legoloop forjar --relatorio`, ou reuso de `internal/instalar`).
3. Gate do e05: `has_pattern('forja/RELATORIO.json','"veredito": "OK"')` e verificação de segredos (`no_secrets`, novo builtin, ou `has_pattern` negativo).
4. Teste: relatório com um segredo falso reprova.

### G04 • ALTO • As verificações dos anticorpos não viram gate
O gap encontrado: o `ANTICORPOS.md` traz 4 verificações mecânicas (`len(harnesses) >= 1`, `hash(home) antes == depois`, `alterados do segundo run == 0`, `exit_code == 1 quando o teto estoura`). Nenhum nó as aplica; todos usam `exit_code == 0`.
Onde está: `processos/legoloop-forjar/ANTICORPOS.md:8-15`; `pipeline.dag.json` (gates).
Evidência real: os 5 gates são `exit_code == 0`. A verificação de idempotência (2ª execução com 0 alterados) não tem nó. A de não-mutação do `--dry-run` (hash do HOME) também não.
Como interfere no resultado final: a forja pode não ser idempotente nem a simulação ser inocente, e o processo não perceberia.
Como eliminar, passo a passo:
1. Novo nó `e03b_idempotencia`: `legoloop forjar --apply --perfil ${PERFIL} --json` de novo, gate `has_pattern('forja/aplicacao2.json','"alterados": \\[\\]')`.
2. Novo nó antes do apply: hash da pasta `HOME` alvo e depois do `--dry-run` (nó `script` de `legoloop hash`, ou teste Go).
3. Teste: `go test ./internal/forja -run Idempot`.

### G05 • MÉDIO • `forja/` na raiz do repositório não está ignorada
O gap encontrado: os 5 artefatos ficam em `forja/*.json` na raiz do projeto.
Onde está: `pipeline.dag.json` (`output.artifact` dos 5 nós); `.gitignore`.
Evidência real: `ls forja` → não existe hoje; `git check-ignore -v forja/x.json` → sem regra. A primeira execução cria arquivos não versionados no repositório. Os arquivos descrevem o `HOME` do usuário (nomes de harness e caminhos).
Como interfere no resultado final: risco de commit de dados do ambiente local.
Como eliminar, passo a passo: 1. Gravar em `out/forja/` e acrescentar `out/forja/` ao `.gitignore` (`git ls-files out` mostra que `out/` tem arquivos versionados, então não dá para ignorá-la inteira). 2. Atualizar os 5 `output.artifact` e `context_*`. 3. `git check-ignore -v out/forja/x.json` deve apontar a regra nova.

### G06 • MÉDIO • Rollback do DAG não desfaz nada no `HOME`; `--desfazer` não está modelado
O gap encontrado: `rollback_on_failure: abort_processo` e `rollback_strategy: stash_changes` são textos copiados do gerador. O desfazer real é `legoloop forjar --desfazer <data>`.
Onde está: `pipeline.dag.json:15` e cada nó (`rollback_strategy`).
Evidência real: `grep -rn 'stash_changes\|abort_processo' internal --include=*.go` (sem testes) acha só `plangen/route.go:19,276`. `git stash` não afeta o `HOME`. Os outros DAGs usam `abort_and_pause`. A SKILL cita `--desfazer`; nenhum nó o chama quando o `e04` reprova o orçamento.
Como interfere no resultado final: se `e04` reprovar depois do `e03`, o ambiente do usuário fica alterado e o processo para.
Como eliminar, passo a passo: 1. Nó `e04b_desfazer` condicional (ou instrução no `stop_gate_final`) com `legoloop forjar --desfazer ${DATA}`. 2. `rollback_on_failure: abort_and_pause`. 3. Teste de desfazer já existe em `internal/forja/desfazer_test.go`; acrescentar teste do DAG.

### G07 • MÉDIO • `limits` morto e roteamento de modelo em nó que não precisa de modelo
O gap encontrado: `limits.max_completion_tokens`, `max_duration_sec` e `routing: haiku/sonnet` descrevem custo de LLM numa forja que é só CLI.
Onde está: `pipeline.dag.json` (`limits`, `routing` dos 5 nós); `internal/dag/types.go:164,170`.
Evidência real: `Limits` é `map[string]any` e o teto real é `token_budget` (`types.go:164`; `token_budget.go:111`). `timeout_sec` de 60 s para nós com modelo; o `e03` tem 120 s.
Como interfere no resultado final: custo e latência de modelo sem necessidade (G01) e falsa sensação de limite.
Como eliminar, passo a passo: 1. Com G01 corrigido, remover `routing`, `limits`, `ref`. 2. Manter `timeout_sec` só nos `script`. 3. `legoloop validate`.

### G08 • MÉDIO • README e triagem citam arquivos e comandos que não existem
O gap encontrado: o `README.md` diz `processo.dag.json`; a triagem lista `/forjar-e01` a `/forjar-e05`.
Onde está: `processos/legoloop-forjar/README.md` (seções "Etapas do DAG" e "Artefatos do Processo"); `triagem.json`.
Evidência real: `ls processos/legoloop-forjar/processo.dag.json` → `No such file or directory` (o arquivo é `pipeline.dag.json`). `ls skills/legoloop-forjar/comandos` → só o comando de `exec`; não há `/forjar-e01`. A flag `--etapa e01` não existe.
Como interfere no resultado final: documentação aponta para vazio.
Como eliminar, passo a passo: 1. Trocar `processo.dag.json` por `pipeline.dag.json` no README e no `Artefatos`. 2. Remover os slash commands inexistentes da triagem. 3. Teste: todo caminho citado no README existe.

### G09 • MÉDIO • Anticorpos misturados com outro projeto e escritos como critério
O gap encontrado: 1 anticorpo global fala de `gw.exe` e Defender (`auto-provider-onboarding`); os outros 5 são frases de critério, não erros.
Onde está: `processos/legoloop-forjar/anticorpos.json`; `ANTICORPOS.md`.
Evidência real: `erro: "Detectar os harnesses instalados no HOME antes de planejar a Forja"` (isto é um requisito); `pacote: ""` vazio em 4 regras. A regra do Defender cita `auto-provider-onboarding/cmd/gw`, pacote de outro repositório.
Como interfere no resultado final: o motor injeta regras sem erro, sem causa e sem pacote; a detecção de reincidência não funciona.
Como eliminar, passo a passo: 1. Reescrever cada regra como erro real ("apply não idempotente", "dry-run grava no HOME"). 2. Preencher `pacote: internal/forja`. 3. Mover a regra do Defender para o escopo global. 4. `legoloop anticorpos sync legoloop-forjar`.

### G10 • MÉDIO • Nenhum teste executa este DAG
O gap encontrado: há testes fortes do motor (`aplicar_test.go`, `desfazer_test.go`, `gatilhos_test.go`, `jail_test.go`), nenhum do `pipeline.dag.json`.
Onde está: `internal/forja/*_test.go`.
Evidência real: `grep -n 'pipeline.dag\|processos/' internal/forja/*_test.go` → vazio. O DAG declara `tdd_enforced: true`.
Como interfere no resultado final: G01 e G02 passam despercebidos pelo CI.
Como eliminar, passo a passo: 1. Teste que lê o DAG e confere: todo nó com `command` tem `type: script`; há `stop_gate` antes do `--apply`. 2. `go test ./internal/forja ./internal/cli`.

### G11 • BAIXO • DAG sem `version` e `id`; memória fora do formato
O gap encontrado: `legoloop validate` imprime `v1.0.0` (ok), mas o DAG não tem `id`; `memoria_execucao.json` não segue `memoria_execucao.v1`.
Onde está: `pipeline.dag.json:1-19`; `memoria_execucao.json`.
Evidência real: `git status --short processos/legoloop-forjar skills/legoloop-forjar` → limpo. O arquivo de memória não tem `schema_version` nem `sessoes`.
Como interfere no resultado final: rastreio fraco.
Como eliminar, passo a passo: 1. Acrescentar `id`. 2. Migrar a memória. 3. `legoloop validate`.

## 3. Melhorias e sugestões

### M01 • `--home` descartável nos testes de ponta a ponta
Qual é a melhoria/sugestão: executar o DAG inteiro com `--home <pasta temporária>` e `--cofre <pasta temporária>`.
Onde deve ser implementada: `internal/forja/dag_test.go` (novo).
Como vai interferir no resultado final: prova a cadeia e2e sem tocar o `HOME` real.
Plano passo a passo: 1. Montar `HOME` falso com 3 harnesses. 2. Rodar o DAG com executor real e `Prompter` fake `true`. 3. Conferir idempotência.

### M02 • Recibo de aplicação com hash
Qual é a melhoria/sugestão: `forja/aplicacao.json` guarda o `MANIFESTO.tsv` e seu hash.
Onde deve ser implementada: `internal/forja/aplicar.go:149`.
Como vai interferir no resultado final: o `--desfazer` valida que o backup não mudou.
Plano passo a passo: 1. Gravar hash. 2. `desfazer` compara. 3. Teste de adulteração.

### M03 • Perfil como variável declarada
Qual é a melhoria/sugestão: `--var PERFIL=minimo|padrao|gateway` obrigatória.
Onde deve ser implementada: DAG e `comandos/`.
Como vai interferir no resultado final: o usuário escolhe o perfil em vez de herdar `padrao`.
Plano passo a passo: 1. `${PERFIL}` nos comandos. 2. Documentar no comando `exec`. 3. Teste de recusa sem a variável.

## 4. Hipóteses a verificar

H1 • O `legoloop forjar --apply` é idempotente no Windows (arquivos `.cmd` e lançadores). Provar: executar duas vezes num `HOME` temporário e comparar `alterados`.
H2 • `runScript` rodando `legoloop` dentro do ambiente isolado acha o binário (`resolveExecutable`, `backends.go:247`) e o `HOME` correto (`sterileEnv`). Provar: teste de integração com `HOME` falso.
H3 • O nó `skill` com `command` falha antes do LLM se o modelo não estiver disponível (`validateNodeCombo`). Provar: `legoloop exec` com roteador desligado.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | Nós `skill` ignoram `command`; gate passa sempre | `pipeline.dag.json`, `prompt.go:31` |
| G02 | CRÍTICO | `--apply` sem Stop-Gate | `pipeline.dag.json` (`e03`), `SKILL.md` |
| G03 | ALTO | `e01`/`e05` repetem `--dry-run`; sem relatório | `pipeline.dag.json`, `README.md` |
| G04 | ALTO | Verificações dos anticorpos não viram gate | `ANTICORPOS.md:8-15` |
| G05 | MÉDIO | `forja/` não ignorada | `pipeline.dag.json` |
| G06 | MÉDIO | Rollback sem efeito no HOME | `pipeline.dag.json:15` |
| G07 | MÉDIO | `limits` morto; modelo desnecessário | `pipeline.dag.json` |
| G08 | MÉDIO | README/triagem citam o que não existe | `README.md`, `triagem.json` |
| G09 | MÉDIO | Anticorpos mal formados e de outro projeto | `anticorpos.json` |
| G10 | MÉDIO | Nenhum teste executa o DAG | `internal/forja/*_test.go` |
| G11 | BAIXO | Sem `id`; memória fora do formato | `pipeline.dag.json:1` |

Contagem: CRÍTICO 2 • ALTO 2 • MÉDIO 6 • BAIXO 1 • Melhorias 3 (M01-M03).
