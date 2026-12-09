# Análise • processo `legoloop-canal-redc`

Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido, linha a linha:
- `processos/legoloop-canal-redc/`: `pipeline.dag.json` (289 linhas, 4 nós), `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`. Não há `*.studio.json`.
- `skills/legoloop-canal-redc/SKILL.md` e `comandos/legoloop-legoloop-canal-redc.md`.
- `docs/specs/2026-11-07_SPEC_CANAL_REDC.md` (ACs `AC-E01.1`..`AC-E04.3`).
- Código que os nós chamam: `internal/cli/canal.go` (`runCanalREDC`, `executeREDC`, `loadAndAnalyzeChannel`, `runCanalGerar`, `executeGerar`), `internal/redc/writer.go`, `brand_swap.go`, `pipeline_gen.go`.
- Motor: `internal/orchestrix/backends.go` (`runScript`), `internal/runner/retry.go`, `internal/dag/provenance.go`.

Comandos reais executados (leitura):
- `./bin/legoloop.exe validate processos/legoloop-canal-redc/pipeline.dag.json` → `✓ legoloop-canal-redc v1.0.0 — 4 nós válidos, sem ciclos` (camadas n01 → n02 → n03, n04).
- `./bin/legoloop.exe canal` → `uso: legoloop canal redc|gerar [opções]`.
- `go test -count=1 ./internal/redc/` → `ok  …/internal/redc 0.028s` (o código do pacote está testado; verificação passou).
- `ls internal/redc` → `brand_swap.go catalog.go cluster.go dna.go pipeline_gen.go types.go writer.go` e os `_test.go`.
- `ls processos/legoloop-canal-redc/processo.dag.json` → não existe.
- `ls testdata/fixtures/canal_sample` → não existe.
- `ls docs/channels` → só `tool-drop`.
- `cmp` Cofre × repositório da SKILL → IGUAL (verificação passou).

Limite honesto: não executei `legoloop canal redc|gerar` nem o processo (grava em `docs/channels/`). As falhas de nó abaixo vêm da leitura do código da CLI, marcadas "por código"; a prova está na seção 4.

## 1. Como o processo funciona hoje (resumo)

Quatro nós `script`, DAG v2.

- n01 `legoloop canal redc internal/redc/catalog.go` → artefato `internal/redc/catalog.go`.
- n02 (depende n01) `legoloop canal redc internal/redc/dna.go` → `internal/redc/dna.go`.
- n03 (depende n02) `legoloop canal gerar internal/redc/processo_gen.go` → `internal/redc/processo_gen.go`.
- n04 (depende n02) `legoloop canal gerar internal/redc/brand_swap.go` → `internal/redc/brand_swap.go`.

Os quatro nós têm `status: COMPLETED`, gate `file_exists('<o próprio .go>')` e `test_seam` com o mesmo `file_exists`.

A SKILL descreve outro processo: ler `metricas.json` de um canal, gravar `docs/channels/<canal>/repc/01..04`, gerar Processos por método e roteiros com Brand Swap.

Por código, nó `script` roda sem shell e só com `--allow-scripts`; o código de saída diferente de zero derruba o nó (`retry.go:19-30`, 2 tentativas).

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • Os nós passam um arquivo `.go` onde a CLI espera a pasta do canal

O gap encontrado: `legoloop canal redc` recebe `<origem-dir>` (pasta com `metricas.json`). O DAG passa `internal/redc/catalog.go` e `internal/redc/dna.go`, que são arquivos Go.

Onde está: `pipeline.dag.json:81-86` (n01), `:144-149` (n02); `internal/cli/canal.go:43-66, 96-102`.

Evidência real:
- `canal.go:97-98`: `metricsPath := filepath.Join(origem, "metricas.json")` seguido de `os.ReadFile(metricsPath)`. Com `origem = internal/redc/catalog.go`, o caminho é `internal/redc/catalog.go/metricas.json` (um arquivo não é pasta; a leitura falha).
- `canal.go:100`: em erro, imprime `erro ao ler ...` e devolve exit 1.
- `ls testdata/fixtures/canal_sample` (a fixture da SKILL) → inexistente; nenhuma pasta de canal real em `docs/channels` além de `tool-drop`.

