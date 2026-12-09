# Análise • processo `legoloop-canonizar`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-canonizar.processo.json` (2 etapas) e `processos/legoloop-canonizar/` (`pipeline.dag.json`, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`).
- `skills/legoloop-canonizar/SKILL.md` e `comandos/legoloop-legoloop-canonizar.md`.
- Filhos: `processos/legoloop-piece-upgrader/pipeline.dag.json` (n01_diagnostico, n02_elevar_peca, n03_aplicar_gate) e `processos/legoloop-fechar/pipeline.dag.json` (ver `analise_legoloop-fechar.md`).
- Código: `internal/orchestrix/subloop.go`, `backends.go` (`expandArgs`, `runScript`), `internal/runner/isolated.go`, `internal/cli/upgrade.go`.
- Dados reais: `out/upgrade_result.json`, `out/fechamento_result.json`.

Comandos executados (só leitura):
- `legoloop validate processos/legoloop-canonizar/pipeline.dag.json` → `✓ legoloop-canonizar v1.0.0 — 2 nós válidos, sem ciclos`.
- `legoloop upgrade` sem argumento → `erro: informe o caminho do arquivo da peça (ex: legoloop upgrade path/to/SKILL.md)`.
- `git ls-files out` → `out/fechamento_result.json`, `out/upgrade_result.json` (versionados).
- `head out/upgrade_result.json` → `"target": "skills/legoloop-matriz/SKILL.md"`, `"score": 0.92`, `"status": "APPROVED"`.
- `legoloop triagem --json legoloop-canonizar` → `ambiguidade`.
- `grep -rln legoloop-canonizar internal --include=*_test.go` → só `internal/artefato/cadeia_fabricacao_test.go`.

Limite: não executei o processo (altera a peça e roda o fechamento).

## 1. Como o processo funciona hoje (resumo)

Dois nós `subprocesso`, `isolated`, 600 s cada:
1. `n01_upgrade` → `ref: legoloop-piece-upgrader` → `out/upgrade_result.json`.
2. `n02_fechar` → `ref: legoloop-fechar` → `out/fechamento_result.json`.

Gates: `file_exists(...) && has_pattern(..., '^\s*[\{\[]')`, ou seja, o arquivo existe e começa com `{` ou `[`. Quem chama: `legoloop exec legoloop-canonizar` ou o nó `n02_canonizar` da cadeia de fabricação.

```mermaid
flowchart LR
  A[n01_upgrade: piece-upgrader] --> B[n02_fechar: fechar]
```

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • Nenhum nó informa a peça-alvo; `$ALVO` e o slug não existem
O gap encontrado: o filho roda `legoloop upgrade $ALVO --apply`. O pai não declara `ALVO` nem `SLUG`, e o filho `legoloop-fechar` tem o slug fixo (`legoloop-video-motion`).
Onde está: `processos/legoloop-piece-upgrader/pipeline.dag.json:45-51,153-159`; `pipeline.dag.json` do canonizar (nenhuma variável); `internal/orchestrix/backends.go:284-298`.
Evidência real: `expandArgs` troca `$ALVO` pela variável ou, se ausente, por `os.Getenv("ALVO")`, e devolve vazio sem erro. `legoloop upgrade` sem caminho sai com `erro: informe o caminho do arquivo da peça`. A SKILL diz "Consumes: a peça-alvo", sem dizer como.
Como interfere no resultado final: o n01 falha por argumento vazio. Mesmo que o `ALVO` exista no ambiente, o n02 fecha `video-motion`, não a peça elevada.
Como eliminar, passo a passo:
1. Declarar `ALVO` e `SLUG` obrigatórios no DAG e documentar `--var ALVO=... --var SLUG=...` em `comandos/`.
2. Em `expandArgs`, tratar variável vazia como erro.
3. Parametrizar `legoloop-fechar` por `${SLUG}` (relatório do fechar G01).
4. Teste: rodar sem `ALVO` e esperar recusa antes do primeiro nó.

