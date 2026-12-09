# Análise • processo `legoloop-especificacao`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-especificacao/` (`pipeline.dag.json`, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`). Não há `.processo.json` nem `README.md`.
- `skills/legoloop-especificacao/SKILL.md` e `comandos/legoloop-legoloop-especificacao.md`.
- Código: `internal/cli/fabricar_spec.go`, `internal/specgen/specgen.go`, `internal/upstream/upstream.go`, `internal/artefato/artefato.go` (`Derivar`), `internal/gate/builtins.go`, `internal/orchestrix/orchestrix.go`, `backends.go`, `subloop.go`, `internal/runner/runner.go`, `isolated.go`, `retry.go`, `artefatos_vars.go`, `internal/brain/antibodies.go`.
- Pai que o chama: `legoloop-ciclo` (ver `analise_legoloop-ciclo.md`).

Comandos executados (só leitura):
- `legoloop validate processos/legoloop-especificacao/pipeline.dag.json` → `✓ legoloop-especificacao v1.0.0 — 2 nós válidos, sem ciclos` (camada 1 `gerar_spec`, camada 2 `stop_gate_02`).
- `legoloop fabricar spec` sem argumentos → `uso: legoloop fabricar spec --intent INTENT [--raiz DIR] [--json]`, exit 2.
- `printf '%s' 'spec gerada sem intent aprovada quebrando a cadeia de valor' | sha256sum` → `50d03a07...`, diferente da assinatura gravada `2ec34291...`.
- `grep -rln 'legoloop-especificacao' internal cmd --include=*_test.go` → `ciclo_contrato_test.go` e `internal/triagem/especificacao_test.go` (teste de roteamento).

Limite: não executei `fabricar spec` com LLM nem o Stop-Gate (exigem harness e humano). O que depende da execução está na seção 4.

## 1. Como o processo funciona hoje (resumo)

Dois nós, ambos `execution.mode: isolated`:
1. `gerar_spec` • `script` • `legoloop fabricar spec --intent docs/intents/${DATA}_INTENT_${TEMA}.md` • `context_in` = a INTENT • gate `exit_code == 0` • 300 s.
2. `stop_gate_02` • `stop_gate` • gate `prompt('Aprovar a SPEC ...?')` • artefato `docs/specs/${DATA}_SPEC_APROVADA_${TEMA}.md` • 3600 s.

`fabricar spec` (`fabricar_spec.go:39`) pega um LLM (`brain.Pick`), exige INTENT com `status: APPROVED` (`specgen.go:81`), valida o markdown (`validateSpecMarkdown`), carimba o cabeçalho e grava `docs/specs/<nome datado>` (`specgen.go:98-112`). Quem chama: `legoloop exec legoloop-especificacao --var DATA=... --var TEMA=...` ou o nó `especificacao` do `legoloop-ciclo`.

```mermaid
flowchart LR
  I[INTENT APPROVED] --> G[gerar_spec]
  G --> S[SPEC datada]
  S --> P[stop_gate_02]
  P --> A[SPEC_APROVADA]
```

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • A pré-condição `status: APPROVED` não é produzida por nenhum processo anterior
O gap encontrado: `gerar_spec` só aceita INTENT `APPROVED`. A concepção grava `UNDER_REVIEW` ou `DRAFT` e o Stop-Gate 01 não altera o arquivo.
Onde está: `internal/specgen/specgen.go:81`; `internal/upstream/upstream.go:59-67`; `internal/interview/intent_render.go:40-45`.
Evidência real:
- `IntencaoAprovada` exige `StatusDoDocumento(b) == "APPROVED"` lido do cabeçalho `status:`; senão devolve `ErrIntencaoNaoAprovada`, e `cmdFabricarSpec` sai com exit 2 (`fabricar_spec.go:46-49`).
- `grep -rniE 'status: *(approved|%s)' internal --include=*.go` (sem testes) só acha `intent_render.go:70`, que escreve `intentStatus(...)` (`DRAFT` ou `UNDER_REVIEW`).
- Parte das INTENTs reais usa `> **Status:** APPROVED` (`docs/intents/2026-11-07_INTENT_VIDEO_MASTER.md:3`), formato que `StatusDoDocumento` não lê (exige `---` e `status:`). Outras usam `status: DRAFT` (`docs/intents/2026-11-14_INTENT_SWARM.md:3`).
Como interfere no resultado final: o nó 1 falha sempre com INTENT recente da concepção. Só passa se alguém editar o cabeçalho à mão, fora do processo, sem recibo.
Como eliminar, passo a passo:
1. Criar `legoloop fabricar entrevista aprovar <sessao>` (ou nó de aprovação após `stop_gate_01`) que grava `status: APPROVED` no cabeçalho, mais quem e quando.
2. Fazer `StatusDoDocumento` aceitar também o formato `> **Status:**` ou migrar as INTENTs antigas.
3. Teste: INTENT aprovada pelo novo comando passa em `specgen.Generate`. `go test ./internal/specgen ./internal/upstream`.
4. Verificação: `legoloop fabricar spec --intent <INTENT aprovada>` devolve exit 0 com harness disponível.