Como interfere no resultado final: n01 sai com exit 1 nas 2 tentativas e o runner marca o processo como falho (`andon_cord`). O processo não chega a produzir dossiê nenhum. Hoje ele só "passa" se alguém ignorar o exit code.

Como eliminar, passo a passo:
1. Declarar variáveis do processo (`ORIGEM_CANAL`, `CANAL`) e usar `command: ["legoloop","canal","redc","${ORIGEM_CANAL}","--canal","${CANAL}","--json"]` (o motor expande `${VAR}` em `expandArgs`, `backends.go:284-298`).
2. Trocar o `output.artifact` de cada nó pelo arquivo real gravado (`docs/channels/${CANAL}/repc/01_dossie_dna.json`, etc.).
3. Atualizar `context_out`, `context_in` e gate (G03).
4. Verificar: `legoloop exec legoloop-canal-redc --allow-scripts --var ORIGEM_CANAL=<pasta> --var CANAL=<slug>` e `ls docs/channels/<slug>/repc`.

### G02 • CRÍTICO • `canal gerar` exige `--tema`; n03 e n04 não passam; n03 ainda gera vídeo em vez de Processos

O gap encontrado: `GenerateStructuralVideo` devolve erro `ErrTemaObrigatorio` quando o tema está vazio. n03 e n04 chamam `canal gerar` sem `--tema`. Além disso, n03 é "Gerador de Processos & Métodos" (AC-E03.1), mas `canal gerar` gera roteiro de vídeo; quem gera Processos é `canal redc` (`GenerateMethodProcessos`).

Onde está: `pipeline.dag.json:207-212` (n03), `:270-275` (n04); `internal/redc/brand_swap.go:13-15`; `internal/cli/canal.go:57-69, 126-148`; `internal/redc/pipeline_gen.go:14-16`.

Evidência real:
- `brand_swap.go:13-15`: `if strings.TrimSpace(req.Tema) == "" { return "", ErrTemaObrigatorio }`.
- `canal.go:162` (`executeGerar`): propaga o erro como `erro ao gerar vídeo estrutural` e exit 1.
- `canal.go:126-147`: o primeiro argumento posicional vira `canalSlug`; o DAG passa `internal/redc/processo_gen.go`.
- `pipeline_gen.go:14`: `baseDir := filepath.Join(rootDir, "docs", "channels", canalSlug, "processos")` → Processos saem do `canal redc`, não do `canal gerar`.

Como interfere no resultado final: n03 e n04 falham sempre (exit 1). O Brand Swap, que é a entrega final prometida, nunca ocorre; n03 e n04 são duas chamadas iguais ao mesmo subcomando com um slug inválido.

Como eliminar, passo a passo:
1. n03: apontar para o resultado do `canal redc` (os Processos em `docs/channels/${CANAL}/processos/`) e usar um nó de conferência (`script` que lista e valida cada `processo.dag.json` com `legoloop validate`).
2. n04: `command: ["legoloop","canal","gerar","${CANAL}","--tema","${TEMA}","--nome-marca","${MARCA}","--cor-primaria","${COR}","--json"]`.
3. Declarar `TEMA`, `MARCA`, `COR` como obrigatórias (G05).
4. Verificar: `ls docs/channels/${CANAL}/outputs/roteiro_*.md`.

### G03 • CRÍTICO • O contrato de artefatos do DAG descreve código-fonte; o da SKILL descreve dados do canal; os gates passam por arquivo que já existe

O gap encontrado: os 4 artefatos do DAG são os `.go` do próprio pacote `internal/redc/`. Os artefatos da SKILL e da SPEC são `docs/channels/<canal>/...`. O gate `file_exists('internal/redc/catalog.go')` é verdadeiro desde sempre.

Onde está: `pipeline.dag.json:78-80, 91-97, 141-160, 204-223, 267-286`; `SKILL.md:8, 36-40`; SPEC `AC-E02.2`.

Evidência real: `ls internal/redc` lista `catalog.go dna.go brand_swap.go pipeline_gen.go` (commitados). Gate do n01 (`:93`): `file_exists('internal/redc/catalog.go')`. `SKILL.md:9`: `artifact: docs/channels/canal_sample/repc/01_dossie_dna.json`.

Como interfere no resultado final: se o exit code fosse ignorado, o gate fecharia verdadeiro mesmo sem nenhum dossiê. A verificação não liga o gate à entrega. O contrato fica ao contrário da Spec.

