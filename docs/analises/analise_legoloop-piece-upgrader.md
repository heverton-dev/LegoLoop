# Análise • processo `legoloop-piece-upgrader`

Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido: `processos/legoloop-piece-upgrader/` (`pipeline.dag.json`, `triagem.json`, `ANTICORPOS.md`; não existem `anticorpos.json`, `memoria_execucao.json`, `.processo.json`, `.studio.json`), `skills/legoloop-piece-upgrader/SKILL.md` (inteira), `comandos/legoloop-legoloop-piece-upgrader.md` (nome).
Lido do código: `internal/cli/upgrade.go` (1-138), `internal/cli/upgrade_test.go`, `internal/orchestrix/backends.go` (`runScript`, `expandArgs`), `internal/dag/provenance.go`, `internal/orchestrix/subloop.go`, `processos/legoloop-canonizar/pipeline.dag.json` (que chama este processo).
Comandos executados (leitura): `bin/legoloop.exe validate processos/legoloop-piece-upgrader/pipeline.dag.json` (✓ 3 nós válidos), `bin/legoloop.exe upgrade skills/legoloop-fabricar-peca-unica/SKILL.md --diagnose --json`, `... --apply --json`, `bin/legoloop.exe upgrade "" --diagnose --json`, `ls`, `grep`.
Limite: o nó n02 (skill) não foi executado (LLM). `upgrade` roda só em leitura (`reputation.ScoreFile`), por isso foi seguro chamá-lo como evidência.

## 1. Como o processo funciona hoje (resumo)

Três nós sequenciais. n01 `script` `legoloop upgrade $ALVO --diagnose --json` → `out/01_diagnostico_upgrade.json` (gate `exit_code == 0`). n02 `skill` `skills/legoloop-piece-upgrader` → `out/02_peca_elevada.md`. n03 `script` `legoloop upgrade $ALVO --apply --json` → `out/upgrade_result.json` (gate `file_exists && exit_code == 0`).
É o n01 do processo `legoloop-canonizar`, usado por `fabricar-pecas`, `fabricar-processos` e `fabricar-apps`. O motor do `upgrade` calcula uma nota de 0 a 1 por heurística de texto (`reputation.ScoreFile`); Ouro = nota ≥ 0,85 (`upgrade.go:16`).

## 2. Gaps, erros, bugs e defeitos

### G01 • CRÍTICO • O gate final `exit_code == 0` nunca reprova: `upgrade --apply --json` sai com 0 mesmo abaixo do Padrão Ouro

O gap encontrado: em `reportUpgrade`, o ramo `case f.asJSON` vem antes de `--apply` e imprime o JSON com `return 0`. O n03 chama `--apply --json`, então o código de saída é sempre 0.
Onde está: `internal/cli/upgrade.go:67-83` (`reportUpgrade`: `case f.asJSON:` ... `return 0`); `processos/legoloop-piece-upgrader/pipeline.dag.json` nó `n03_aplicar_gate` (`command` e gate).
Evidência real: `bin/legoloop.exe upgrade skills/legoloop-fabricar-peca-unica/SKILL.md --apply --json` → `apply_exit=0` com `"is_gold": false`, `"total_score": 0.68`, `"tier": "prata"`. Sem `--json` o mesmo comando devolve 1 (`upgrade.go:101-104` `reportUpgradeApply`). `internal/cli/upgrade_test.go:36` e `:67` testam `--apply` sem `--json`; nenhum teste cobre `--apply --json`.
Como interfere no resultado final: o "gate Padrão Ouro" aprova qualquer peça. O `legoloop-canonizar` e as 3 cadeias de fabricação recebem `upgrade_result.json` com `is_gold: false` e seguem. O anticorpo do processo ("elevarção declarada sem nota mecânica comprovada") fica sem efeito.
Como eliminar:
1. Em `internal/cli/upgrade.go`, fazer `--apply` ter prioridade: `if f.apply && rating.TotalScore < goldScore { ...; return 1 }`, mesmo com `--json` (imprime o JSON e sai com 1).
2. Teste novo em `upgrade_test.go`: `[]string{"upgrade", anemicSkill, "--apply", "--json"}` espera `code == 1` e `is_gold == false`.
3. Em `pipeline.dag.json` n03, gate `exit_code == 0 && has_pattern('out/upgrade_result.json','"is_gold": true')`.
4. Verificação: `go test ./internal/cli -run Upgrade` e o comando acima, esperando exit 1.