### G02 • CRÍTICO • As entradas não chegam aos filhos e o artefato do n02 é outro
O gap encontrado: os dois nós declaram `context_in` e `inputs` em formato de mapa, mas o motor copia para o sub-loop só `n.Inputs` quando é lista de caminhos; aqui é mapa `file('...')`. O filho `legoloop-fechar` termina em outro arquivo.
Onde está: `pipeline.dag.json` (n01 `inputs.template`, n02 `inputs.resultado_upgrade`); `internal/orchestrix/subloop.go:127-159`; `processos/legoloop-fechar/pipeline.dag.json` (n08).
Evidência real:
- `collectSubloopInputs` percorre os valores de `n.Inputs` e os trata como caminho. O valor é `file('docs/templates/TEMPLATE_PIECE_UNIT.json')`, que `filepath.IsLocal` aceita como nome literal; `copySubloopInput` não acha o arquivo e retorna `nil` (`subloop.go:188-191`). Nada é copiado.
- O último nó do `legoloop-fechar` entrega `docs/templates/TEMPLATE_REPORT.md`; o pai espera `out/fechamento_result.json` e não declara `sub_artifact` (`grep -c sub_artifact` → 0). `finalizeSubloop` falha com `artefato final "out/fechamento_result.json" não produzido pelo sub-loop`.
Como interfere no resultado final: o n02 nunca fecha com sucesso por este caminho; o n01 roda sem o template.
Como eliminar, passo a passo:
1. Usar `inputs` como lista de caminhos reais, ou fazer `collectSubloopInputs` interpretar `file('x')`.
2. Declarar `sub_artifact` no n02 igual ao artefato final do filho, ou fazer o `legoloop-fechar` gravar `out/fechamento_result.json`.
3. Teste com executor fake (helper de `internal/orchestrix/subloop_artefato_test.go`).

### G03 • CRÍTICO • Gates passam com resultado velho e com peça reprovada
O gap encontrado: os arquivos `out/upgrade_result.json` e `out/fechamento_result.json` já existem e estão versionados. O gate só confere existência e a primeira chave.
Onde está: `pipeline.dag.json` (gates dos 2 nós); `processos/legoloop-canonizar.processo.json` (gates iguais); `out/*.json`.
Evidência real: `git ls-files out` lista os dois. O ambiente isolado é `git worktree` de `HEAD`, que já os contém (`isolated.go:73-81`). O conteúdo atual descreve `legoloop-matriz` (`"peca": "legoloop-matriz"`), não a peça processada. O padrão `'^\s*[\{\[]'` aceita `{"status": "REJECTED", "score": 0.1}`. O anticorpo AC-CAN-001 exige "score >= 0.85 antes de n02", e nenhum gate confere `score`.
Como interfere no resultado final: a canonização pode terminar `passed` sem elevar nada, ou fechar uma peça abaixo do Padrão Ouro.
Como eliminar, passo a passo:
1. Gate do n01: `has_pattern('out/upgrade_result.json','"is_gold": true') && has_pattern('out/upgrade_result.json','"peca": "${SLUG}"')`.
2. Gate do n02: `has_pattern('out/fechamento_result.json','"slug": "${SLUG}"') && has_pattern('out/fechamento_result.json','"sucesso": true')`.
3. Gravar em `out/${SLUG}/` e remover os dois arquivos versionados (`git rm --cached`, a pedido do dono).
4. Teste: resultado de outra peça reprova.

### G04 • ALTO • Anticorpo AC-CAN-001 registrado e não aplicado; banco JSON vazio
O gap encontrado: `ANTICORPOS.md` tem 1 linha e `anticorpos.json` tem `dominio: []`.
Onde está: `processos/legoloop-canonizar/ANTICORPOS.md`, `anticorpos.json`.
Evidência real: o `anticorpos.json` não tem a regra, e o motor lê só o JSON (`internal/brain/antibodies.go`). O `.md` está em formato de tabela, não `anticorpos.v1`. O portão "score >= 0.85 antes de n02" não existe no DAG (G03).
Como interfere no resultado final: o motor não injeta a regra e nenhum gate a aplica.
Como eliminar, passo a passo: 1. Registrar AC-CAN-001 com `legoloop anticorpos registrar`. 2. Regenerar o `.md` por `anticorpos sync`. 3. Aplicar o gate do G03.

### G05 • ALTO • Timeouts, `limits` e retry sem efeito
O gap encontrado: `timeout_sec: 600` por nó contra filhos com 3 nós (upgrader) e 8 nós (fechar); `limits.max_output_tokens` e `rollback_strategy: stash_changes` não são lidos.
Onde está: `pipeline.dag.json` (n01, n02, `execution_strategy`).
Evidência real: o filho `fechar` soma 8×180 s mais o subprocesso de 300 s, 1620 s contra 600 s do pai. `grep -rn 'max_output_tokens\|stash_changes' internal --include=*.go` (sem testes) só acha o gerador `plangen`. Retry fixo em 2 (`internal/runner/retry.go:10`).
Como interfere no resultado final: corte por tempo no meio do fechamento; limites que o operador acredita ativos.
Como eliminar, passo a passo: 1. `timeout_sec` do n02 ≥ 2000. 2. Remover campos mortos. 3. Teste de contrato `timeout pai >= soma filho`.