Como eliminar, passo a passo:
1. Reescrever `output.artifact`/`gate` de n01..n04 para os arquivos de `docs/channels/${CANAL}/`: `repc/01_dossie_dna.json` (n02), `repc/04_matriz_ganchos.md`, `processos/*/processo.dag.json` (n03), `outputs/roteiro_*.md` (n04).
2. Gates com conteúdo: `has_pattern('docs/channels/${CANAL}/repc/01_dossie_dna.json','"canal_slug"')`.
3. Cobrir com teste em `internal/artefato` (artefato do DAG ⊂ `docs/channels`).
4. Verificar: `legoloop validate` e `go test ./internal/artefato`.

### G04 • ALTO • O slug do canal não é validado: escrita fora de `docs/channels/`

O gap encontrado: `--canal` e o argumento posicional entram direto em `filepath.Join`. A regra negativa 3 da SKILL ("NUNCA grave fora de `docs/channels/<canal>/`") não é aplicada no código.

Onde está: `internal/redc/writer.go:13` (`repcDir`), `internal/redc/brand_swap.go:16` (`outDir`), `internal/redc/pipeline_gen.go:14` (`baseDir`), `internal/cli/canal.go:43-66, 126-147`.

Evidência real: `writer.go:13`: `filepath.Join(rootDir, "docs", "channels", dna.CanalSlug, "repc")`. Nenhuma função `IsLocal`/`Clean`/validação de slug no pacote (`grep -n "IsLocal\|Clean" internal/redc/*.go` fora de testes não devolve validação do slug). Um `--canal ..\..\x` sobe de nível.

Como interfere no resultado final: um valor de variável malformado grava `repc/`, `processos/` e roteiros fora da árvore permitida. Em modo não interativo, a variável vem de quem chama o processo.

Como eliminar, passo a passo:
1. Criar `redc.ValidarSlug(s string) error` (`^[a-z0-9][a-z0-9-]{0,62}$`) e chamar em `WriteREPC`, `GenerateMethodProcessos`, `GenerateStructuralVideo` e nos dois comandos da CLI.
2. Para `slug` já existente, normalizar com `slugify` (`brand_swap.go` já tem).
3. Teste: `--canal ../x` deve falhar com exit 2.
4. Verificar: `go test ./internal/redc ./internal/cli -run Canal`.

### G05 • ALTO • O processo não recebe canal, tema nem marca

O gap encontrado: nenhum nó declara de onde vem a pasta do canal, o slug, o tema, a marca e a cor. Sem variáveis, o `command` usa caminhos fixos errados (G01, G02).

Onde está: `pipeline.dag.json:77` (`context_in: []` do n01), todos os `command`; `SKILL.md:32, 74`.

Evidência real: nenhum `${...}` nem `var.` no DAG (`grep -c '\$' pipeline.dag.json` → 1, só a linha `$schema`); `n01.context_in = []`.

Como interfere no resultado final: o processo não serve para nenhum canal. A SKILL promete `--canal meu-canal`, `--tema`, `--nome-marca`; o DAG não permite informar nada disso.

Como eliminar, passo a passo:
1. Declarar as variáveis e usar `${...}` (G01, G02).
2. Fazer `expandArgs` recusar variável vazia (hoje vira `""`: `backends.go:287-296`).
3. Verificar: `exec` sem `--var` falha na partida.

### G06 • MÉDIO • `upstream_signatures` com hash que não confere e que ninguém verifica; ACs não realizáveis

O gap encontrado: `spec: a61ce6fe…` não é o hash da Spec atual; `intent`/`plan` apontam hashes sem arquivo associado no DAG. O AC-E04.1 pede `--amostra 15`, que a CLI não tem.

Onde está: `pipeline.dag.json:8-13`; `docs/specs/2026-11-07_SPEC_CANAL_REDC.md:203-206`; `internal/cli/canal.go:46-50`.

Evidência real:
- `sha256sum docs/specs/2026-11-07_SPEC_CANAL_REDC.md` → `695d4ba4…`; DAG: `a61ce6fe…`. `grep -rn "sha256\|Sha256" internal/dag internal/runner internal/cli/exec.go` (sem testes) → 0 linhas (nada verifica).
- `canal.go:46-50`: flags `canal`, `root`, `json`, `model`, `effort`. Não há `amostra`; `fs.Parse` falha com `--amostra 15`.
- A Spec tem `AC-E04.3` apontando `processos/legoloop-canal-redc/pipeline.dag.json`, que existe; mas o nó não tem `spec_ref: AC-E04.*`.

