# Análise • processo `legoloop-auditoria-atomica`

Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido, linha a linha:

- `processos/legoloop-auditoria-atomica/` inteiro: `pipeline.dag.json`, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`, `legoloop-auditoria-atomica.studio.json`.
- `skills/legoloop-auditoria-atomica/SKILL.md`, `SKILL.md.legoloop-bak` e `comandos/legoloop-legoloop-auditoria-atomica.md`.
- `docs/dags/2026-11-17_DAG_AUDITORIA_ATOMICA.json` e `docs/specs/2026-11-17_SPEC_AUDITORIA_ATOMICA.md` (cópias citadas pela SKILL).
- Motor: `internal/orchestrix/orchestrix.go`, `prompt.go`, `backends.go`, `harness.go`, `internal/runner/retry.go`, `artefatos_vars.go`, `internal/dag/provenance.go`, `internal/artefato/trace.go`, `internal/fabricar/auditoria.go`.

Comandos reais executados (leitura):

- `./bin/legoloop.exe validate processos/legoloop-auditoria-atomica/pipeline.dag.json` → `camada 1: e01_dissecao … camada 5: e05_veredito` (válido, sem ciclos; o `✓` aparece no topo da saída).
- `./bin/legoloop.exe validate docs/dags/2026-11-17_DAG_AUDITORIA_ATOMICA.json` → também válido.
- `diff processos/.../pipeline.dag.json docs/dags/2026-11-17_DAG_AUDITORIA_ATOMICA.json | wc -l` → 286 linhas.
- `cmp` entre `skills/<nome>/SKILL.md` e `~/.aidd/canonical/skills/<nome>/SKILL.md` → IGUAL (o Cofre tem a skill; verificação passou).
- `legoloop exec --help` → não existe a flag `--etapa`.
- `git log --oneline -- processos/legoloop-auditoria-atomica` → `9decf76 chore: sincronizar 312 arquivos do repositório` (um único commit).

Limite honesto: não executei o processo (exige modelo via 9Router/harness e gastaria tokens). Onde a evidência vem do código do motor, o texto diz "por código". O que só a execução prova está na seção 4.

## 1. Como o processo funciona hoje (resumo)

Cinco nós `type: skill`, em cadeia linear, todos com `ref: skills/legoloop-auditoria-atomica` e a mesma rota (`suggested`, sonnet, fallback `code-fast`, `pipeline.dag.json:25-30`).

- e01_dissecao → `out/01_dissecao.md`.
- e02_lacunas (lê e01) → `out/02_lacunas.md`.
- e03_tickets (lê e02) → `out/03_tickets.md`.
- e04_refatoracao (lê e03) → `out/04_refatoracao.md`.
- e05_veredito (lê e04) → `out/05_veredito.md`.

Por código (`prompt.go:30-39`), cada nó vira UM prompt: cabeçalho com o ID do nó, o nome do artefato, o gate, o núcleo inviolável, o texto inteiro do `SKILL.md`, o `context_in` e os `inputs`. O modelo responde só com texto; o motor grava a resposta no artefato (`orchestrix.go` `buildSkillResult` → `writeArtifact`). O gate de cada nó exige arquivo, 30 palavras e ausência de `{{`.

Quem chama: `legoloop exec legoloop-auditoria-atomica` (comando do slash em `comandos/`). A cadeia `legoloop-fabricar-apps` usa este processo como n03 (ver `analise_legoloop-fabricar-apps` do relatório irmão de 2026-12-08).

Existe um motor Go determinístico para o mesmo propósito (`internal/fabricar/auditoria.go`: `Auditar`, `AuditarEGravar`, critérios por tipo de alvo, veredito `APROVADO`/`REPROVADO`, exit 0/1/2). O DAG não o usa (G03).

## 2. Gaps, erros, bugs e defeitos

Severidade:

- CRÍTICO = o processo não entrega ou entrega falso;
- ALTO = entrega com risco real;
- MÉDIO = degrada rastreio e manutenção;
- BAIXO = ruído.

### G01 • CRÍTICO • Nenhum nó recebe o alvo da auditoria

O gap encontrado: o processo audita "qualquer alvo", mas nenhum nó declara de onde vem esse alvo. O e01 não tem `context_in`, nem `inputs`, nem variável.

Onde está: `processos/legoloop-auditoria-atomica/pipeline.dag.json:7-41` (nó `e01_dissecao`, sem `context_in` nem `inputs`); `prompt.go:30-39`.

Evidência real:

- `pipeline.dag.json` linhas 8-41: as únicas chaves do e01 são `context_out`, `isolation`, `output`, `ref`, `routing`, `tooling`, `type` etc. Não há `context_in` nem `inputs`.
- `prompt.go` `buildPrompt` monta o prompt só com `n.ID`, `n.Output.Artifact`, `n.Output.Gate`, o `SKILL.md`, `n.Tooling`, `n.ContextIn` e `n.Inputs`. O nome do nó ("Dissecar o alvo da auditoria") não entra no prompt (`prompt.go:30-39`).
- `SKILL.md:30-42` não diz nada sobre qual é o alvo.

Como interfere no resultado final: o modelo recebe um pedido sem objeto. Ele inventa um alvo ou escreve texto genérico de 30 palavras. O gate passa. O veredito final fica sem relação com o que o operador queria auditar. É um "aprovado por inércia".

Como eliminar, passo a passo:

1. Em `pipeline.dag.json`, e01: acrescentar `"inputs": {"alvo": "var.ALVO", "tipo_alvo": "var.TIPO_ALVO"}` (o motor resolve `var.X` em `prompt.go` `resolveInput`; variável ausente dá erro claro).
2. Em e02..e05, repetir `alvo` em `inputs` para cada etapa enxergar o mesmo alvo.
3. Atualizar `SKILL.md` com a seção "Entradas: ALVO, TIPO_ALVO" e o formato de cada etapa.
4. Verificar: `legoloop exec legoloop-auditoria-atomica --var ALVO=internal/fabricar --var TIPO_ALVO=verbo` e confirmar que `out/01_dissecao.md` cita `internal/fabricar`; sem a variável, o motor deve recusar.

### G02 • CRÍTICO • Os 5 nós recebem o mesmo prompt de skill; a etapa não é distinguida

O gap encontrado: todos os nós usam `ref: skills/legoloop-auditoria-atomica`. O prompt de cada nó traz o `SKILL.md` inteiro, que descreve as 5 etapas juntas. A única diferença entre os prompts é o nome do artefato e o conteúdo do `context_in`.

Onde está: `pipeline.dag.json:24, 68, 112, 156, 200` (mesmo `ref` nos 5 nós); `SKILL.md:30-42`; `prompt.go:30-39`.

Evidência real:

- `grep -n '"ref"' pipeline.dag.json` mostra o mesmo valor nas linhas 24, 68, 112, 156 e 200.
- O `SKILL.md` traz o procedimento das 5 etapas numa lista só (itens 2-6) e não define o conteúdo esperado de nenhuma delas (ex.: o que é "lacuna", formato de "ticket", como o veredito escolhe APROVADO ou REPROVADO).
- O `name` do nó não vai ao prompt, só o ID (`prompt.go:30`).

Como interfere no resultado final: o modelo precisa adivinhar qual etapa executa a partir do ID do nó e do nome do arquivo. O conteúdo de "tickets" e "refatoração" varia por execução e o gate de 30 palavras não detecta a troca de etapa.

Como eliminar, passo a passo:

1. Criar um modelo por etapa em `skills/legoloop-auditoria-atomica/modelos/` (`dissecao.md`, `lacunas.md`, `tickets.md`, `refatoracao.md`, `veredito.md`) com seções obrigatórias.
2. Em cada nó, referenciar o modelo por `tooling.skills` ou como `inputs` literal (`prompt.go` `appendTooling` já injeta `tooling.skill`).
3. Fazer o gate checar os cabeçalhos do modelo (`has_pattern('out/02_lacunas.md','^## Lacunas')`).
4. Verificar: `legoloop validate` e um teste que monta o prompt de cada nó (`buildPrompt`) e confere que os 5 prompts diferem.

### G03 • ALTO • Motor Go determinístico de auditoria existe, está testado e não é chamado pelo processo

O gap encontrado: `internal/fabricar/auditoria.go` já implementa dissecação, critérios binários por tipo de alvo, tickets `TICK-AUD-NN`, veredito e exit code. Nenhum código de produção o chama; só testes.

Onde está: `internal/fabricar/auditoria.go:101` (`Auditar`), `:121` (`AuditarEGravar`), `:408` (`AuditarVerbosEGravar`); chamadores só em `auditoria_test.go:226` e `auditoria_verbos_test.go:42,95,99,126`.

Evidência real:

- `grep -rn "AuditarVerbos\|AuditarEGravar\|RelatorioUniversal" internal --include=*.go` fora de `auditoria.go` devolve só arquivos `_test.go`.
- `./bin/legoloop.exe auditar --help` → `comando desconhecido "auditar"`.
- O DAG usa só nós `skill` (LLM).

Como interfere no resultado final: a auditoria "atômica" do processo é prosa de modelo, sem execução de teste nem hash. O código determinístico, com critério binário real (`go test -count=1`, SHA-256, `exit 0/1/2`), fica sem uso. É duplicidade de lógica e risco de veredito falso.

Como eliminar, passo a passo:

1. Criar o comando `legoloop auditar --tipo T --alvo CAMINHO --saida out/05_veredito.md` em `internal/cli/` que chama `fabricar.AuditarEGravar`.
2. No DAG, trocar e01 (dissecação), e02/e03/e05 por um nó `script` (`legoloop auditar ...`) com gate `exit_code == 0 || exit_code == 1` e artefato do relatório; deixar o modelo só para a sugestão de refatoração (e04).
3. Registrar o comando no `--help` e em `triagem.json`.
4. Verificar: `go test ./internal/fabricar ./internal/cli` e `legoloop auditar --tipo verbo --alvo internal/fabricar`.

### G04 • ALTO • Skill roda sem ferramenta e sem acesso ao repositório, mas o processo pede "inspecionar o alvo"

O gap encontrado: os nós `skill` chamam o modelo em sandbox temporário vazio e sem ferramentas. O modelo não lê arquivo, não roda comando e não vê o alvo, a menos que o conteúdo venha dentro do prompt.

Onde está: `internal/orchestrix/backends.go:178-184` (`claude -p ... --tools "" ... --safe-mode`, `cwd` = `MkdirTemp`); `internal/orchestrix/harness.go:53, 105` (`harness` em sandbox vazio; `ompArgs` usa `--no-tools`).

Evidência real: `backends.go:178-184`: `sandbox, err := os.MkdirTemp("legoloop-orchestrix-*")`, `args := {"-p","--model",model,...,"--tools","",...}`. Para ler arquivos o DAG precisaria de nó `unit_no` (`--allow-unit-no`), que este processo não usa.

Como interfere no resultado final: "dissecar o alvo" e "emitir veredito com evidências" viram texto sem evidência verificável. O leitor não consegue distinguir observação real de invenção.

Como eliminar, passo a passo:

1. Fazer o e01 ser um nó `script` que coleta evidência (listagem, contagem, hash) e grava `out/00_evidencias.json` (reuso de G03).
2. Passar `out/00_evidencias.json` como `context_in` de e02..e05.
3. No gate do veredito exigir citação de pelo menos uma evidência (`has_pattern('out/05_veredito.md','evid')`).
4. Verificar: rodar `legoloop exec` com `--var ALVO=...` e conferir que cada lacuna cita um item de `00_evidencias.json`.

### G05 • ALTO • Gates frouxos: "APROVADO" e "REPROVADO" passam do mesmo jeito

O gap encontrado: todos os gates são `file_exists && word_count >= 30 && !has_pattern('{{')`. Nenhum confere conteúdo semântico. O e05 ("veredito binário") não exige a palavra APROVADO ou REPROVADO.

Onde está: `pipeline.dag.json:22, 66, 110, 154, 198`; `SKILL.md:6`.

Evidência real: linha 198: `"gate": "file_exists('out/05_veredito.md') && word_count('out/05_veredito.md') >= 30 && !has_pattern('out/05_veredito.md', '\\{\\{')"`. Nenhum `has_pattern` busca `APROVADO|REPROVADO`.

Como interfere no resultado final: o processo `fabricar-apps` consome este veredito (n03) com gate só de existência. Uma resposta como "não consegui acessar o alvo, mas parece bom" passa nos dois gates.

Como eliminar, passo a passo:

1. Em e05, gate: `file_exists(...) && has_pattern('out/05_veredito.md','^VEREDITO: (APROVADO|REPROVADO)$')`.
2. Em e02, exigir `has_pattern('out/02_lacunas.md','^- LAC-[0-9]+')` ou o texto "Nenhuma lacuna"; em e03 exigir um ticket por lacuna (`TICK-`).
3. Fazer o veredito REPROVADO terminar com exit diferente de zero (G03) para o pai reagir.
4. Verificar: teste do `gate.Compile` com um veredito sem a linha `VEREDITO:` deve dar falso.

### G06 • MÉDIO • Contrato da skill diverge do artefato real

O gap encontrado: o cabeçalho da SKILL declara `consumes: Artifact:Idea` e `produces: Artifact:Spec`. O processo produz um veredito, não uma Spec, e a entrada real seria o alvo (G01).

Onde está: `skills/legoloop-auditoria-atomica/SKILL.md:4-6`.

Evidência real: `SKILL.md:4-5` (`consumes: Artifact:Idea`, `produces: Artifact:Spec`) versus `SKILL.md:6` (`artifact: out/05_veredito.md`).

Como interfere no resultado final: o roteador semântico (`legoloop route --from Artifact:X --to Artifact:Y`) pode encadear a skill como produtora de Spec para um nó que espera Spec e receber um veredito.

Como eliminar, passo a passo:

1. Escolher tipos de artefato corretos do catálogo (ex.: `consumes: Artifact:Alvo`, `produces: Artifact:Veredito`) em `SKILL.md`.
2. Se o tipo não existir no catálogo de `internal/graph`, criá-lo.
3. Verificar: `legoloop route --from Artifact:Alvo --to Artifact:Veredito`.

### G07 • MÉDIO • Anticorpos vazios e sem regra do domínio

O gap encontrado: banco de anticorpos com zero regra. O motor injeta anticorpos no prompt por `n.Ref`, mas aqui não há nada para injetar.

Onde está: `processos/legoloop-auditoria-atomica/ANTICORPOS.md:4-6` (`total_anticorpos: 0`), `anticorpos.json:1-6` (listas vazias).

Evidência real: `ANTICORPOS.md:16` e `:20`: "Nenhuma regra cadastrada nesta seção.". `orchestrix.go` `prepareSkillPrompt` só injeta se `InjectPreventiveContext` devolver texto.

Como interfere no resultado final: os erros típicos desta auditoria (inventar alvo, aprovar sem evidência, G01 a G05 deste relatório) não têm barreira preventiva.

Como eliminar, passo a passo:

1. Registrar em `anticorpos.json` e `ANTICORPOS.md` as regras: "nunca emitir veredito sem evidência citada", "nunca auditar sem alvo declarado", "nunca aprovar com lacuna aberta".
2. Manter o espelho `.md` alinhado (`total_anticorpos`, `dominio`).
3. Verificar: `grep -c pacote processos/legoloop-auditoria-atomica/ANTICORPOS.md` > 0 e `legoloop validate`.

### G08 • MÉDIO • DAG v1 sem `spec_ref`, sem limites e sem política de retry declarados

O gap encontrado: o DAG usa `$schema ... dag.v1`, sem `spec_ref`, `limits`, `execution_strategy`, `depends_on` no e01 ou `upstream_signatures`. A Spec existe (`docs/specs/2026-11-17_SPEC_AUDITORIA_ATOMICA.md`, com ACs `AC-E01.1…`), mas nenhum nó aponta para ela.

Onde está: `pipeline.dag.json:2`, nós sem `spec_ref`; `internal/artefato/trace.go:39-41`.

Evidência real: `trace.go:39`: `if n.SpecRef == "" { out = append(out, n.ID); continue }` marca o nó como órfão. Além disso, o regex de AC (`trace.go:25`, `AC-[A-Z0-9]+-\d+\.\d+`) não casa com `AC-E01.1` da Spec (falta o segundo hífen), então a rastreabilidade não fecha mesmo se o DAG for corrigido (por código; confirmar na H3).

Como interfere no resultado final: sem elo entre Spec, DAG e teste, ninguém prova que os critérios de aceite foram cobertos.

Como eliminar, passo a passo:

1. Em cada nó, acrescentar `spec_ref` com o AC correspondente.
2. Alinhar o formato do AC na Spec com o regex (`AC-AA-01.1`) ou ajustar o regex em `trace.go`.
3. Verificar: `go test ./internal/artefato` e o comando de rastreio do Cadeia.

### G09 • MÉDIO • Triagem aponta comandos e flags que não existem

O gap encontrado: `triagem.json` lista 5 slash commands e 5 flags `--etapa`. A pasta `comandos/` tem só 1 arquivo, e `legoloop exec` não aceita `--etapa`.

Onde está: `processos/legoloop-auditoria-atomica/triagem.json:14-52` (`flag_cli`, `slash_command`); `skills/legoloop-auditoria-atomica/comandos/`.

Evidência real:

- `ls skills/legoloop-auditoria-atomica/comandos` → só `legoloop-legoloop-auditoria-atomica.md` (prefixo `legoloop-` duplicado).
- `legoloop exec --help` lista as flags `-allow-scripts`, `-var`, `-workdir`, etc., sem `--etapa`.
- `triagem.json:64-66` cita `/legoloop-legoloop-auditoria-atomica` e `legoloop legoloop-auditoria-atomica` (nome duplicado).

Como interfere no resultado final: o roteador de triagem encaminha o pedido para um comando inexistente; o operador não consegue rodar uma etapa isolada.

Como eliminar, passo a passo:

1. Escolher: implementar `--etapa` em `internal/cli/exec` (roda só o nó pedido) ou remover `flag_cli`/`slash_command` da triagem.
2. Corrigir o nome duplicado `legoloop-legoloop-` no comando e na triagem.
3. Verificar: teste que cada `slash_command` da triagem tem arquivo em `comandos/` e cada `flag_cli` é aceita pelo `exec`.

### G10 • MÉDIO • SKILL promete Stop-Gate humano que o DAG não tem; referência a DAG duplicado

O gap encontrado: o `SKILL.md` manda "Pare no Stop-Gate humano antes de qualquer gravação definitiva" e pede `legoloop validate docs/dags/2026-11-17_DAG_AUDITORIA_ATOMICA.json`. O DAG do processo não tem nó `stop_gate`. A cópia em `docs/dags/` diverge do DAG real (286 linhas de diff).

Onde está: `SKILL.md:31, 42, 57, 66`; `docs/dags/2026-11-17_DAG_AUDITORIA_ATOMICA.json`; `pipeline.dag.json`.

Evidência real: `grep -n stop_gate processos/legoloop-auditoria-atomica/pipeline.dag.json` → zero ocorrências. `diff processos/.../pipeline.dag.json docs/dags/...DAG_AUDITORIA_ATOMICA.json | wc -l` → 286. Os dois DAGs validam, então há duas fontes de verdade.

Como interfere no resultado final: o operador espera uma pausa humana que nunca acontece; a SKILL manda validar o arquivo errado.

Como eliminar, passo a passo:

1. Decidir a fonte única (`processos/<nome>/pipeline.dag.json`) e apontar a SKILL para ele.
2. Se a pausa é desejada, acrescentar `e06_aprovacao` (`type: stop_gate`) com `spec_ref`; se não, remover o item 7 e o checklist da SKILL.
3. Verificar: `legoloop validate processos/legoloop-auditoria-atomica/pipeline.dag.json` e `grep docs/dags SKILL.md` sem resultado.

### G11 • BAIXO • Memória de execução vazia e arquivos de backup no repositório de skills

O gap encontrado: `memoria_execucao.json` nunca foi preenchido (`sessao_id: ""`, `pid: 0`, `atualizado_em: 2026-11-17`). Há `SKILL.md.legoloop-bak` idêntico ao `SKILL.md`.

Onde está: `processos/legoloop-auditoria-atomica/memoria_execucao.json:1-8`; `skills/legoloop-auditoria-atomica/SKILL.md.legoloop-bak`.

Evidência real: `diff SKILL.md SKILL.md.legoloop-bak` → `IGUAL`. `git check-ignore -v` mostra `.gitignore:64:*.legoloop-bak` (arquivo ignorado, só lixo local). Também existe `docs/specs/2026-11-17_SPEC_AUDITORIA_ATOMICA.md.legoloop-bak` e `docs/dags/...json.legoloop-bak`.

Como interfere no resultado final: nenhuma execução registrou estado; não há retomada. O backup é ruído.

Como eliminar, passo a passo:

1. Fazer o runner gravar `memoria_execucao.json` ao fim de cada nó (ver `internal/runner/memoria_runtime.go`) e confirmar com uma execução real.
2. Apagar os `.legoloop-bak` depois de confirmar que não são fonte de restauração (`ls` antes, `rm` depois).
3. Verificar: `cat processos/legoloop-auditoria-atomica/memoria_execucao.json` após uma execução.

## 3. Melhorias e sugestões

### M01 • Perfil de alvo com critério binário versionado

Qual é a melhoria/sugestão: criar um arquivo de critérios por tipo de alvo (verbo, processo, peça, função, documento, binário, repo externo) com cada critério e o comando que o verifica.

Onde deve ser implementada: `skills/legoloop-auditoria-atomica/criterios/<tipo>.json` + leitura em `internal/fabricar/auditoria.go` (`criteriosDe`).

Como vai interferir no resultado final: o veredito deixa de depender de texto e passa a listar "critério → comando → exit".

Plano passo a passo:

1. Definir o esquema `criterio.v1` (id, descrição, comando, esperado).
2. Migrar os critérios hoje em código (`criteriosVerbo`, `criteriosFuncao`…) para JSON.
3. Cobrir com teste por tipo em `internal/fabricar`.

### M02 • Relatório com tabela de evidência por lacuna

Qual é a melhoria/sugestão: cada lacuna do `02_lacunas.md` traz o comando, a saída resumida e o hash do alvo.

Onde deve ser implementada: `Renderizar` em `internal/fabricar/auditoria.go` e o modelo de e02.

Como vai interferir no resultado final: o leitor reproduz cada lacuna sem confiar no texto.

Plano passo a passo:

1. Estender `Lacuna` com `Evidencia ResultadoTeste`.
2. Renderizar a evidência em `secaoLacunas`.
3. Teste de golden file do relatório.

### M03 • Teste de contrato do processo

Qual é a melhoria/sugestão: um teste Go que carrega o DAG e confere (a) `ref` existe no Cofre, (b) `context_in` de cada nó é `context_out` do anterior, (c) cada `slash_command` da triagem tem comando.

Onde deve ser implementada: `internal/artefato/auditoria_atomica_test.go` (modelo: `cadeia_fabricacao_test.go`).

Como vai interferir no resultado final: pega G09 e G10 em CI antes da execução.

Plano passo a passo:

1. Reaproveitar o carregador de DAG do teste da cadeia.
2. Escrever as três asserções.
3. `go test ./internal/artefato -run AuditoriaAtomica`.

## 4. Hipóteses a verificar

- H1 • O e01 sem alvo produz texto genérico que passa no gate. Prova: `legoloop exec legoloop-auditoria-atomica --workdir <pasta vazia>` e ler `out/01_dissecao.md`.
- H2 • O modelo inclui cercas de código ou prefácio na resposta e o artefato fica com ruído. Prova: inspecionar os cinco `.md` após uma execução real.
- H3 • O regex de AC em `trace.go:25` não casa `AC-E01.1`. Prova: teste unitário de `acDef` com a linha da Spec.
- H4 • `routing.fallback: code-fast` pode não estar no inventário e o nó cair no erro `nenhum modelo ... está no inventário`. Prova: `legoloop doctor --json` e conferir o inventário.

## 5. Quadro-resumo


| ID  | Severidade | Título                                          | Arquivo                            |
| :-- | :--------- | :----------------------------------------------- | :--------------------------------- |
| G01 | CRÍTICO   | Nenhum nó recebe o alvo da auditoria            | `pipeline.dag.json`                |
| G02 | CRÍTICO   | Os 5 nós recebem o mesmo prompt de skill        | `pipeline.dag.json`, `SKILL.md`    |
| G03 | ALTO       | Motor Go de auditoria existe e não é chamado   | `internal/fabricar/auditoria.go`   |
| G04 | ALTO       | Skill sem ferramenta nem acesso ao repositório  | `internal/orchestrix/backends.go`  |
| G05 | ALTO       | Gates frouxos: APROVADO e REPROVADO passam igual | `pipeline.dag.json`                |
| G06 | MÉDIO     | Contrato da skill diverge do artefato            | `SKILL.md`                         |
| G07 | MÉDIO     | Anticorpos vazios                                | `ANTICORPOS.md`, `anticorpos.json` |
| G08 | MÉDIO     | DAG v1 sem `spec_ref`, limites e retry           | `pipeline.dag.json`                |
| G09 | MÉDIO     | Triagem aponta comandos e flags inexistentes     | `triagem.json`                     |
| G10 | MÉDIO     | Stop-Gate prometido e DAG duplicado              | `SKILL.md`, `docs/dags/`           |
| G11 | BAIXO      | Memória vazia e backups no repositório         | `memoria_execucao.json`            |

Contagem: CRÍTICO 2 • ALTO 3 • MÉDIO 5 • BAIXO 1 • Melhorias 3.