### G02 • CRÍTICO • A peça elevada pelo n02 nunca chega ao arquivo que o n03 mede

O gap encontrado: o n02 grava `out/02_peca_elevada.md` (cópia em markdown). O n03 mede `$ALVO`, o arquivo original. Nenhum nó grava a peça elevada sobre `$ALVO`. O n03 não lê `out/02_peca_elevada.md`: o comando só cita `$ALVO`.
Onde está: `pipeline.dag.json` nós `n02_elevar_peca` (`output.artifact`) e `n03_aplicar_gate` (`command`, `context_in`).
Evidência real: n03 `command: ["legoloop","upgrade","$ALVO","--apply","--json"]`; `context_in: ["out/02_peca_elevada.md"]` declara a dependência, mas `expandArgs` (`backends.go`) só troca variáveis e o motor não usa `context_in` para montar argumentos. `internal/cli/upgrade.go:41` mede `targetPath` com `reputation.ScoreFile(targetPath)`.
Como interfere: mesmo com G01 corrigido, o n03 mediria a peça antiga e reprovaria sempre (ou, com G01, aprovaria sem relação com o trabalho do n02). A elevada fica solta no `out/` e some se for sub-loop (ver G05).
Como eliminar:
1. Passar o arquivo elevado a n03: `command: ["legoloop","upgrade","out/02_peca_elevada.md","--apply","--json"]`.
2. Acrescentar nó `n04_gravar_peca` (script com `write_boundary` ao alvo, após `stop_gate`) que copia `out/02_peca_elevada.md` sobre `$ALVO` com backup.
3. Teste fake: n02 grava peca Ouro, n03 mede a elevada e devolve exit 0.
4. Verificação: `legoloop upgrade out/02_peca_elevada.md --apply` após a execução.

### G03 • CRÍTICO • A variável `$ALVO` não é declarada e vazia vira erro tardio; no sub-loop o arquivo não existe

O gap encontrado: os dois scripts usam `$ALVO`, sem declaração. `expandArgs` troca variável ausente por texto vazio, e o `legoloop upgrade ""` recusa.
Onde está: `pipeline.dag.json` nós n01 e n03 (`command`); `internal/orchestrix/backends.go` `expandArgs`; `internal/cli/upgrade.go:34-38`.
Evidência real: `bin/legoloop.exe upgrade "" --diagnose --json` → `erro: informe o caminho do arquivo da peça (ex: legoloop upgrade path/to/SKILL.md)`. `grep -rn '"ALVO"' internal --include=*.go` não acha definição. `processos/legoloop-canonizar/pipeline.dag.json` n01 chama este processo como `subprocesso` sem `inputs` com a peça (ver `analise_legoloop-fabricar-pecas.md` G01 e G02); na pasta estéril a peça não existe, e `reputation.ScoreFile` devolve erro (exit 1, `upgrade.go:43-46`).
Como interfere: sem `--var ALVO=...`, n01 falha com exit 2. Como filho do `canonizar`, o `$ALVO` relativo não existe na pasta estéril; o n01 falha com exit 1. O processo só funciona se alguém passa caminho absoluto por `--var`.
Como eliminar:
1. Declarar `ALVO` como variável obrigatória do DAG e fazer `legoloop exec` recusar na partida sem ela.
2. Em `expandArgs`, tratar variável vazia/ausente como erro (`a variável $ALVO não tem valor`).
3. No pai, copiar a peça por `inputs: {"alvo": "<caminho>"}` e usar o caminho relativo copiado.
4. Teste: partida sem `ALVO` retorna erro antes do n01.