Como interfere no resultado final: a Spec foi alterada depois do DAG e o processo não percebe; um AC não pode ser cumprido tal como escrito.

Como eliminar, passo a passo:
1. Implementar a verificação de hash no `validate` (`internal/dag`) e atualizar os hashes.
2. Implementar `--amostra N` em `runCanalREDC` (o pacote usa Top 15 fixo) ou corrigir o AC.
3. Verificar: `legoloop validate` acusa hash divergente.

### G07 • MÉDIO • Campos de execução declarados e não honrados

O gap encontrado: `limits` (`max_prompt_tokens`, `max_duration_sec`), `token_budget`, `rollback_strategy: stash_changes`, `rollback_policy.git_strategy: checkpoint_commit`, `commit_on_node_pass: true`, `test_seam: unit_test_gate`, `routing` (haiku/sonnet), `status: COMPLETED`.

Onde está: `pipeline.dag.json:14-36, 47-73, 87-90`.

Evidência real: `grep -rn "commit_on_node_pass\|CommitOnNodePass\|checkpoint_commit" internal --include=*.go` (sem testes) → 0 linhas. `COMPLETED` só aparece em `internal/interview/session.go:24`; `dag/provenance.go` `estadoNoValido` aceita `PENDING|IN_PROGRESS|PASSED|FAILED|BLOCKED`, não `COMPLETED`. O nó `script` não usa `routing` nem `token_budget`. O `test_seam` do tipo `unit_test_gate` só serve a nó `unit_no` (`unit.go:19, 85`).

Como interfere no resultado final: o DAG afirma commit automático, checkpoint e testes que não existem. O `status: COMPLETED` induz a achar que o processo já rodou com sucesso, o que G01/G02 desmentem.

Como eliminar, passo a passo:
1. Remover os campos mortos ou implementá-los (decidir por nó).
2. Trocar `status` por `PENDING` (valor canônico).
3. Fazer o `validate` rejeitar `status` fora do conjunto.
4. Verificar: `legoloop validate` e `grep -c COMPLETED pipeline.dag.json` → 0.

### G08 • MÉDIO • Nomes e comandos divergem entre DAG, SKILL, triagem e CLI

O gap encontrado: a SKILL manda validar `processos/legoloop-canal-redc/processo.dag.json` (não existe; o arquivo é `pipeline.dag.json`). A triagem lista 4 `slash_command` e 4 `--etapa` sem comando; `comandos/` tem 1 arquivo com prefixo duplicado; `comandos_cli` cita `legoloop legoloop-canal-redc`, e a CLI real é `legoloop canal ...`.

Onde está: `SKILL.md:77`; `triagem.json:7-9, 31-59`; `skills/legoloop-canal-redc/comandos/`.

Evidência real: `ls processos/legoloop-canal-redc/processo.dag.json` → `No such file`; `ls comandos` → 1 arquivo; `legoloop exec --help` sem `--etapa`.

Como interfere no resultado final: o operador copia da SKILL um comando de validação que falha; a triagem leva a comandos inexistentes.

Como eliminar, passo a passo:
1. Corrigir `SKILL.md` para `processos/legoloop-canal-redc/pipeline.dag.json`.
2. Ajustar `comandos_cli` para `legoloop canal redc|gerar` e `legoloop exec legoloop-canal-redc`.
3. Remover ou criar os 4 slash commands.
4. Verificar: `grep -n processo.dag.json skills/legoloop-canal-redc/SKILL.md` sem resultado.

### G09 • MÉDIO • Banco de anticorpos vazio e memória sem uso

O gap encontrado: `anticorpos.json` com listas vazias; `ANTICORPOS.md` `total_anticorpos: 0`; `memoria_execucao.json` sem sessão (`atualizado_em: 2026-11-14`).

Onde está: `processos/legoloop-canal-redc/ANTICORPOS.md:4`, `anticorpos.json:1-6`, `memoria_execucao.json:1-6`.

Evidência real: leitura integral dos três arquivos (valores citados).

