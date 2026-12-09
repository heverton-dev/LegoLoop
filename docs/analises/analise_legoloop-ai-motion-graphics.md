# Análise • processo `legoloop-ai-motion-graphics`

Data: 2026-12-08 • Modo: somente leitura (nenhum arquivo do repositório alterado, além deste relatório).

## 0. Escopo, método e limites

Lido, linha a linha:
- `processos/legoloop-ai-motion-graphics/`: `pipeline.dag.json` (17 nós, 30.156 bytes), `triagem.json`, `anticorpos.json`, `ANTICORPOS.md`, `memoria_execucao.json`, `fixture_3s.mp4`. Não existe `.processo.json` nem `.studio.json`.
- `skills/legoloop-ai-motion-graphics/SKILL.md` (416 bytes) e `comandos/`.
- Código: `internal/motion/` (listagem completa e testes), `internal/orchestrix/subloop.go` (`loadSubProcess`), `unit_run.go`, `orchestrix.go`; `internal/studiodoc/store.go` (`filePath`, `readCandidate`); `internal/cli/commands.go:358` (`LoopStore`); `internal/runner/runner.go`, `isolated.go`; `internal/dag/provenance.go`.

Comandos reais executados (somente leitura):
- `bin/legoloop.exe validate processos/legoloop-ai-motion-graphics/pipeline.dag.json` → `✓ ... sem ciclos`, 17 camadas.
- `go vet ./internal/motion/...` → exit 0; `go test -count=1 ./internal/motion/...` → `ok ... 0.689s`.
- `ls` de 13 caminhos citados no DAG (resultado na seção 2); `git ls-files` dos tracked; `git check-ignore -v bin/legoloop.exe` → `.gitignore:2:bin/`.
- `ls ~/.aidd/canonical/loops | grep -i 'instalar\|legopress'` → nada.

Limite honesto: não executei o DAG (nós `unit_no` chamam LLM com ferramentas e exigem `--allow-unit-no`). As 3 assinaturas hash de `upstream_signatures` não foram conferidas; a rota `docs/routes/2026-11-09_ROUTE_AI_MOTION_GRAPHICS.json` existe.

## 1. Como o processo funciona hoje (resumo)

O DAG é um plano de construção em 4 épicos do pacote `internal/motion`, com 17 nós:
- Épico 1: `t01_types`, `t02_suggest`, `t03_vet_e01`, `sg_e01` (stop_gate).
- Épico 2: `t04_build`, `t05_vet_e02`, `sg_e02`.
- Épico 3: `t06_render`, `t07_encode`, `t08_vet_e03`, `sg_e03`.
- Épico 4: `t09_sync`, `t10_vet_e04`, `sg_e04`.
- Fechamento: `t11_skill` e `t12_book` (tipo `subprocesso`) e `sg_final` (tipo `stop_gate` com `go build`).

Os nós `t*` são `unit_no` (worker LLM com ferramentas numa worktree git; `command` = `go test` ou `go vet` como verificação). Execução `hybrid`, 2 workers. Os 4 Stop-Gates `sg_e01..sg_e04` têm `prompt(...)` no gate.

`internal/motion/` já existe completo (`types.go`, `suggest.go`, `build.go`, `render.go`, `encode.go`, `sync.go`, `audio.go`, `brand.go`, `engine.go`, `library.go`, `style.go` e testes) e passa em `go test` e `go vet`.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

---

### G01 • CRÍTICO • O processo aborta antes do primeiro nó: `dossier.json` e `curation.json` não existem e nenhum nó os produz

O gap encontrado: `t11_skill` declara `context_in = [docs/videorea/ai-motion-graphics-10-repos/dossier.json]` e `t12_book` declara `docs/videorea/ai-motion-graphics-10-repos/curation.json`. Nenhum ancestral os gera e eles não existem.

Onde está: `pipeline.dag.json` nós `t11_skill` e `t12_book`; `internal/runner/runner.go:129`; `internal/dag/provenance.go:21-34`.