### G02 • CRÍTICO • O `stop_gate_02` falha depois da aprovação: o artefato `SPEC_APROVADA` não existe
O gap encontrado: o nó declara `output.artifact` e `mode: isolated`, mas o `stop_gate` não grava arquivo nenhum.
Onde está: `pipeline.dag.json:128-129,135`; `internal/orchestrix/orchestrix.go:116-118`; `internal/runner/isolated.go:323-325`.
Evidência real: `Execute` de `stop_gate` devolve `runner.Result{Model: "stop_gate/human"}` sem escrever. Com o gate aprovado, `postExecAndPromote` chama `promoteArtifact`, que devolve `artefato declarado ... não foi gerado no ambiente isolado`. O nó vira `StatusError`.
Como interfere no resultado final: a aprovação humana da SPEC termina em erro. O nó nunca fecha `passed`, e o recibo que a SKILL promete não existe.
Como eliminar, passo a passo:
1. Fazer o `Execute` do `stop_gate` gravar o recibo declarado (quem, quando, hash da SPEC) depois do gate aprovar; ou remover `output.artifact` dos `stop_gate`.
2. Teste de runner: `stop_gate` isolado com `Prompter` fake `true` termina `passed`. `go test ./internal/runner -run StopGate`.
3. Verificação: `legoloop validate` e o teste novo.

### G03 • ALTO • Gate `exit_code == 0` aceita stdout como SPEC
O gap encontrado: o motor grava o stdout do script no artefato quando o arquivo esperado não existe. O gate do `gerar_spec` só confere o exit code.
Onde está: `pipeline.dag.json:78-79,92`; `internal/orchestrix/backends.go:261-263`; `internal/cli/fabricar_spec.go:64`.
Evidência real: `backends.go:261-263`: `if !artifactExists(root, n.Output.Artifact) { err = writeArtifact(root, n.Output.Artifact, out) }`. `fabricar spec` imprime `SPEC gravada em <caminho>` no stdout. Se a SPEC sair com nome diferente de `${DATA}_SPEC_${TEMA}.md` (a derivada por `artefato.Derivar`, `artefato.go:30-36`, depende do nome da INTENT), o motor grava essa única linha de texto no nome esperado e o gate passa.
Como interfere no resultado final: o `stop_gate_02` pode pedir aprovação de um arquivo de 1 linha, e o plano seguinte lê esse arquivo.
Como eliminar, passo a passo:
1. Trocar o gate para `file_exists('docs/specs/${DATA}_SPEC_${TEMA}.md') && has_acceptance_criteria('docs/specs/${DATA}_SPEC_${TEMA}.md') && no_stubs('docs/specs/${DATA}_SPEC_${TEMA}.md')`. Os três existem em `internal/gate/builtins.go:37-48`.
2. Adicionar `--raiz .` explícito e `--json` ao comando e gravar o caminho real em `out/`.
3. Teste: script fake que sai 0 e só imprime texto deve reprovar. `go test ./internal/orchestrix ./internal/gate`.

### G04 • ALTO • A SKILL promete validação ASD-STE100, e o DAG não a aplica
O gap encontrado: o nó não declara `rule_tags`. A validação STE do runner só roda para nós com a tag.
Onde está: `pipeline.dag.json:41-94` (sem `rule_tags`); `internal/runner/runner.go:533-548` (`hasSTE100Tag`, `evalSTE100Artifact`).
Evidência real: `grep -n rule_tags processos/legoloop-especificacao/pipeline.dag.json` → vazio. A SKILL, passo 3: "conferir que o arquivo gerado atende aos padrões ASD-STE100", como passo manual do agente.
Como interfere no resultado final: a SPEC pode ir ao Stop-Gate sem checagem STE-PT mecânica; o humano revisa sem apoio de gate.
Como eliminar, passo a passo:
1. Acrescentar `"rule_tags": ["ste100"]` ao nó `gerar_spec`.
2. Teste: SPEC com frase de 40 palavras reprova no nó. `go test ./internal/runner -run STE`.
3. Verificação: `legoloop validate`.

