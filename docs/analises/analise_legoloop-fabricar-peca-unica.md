# Análise • processo `legoloop-fabricar-peca-unica`

Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido: todos os 13 arquivos de `processos/legoloop-fabricar-peca-unica/` (`pipeline.dag.json`, `legoloop-fabricar-peca-unica.studio.json`, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`, `swarm.plan.json` e os 4 `.legoloop-bak`), `processos/legoloop-fabricar-peca-unica.processo.json`, `skills/legoloop-fabricar-peca-unica/SKILL.md` e `comandos/legoloop-legoloop-fabricar-peca-unica.md`.
Lido do motor: `internal/fabricar/peca_unica.go` (gerador do processo), `internal/dag/executor.go`, `internal/plangen/route.go`, `internal/artefato/cadeia_fabricacao_test.go:19`, `internal/cli/validate_triagem_test.go`.
Comandos executados (leitura): `bin/legoloop.exe validate processos/legoloop-fabricar-peca-unica/pipeline.dag.json` (✓ 1 nó válido), `diff` entre cada arquivo e o seu `.legoloop-bak`, `ls docs/dags/...`, `grep`, `git ls-files`.
Limite: o processo não foi executado (nó `skill` chama LLM). O que depende de execução está em "Hipóteses".

## 1. Como o processo funciona hoje (resumo)

O DAG tem 1 nó: `e01` tipo `skill`, `ref: skills/legoloop-fabricar-peca-unica`, artefato `out/01_processo.md`, gate `file_exists && word_count >= 30 && !has_pattern('\{\{')`.
O processo é GERADO por `legoloop fabricar --peca <tipo>` (`internal/fabricar/peca_unica.go`, `ProcessoPeca`). Esse gerador cria 1 etapa do tipo da peça e troca a triagem por um `swarm.plan.json` (`ajustarPeca`).
O processo é usado como filho do `legoloop-fabricar-pecas` (`internal/artefato/cadeia_fabricacao_test.go:19`; `processos/legoloop-fabricar-pecas/pipeline.dag.json`).

## 2. Gaps, erros, bugs e defeitos

### G01 • CRÍTICO • O nó e01 é uma skill que referencia a si mesma e o artefato não tem conteúdo definido

O gap encontrado: `e01` roda a skill `legoloop-fabricar-peca-unica`, e o passo 2 dessa skill manda "aplique a skill `legoloop-fabricar-peca-unica`" para produzir `out/01_processo.md`. A skill não diz o que escrever em `out/01_processo.md`, nem como fabricar a peça. Ela não menciona `legoloop fabricar --peca`.
Onde está: `skills/legoloop-fabricar-peca-unica/SKILL.md` (Procedimento, passo 2); `pipeline.dag.json` nó `e01` (`ref`).
Evidência real: `grep -n 'fabricar --peca' skills/legoloop-fabricar-peca-unica/SKILL.md` não acha nada. A descrição promete "Fabricar uma peça única ... refinar com --adicionar e compor com --depende". Nenhuma dessas flags aparece no DAG nem na SKILL. `internal/fabricar/peca_unica.go` só gera a peça; ele não é chamado pelo nó.
Como interfere no resultado final: o LLM escreve um texto qualquer com 30 palavras e o gate passa. Nenhuma peça (script, skill, gate, hook, mcp, processo) é fabricada. O processo existe para entregar uma peça, e entrega um markdown.
Como eliminar:
1. Trocar `e01` para um nó `script` com `command: ["legoloop","fabricar","$NOME","--peca","$TIPO","--yes","--entrevista","$SESSAO"]`, ou manter a skill, mas escrever na SKILL o procedimento real (`legoloop fabricar --peca`, `--adicionar`, `--depende`).
2. Gate novo: `file_exists('processos/legoloop-$NOME/pipeline.dag.json')` e `has_pattern('out/01_processo.md','legoloop validate')`.
3. Verificação: `bin/legoloop.exe fabricar --help` lista as flags; `legoloop validate` no DAG gerado; teste em `internal/fabricar/peca_unica_test.go`.

### G02 • ALTO • O processo não recebe nem declara nenhuma entrada (nome, tipo, objetivo)

O gap encontrado: o nó não tem `context_in`, `inputs` nem variáveis. O manifesto declara `consome: null`.
Onde está: `pipeline.dag.json` nó `e01`; `processos/legoloop-fabricar-peca-unica.processo.json` (`"consome": null`, `"depende": null`).
Evidência real: leitura dos dois arquivos; `internal/fabricar/peca_unica.go` `ProcessoPeca` monta `processo.Etapa{... Produz: art, Gate: g}` sem `Consome`.
Como interfere: quem chama o processo (`fabricar-pecas`) não tem como passar o nome ou o tipo da peça. A skill não sabe qual peça fabricar.
Como eliminar:
1. Declarar variáveis `NOME` e `TIPO` e usá-las em `context_in`/`command`.
2. Atualizar o gerador (`ProcessoPeca`) para preencher `Consome`.
3. Verificação: `go test ./internal/fabricar -run PecaUnica`.

### G03 • ALTO • O processo viola a regra do próprio gerador: tem `triagem.json` em vez de só `swarm.plan.json`

O gap encontrado: `ajustarPeca` remove a triagem de peça única ("a triagem roteia pedidos entre vários nós e uma peça só tem um"). Esta pasta tem `triagem.json` E `swarm.plan.json`.
Onde está: `processos/legoloop-fabricar-peca-unica/triagem.json`; `internal/fabricar/peca_unica.go:58-71`.
Evidência real: `ls processos/legoloop-fabricar-peca-unica` lista `triagem.json` e `swarm.plan.json`. A triagem tem 1 etapa `e01` com `palavras_chave: ["e01"]` e `artefatos_ativos: null`.
Como interfere: ruído: o roteador de triagem pode casar `e01` como palavra-chave. O estado do processo não segue o contrato que o código declara.
Como eliminar:
1. Remover `triagem.json` desta pasta (ou ajustar o gerador para criar uma triagem mínima, e a regra do `validate` aceitar 1 nó).
2. Teste: "processo de peça única não tem triagem.json".
3. Verificação: `ls`.

### G04 • ALTO • O SKILL manda parar no stop-gate humano; o DAG não tem stop-gate

O gap encontrado: o passo 3 da SKILL diz "Pare no Stop-Gate humano antes de qualquer gravação definitiva" e o checklist exige "Stop-Gate humano aprovado formalmente". O DAG tem só `e01` do tipo `skill`.
Onde está: `SKILL.md` passo 3 e seção 4; `pipeline.dag.json`.
Evidência real: `grep -c stop_gate processos/legoloop-fabricar-peca-unica/pipeline.dag.json` → 0.
Como interfere: a regra de segurança é texto; nenhum mecanismo a faz valer. Se a skill gravar a peça, nada barra.
Como eliminar:
1. Acrescentar o nó `e02` tipo `stop_gate` após `e01`, com gate `prompt('Aprovar a gravação da peça?')`.
2. Mover a gravação para um nó `e03` script depois do gate.
3. Verificação: `legoloop validate` e teste de ordem.

### G05 • MÉDIO • Procedimento da SKILL valida outro DAG, não o do processo

O gap encontrado: o passo 1 e a seção 3 mandam `legoloop validate docs/dags/2026-11-15_DAG_FABRICAR_PECA_UNICA.json`.
Onde está: `SKILL.md` passo 1 e seção 3.
Evidência real: `ls docs/dags/2026-11-15_DAG_FABRICAR_PECA_UNICA.json` existe; o arquivo tem o mesmo conteúdo do `pipeline.dag.json` (cabeçalho id/name/description iguais). São duas cópias do mesmo DAG, sem vínculo.
Como interfere: a validação aprova a cópia em `docs/dags`, não o DAG que o motor executa. Se divergirem, a SKILL aprova o arquivo errado.
Como eliminar:
1. Trocar o comando por `legoloop validate processos/legoloop-fabricar-peca-unica/pipeline.dag.json`.
2. Teste: o caminho citado na SKILL existe e é o DAG executado.

### G06 • MÉDIO • Tipo do nó diverge entre manifesto e DAG

O gap encontrado: o manifesto diz `"tipo": "processo"` e o DAG diz `"type": "skill"`. O manifesto também diz `natureza: "qualquer"`, enquanto o DAG diz `nature: "micro"` (campo diferente, mas sem tradução explícita).
Onde está: `processos/legoloop-fabricar-peca-unica.processo.json` etapa `e01`; `pipeline.dag.json` nó `e01`.
Evidência real: leitura dos dois arquivos; `internal/fabricar/peca_unica.go:21` `TiposPeca` inclui `processo`, e `ProcessoPeca` usa `Tipo: tipo`.
Como interfere: a mesma etapa tem dois tipos. O Studio e o motor leem coisas diferentes.
Como eliminar: gerar o DAG a partir do manifesto com tradução explícita (`processo` → `skill`) e testar em `peca_unica_test.go`.

### G07 • MÉDIO • Arquivos `.legoloop-bak` versionados e com divergência sem sentido

O gap encontrado: 4 arquivos de backup estão no git. Três diferem do original (`runtime: "powershell"` no backup contra `legoloop` no original; `atualizado_em` diferente).
Onde está: `processos/legoloop-fabricar-peca-unica/*.legoloop-bak`.
Evidência real: `git ls-files processos/legoloop-fabricar-peca-unica` lista os 4 `.legoloop-bak`. `diff pipeline.dag.json pipeline.dag.json.legoloop-bak` → `39c39 < "runtime": "legoloop" --- > "runtime": "powershell"`.
Como interfere: o loader pode ler o backup como processo (extensão termina em `.legoloop-bak`, não `.json`, então provavelmente não, mas ninguém prova); polui o repositório e mostra que `--force` deixa lixo versionado. O `SKILL.md.legoloop-bak` em `skills/` repete o caso.
Como eliminar:
1. `.gitignore` com `*.legoloop-bak` e `git rm --cached` (a pedido do usuário).
2. Fazer `--force` gravar o backup fora da pasta do processo.
3. Verificação: `git ls-files | grep legoloop-bak` vazio.

### G08 • MÉDIO • Slash command e CLI da triagem com nome duplicado e inexistente

O gap encontrado: a triagem cita `/legoloop-legoloop-fabricar-peca-unica` (prefixo duplicado) e `legoloop legoloop-fabricar-peca-unica`, e o slash `/legoloop-fabricar-peca-unica-e01`. Só existe o arquivo `comandos/legoloop-legoloop-fabricar-peca-unica.md`.
Onde está: `triagem.json` (`comandos_cli`, `slash_command`); `skills/.../comandos/`.
Evidência real: `ls skills/legoloop-fabricar-peca-unica/comandos` → `legoloop-legoloop-fabricar-peca-unica.md`; o comando indicado é `legoloop exec legoloop-fabricar-peca-unica`.
Como interfere: o slash `-e01` não existe; o usuário digita um nome com prefixo repetido.
Como eliminar: renomear o comando para `legoloop-fabricar-peca-unica.md`, corrigir a triagem, ou eliminar a triagem (G03).

### G09 • MÉDIO • Anticorpos vazios; memória sem schema de sessão

O gap encontrado: `anticorpos.json` tem `globais: []` e `dominio: []`. `memoria_execucao.json` não tem `schema_version` nem `sessoes`, ao contrário de `legoloop-fabricar/memoria_execucao.json`.
Onde está: os dois arquivos.
Evidência real: leitura (143 bytes cada).
Como interfere: não há proteção contra erros já vistos no gerador de peças; o motor injeta contexto vazio.
Como eliminar: herdar as regras de `internal/fabricar` e `internal/plangen` do `legoloop-fabricar/anticorpos.json` e migrar a memória para `memoria_execucao.v1`.

### G10 • BAIXO • Gate com `word_count >= 30` aprova texto qualquer

O gap encontrado: o gate só exige 30 palavras e ausência de `{{`.
Onde está: `pipeline.dag.json` `output.gate`.
Evidência real: leitura da linha do gate; o gerador usa `processo.GateParaArtefato`, padrão para markdown.
Como interfere: um "relatório" qualquer passa.
Como eliminar: exigir a linha `PECA: <tipo>/<nome>` e `has_pattern` do caminho gravado (junto com G01).

## 3. Melhorias e sugestões

### M01 • Teste de contrato gerador × pasta no cofre
Qual é a melhoria/sugestão: um teste que gere a peça única em pasta temporária e compare com `processos/legoloop-fabricar-peca-unica/`.
Onde deve ser implementada: `internal/fabricar/peca_unica_test.go`.
Como vai interferir: pega G03, G06 e G09.
Plano: 1. chamar `ProcessoPeca`; 2. chamar `ajustarPeca`; 3. comparar nomes de arquivo; 4. `go test ./internal/fabricar`.

### M02 • Entradas por variável e fabricação de verdade
Qual é a melhoria/sugestão: nó `script` que chama `legoloop fabricar --peca`, depois nó `validate`.
Onde deve ser implementada: `pipeline.dag.json` e `ProcessoPeca`.
Como vai interferir: a peça passa a existir de fato.
Plano: 1. definir `NOME`, `TIPO`; 2. nó script; 3. nó validate; 4. teste.

### M03 • Absorver o processo no `legoloop-fabricar-pecas`
Qual é a melhoria/sugestão: o processo tem 1 nó e atua como casca. Avaliar se o filho precisa existir ou se vira nó do pai.
Onde deve ser implementada: `processos/legoloop-fabricar-pecas/pipeline.dag.json`.
Como vai interferir: menos uma pasta, menos um sub-loop estéril por execução (ver relatório de `legoloop-fabricar-pecas`).
Plano: 1. medir uso; 2. mover o nó; 3. ajustar o teste `cadeia_fabricacao_test.go`.

## 4. Hipóteses a verificar

H1: a skill produz mesmo um markdown sem fabricar a peça. Provar rodando `legoloop exec` com executor fake e conferindo se algum arquivo de peça nasce.
H2: o loader ignora `*.legoloop-bak`. Provar com `legoloop list` e `grep legoloop-bak internal/studiodoc/*.go`.
H3: o gate do e01 é satisfeito por texto genérico. Provar com executor fake que grava 30 palavras.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | e01 é skill auto-referente, não fabrica a peça | SKILL.md, pipeline.dag.json |
| G02 | ALTO | sem entradas (nome/tipo) | pipeline.dag.json |
| G03 | ALTO | tem triagem contra a regra do gerador | triagem.json |
| G04 | ALTO | stop-gate só no texto | SKILL.md |
| G05 | MÉDIO | SKILL valida outro DAG | SKILL.md |
| G06 | MÉDIO | tipo manifesto × DAG | .processo.json |
| G07 | MÉDIO | `.legoloop-bak` versionados | pasta do processo |
| G08 | MÉDIO | slash commands com nome duplicado | triagem.json |
| G09 | MÉDIO | anticorpos vazios, memória sem schema | anticorpos.json |
| G10 | BAIXO | gate fraco | pipeline.dag.json |

Contagem: CRÍTICO 1 • ALTO 3 • MÉDIO 5 • BAIXO 1 • Melhorias 3.