Evidência real:
- `ls docs/videorea/ai-motion-graphics-10-repos/dossier.json` e `curation.json` → `AUSENTE` os dois.
- `provenance.go:26-30`: arquivo ausente e sem ancestral → erro `arquivo fantasma`. A validação roda antes de executar qualquer nó (`runner.go:129`).
- `legoloop validate` aprova o DAG, porque a checagem só existe na execução.

Como interfere no resultado final: o DAG não parte; nenhum dos 17 nós roda.

Como eliminar, passo a passo:
1. Recriar o dossiê e a curadoria (`legoloop video-rea ... --slug ai-motion-graphics-10-repos`) ou remover os dois `context_in` se não forem necessários.
2. Acrescentar a chamada de `ValidateProvenance` ao `legoloop validate` (`internal/cli`).
3. Verificação: `bin/legoloop.exe run legoloop-ai-motion-graphics --allow-unit-no` deve passar da proveniência; `ls` dos dois arquivos.

---

### G02 • CRÍTICO • Os subprocessos `legoloop-instalar-skills` e `legoloop-legopress` não existem; o `command` do nó é ignorado

O gap encontrado: `t11_skill` e `t12_book` são `type: subprocesso` com `ref` para processos que não estão no acervo. O motor busca o sub-DAG no `LoopStore`, que é o acervo do cofre (`~/.aidd/canonical/processos`, `internal/cli/commands.go:343-360`), não a pasta `processos/` do repositório; o campo `command` não é usado por nó `subprocesso`. (O experimento `exp3`, descrito em `analise_legoloop-video-animado.md` G09, mostra o erro `sub-loop ... não encontrado` para um `ref` que só existe no repositório.) Além disso o artefato do `t12` diverge entre `output.artifact`, `output.gate` e `context_out`.

Onde está: `pipeline.dag.json` nós `t11_skill` (`ref: legoloop-instalar-skills`) e `t12_book` (`ref: legoloop-legopress`); `internal/orchestrix/subloop.go:45-54` (`loadSubProcess`); `internal/studiodoc/store.go:27-39,112-129`.

Evidência real:
- `ls processos/legoloop-instalar-skills processos/legoloop-legopress` → `AUSENTE` os dois; `ls ~/.aidd/canonical/processos` → só `legoloop-canonizar` e `legoloop-diagram-design`; `ls ~/.aidd/canonical/loops | grep -i 'instalar\|legopress'` → vazio. Não existem nem no cofre nem no repositório.
- `store.go:112-129`: `readCandidate` devolve `ErrNotFound` quando nenhum candidato existe; `subloop.go:48-50` vira o erro `sub-loop %q não encontrado`.
- `t12_book`: `output.artifact = docs/books/ai-motion-graphics-engenheiro/livro.json`, `output.gate` e `context_out` usam `docs/books/ai-motion-graphics/...`. `ls` dos dois `livro.json` → ausentes.
- `t11_skill`: `command = legoloop instalar-skills --dry-run --json`; `--dry-run` não grava nada e o nó nem roda o comando.

Como interfere no resultado final: mesmo corrigindo o G01, o nó `t11` falha com "sub-loop não encontrado". O livro (`t12`) nunca é gerado e os nomes de pasta não batem.

Como eliminar, passo a passo:
1. Trocar `t11` e `t12` por `type: script` com `command` real: `legoloop instalar-skills` (sem `--dry-run`) e `legoloop legopress auditar docs/books/ai-motion-graphics/livro.json`.
2. Se forem mesmo subprocessos, criar os dois processos com DAG e `sub_artifact`.
3. Unificar o caminho do livro em `artifact`, `gate` e `context_out`.
4. Verificação: `legoloop validate` e `ls docs/books/ai-motion-graphics/livro.json` após a execução.

---

### G03 • ALTO • `sg_final` ("Homologação Final") nunca compila nem testa nada: é um `stop_gate`, que não executa comando

