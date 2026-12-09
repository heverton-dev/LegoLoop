# Análise • processo `legoloop-fabricar-pecas`

Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido: `processos/legoloop-fabricar-pecas/` (`pipeline.dag.json`, `triagem.json`, `ANTICORPOS.md`; não existem `anticorpos.json`, `memoria_execucao.json`, `.processo.json`, `.studio.json`), `skills/legoloop-fabricar-pecas/SKILL.md`, `comandos/legoloop-legoloop-fabricar-pecas.md`.
Lido dos filhos: `legoloop-fabricar-peca-unica` (1 nó), `legoloop-canonizar` (2 nós), `legoloop-auditoria-atomica` (5 nós), `skills/legoloop-piece-upgrader/SKILL.md`, `skills/legoloop-fechar/SKILL.md` (cabeçalho).
Lido do motor: `internal/orchestrix/subloop.go` (linhas 17-267), `internal/studiodoc/ports.go:22-100`, `internal/runner/runner.go:112-135`, `internal/dag/provenance.go`, `internal/artefato/cadeia_fabricacao_test.go`.
Comandos executados (leitura): `bin/legoloop.exe validate processos/legoloop-fabricar-pecas/pipeline.dag.json` (✓ 3 nós válidos, sem ciclos), `ls`, `grep`, `sed`.
Limite: não executei o processo (chama LLM e sub-loops). As falhas de execução abaixo vieram da leitura do código e estão marcadas "por código" e em "Hipóteses". O mesmo defeito de motor aparece no relatório irmão `analise_legoloop-fabricar-apps.md` (G02, G03, G09).

## 1. Como o processo funciona hoje (resumo)

Três nós `subprocesso`, em sequência. n01 `legoloop-fabricar-peca-unica` (1 skill) grava `out/01_processo.md`. n02 `legoloop-canonizar` (`legoloop-piece-upgrader` e `legoloop-fechar`) grava `out/fechamento_result.json`. n03 `legoloop-auditoria-atomica` (5 skills) grava `out/05_veredito.md`.
Cada nó roda `runSubloop` (`subloop.go:17-43`): cria pasta temporária estéril (`os.MkdirTemp`), copia só as entradas de `n.Inputs` (ou o `Consumes` do catálogo), roda o sub-DAG com `runner.Run`, lê 1 artefato e grava no pai. `defer os.RemoveAll(subWorkdir)` apaga a pasta no fim (`subloop.go:26`).
O processo é o n02 da cadeia `legoloop-cadeia-fabricacao`.

## 2. Gaps, erros, bugs e defeitos

### G01 • CRÍTICO • O filho `legoloop-canonizar` falha na partida: template ausente na pasta estéril (por código)

O gap encontrado: o n01 de `canonizar` declara `context_in: ["docs/templates/TEMPLATE_PIECE_UNIT.json"]`. O sub-loop de n02 roda em pasta temporária vazia. O pai não declara `inputs` em n02, e o `Consumes` derivado do catálogo é do tipo `Artifact:...`, que o motor descarta.
Onde está: `pipeline.dag.json` nó `n02_canonizar` (sem campo `inputs`); `processos/legoloop-canonizar/pipeline.dag.json:57-59`; `internal/orchestrix/subloop.go:127-158`; `internal/dag/provenance.go:21-34`; `internal/runner/runner.go:129`.
Evidência real: `subloop.go:141-158` copia `n.Inputs` e, se vazio, só os `Consumes` sem `:`; `ports.go:86-96` `matchConsumes` devolve `b.Consumes` do catálogo (valores `Artifact:Spec` etc.) ou `AnyArtifact` (`Artifact:Any`). Todos têm `:` e são saltados. `runner.Run` chama `d.ValidateProvenance(opts.Workdir)` com `Workdir = subWorkdir` (`subloop.go:56-58`), e `provenance.go:30` devolve `arquivo fantasma` quando o arquivo não existe na pasta e nenhum ancestral o produz. `ls docs/templates/TEMPLATE_PIECE_UNIT.json` existe no repositório, mas na pasta estéril não.
Como interfere no resultado final: n02 aborta antes de chamar o piece-upgrader. A peça fabricada nunca é canonizada, n03 não roda, e o processo não entrega veredito. O anticorpo registrado ("Peça atômica entregue sem canonização") nunca é exercitado.
Como eliminar:
1. Em `pipeline.dag.json` n02, acrescentar `"inputs": {"template": "docs/templates/TEMPLATE_PIECE_UNIT.json", "peca": "out/01_processo.md"}` (o motor copia cada valor como caminho relativo).
2. Para n03, `"inputs": {"fechamento": "out/fechamento_result.json", "peca": "out/01_processo.md"}`.
3. Teste em `internal/orchestrix/subloop_artefato_test.go`: executor fake em n02 que exige o template na pasta estéril.
4. Verificação: `go test ./internal/orchestrix -run Subloop` e `bin/legoloop.exe validate` no DAG.