### G04 • ALTO • A SKILL exige Tríade, 3 Stop-Gates humanos e entrevista; o DAG tem 3 nós e nenhum Stop-Gate

O gap encontrado: a SKILL descreve 6 etapas (diagnóstico, entrevista socrática, INTENT, SPEC, PLAN e ROUTE, build) e Stop-Gates 01-03. O DAG tem diagnóstico, reescrita e `--apply`.
Onde está: `SKILL.md` seção 1 (Mermaid) e seção 3 regra 1 ("Zero Shortcuts"); `pipeline.dag.json`.
Evidência real: `grep -c stop_gate processos/legoloop-piece-upgrader/pipeline.dag.json` → 0; nenhum nó grava `docs/intents/..._INTENT_UPGRADE_*.md`.
Como interfere: a regra inviolável "nunca pular da diagnose para o código" é violada pelo próprio DAG. O n02 reescreve a peça direto do diagnóstico, sem entrevista nem aprovação. Em sub-loop (canonização), o fluxo também não tem prompter.
Como eliminar: decidir se o DAG é o fluxo curto (e reescrever a SKILL com a verdade) ou se tem os nós da SKILL; no segundo caso, acrescentar nós `entrevista` (skill), `sg_intencao`, `sg_spec`, `sg_rota` (stop_gates) antes do n02; teste de contrato SKILL × DAG.

### G05 • ALTO • Gates fracos: n02 aprova com `file_exists`; JSON de n01 aprova com exit 0

O gap encontrado: o n02 só exige `file_exists('out/02_peca_elevada.md')`; o n01 e o n03 gravam o stdout do comando como artefato.
Onde está: `pipeline.dag.json` nós n01, n02, n03 (`gate`).
Evidência real: `backends.go:261-262` grava o stdout em `output.artifact` quando o arquivo não existe. O n03 produz `out/upgrade_result.json` com o mesmo formato do n01 (`target`, `rating`, `gaps`, `is_gold`, `actionable`).
Como interfere: um arquivo vazio ou um texto "TODO" passa no n02; n01 e n03 não diferem (não há antes/depois).
Como eliminar: gate do n02 com `word_count >= 100 && !has_pattern('TODO|\{\{')` e uso de `no_stubs`; n03 com `is_gold: true` (G01); gravar `delta` (nota antes/depois) em `out/upgrade_result.json`.

### G06 • ALTO • Evidência de execução apagada quando roda como filho; o `upgrade_result.json` real no repositório é de outra peça

O gap encontrado: ao rodar via `canonizar`, o sub-loop apaga a pasta e grava só `out/upgrade_result.json`. O `out/upgrade_result.json` hoje presente no repositório descreve `skills/legoloop-matriz/SKILL.md`.
Onde está: `internal/orchestrix/subloop.go:26`; `out/upgrade_result.json`.
Evidência real: `grep -n RemoveAll internal/orchestrix/subloop.go` → linha 26; o relatório `analise_legoloop-fabricar-apps.md` G06 registrou `"target": "skills/legoloop-matriz/SKILL.md"` em `out/upgrade_result.json`.
Como interfere: um gate `file_exists` aprova com resultado de peça antiga; a fatura do diagnóstico e da peça elevada some.
Como eliminar: `retain_artifacts` no motor; gate com `has_pattern('"target": "'+$ALVO)`; namespace `out/${RUN_ID}/`.

### G07 • MÉDIO • `limits.max_attempts` ignorado e n02 repete a LLM

O gap encontrado: n01 e n03 declaram `max_attempts: 2`; n02 declara 3. O motor repete 2 vezes em todos.
Onde está: `pipeline.dag.json` `limits`; `internal/runner/retry.go:11`.
Evidência real: `const MaxNodeRetries = 2`.
Como interfere: o n02 declara 3 e executa 2; n01 e n03 (determinísticos) repetem sem necessidade quando falham por erro permanente (G03).
Como eliminar: `ExecuteWithAndon` ler `Limits.MaxAttempts`; marcar erro de argumento como `permanent`.