### G06 • MÉDIO • Duas definições do mesmo processo
O gap encontrado: `legoloop-canonizar.processo.json` (formato `etapas`/`peca`/`consome`) e `pipeline.dag.json` (formato DAG v2) coexistem. O hash do `upstream_signatures` é zero.
Onde está: `processos/legoloop-canonizar.processo.json`; `pipeline.dag.json:7-11`.
Evidência real: `sha256: "000...0"` com `path: docs/routes/2026-11-20_ROUTE_CANONIZAR.json`. `rollback_on_failure: abort_processo` só existe no gerador. O `.processo.json` usa o `gate` com `produz.promete: true`.
Como interfere no resultado final: edição de um lado não vale para o outro.
Como eliminar, passo a passo: 1. Escolher o DAG como fonte e derivar o `.processo.json`. 2. Gravar o hash real da ROUTE (`sha256sum`). 3. Teste de paridade.

### G07 • MÉDIO • SKILL, triagem e comandos divergentes
O gap encontrado: a SKILL cita `legoloop upgrade <alvo> --diagnose` e `legoloop fechar <slug>`; a triagem cita `legoloop canonizar` e `/legoloop-canonizar-upgrade`.
Onde está: `SKILL.md`, `triagem.json`, `comandos/`.
Evidência real: `legoloop canonizar` não é comando (cf. `legoloop ciclo`, `comando desconhecido`). A pasta `comandos/` só tem o arquivo de `exec`. O slug `legoloop-canonizar` é ambíguo na triagem (colisão com o termo de `legoloop-fabricar-pecas`; ver `analise_legoloop-triagem.md` G01).
Como interfere no resultado final: roteador aponta comandos vazios.
Como eliminar, passo a passo: 1. Remover comandos inexistentes da triagem. 2. Atualizar `comandos/` com `--var`. 3. Corrigir o motor da triagem.

### G08 • MÉDIO • Sem teste de execução
O gap encontrado: só `cadeia_fabricacao_test.go` cita o processo.
Onde está: `internal/artefato/cadeia_fabricacao_test.go`.
Evidência real: `grep -rln legoloop-canonizar internal --include=*_test.go` → 1 arquivo.
Como interfere no resultado final: G01 a G03 passam no CI.
Como eliminar, passo a passo: 1. Teste com executor fake e dois filhos reais. 2. Afirmar `sub_artifact` e gates. 3. `go test ./internal/orchestrix`.

## 3. Melhorias e sugestões

### M01 • Canonização por peça com recibo
Qual é a melhoria/sugestão: `out/${SLUG}/canonizacao.json` com score, hash da peça antes e depois, etapas do fechamento.
Onde deve ser implementada: DAG e `internal/fechar`.
Como vai interferir no resultado final: prova auditável por peça.
Plano passo a passo: 1. Schema. 2. Nó final agregador. 3. Gate de schema.

### M02 • Stop-Gate entre elevação e fechamento
Qual é a melhoria/sugestão: pedir aprovação humana do diff da peça elevada.
Onde deve ser implementada: DAG.
Como vai interferir no resultado final: evita fechar peça com mudança indesejada.
Plano passo a passo: 1. `stop_gate` entre n01 e n02 (após correção do `stop_gate` isolado, relatório do ciclo G12). 2. Recibo. 3. Teste.

## 4. Hipóteses a verificar

H1 • `legoloop upgrade --apply` sai com código ≠ 0 quando o score fica abaixo de 0.85. Provar: executar em peça de teste num clone.
H2 • `legoloop-piece-upgrader` roda como subprocesso (o n02 `skill` precisa de modelo). Provar: executor fake.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | Sem peça-alvo (`$ALVO`, slug) | `piece-upgrader/pipeline.dag.json:45`, `backends.go:284` |
| G02 | CRÍTICO | Entradas não chegam; artefato do n02 diverge | `subloop.go:127`, `fechar` n08 |
| G03 | CRÍTICO | Gates aprovam resultado velho/reprovado | `pipeline.dag.json`, `out/*.json` |
| G04 | ALTO | AC-CAN-001 não aplicado | `anticorpos.json` |
| G05 | ALTO | Timeouts e campos mortos | `pipeline.dag.json` |
| G06 | MÉDIO | Duas definições; hash zero | `.processo.json`, `pipeline.dag.json:9` |
| G07 | MÉDIO | Comandos e triagem divergentes | `triagem.json` |
| G08 | MÉDIO | Sem teste de execução | `cadeia_fabricacao_test.go` |

Contagem: CRÍTICO 3 • ALTO 2 • MÉDIO 3 • BAIXO 0 • Melhorias 2 (M01-M02).