### G02 • CRÍTICO • `context_in` dos nós `subprocesso` não move dados entre pai e filho; peca fabricada não chega à canonização nem à auditoria

O gap encontrado: n01 `context_in` = `docs/plans/${DATA}_PLAN_${TEMA}.md`; n02 `context_in` = `out/01_processo.md`; n03 `context_in` = `out/fechamento_result.json`. Nenhum nó declara `inputs`. O motor só copia `inputs`.
Onde está: os três nós do `pipeline.dag.json`; `internal/orchestrix/subloop.go:141-158`.
Evidência real: `grep -n '"inputs"' processos/legoloop-fabricar-pecas/pipeline.dag.json` não acha nada. `subloop.go:101-125` `transferInputs` só usa `collectSubloopInputs`. O filho `legoloop-auditoria-atomica` não declara `context_in` no `e01_dissecao` (`processos/legoloop-auditoria-atomica/pipeline.dag.json`: `e01_dissecao` só tem `context_out`).
Como interfere: n01 não recebe o PLAN; a skill fabrica sem plano. n03 "audita" sem receber a peça nem o fechamento: o veredito é texto de LLM sem alvo e passa pelo gate de 30 palavras.
Como eliminar:
1. n01: `"inputs": {"plano": "docs/plans/${DATA}_PLAN_${TEMA}.md"}`.
2. `legoloop-fabricar-peca-unica` e `legoloop-auditoria-atomica` e01: declarar `context_in` com os arquivos copiados.
3. Teste: afirmar que cada `context_in` do pai existe na pasta estéril do filho.
4. Verificação: `go test ./internal/orchestrix`.

### G03 • ALTO • Toda a evidência dos filhos é apagada ao fim de cada nó

O gap encontrado: `defer os.RemoveAll(subWorkdir)` apaga a pasta; `finalizeSubloop` grava 1 arquivo. O DAG declara `preserve_artifacts: true`.
Onde está: `subloop.go:26` e `243-267`; `pipeline.dag.json` `execution_strategy.rollback_policy.preserve_artifacts`.
Evidência real: `grep -n 'RemoveAll' internal/orchestrix/subloop.go` → linha 26. `finalizeSubloop` só chama `writeArtifact(root, n.Output.Artifact, data)`.
Como interfere: `upgrade_result.json`, `01_dissecao.md`, `02_lacunas.md`, `03_tickets.md`, `04_refatoracao.md` somem. O veredito não tem prova que o sustente, e a falha em n03 não dá para investigar.
Como eliminar: opção de nó `retain_artifacts` no motor (`subloop.go`) que copia os arquivos para `out/<run_id>/<nó>/` antes do `RemoveAll`; declarar no n02 e n03; teste verificando a cópia.

### G04 • ALTO • `limits.max_attempts: 3` e `timeout_seconds` são letra morta; o motor repete 2 vezes