O gap encontrado: `sg_final` tem `type: stop_gate`, `command: go build -o bin/legoloop.exe ./cmd/legoloop` e gate `exit_code == 0 && file_exists('bin/legoloop.exe')` (sem `prompt`). O motor não executa `command` num `stop_gate` e o exit code é sempre 0. O arquivo `bin/` é ignorado pelo git.

Onde está: `pipeline.dag.json` nó `sg_final`; `internal/orchestrix/orchestrix.go:116-118`; `.gitignore:2`; `internal/runner/isolated.go:298-337`.

Evidência real:
- `orchestrix.go:116-118`: `case dag.TypeStopGate: // Barreira humana: o Execute não faz nada`.
- `git check-ignore -v bin/legoloop.exe` → `.gitignore:2:bin/`.
- `execution.mode: isolated`: o worktree parte de `HEAD`, sem `bin/`; `copyArtifactRoot` falha com `artefato declarado ... não foi gerado no ambiente isolado` (`isolated.go:319-326`).

Como interfere no resultado final: a "regressão global e recompilação fresca" não acontece; o nó falha na promoção ou, se `bin/legoloop.exe` existir por acaso, aprova sem compilar.

Como eliminar, passo a passo:
1. Trocar `sg_final` por dois nós: `script` com `go build ...` e `go test ./...` (gate `exit_code == 0`), e `stop_gate` com `prompt('Homologar a entrega?')`.
2. Rodar o build `inline` ou promover o binário.
3. Verificação: `bin/legoloop.exe run ...` e `go test ./...`.

---

### G04 • ALTO • Stop-Gates apontam para artefatos que não são a sua saída; `sg_e01` aponta para arquivo que não existe

O gap encontrado: `sg_e01` tem `output.artifact = docs/reports/2026-11-09_REPORT_AI_MOTION_GRAPHICS.md`, que não existe. `sg_e02`, `sg_e03` e `sg_e04` apontam para o INTENT, a SPEC e o PLAN (arquivos existentes e já versionados, que não são produzidos pelos épicos). Os 4 nós são `isolated` e a promoção exige o artefato no diretório isolado.

Onde está: `pipeline.dag.json` nós `sg_e01` a `sg_e04`; `internal/runner/runner.go:432-470` (`postExecAndPromote`); `isolated.go:319-326`.

Evidência real: `ls docs/reports/2026-11-09_REPORT_AI_MOTION_GRAPHICS.md` → `AUSENTE`; `git ls-files docs/intents/2026-11-09_INTENT_AI_MOTION_GRAPHICS.md docs/specs/2026-11-09_SPEC_AI_MOTION_GRAPHICS.md docs/plans/2026-11-09_PLAN_AI_MOTION_GRAPHICS.md` → os três versionados.

Como interfere no resultado final: após o "sim" humano em `sg_e01`, a promoção falha com "artefato declarado ... não foi gerado" e o Épico 2 nunca começa. Nos outros três, o artefato é uma cópia sem relação com a aprovação (nenhum carimbo de decisão é gravado).

Como eliminar, passo a passo: 1. Fazer os nós anteriores gravarem o relatório do épico (`docs/reports/..._REPORT_...md`) e apontar o `stop_gate` para ele. 2. Ou o runner gravar um carimbo de aprovação (`internal/runner/runner.go`). 3. Teste: DAG de 2 nós com `stop_gate` isolado e aprovado por `--yes`. 4. Verificar com `legoloop run --yes`.

---

### G05 • ALTO • O DAG é um plano de construção de código já pronto, não um processo de produção

O gap encontrado: `internal/motion/` já está implementado e testado. O DAG manda um LLM "construir" `types.go`, `suggest.go`, etc. Reexecutar reescreve código pronto. O produto prometido no nome (motion graphics) não tem caminho de execução neste processo; o comando de produção é `legoloop motion-style` (`cli.go:177`).

