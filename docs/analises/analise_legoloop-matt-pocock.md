# Análise • processo `legoloop-matt-pocock`

Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido, linha a linha:
- `processos/legoloop-matt-pocock/`: `pipeline.dag.json` (6 nós), `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`. Não há `*.studio.json`.
- `skills/legoloop-matt-pocock/SKILL.md`, `comandos/`.
- A skill dos nós: `~/.aidd/canonical/skills/aidd-pocock/SKILL.md` (15.593 bytes).
- Motor: `internal/orchestrix/prompt.go`, `orchestrix.go` (`routes`), `backends.go`, `internal/dag/provenance.go`, `internal/runner/runner.go`, `retry.go`, `internal/artefato/trace.go`.

Comandos reais executados (leitura):
- `./bin/legoloop.exe validate processos/legoloop-matt-pocock/pipeline.dag.json` → `✓ legoloop-matt-pocock v1.0.0 — 6 nós válidos, sem ciclos`.
- `cmp` Cofre × repositório da SKILL → IGUAL; `aidd-pocock` existe no Cofre (verificações passaram).
- `ls docs/routes docs/specs docs/intents docs/plans | grep -i pocock` → vazio.
- `ls GLOSSARY.md` (raiz) → não existe.
- `ls processos/legoloop-matt-pocock/processo.dag.json` → não existe.
- `printf '9'|sha256sum`, `'b'`, `'c'`, `'d'`, `'2'`, `'1'` → nenhum casa com `9812a677…`, `2b6b66e1…`, `ec6576b2…` (esses hashes não são de strings triviais; sem arquivo associado não dá para conferir).

Limite honesto: não executei o processo (6 chamadas de modelo). Mesma estrutura de `legoloop-addy-osmani` e `legoloop-lauren-tan`; repito as evidências para o relatório ser autônomo.

## 1. Como o processo funciona hoje (resumo)

Seis nós `type: skill`, todos com `ref: skills/aidd-pocock`, em cadeia.

- 1 alinhar domínio → `GLOSSARY.md` (raiz do projeto; lê a pasta `docs/specs/`).
- 2 especificar → `docs/specs/${DATA}_SPEC_${TEMA}.md`.
- 3 planejar tickets → `docs/plans/${DATA}_PLAN_${TEMA}.md`.
- 4 construir TDD → `docs/reports/TDD_REPORT.md`.
- 5 review e hardening → `docs/reports/CODE_REVIEW.md`.
- 6 retroalimentação → `docs/reports/RETRO.md`.

Por código, cada nó envia ao modelo o `SKILL.md` inteiro + `context_in` + `inputs` (`prompt.go:30-39`), sem ferramentas (`backends.go:178-184`); o motor grava o texto no artefato.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • `context_in: ["docs/specs/"]` é pasta: "arquivo fantasma" na partida

O gap encontrado: o nó 1 usa uma pasta como entrada; a provência só aceita arquivo.

Onde está: `pipeline.dag.json:32-34`; `internal/dag/provenance.go:21-28, 36-39`; `internal/runner/runner.go:129`.

Evidência real: `provenance.go:38-39`: `return err == nil && !st.IsDir()`. Sem nó ancestral que produza `docs/specs/`, `provenance.go:23-26` devolve `... (arquivo fantasma)`. O `validate` (✓ acima) não chama a checagem; `runner.Run` chama (`runner.go:129`).

Como interfere no resultado final: `legoloop exec legoloop-matt-pocock` falha antes do nó 1, por código (H1).

Como eliminar, passo a passo:
1. Trocar a pasta por arquivo ou `inputs: {"pedido": "var.pedido"}`.
2. Fazer `validate` chamar `ValidateProvenance`.
3. Teste Go: `context_in` de diretório falha no `validate`.
4. Verificar: `legoloop validate` falha antes da correção e passa depois.

### G02 • CRÍTICO • TDD zero stubs, review e hardening são texto de modelo sem ferramenta e sem código-alvo

O gap encontrado: o nó 4 ("Construção TDD Cirúrgica (Zero Stubs)"), o 5 ("Code Review de 2 Eixos & Hardening") e o 6 são `skill`. O modelo não escreve código, não roda teste e não lê o código revisado. `verification.command: go test -count=1 ./...` não é executado.