### G08 • MÉDIO • `ANTICORPOS.md` genérico; faltam `anticorpos.json`, `memoria_execucao.json` e manifesto

O gap encontrado: 1 regra do pacote `internal/studiodoc` (que o processo não altera) e nenhum registro do bug G01 (que a própria regra pretende evitar).
Onde está: `processos/legoloop-piece-upgrader/`.
Evidência real: `ls processos/legoloop-piece-upgrader` → `ANTICORPOS.md pipeline.dag.json triagem.json`; a regra diz "exigir diagnóstico e aprovação mecânica ... antes de emitir out/upgrade_result.json", mas G01 mostra que a aprovação não é mecânica.
Como interfere: o banco afirma uma proteção que não existe; o motor injeta esse texto no prompt do n02.
Como eliminar: gerar `anticorpos.json`; reescrever o antídoto com o fix real (`--apply` prioriza o código de saída).

### G09 • MÉDIO • Nomes de comandos e triagem divergem do que existe

O gap encontrado: a triagem cita `/legoloop-upgrade-diagnostico`, `-elevar`, `-aplicar`, mais `legoloop upgrade` e `/legoloop-upgrade`. A SKILL lista 5 comandos (`/legoloop-upgrade`, `/upgrade-piece`, `/elevar-peca`, `/upgrade`, `/aidd-piece-upgrader`). A pasta `comandos/` tem só `legoloop-legoloop-piece-upgrader.md`.
Onde está: `triagem.json`; `SKILL.md` (frontmatter `commands`); `skills/legoloop-piece-upgrader/comandos/`.
Evidência real: `ls skills/legoloop-piece-upgrader/comandos` → `legoloop-legoloop-piece-upgrader.md`.
Como interfere: os slashes `-diagnostico/-elevar/-aplicar` não existem; os 5 aliases da SKILL não têm arquivo.
Como eliminar: criar os arquivos ou remover da triagem e do frontmatter; renomear o arquivo duplicado.

### G10 • MÉDIO • `docs/templates` correto mas o DAG só cita `TEMPLATE_PIECE_UNIT.json`; a SKILL cita um template por tipo

O gap encontrado: a SKILL lista `TEMPLATE_PIECE_SKILL.md`, `_SCRIPT.ps1`, `_HOOK.json`, `_MCP.json`, `_GATE.json`. O DAG só declara `docs/templates/TEMPLATE_PIECE_UNIT.json` em `context_in`.
Onde está: `pipeline.dag.json` n01 e n02 (`context_in`); `SKILL.md` Passo 5.
Evidência real: `ls docs/templates | grep PIECE` → 11 templates, entre eles `TEMPLATE_PIECE_SKILL.md`, `TEMPLATE_PIECE_SCRIPT.ps1`, `TEMPLATE_PIECE_HOOK.json`, `TEMPLATE_PIECE_MCP.json`, `TEMPLATE_PIECE_GATE.json`, `TEMPLATE_PIECE_PROCESSO.json`, `TEMPLATE_PIECE_UNIT.json`.
Como interfere: o n02 recebe o template de unidade para qualquer tipo de peça; reescrever uma skill com template de "unit" desvia do Padrão Ouro de skill (o `upgrade` mede `templateHint`, `upgrade.go:123-138`).
Como eliminar: um nó script que escolha o template por extensão do `$ALVO` (reaproveitar `templateHint`) e grave `out/00_template.txt`; o n02 lê esse arquivo.

### G11 • BAIXO • `upstream_signatures` sem hash; roteamento `9router` no n02

O gap encontrado: `template_peca` e `skill` são strings de caminho; n02 usa `sonnet` via `9router`.
Onde está: `pipeline.dag.json`.
Evidência real: leitura.
Como interfere: sem prova de integridade do template e da SKILL; custo de n02 sem cache.
Como eliminar: `{path, sha256}`; conferir `legoloop doctor`.

## 3. Melhorias e sugestões