Onde está: `pipeline.dag.json` nós `t01` a `t10`; `internal/motion/`; `skills/legoloop-ai-motion-graphics/SKILL.md`.

Evidência real: `go test -count=1 ./internal/motion/...` → `ok`; `go vet ./internal/motion/...` → exit 0; `ls internal/motion` lista todos os arquivos do plano. `t03_vet_e01`, `t05_vet_e02`, `t10_vet_e04` têm `output.artifact` = um `*_test.go` e `context_out: []`, embora `go vet` não produza arquivo.

Como interfere no resultado final: gasta tokens para regravar código existente com risco de regressão. O `legoloop exec` dá a impressão de que gera motion graphics.

Como eliminar, passo a passo: 1. Arquivar o DAG como histórico (`status: ARCHIVED`) ou convertê-lo em processo de produção (`legoloop motion-style`). 2. Nos nós `go vet`, usar `output.artifact` = relatório gravado pelo comando. 3. Verificar com `legoloop validate` e `go test ./internal/motion`.

---

### G06 • MÉDIO • SKILL mínima, sem contrato de I/O

O gap encontrado: a SKILL tem 416 bytes: front matter só com `name` e `description`, o texto repete o comando e duas regras genéricas. Não há `consumes`, `produces`, `artifact`, `gate`, quando usar, guardrails nem o critério de parada, ao contrário das SKILLs irmãs.

Onde está: `skills/legoloop-ai-motion-graphics/SKILL.md`.

Evidência real: `cat skills/legoloop-ai-motion-graphics/SKILL.md` (16 linhas, front matter de 2 campos).

Como interfere no resultado final: o roteador não sabe entradas e saídas; o usuário não sabe que o processo exige `--allow-unit-no` e LLM.

Como eliminar, passo a passo: 1. Preencher `consumes`, `produces`, `artifact`, `gate`. 2. Documentar `--allow-unit-no`. 3. Acrescentar guardrails. 4. `legoloop skills-custo`.

---

### G07 • MÉDIO • Estados pré-gravados: `APPROVED`/`COMPLETED` sem evidência, memória vazia, anticorpos zerados

O gap encontrado: os 4 Stop-Gates `sg_e01..sg_e04` têm `status: APPROVED`; os demais nós `COMPLETED`, inclusive `t11`, `t12` e `sg_final`, cujos artefatos não existem. `memoria_execucao.json` tem `etapa_atual: ""` (2026-11-14) e `anticorpos.json` tem 0 itens.

Onde está: `pipeline.dag.json` (campo `status`); `memoria_execucao.json`; `anticorpos.json`.

Evidência real: `jq` → `"st":"APPROVED"` nos 4 `sg_*` e `COMPLETED` nos 13 `t*`/`sg_final`; `docs/books/ai-motion-graphics/livro.json` ausente.

Como interfere no resultado final: o Studio e `progresso` mostram aprovações humanas que não têm registro; ferramentas de retomada podem pular etapas.

Como eliminar, passo a passo: 1. Voltar `status` a `PENDING` onde não há evidência. 2. Registrar quem aprovou e quando (carimbo gravado pelo runner, G04). 3. `legoloop progresso`.

---

### G08 • BAIXO • Triagem e nomes

O gap encontrado: `triagem.json` tem `comandos_cli: ["legoloop legoloop-ai-motion-graphics", "/legoloop-ai-motion-graphics"]` (o primeiro é um verbo inexistente), `artefatos_ativos: null`, `pontos_entrada: ["cli","chat","studio"]`. O DAG usa executor `local_process` em `sg_final` e `orchestrix_hermetic` nos demais.

Onde está: `triagem.json`; `pipeline.dag.json` nó `sg_final`.

Evidência real: `jq` em `triagem.json`; `legoloop legoloop-ai-motion-graphics` não é chave de `mapaComandos` (`cli.go:160-190`).

Como interfere no resultado final: triagem aponta para comando que não existe.