Onde está: `pipeline.dag.json:212-259` (nó 4), `:271-318` (nó 5), `:330-377` (nó 6); `:79-81, 138-140, 197-199, 256-258, 315-317, 374-376` (`verification`); `backends.go:178-184`.

Evidência real: `backends.go:184`: `"--tools", ""`; cwd em `MkdirTemp` (`:178`). `grep -n "Verification" internal/orchestrix/*.go` (sem testes) → só `unit_retention.go:32-62` (`diagnostic*`). O nó 5 recebe o `TDD_REPORT.md` como entrada e não o código.

Como interfere no resultado final: `TDD_REPORT.md` pode dizer "zero stubs, testes verdes" e `CODE_REVIEW.md` "sem achados" sem nada executado.

Como eliminar, passo a passo:
1. nó 4: `unit_no` com `command: ["go","test","-count=1","./..."]`, `test_seam` e `write_boundary: strict` (exige `--allow-unit-no`).
2. nó 5: `script` com `go vet`, o linter de stubs (`no_stubs` do gate) e `go test`; o modelo só resume.
3. Gate do nó 5: `has_pattern(CODE_REVIEW.md,'^VEREDITO: ')` mais a evidência.
4. Verificar: cada relatório cita comando e exit real.

### G03 • ALTO • Mesma skill de 15,6 KB em todos os nós; sem pedido; `GLOSSARY.md` solto na raiz

O gap encontrado: o prompt de cada nó traz a skill inteira, o ID e o nome do artefato; o nome do nó não entra. O artefato do nó 1 é `GLOSSARY.md` na raiz, com nome fixo; qualquer execução o sobrescreve.

Onde está: `pipeline.dag.json:55, 114, 173, 232, 291, 350` (`ref` igual); `:52-53` (artefato e gate do nó 1); `prompt.go:30-39`.

Evidência real: `grep -n '"ref"' pipeline.dag.json` → 6 linhas iguais; `pipeline.dag.json:52`: `"artifact": "GLOSSARY.md"`; `ls GLOSSARY.md` → não existe hoje (nenhuma execução o criou).

Como interfere no resultado final: o modelo adivinha a etapa; o glossário de um projeto sobrescreve o de outro e fica na raiz do repositório, fora de `docs/`.

Como eliminar, passo a passo:
1. Mover o artefato para `docs/glossary/${DATA}_GLOSSARY_${TEMA}.md`.
2. Acrescentar `inputs: {"pedido": "var.pedido"}` e instrução por nó (modelo em `skills/legoloop-matt-pocock/modelos/`, lido por `inputs: file(...)`; `prompt.go:127-137` só lê `SKILL.md`).
3. Teste: os 6 prompts diferem.

### G04 • ALTO • Gates de existência; três relatórios com nome fixo

O gap encontrado: os 6 gates são `file_exists`. `TDD_REPORT.md`, `CODE_REVIEW.md` e `RETRO.md` não têm data nem tema.

Onde está: `pipeline.dag.json:53, 112, 171, 230, 289, 348` (gates); `:229, 288, 347` (nomes).

Evidência real: `pipeline.dag.json:229`: `"artifact": "docs/reports/TDD_REPORT.md"`.

Como interfere no resultado final: execuções de temas diferentes se sobrescrevem; o gate aceita arquivo antigo.

Como eliminar, passo a passo:
1. Renomear para `docs/reports/${DATA}_..._${TEMA}.md`.
2. Gates com conteúdo (`has_pattern`).
3. Verificar: 2 execuções → 2 conjuntos de arquivos.

### G05 • MÉDIO • `upstream_signatures` sem arquivo-fonte; Spec, ROUTE e ACs inexistentes

O gap encontrado: o DAG traz hashes de `intent`, `plan` e `spec`, e a ROUTE `docs/routes/2026-11-07_ROUTE_MATT_POCOCK.json`. Nenhum desses arquivos existe; os `spec_ref` são `AC-subprocesso-N-...`.

Onde está: `pipeline.dag.json:384-387`, `:65, 124, 183, 242, 301, 360`; `internal/artefato/trace.go:25`.