O gap encontrado: os três nós declaram `limits.max_attempts: 3`. O motor repete no máximo 2 vezes.
Onde está: `pipeline.dag.json` `limits` dos nós; `internal/runner/retry.go:11` `const MaxNodeRetries = 2`.
Evidência real: `sed -n 10,12p internal/runner/retry.go` mostra a constante; `grep -rn 'max_attempts' internal --include=*.go` só acha definição de campo e testes (sem uso em `retry.go`).
Como interfere: o contrato diz 3, o real é 2. Cada repetição de n02/n03 refaz as chamadas LLM do filho (5 skills em n03).
Como eliminar: `ExecuteWithAndon` ler `n.Limits.MaxAttempts` (default 2); teste com executor fake falhando.

### G05 • ALTO • Gates `file_exists` aprovam veredito reprovado e arquivos vazios

O gap encontrado: os três gates do pai (`verification.gate` e `output.gate`) são só `file_exists`. O gate do filho `auditoria-atomica` e05 exige 30 palavras, e `canonizar` exige que o JSON comece com `{` ou `[`. O pai rebaixa esses gates.
Onde está: `pipeline.dag.json` nós n01, n02, n03 (campos `gate`).
Evidência real: leitura: `"gate": "file_exists('out/05_veredito.md')"`; `processos/legoloop-canonizar/pipeline.dag.json:34` tem `has_pattern(..., '^\s*[\{\[]')`.
Como interfere: n03 "aprova" mesmo com texto `REPROVADO`; `fechamento_result.json` vazio passa. O anticorpo "peça entregue sem veredito de auditoria" não protege contra veredito negativo.
Como eliminar: exigir `has_pattern('out/05_veredito.md','VEREDITO: APROVADO')` no pai; `has_pattern` do JSON no n02; `output.schema` com `schemas/fechamento-peca.v1.json`.

### G06 • ALTO • Colisão de nomes de artefato entre irmãs e `out/` obsoleto

O gap encontrado: `out/fechamento_result.json` e `out/05_veredito.md` são os mesmos nomes usados por `fabricar-apps` e `fabricar-processos`. O diretório `out/` do repositório já guarda um `fechamento_result.json` antigo.
Onde está: `pipeline.dag.json` nós n02 e n03; `out/`.
Evidência real: `ls out/fechamento_result.json` (existe, descreve outro alvo, conforme o relatório irmão `analise_legoloop-fabricar-apps.md` G11).
Como interfere: um gate `file_exists` passa com arquivo de execução anterior; a cadeia pode misturar resultados de peças, apps e processos.
Como eliminar: namespace `out/${RUN_ID}/pecas/...`, gate com `has_pattern` do `slug`, limpeza do `out/` na partida.

### G07 • MÉDIO • Timeouts abaixo da soma dos filhos

O gap encontrado: n01 600 s (1 skill, 600 s no filho: igual, sem folga), n02 900 s (2 nós), n03 900 s (5 nós).
Onde está: `timeout_sec` do pai; `timeout_sec` dos nós do `auditoria-atomica` (soma por leitura do DAG).
Evidência real: `grep -n timeout_sec processos/legoloop-auditoria-atomica/pipeline.dag.json` (5 nós); `grep -n timeout_sec processos/legoloop-canonizar/pipeline.dag.json` (2 nós). O sub-runner herda o `ctx` do pai (`subloop.go:34`).
Como interfere: o pai cancela o filho no meio de uma skill, sem resultado parcial (e G03 apaga o rastro).
Como eliminar: `timeout_pai >= soma(timeout_filho) * 1,2`, e teste de contrato nos nós `subprocesso` (ver M01).

### G08 • MÉDIO • A SKILL declara `consumes: Artifact:Plan`, mas o processo não fabrica a partir do PLAN