Como interfere no resultado final: os erros G01..G04 não têm barreira preventiva.

Como eliminar, passo a passo:
1. Registrar anticorpos: "nunca passar arquivo `.go` como origem do canal", "nunca chamar `canal gerar` sem tema", "validar slug de canal".
2. Espelhar em `ANTICORPOS.md`.
3. Verificar: `grep -c pacote ANTICORPOS.md` > 0.

## 3. Melhorias e sugestões

### M01 • Teste que executa o DAG com um canal fixture

Qual é a melhoria/sugestão: criar `testdata/fixtures/canal_sample/metricas.json` e um teste que roda `executeREDC` e `executeGerar` na pasta temporária e confere os 6 artefatos da SKILL.

Onde deve ser implementada: `internal/cli/canal_test.go` e `testdata/fixtures/canal_sample/`.

Como vai interferir no resultado final: prova G01..G03 e cumpre `tdd_enforced: true`.

Plano passo a passo:
1. Criar a fixture mínima (2 vídeos).
2. Rodar `executeREDC` com `t.TempDir()` como `--root`.
3. Conferir `repc/01..04`, `processos/*/processo.dag.json` e o roteiro.

### M02 • Teste de contrato DAG × CLI

Qual é a melhoria/sugestão: um teste que, para cada nó `script`, valida os argumentos contra as flags da CLI (`fs.Parse` em modo seco).

Onde deve ser implementada: `internal/artefato/` (modelo: `cadeia_fabricacao_test.go`).

Como vai interferir no resultado final: pega argumento inválido antes da execução.

Plano passo a passo:
1. Extrair o parse de flags de `canal.go` para função testável.
2. Chamar com os `command` do DAG.
3. Falhar se o parse devolver erro ou o primeiro argumento não for diretório.

### M03 • Amostragem configurável dos Top N vídeos

Qual é a melhoria/sugestão: flag `--amostra N` (padrão 15) em `canal redc`, alinhada ao AC-E04.1.

Onde deve ser implementada: `internal/cli/canal.go` e `internal/redc/dna.go`.

Como vai interferir no resultado final: o operador ajusta o custo/profundidade sem alterar código.

Plano passo a passo:
1. Acrescentar a flag.
2. Passar o valor a `ExtractDNA`.
3. Teste com `--amostra 3`.

## 4. Hipóteses a verificar

- H1 • `legoloop canal redc internal/redc/catalog.go` sai com exit 1. Prova: rodar o comando numa cópia temporária do repositório com `timeout 20s` e ver `erro ao ler ...`.
- H2 • `canal gerar` com slug `..` escreve fora de `docs/channels/`. Prova: teste em `t.TempDir()` com `--canal ..`.
- H3 • O runner ignora o campo `status: COMPLETED` do DAG e executa os nós. Prova: executor fake e checagem de chamadas.
- H4 • Os nós só rodam com `--allow-scripts` (`backends.go:244`). Prova: `legoloop exec` sem a flag e ver o erro.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
| :--- | :--- | :--- | :--- |
| G01 | CRÍTICO | Arquivo `.go` passado no lugar da pasta do canal | `pipeline.dag.json`, `canal.go` |
| G02 | CRÍTICO | `canal gerar` sem `--tema`; n03 gera vídeo em vez de Processos | `pipeline.dag.json`, `brand_swap.go` |
| G03 | CRÍTICO | Artefatos do DAG são código-fonte; gates passam por arquivo existente | `pipeline.dag.json` |
| G04 | ALTO | Slug do canal sem validação: escrita fora de `docs/channels/` | `writer.go`, `brand_swap.go`, `pipeline_gen.go` |
| G05 | ALTO | Processo sem entradas (canal, tema, marca) | `pipeline.dag.json` |
| G06 | MÉDIO | Hash da Spec não confere; `--amostra` inexistente | `pipeline.dag.json`, `canal.go` |
| G07 | MÉDIO | Campos de execução mortos; `status: COMPLETED` | `pipeline.dag.json` |
| G08 | MÉDIO | Nomes e comandos divergentes | `SKILL.md`, `triagem.json` |
| G09 | MÉDIO | Anticorpos vazios; memória sem uso | `ANTICORPOS.md` |

Contagem: CRÍTICO 3 • ALTO 2 • MÉDIO 4 • BAIXO 0 • Melhorias 3.