### M01 • `upgrade --apply` retornar o código de saída correto em todos os formatos
Qual é a melhoria/sugestão: uma só função decide o código; o formato só muda a impressão.
Onde deve ser implementada: `internal/cli/upgrade.go` (`reportUpgrade`).
Como vai interferir: corrige G01 em todos os processos que dependem do gate.
Plano: 1. calcular `exit` antes do `switch`; 2. imprimir JSON ou texto; 3. teste `--apply --json` anemica → 1; 4. `go test ./internal/cli`.

### M02 • Registrar o delta de nota (antes/depois) no resultado
Qual é a melhoria/sugestão: `upgrade_result.json` com `antes`, `depois`, `delta`, `dimensoes`.
Onde deve ser implementada: n01 grava `out/01_*.json`; n03 lê e consolida (novo nó script) ou `upgrade --apply --baseline out/01_diagnostico_upgrade.json`.
Como vai interferir: prova a elevacão; hoje n01 e n03 produzem saídas parecidas.
Plano: 1. flag `--baseline`; 2. calcular delta; 3. teste.

### M03 • Parametrizar o alvo (peça, processo, app) para o `canonizar`
Qual é a melhoria/sugestão: `legoloop-canonizar` chama este processo para peças, processos e apps; o `upgrade` só mede arquivo.
Onde deve ser implementada: `internal/cli/upgrade.go` (modo `--alvo processo|app`) e `canonizar`.
Como vai interferir: ver `analise_legoloop-fabricar-apps.md` G06.
Plano: 1. definir critérios por alvo; 2. flag; 3. teste.

### M04 • Teste de contrato DAG × SKILL × CLI
Qual é a melhoria/sugestão: um teste que carrega o DAG e confere que cada `command` de nó `script` roda com os argumentos declarados.
Onde deve ser implementada: `internal/artefato/cadeia_fabricacao_test.go` (`validarProcessoBase` já existe para este processo).
Como vai interferir: pega G01, G03 e G09 antes de usar.
Plano: 1. rodar `RunUpgrade` com os args do DAG sobre uma peça de fixture; 2. conferir código de saída.

## 4. Hipóteses a verificar

H1: o n02 grava mesmo `out/02_peca_elevada.md` sem tocar `$ALVO`. Provar executando o nó com executor fake e inspecionando a árvore.
H2: o motor trata `exit_code` do n03 como 0 com `--json`. Provar com `legoloop exec` e peça anêmica; o gate já foi provado pela chamada isolada ao CLI (`apply_exit=0`).
H3: ao rodar via `canonizar`, o n01 falha por `$ALVO` relativo. Provar com executor fake no helper de `subloop_artefato_test.go`.
H4: `reputation.ScoreFile` dá nota alta a texto que só cita as palavras-chave do rigor (nota por heurística). Provar com um arquivo de teste artificial no diretório temporário.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | `--apply --json` sai com 0 abaixo do Ouro | internal/cli/upgrade.go:67-83 |
| G02 | CRÍTICO | peça elevada não chega ao arquivo medido | pipeline.dag.json n02/n03 |
| G03 | CRÍTICO | `$ALVO` indeclarado e ausente no sub-loop | pipeline.dag.json n01/n03 |
| G04 | ALTO | SKILL exige Tríade e Stop-Gates; DAG não tem | SKILL.md; pipeline.dag.json |
| G05 | ALTO | gates fracos, n01 ≈ n03 | pipeline.dag.json |
| G06 | ALTO | evidência apagada; resultado antigo no `out/` | subloop.go:26 |
| G07 | MÉDIO | `max_attempts` ignorado | retry.go:11 |
| G08 | MÉDIO | anticorpo declara proteção inexistente | ANTICORPOS.md |
| G09 | MÉDIO | comandos e triagem inexistentes | triagem.json |
| G10 | MÉDIO | template único para todos os tipos | pipeline.dag.json |
| G11 | BAIXO | assinaturas sem hash | pipeline.dag.json |

Contagem: CRÍTICO 3 • ALTO 3 • MÉDIO 4 • BAIXO 1 • Melhorias 4.