Como eliminar, passo a passo: 1. Trocar por `legoloop exec legoloop-ai-motion-graphics`. 2. Preencher `artefatos_ativos`. 3. `legoloop validate`.

## 3. Melhorias e sugestões

### M01 • Separar "plano de construção" de "processo de produção"

Qual é a melhoria: um campo `finalidade` (`construcao` ou `producao`) no DAG, e o `legoloop exec` avisar antes de rodar um plano de construção que reescreve código.
Onde deve ser implementada: `internal/dag/types.go` e `internal/cli/exec.go`.
Como vai interferir no resultado final: evita reexecutar planos concluídos.
Plano passo a passo: 1. Acrescentar o campo. 2. Aviso no `exec`. 3. Teste.

### M02 • `validate` com proveniência e referências

Qual é a melhoria: o `validate` conferir `context_in`, `ref` de `subprocesso`, caminhos de `artifact` e `stop_gate` sem `prompt`.
Onde deve ser implementada: `internal/cli/validate` e `internal/dag`.
Como vai interferir no resultado final: G01 a G04 aparecem antes da execução.
Plano passo a passo: 1. Chamar `ValidateProvenance`. 2. Consultar o `LoopStore` para cada `ref`. 3. Falhar com a lista.

### M03 • Carimbo de aprovação do Stop-Gate

Qual é a melhoria: gravar `{aprovado, quem, quando, gate}` no `output.artifact` do `stop_gate` aprovado.
Onde deve ser implementada: `internal/runner/runner.go`.
Como vai interferir no resultado final: aprovação rastreável e promoção isolada funcional.
Plano passo a passo: 1. Capturar o resultado do `Prompter`. 2. Escrever o JSON. 3. Teste com `--yes` e sem.

## 4. Hipóteses a verificar

- H1: `unit_no` com `write_boundary: strict` impede o LLM de alterar `internal/motion/*` fora de `context_out`. Prova: executar `t01` em copia descartável e ver `git diff`.
- H2: `executor: local_process` é aceito no `sg_final`. Prova: `legoloop validate` já passa; confirmar em `internal/dag` o valor válido.
- H3: com `--skills <raiz do repositório>` o `LoopStore` passa a ler `processos/` do repositório. Prova: rodar `legoloop run ... --skills .` só até o primeiro subprocesso de um DAG de teste (o `acervos[0]` vem de `caminhos.DirsLeitura(<cofre>)`).

Verificado e sem gap: `legoloop validate` aprova; `internal/motion` passa em `go test` e `go vet`; `scripts/beat_detect.py` existe; INTENT, SPEC, PLAN e a rota existem; os 4 Stop-Gates `sg_e*` têm `prompt(...)` no gate.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | `context_in` fantasma (dossier, curation) aborta a execução | `pipeline.dag.json` t11, t12; `provenance.go:30` |
| G02 | CRÍTICO | Subprocessos inexistentes; artefato do livro divergente | `pipeline.dag.json` t11, t12; `subloop.go:45` |
| G03 | ALTO | `sg_final` não compila nem testa | `pipeline.dag.json` sg_final; `orchestrix.go:116` |
| G04 | ALTO | Artefatos dos Stop-Gates inválidos; `sg_e01` aponta arquivo ausente | `pipeline.dag.json` sg_e01..e04; `isolated.go:319` |
| G05 | ALTO | Plano de construção de código pronto tratado como processo | `pipeline.dag.json` t01..t10; `internal/motion/` |
| G06 | MÉDIO | SKILL mínima, sem contrato | `SKILL.md` |
| G07 | MÉDIO | `APPROVED`/`COMPLETED` sem evidência | `pipeline.dag.json`; `memoria_execucao.json` |
| G08 | BAIXO | Triagem com comando inexistente | `triagem.json` |

Contagem: CRÍTICO 2 • ALTO 3 • MÉDIO 2 • BAIXO 1 • Melhorias 3.