Evidência real: `ls docs/routes docs/specs docs/intents docs/plans | grep -i pocock` → vazio. `grep -rn "sha256" internal/dag internal/runner internal/cli/exec.go` (sem testes) → 0 (nada confere hash). `trace.go:25` exige `AC-XX-N.N`.

Como interfere no resultado final: os hashes não têm o que provar; rastro Spec→DAG inexistente.

Como eliminar, passo a passo:
1. Escrever `docs/specs/2026-12-08_SPEC_MATT_POCOCK.md` com ACs `AC-MP-01.1`...
2. Gerar ROUTE e hashes reais, ou remover o bloco.
3. Alinhar `spec_ref`.

### G06 • MÉDIO • Campos declarados e não honrados; sem Stop-Gate

O gap encontrado: `commit_on_node_pass`, `git_strategy`, `rollback_strategy`, `limits.max_attempts`, `token_budget` e `test_seam` (tipos `contract_gate`, `unit_test_gate`, `review_gate`) constam no DAG; o runner não os usa. Não há `stop_gate`.

Onde está: `pipeline.dag.json` (blocos `execution_strategy`, `limits`, `test_seam`).

Evidência real: `grep -rn "commit_on_node_pass\|checkpoint_commit\|git_reset" internal --include=*.go` (sem testes) → só geradores; `retry.go:11`: `MaxNodeRetries = 2`; `test_seam` só é lido por `unit_no` (`unit.go:19, 85`); `grep -c stop_gate pipeline.dag.json` → 0.

Como interfere no resultado final: promessas de commit, rollback e teste que não existem; o nó 5 "audita" sem aprovação humana. Se o commit automático fosse implementado, violaria a regra de commit só por pedido.

Como eliminar, passo a passo:
1. Remover os campos mortos ou implementar a leitura.
2. Inserir `stop_gate` antes do nó 6.
3. Teste do runner para `max_attempts`.

### G07 • MÉDIO • Roteamento `auto` misto: combo `t-chat-128k` com `model: t-codigo-128k`

O gap encontrado: os nós 2, 3, 5 e 6 usam `mode: auto`. Os nós 3, 5 e 6 declaram `combo: t-chat-128k` e `model: t-codigo-128k` (dois combos diferentes). No modo `auto`, o motor exige o combo no inventário do 9Router e usa `model` só como reserva.

Onde está: `pipeline.dag.json:117-121, 176-180, 294-298, 353-357`; `internal/orchestrix/orchestrix.go` (`routes`, ramo `ModeAuto`).

Evidência real: `orchestrix.go`: `if !ok || src != provider.SourceRouter { return nil, fmt.Errorf("combo %q não está no inventário (9Router offline?)", r.Combo) }`; a reserva é `r.Fallback`, depois `r.Model`.

Como interfere no resultado final: sem o 9Router, os nós 2, 3, 5 e 6 falham; a intenção (qual combo vale) fica ambígua.

Como eliminar, passo a passo:
1. Definir um combo por nó e remover o `model` divergente.
2. Declarar o 9Router como requisito de pré-voo.
3. Verificar: `legoloop doctor --json` lista os combos.

### G08 • MÉDIO • Nomes e formatos inconsistentes

O gap encontrado: o DAG não tem `id` (só `name`); o `ANTICORPOS.md` cita `processo: matt-pocock`; os nós `subprocesso-N-...` são `type: skill`; a SKILL cita `processos/legoloop-matt-pocock/processo.dag.json` (inexistente) e declara `produces: Artifact:Spec` com artefato final `RETRO.md`.

Onde está: `pipeline.dag.json:28`; `ANTICORPOS.md:3`; `SKILL.md:4-6, 15`.

Evidência real: `grep -n '"id"' pipeline.dag.json | head -1` → só o `id` do nó 1 (linha 38); `ls processos/legoloop-matt-pocock/processo.dag.json` → `No such file`; `SKILL.md:5-6`.

Como interfere no resultado final: o rastro e o roteador semântico seguem referências erradas.

Como eliminar, passo a passo:
1. Acrescentar `id: legoloop-matt-pocock` e padronizar `ANTICORPOS.md`.
2. Corrigir a referência da SKILL e o tipo `produces`.
3. Verificar: `grep -rn processo.dag.json skills/legoloop-matt-pocock`.