O gap encontrado: a SKILL promete "plano aprovado em `docs/plans/${DATA}_PLAN_${TEMA}.md` ou especificação da peça única". O filho n01 não lê plano (G02 do relatório `analise_legoloop-fabricar-peca-unica.md`: skill auto-referente).
Onde está: `skills/legoloop-fabricar-pecas/SKILL.md` seção 1 e 2; `legoloop-fabricar-peca-unica`.
Evidência real: leitura da SKILL e do filho; `legoloop-fabricar-peca-unica` não tem `context_in`.
Como interfere: o plano é ignorado de ponta a ponta.
Como eliminar: corrigir G02 e o filho (ver relatório irmão); atualizar a SKILL.

### G09 • MÉDIO • `upstream_signatures` sem hash e com caminho que não existe

O gap encontrado: `plano: docs/plans/${DATA}_PLAN_${TEMA}.md` e `template_peca` são strings, não objetos `{path, sha256}` como em `legoloop-fabricar`.
Onde está: `pipeline.dag.json` `upstream_signatures`.
Evidência real: leitura; `processos/legoloop-fabricar/pipeline.dag.json` usa objeto com `sha256`. `ls docs/plans` só lista planos `2026-10-30_PLAN_MASTER.md` e `2026-11-07_PLAN_CANAL_REDC.md`; não há plano para o tema.
Como interfere: sem hash, nenhuma verificação de integridade; o campo é decorativo.
Como eliminar: usar `{path, sha256}` com hash real calculado na partida e falhar se divergir.

### G10 • MÉDIO • Faltam `anticorpos.json`, `memoria_execucao.json`, manifesto e `.studio.json`

O gap encontrado: a pasta tem 3 arquivos; os processos irmãos mais antigos têm 7 a 13.
Onde está: `processos/legoloop-fabricar-pecas/`; não existe `processos/legoloop-fabricar-pecas.processo.json`.
Evidência real: `ls processos/legoloop-fabricar-pecas` → `ANTICORPOS.md pipeline.dag.json triagem.json`; `ls processos/legoloop-fabricar-pecas.processo.json` → `No such file or directory`.
Como interfere: `ANTICORPOS.md` (a única fonte) não tem a estrutura `anticorpos.json`; o Studio não enxerga o processo pelo manifesto.
Como eliminar: gerar os arquivos com `legoloop fabricar` ou o comando de projeção; teste de completude da pasta.

### G11 • MÉDIO • Triagem e comandos: slash commands inexistentes e nome duplicado

O gap encontrado: a triagem cita `/legoloop-fabricar-pecas-fabricar`, `-canonizar`, `-auditar`. A pasta de comandos tem só `legoloop-legoloop-fabricar-pecas.md`.
Onde está: `triagem.json` (`slash_command`); `skills/legoloop-fabricar-pecas/comandos/`.
Evidência real: `ls skills/legoloop-fabricar-pecas/comandos` → `legoloop-legoloop-fabricar-pecas.md`. A triagem também cita o CLI `legoloop fabricar-pecas`, que não é subcomando (o comando é `legoloop exec <processo>`).
Como interfere: o roteador sugere comandos que não existem.
Como eliminar: criar os 3 comandos ou remover da triagem; renomear o arquivo de comando.

### G12 • BAIXO • Roteamento `via 9router` em nós que não usam modelo

O gap encontrado: os três nós `subprocesso` têm `routing` com `sonnet/opus` e `via 9router`.
Onde está: `pipeline.dag.json` `routing`.
Evidência real: `runSubloop` (`subloop.go:17-43`) não chama `o.routes(...)`; o roteamento só vale em `runSkill` (`orchestrix.go`).
Como interfere: ruído e falsa expectativa de custo/chave.
Como eliminar: trocar por `routing: {mode: manual, model: none}` e mover a escolha para os nós `skill` do filho.

### G13 • BAIXO • O teste de contrato cobre só existência e ciclos

O gap encontrado: `TestCadeiaFabricacaoDAGsCompostosValidos` confere `refs`, triagem e `name:` da SKILL.
Onde está: `internal/artefato/cadeia_fabricacao_test.go:13-47`.
Evidência real: leitura das funções `validarProcessoComposto`, `validarSkillDoProcesso` (verificam frontmatter e triagem); nenhum teste confere `inputs`, `sub_artifact` nem timeouts.
Como interfere: G01 e G02 passam no teste e no `validate`.
Como eliminar: ver M01.