### G05 • ALTO • Recusa permanente (exit 2) é repetida e custa outra chamada de LLM
O gap encontrado: `fabricar spec` sai com 2 quando a trava upstream recusa. O motor repete o nó uma vez.
Onde está: `fabricar_spec.go:46-49`; `internal/runner/retry.go:10-31`; `pipeline.dag.json:126-129` (`max_attempts: 3`).
Evidência real: `ExecuteWithAndon` só para na hora se `IsPermanent(err)`. O `runScript` devolve `ExitCode: 2` sem marcar erro permanente. O campo `limits.max_attempts: 3` não é lido (`grep max_attempts internal --include=*.go`, sem testes, não acha leitura).
Como interfere no resultado final: segunda tentativa inútil e rotulo enganoso ("3 tentativas"). Se a recusa fosse outra falha, haveria duas chamadas de LLM cobradas.
Como eliminar, passo a passo: 1. Tratar exit 2 de `runScript` como `permanent`. 2. Ler `n.Limits.MaxAttempts`. 3. Teste de retry. `go test ./internal/runner -run Andon`.

### G06 • MÉDIO • Como subprocesso do ciclo, a INTENT não entra no sub-loop e o Stop-Gate não tem `Prompter`
O gap encontrado: defeitos do motor compartilhados com o ciclo.
Onde está: `internal/orchestrix/subloop.go:56-67,127-159`.
Evidência real: veja `analise_legoloop-ciclo.md` G01 e G02. O nó `especificacao` do ciclo não declara `inputs`; o sub-runner não recebe `Prompter`.
Como interfere no resultado final: dentro do ciclo, `gerar_spec` não acha a INTENT e o gate humano falha ou é automático.
Como eliminar, passo a passo: 1. `inputs` no nó `especificacao` do ciclo. 2. `Prompter` em `subRunnerOptions`. 3. Testes citados no relatório do ciclo.

### G07 • MÉDIO • Comandos documentados não executam como estão
O gap encontrado: o comando da SKILL e o da triagem não dão o resultado dito.
Onde está: `skills/legoloop-especificacao/comandos/legoloop-legoloop-especificacao.md`; `triagem.json` (`slash_command`, `flag_cli`).
Evidência real:
- O comando `legoloop exec legoloop-especificacao` não traz `--var DATA` e `--var TEMA`. `expandirTexto` (`artefatos_vars.go:72-92`) devolve `a variável ${DATA} não tem valor (use --var DATA=...)` e o runner recusa o DAG.
- `ls skills/legoloop-especificacao/comandos` → só o arquivo de `exec`. Não existem `/legoloop-especificacao-gerar-spec` nem `/legoloop-especificacao-stop-gate-02`. A flag `--etapa gerar_spec` não existe.
Como interfere no resultado final: quem copia o comando documentado recebe recusa; o roteador de triagem indica comandos vazios.
Como eliminar, passo a passo: 1. Atualizar o comando para `legoloop exec legoloop-especificacao --var DATA=AAAA-MM-DD --var TEMA=<TEMA>`. 2. Remover os slash commands inexistentes da triagem ou criar os arquivos. 3. Teste: todo `slash_command` tem arquivo.

### G08 • MÉDIO • Colisão de triagem: o slug do processo não roteia para ele
O gap encontrado: `legoloop triagem --json legoloop-especificacao` dá `ambiguidade`.
Onde está: `internal/triagem/motor.go:46-62` (exige 1 match); `processos/legoloop-cadeia-fabricacao/triagem.json`, `legoloop-ciclo/triagem.json` e `legoloop-studio-architect/triagem.json` contendo o termo `especificacao`.
Evidência real: laço dos 75 slugs (`ok=24 ambiguo=51`); o slug `legoloop-especificacao` está entre os ambiguos. Veja `analise_legoloop-triagem.md` G01.
Como interfere no resultado final: a triagem não aponta este processo nem para o próprio nome.
Como eliminar, passo a passo: 1. Corrigir o motor de triagem (precedência do slug exato). 2. Teste de catálogo real. 3. Repetir o laço.

### G09 • MÉDIO • Nenhum teste executa este DAG
O gap encontrado: o DAG não tem teste de execução.
Onde está: `internal/cli/ciclo_contrato_test.go` (só `legoloop-ciclo`), `internal/triagem/especificacao_test.go` (`TestTriagemRoteiaEspecificacao`).
Evidência real: `grep -rln 'legoloop-especificacao' internal cmd --include=*_test.go` devolve 3 arquivos, nenhum roda `gerar_spec` nem `stop_gate_02`. O DAG declara `tdd_enforced: true`.
Como interfere no resultado final: G01-G03 passam despercebidos pelo CI.
Como eliminar, passo a passo: 1. Teste com `Fabricar.LLM` fake e `Prompter` fake rodando o DAG real. 2. Afirmar a SPEC datada e o recibo. 3. `go test ./internal/cli`.