### G09 • BAIXO • Triagem, anticorpos e memória

O gap encontrado: 6 `slash_command` na triagem sem arquivo (`comandos/` tem 1, prefixo duplicado); `exec` sem `--etapa`; anticorpos vazios (`total_anticorpos: 0`); memória sem sessão.

Onde está: `triagem.json`; `ANTICORPOS.md:4`; `anticorpos.json:1-5`.

Evidência real: `grep -c slash_command triagem.json` → 6; `legoloop exec --help` sem `--etapa`.

Como interfere no resultado final: ruído; G01 a G04 sem barreira.

Como eliminar, passo a passo:
1. Registrar anticorpos.
2. Criar ou remover slash commands.

## 3. Melhorias e sugestões

### M01 • Validação de provência no `legoloop validate`

Qual é a melhoria/sugestão: chamar `ValidateProvenance` no `validate`.

Onde deve ser implementada: `internal/cli` (`validate`) e `internal/dag/provenance.go`.

Como vai interferir no resultado final: pega G01 em todos os DAGs.

Plano passo a passo:
1. Chamar após o parse.
2. Rodar em todos os `processos/*/pipeline.dag.json`.
3. Corrigir os que falham.

### M02 • Glossário do domínio como artefato vivo

Qual é a melhoria/sugestão: o nó 1 atualiza `docs/glossary/<projeto>.md` (acréscimos com diff) em vez de recriar o arquivo; os nós seguintes usam o glossário como `context_in`.

Onde deve ser implementada: nós 1 a 3 do DAG.

Como vai interferir no resultado final: vocabulário coerente entre Spec, Plano e código.

Plano passo a passo:
1. Definir o formato (termo, definição, anti-termo).
2. Passar o glossário como entrada dos nós 2 e 3.
3. Gate: toda Spec cita os termos usados.

### M03 • Teste de contrato dos 6 prompts

Qual é a melhoria/sugestão: teste que monta o prompt de cada nó e confere diferenças, presença do pedido e tamanho.

Onde deve ser implementada: `internal/orchestrix/` (teste de `buildPrompt`).

Como vai interferir no resultado final: G03 vira falha de CI.

Plano passo a passo:
1. Carregar o DAG.
2. Montar os 6 prompts.
3. Comparar.

## 4. Hipóteses a verificar

- H1 • `exec` falha com `arquivo fantasma` para `docs/specs/`. Prova: `timeout 60s legoloop exec legoloop-matt-pocock --var DATA=2026-12-08 --var TEMA=t` em cópia temporária do repositório.
- H2 • O prompt (skill de 15,6 KB) passa o `token_budget.input_tokens` declarado. Prova: medir `len(prompt)/4`.
- H3 • Os combos `t-chat-128k` e `t-codigo-128k` estão no inventário local. Prova: `legoloop doctor --json`.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
| :--- | :--- | :--- | :--- |
| G01 | CRÍTICO | `context_in` é pasta: arquivo fantasma na partida | `pipeline.dag.json`, `provenance.go` |
| G02 | CRÍTICO | TDD, review e hardening são texto sem ferramenta | `pipeline.dag.json`, `backends.go` |
| G03 | ALTO | Mesma skill em todos; sem pedido; `GLOSSARY.md` na raiz | `pipeline.dag.json`, `prompt.go` |
| G04 | ALTO | Gates de existência; nomes fixos | `pipeline.dag.json` |
| G05 | MÉDIO | Hashes sem fonte; Spec e ROUTE inexistentes | `pipeline.dag.json` |
| G06 | MÉDIO | Campos mortos; sem Stop-Gate | `pipeline.dag.json` |
| G07 | MÉDIO | Roteamento `auto` misto | `pipeline.dag.json`, `orchestrix.go` |
| G08 | MÉDIO | Nomes e formatos inconsistentes | `SKILL.md`, `ANTICORPOS.md` |
| G09 | BAIXO | Triagem, anticorpos, memória | `triagem.json` |

Contagem: CRÍTICO 2 • ALTO 2 • MÉDIO 4 • BAIXO 1 • Melhorias 3.