## 3. Melhorias e sugestões

### M01 • Verificador de contrato pai→filho no `legoloop validate`
Qual é a melhoria/sugestão: para cada nó `subprocesso`, conferir `inputs` ⊇ `context_in` do filho, artefato final igual, timeout ≥ soma e variáveis declaradas.
Onde deve ser implementada: `internal/dag/contratos.go` (novo) e `internal/cli/validate`.
Como vai interferir: pega G01, G02, G07 antes de rodar; hoje `validate` dá ✓.
Plano: 1. carregar filho por `studiodoc.Store`; 2. checar cada regra; 3. teste em `cadeia_fabricacao_test.go`; 4. `go test ./internal/dag ./internal/artefato`.

### M02 • Teste de ponta a ponta com executor fake
Qual é a melhoria/sugestão: rodar n01→n03 com executor fake e afirmar entradas e artefato final.
Onde deve ser implementada: `internal/orchestrix/subloop_artefato_test.go` (helper existente).
Como vai interferir: prova G01 e G02 e cumpre `tdd_enforced: true`.
Plano: 1. executor fake por nó; 2. afirmar arquivo na pasta estéril; 3. afirmar artefato no pai.

### M03 • Veredito estruturado com schema
Qual é a melhoria/sugestão: `veredito.v1.json` com `{slug, veredito, evidencias[]}`.
Onde deve ser implementada: `schemas/` e `output.schema` no n03.
Como vai interferir: troca gate de 30 palavras por regra binária.
Plano: 1. criar schema; 2. apontar nó; 3. teste com veredito REPROVADO.

### M04 • Absorver `fabricar-peca-unica` como nó do pai
Qual é a melhoria/sugestão: o filho tem 1 nó e custa 1 sub-loop estéril.
Onde deve ser implementada: `pipeline.dag.json` n01.
Como vai interferir: menos camadas; ver `analise_legoloop-fabricar-peca-unica.md` M03.
Plano: 1. mover nó; 2. ajustar teste; 3. validar.

## 4. Hipóteses a verificar

H1: n02 falha com `arquivo fantasma` (G01). Provar com executor fake no helper de `subloop_artefato_test.go`, sem `inputs`.
H2: o `Consumes` do catálogo para `legoloop-piece-upgrader` é `Artifact:...` (descartado). Provar com `go test` que imprime `DerivePorts`.
H3: o `.processo.json` ausente impede listagem no Studio. Provar com `legoloop list`.
H4: um `out/` limpo muda o resultado de G06. Provar rodando em pasta vazia.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | canonizar falha na partida (template ausente) | pipeline.dag.json n02; subloop.go:127-158 |
| G02 | CRÍTICO | `context_in` não move dados pai→filho | pipeline.dag.json |
| G03 | ALTO | evidência dos filhos apagada | subloop.go:26 |
| G04 | ALTO | `max_attempts` ignorado | retry.go:11 |
| G05 | ALTO | gates só `file_exists` | pipeline.dag.json |
| G06 | ALTO | colisão de nomes em `out/` | pipeline.dag.json |
| G07 | MÉDIO | timeouts abaixo da soma | pipeline.dag.json |
| G08 | MÉDIO | SKILL promete PLAN que não é usado | SKILL.md |
| G09 | MÉDIO | `upstream_signatures` sem hash | pipeline.dag.json |
| G10 | MÉDIO | faltam 4 arquivos da pasta | processos/legoloop-fabricar-pecas/ |
| G11 | MÉDIO | slash commands inexistentes | triagem.json |
| G12 | BAIXO | roteamento inútil | pipeline.dag.json |
| G13 | BAIXO | teste de contrato raso | cadeia_fabricacao_test.go |

Contagem: CRÍTICO 2 • ALTO 4 • MÉDIO 5 • BAIXO 2 • Melhorias 4.