### G10 • BAIXO • Anticorpos com assinatura inventada e memória vazia
O gap encontrado: assinaturas `sha256:2ec34291...` e `sha256:2ce32da3...` não batem com o algoritmo do motor.
Onde está: `processos/legoloop-especificacao/anticorpos.json:7,17`.
Evidência real: `assinaturaErro` (`internal/brain/antibodies.go:229-231`) é `sha256` do texto do erro em minúsculas. `printf '%s' 'spec gerada sem intent aprovada quebrando a cadeia de valor' | sha256sum` → `50d03a07...`. `memoria_execucao.json` tem `"sessoes": {}`. Os dois anticorpos descrevem a trava upstream e a validação de critérios; nenhum cobre G01-G03.
Como interfere no resultado final: pouco; o motor recalcula a assinatura ao persistir (`paraVacinas`). A reincidência não é detectada pelo valor inventado.
Como eliminar, passo a passo: 1. `legoloop anticorpos sync legoloop-especificacao` para recalcular. 2. Registrar anticorpos para G01-G03. 3. Conferir com `sha256sum`.

## 3. Melhorias e sugestões

### M01 • Gate de conteúdo completo para a SPEC
Qual é a melhoria/sugestão: gate com `has_acceptance_criteria`, `no_stubs`, `artefato_datado` e `has_pattern('...','Referência da Intenção')`.
Onde deve ser implementada: nó `gerar_spec` do DAG.
Como vai interferir no resultado final: SPEC sem critério binário não chega ao humano.
Plano passo a passo: 1. Montar o gate. 2. Teste com SPEC sem critério. 3. `legoloop validate`.

### M02 • Recibo de aprovação com hash da SPEC
Qual é a melhoria/sugestão: o recibo do Stop-Gate 02 guarda `sha256` da SPEC.
Onde deve ser implementada: `orchestrix.go` (`stop_gate`) e `internal/upstream`.
Como vai interferir no resultado final: editar a SPEC depois da aprovação invalida o plano.
Plano passo a passo: 1. Gravar hash. 2. `VerificarSpec` compara. 3. Teste de adulteração.

### M03 • `legoloop fabricar spec --json` como artefato
Qual é a melhoria/sugestão: o nó grava `out/${DATA}_SPEC_RESULT_${TEMA}.json` com `FilePath` e `Criteria`.
Onde deve ser implementada: `command` do nó `gerar_spec`.
Como vai interferir no resultado final: o plano lê a lista real de critérios.
Plano passo a passo: 1. Acrescentar `--json`. 2. Gate `schema_valid`. 3. Teste.

## 4. Hipóteses a verificar

H1 • 300 s bastam para `fabricar spec` com um LLM real. Provar: medir uma chamada com o harness do operador.
H2 • Em INTENT sem data no nome, `Derivar` usa o título do texto e gera nome diferente de `${DATA}_SPEC_${TEMA}`. Provar: teste de `artefato.Derivar` com nome sem data.
H3 • `legoloop espinha verificar` (citado na SKILL) retorna 0. Provar: rodar o comando e conferir o código (o comando não imprimiu saída quando o executei).

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | `APPROVED` não é produzido por nenhum processo | `specgen.go:81`, `intent_render.go:40` |
| G02 | CRÍTICO | `stop_gate_02` falha após aprovação | `isolated.go:323`, `orchestrix.go:116` |
| G03 | ALTO | Gate `exit_code` aceita stdout como SPEC | `backends.go:261` |
| G04 | ALTO | STE100 prometido, não aplicado | `pipeline.dag.json:41` |
| G05 | ALTO | Recusa exit 2 é repetida; `max_attempts` não lido | `retry.go:10` |
| G06 | MÉDIO | Sub-loop sem INTENT e sem `Prompter` | `subloop.go:56,127` |
| G07 | MÉDIO | Comandos documentados não executam | `comandos/`, `triagem.json` |
| G08 | MÉDIO | Triagem ambígua para este slug | `motor.go:46` |
| G09 | MÉDIO | Nenhum teste executa o DAG | `ciclo_contrato_test.go` |
| G10 | BAIXO | Assinaturas inventadas, memória vazia | `anticorpos.json:7` |

Contagem: CRÍTICO 2 • ALTO 3 • MÉDIO 4 • BAIXO 1 • Melhorias 3 (M01-M03).
