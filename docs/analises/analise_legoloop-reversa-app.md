# Análise • processo `legoloop-reversa-app`

Data: 2026-12-08 • Modo: somente leitura (única escrita: este relatório).

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-reversa-app/`: `pipeline.dag.json` (3 nós), `triagem.json`, `ANTICORPOS.md`. Não existem `anticorpos.json`, `memoria_execucao.json` nem `.processo.json` (`ls` da pasta).
- `skills/legoloop-reversa-app/SKILL.md` e `comandos/legoloop-legoloop-reversa-app.md`.
- Código: `internal/reversa/` (`reversa.go`, `motor_craft.go`), `internal/studioapps/preparar_onda.go`, `internal/orchestrix/backends.go` (`callClaude`, `runScript`), `internal/runner/runner.go`, `isolated.go`, `retry.go`, `internal/dag/provenance.go`.

Comandos executados (leitura):
- `bin/legoloop.exe validate processos/legoloop-reversa-app/pipeline.dag.json` → `✓ legoloop-reversa-app v1.0.0 — 3 nós válidos, sem ciclos`.
- `bin/legoloop.exe run processos/legoloop-reversa-app/pipeline.dag.json --non-interactive` → `erro: dag: nó "n01_classificar_e_inventariar" exige "MODO.json" em context_in, mas o arquivo não é gerado por nenhum nó ancestral nem existe no repositório (arquivo fantasma)`. Esse `run` pode ter regravado `.gemini/flight_record.json` (ver `analise_legoloop-studio-apps.md`, seção 0).
- `git status --short processos/legoloop-reversa-app internal/reversa` → `?? internal/reversa/` e `?? processos/legoloop-reversa-app/` (nada commitado).
- `grep -rn 'ValidarEnvelopeEstrito|ValidarMatrizParidadeEstrita' internal --include=*.go` (sem testes) → só as definições em `reversa.go:280,359`.
- `grep -rn "MaxAttempts|max_attempts" internal --include=*.go` (sem testes) → zero linhas.

Não executei Craft Anything CLI nem Ghidra (não são parte da leitura e exigem alvo real). Ver seção 4.

## 1. Como o processo funciona hoje (resumo)

Três nós:
- `n01_classificar_e_inventariar` (script): `legoloop studio-apps preparar-onda --onda $ONDA --json`. Artefato `EVIDENCE_ENVELOPE.json`.
- `n02_aprofundar_evidencias` (`skill`, `claude` via 9router, sonnet, 900 s, `max_attempts: 2`): deveria usar Craft CLI, Ghidra e MCP REA. Artefato `PARITY_MATRIX.json`.
- `n03_validar_gates_paridade` (script): `go test -count=1 ./internal/reversa`. Artefato `out/reversa_veredito.json`.

Caminho real: `legoloop studio-apps iniciar --origem reversa ...` grava `MODO.json`; `preparar-onda` chama `prepararViaReversa` (`internal/studioapps/preparar_onda.go:45-46`) que roda a extração determinística (`internal/reversa/motor_craft.go:78`). Esse caminho não executa o DAG.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • O DAG não parte: `MODO.json` é "arquivo fantasma"

O gap encontrado: `n01` declara `context_in: ["MODO.json"]`; nada o produz e ele não existe na raiz.

Onde está: `pipeline.dag.json` nó `n01_classificar_e_inventariar`; `internal/runner/runner.go:129`; `internal/dag/provenance.go`.

Evidência real: saída do `run` na seção 0.

Como interfere no resultado final: `legoloop exec legoloop-reversa-app` (o comando da SKILL) falha na partida. Os Gates 2 e 3 do processo nunca rodam pelo motor.

Como eliminar, passo a passo:
1. Declarar `MODO.json` como saída de um nó anterior (`studio-apps iniciar`) ou ler da pasta da onda (`--onda`).
2. Teste de DAG com `ValidateProvenance` (ver M01 do `analise_legoloop-studio-apps-harness.md`).
3. Verificar: `bin/legoloop.exe run processos/legoloop-reversa-app/pipeline.dag.json --non-interactive` passa da proveniência.

### G02 • CRÍTICO • Os Gates 2 e 3 (`ValidarEnvelopeEstrito`, `ValidarMatrizParidadeEstrita`) nunca são aplicados aos artefatos reais

O gap encontrado: as funções que implementam "leitura integral" e "zero casca" existem, mas nenhum código de produção as chama. O `n03` roda `go test ./internal/reversa`, que testa o código do pacote com dados de fixture, não o `EVIDENCE_ENVELOPE.json` nem o `PARITY_MATRIX.json` do alvo.

Onde está: `internal/reversa/reversa.go:279-280,358-359`; `pipeline.dag.json` nó `n03_validar_gates_paridade` (`command: go test ...`).

Evidência real: `grep -rn 'ValidarEnvelopeEstrito|ValidarMatrizParidadeEstrita' internal --include=*.go` (sem testes) → só as duas definições.

Como interfere no resultado final: um envelope com `arquivos_lidos < arquivos_total` ou uma matriz com "casca" passa. O anticorpo AC-REV-01 ("nunca aceitar envelope com arquivos_lidos < arquivos_total") não tem enforço. Foi justamente o erro que o guia global registra como grave (REA raso).

Como eliminar, passo a passo:
1. Criar subcomando `legoloop reversa validar --envelope EVIDENCE_ENVELOPE.json --matriz PARITY_MATRIX.json` que carrega os JSON e chama as duas funções (exit 1 se reprovar).
2. Trocar o `command` do `n03` por esse subcomando.
3. Gate: `exit_code == 0 && has_pattern('out/reversa_veredito.json','"aprovado":\s*true')`.
4. Teste: envelope com 9 de 10 arquivos lidos reprova. `timeout 120s go test ./internal/reversa < /dev/null`.

### G03 • CRÍTICO • Artefatos são stdout de comandos que não os produzem: o envelope e o veredito são texto de outro comando

O gap encontrado:
- `n01` declara `EVIDENCE_ENVELOPE.json` como artefato, mas `preparar-onda --json` imprime o resultado do despachante (`ResultadoPrepararOnda`). Se o arquivo não existe no worktree, o motor grava o stdout nele.
- `n03` declara `out/reversa_veredito.json`, e `go test` imprime texto (`ok  \tgithub.com/...`). O motor grava esse texto no `.json`.
- O gate de `n01` e `n02` é `file_exists(...)`: passa com qualquer conteúdo.

Onde está: `internal/orchestrix/backends.go:261`; `pipeline.dag.json` nós `n01`, `n03`; `internal/studioapps/preparar_onda.go:30` (campo `Reversa` do resultado).

Evidência real: leitura de `runScript` (`if !artifactExists(...) writeArtifact(root, artifact, out)`) e dos comandos do DAG. O `n01` também herda a perda do worktree (G05).

Como interfere no resultado final: `EVIDENCE_ENVELOPE.json` e `out/reversa_veredito.json` podem ser lixo textual com gate verde. O próximo nó e o operador confiam em evidência que não existe.

Como eliminar, passo a passo:
1. Fazer `preparar-onda` (ou `reversa extrair`) gravar `FILE_INVENTORY.json`, `EVIDENCE_ENVELOPE.json` e `PARITY_MATRIX.json` em `--onda` e imprimir só o caminho.
2. Em `backends.go:261`, recusar artefato `.json` com conteúdo que não é JSON.
3. Usar `output.schema` com esquemas `evidence_envelope.v1` e `parity_matrix.v1` (o runner já valida: `runner.go`, `evalSchema`).
4. Teste: nó com stdout não-JSON falha.

### G04 • ALTO • O `n02` não consegue usar Craft CLI, Ghidra nem MCP REA: o executor `skill` chama `claude -p` sem ferramentas

O gap encontrado: `callClaude` roda `claude -p --tools "" --strict-mcp-config --safe-mode --no-session-persistence` em pasta temporária vazia. O nó descreve "Craft CLI, Ghidra e MCP REA"; o modelo só devolve texto, sem ler o alvo.

Onde está: `internal/orchestrix/backends.go:177-184` (`callClaude`); `pipeline.dag.json` nó `n02` (`type: skill`, `harness: claude`, `via: 9router`).

Evidência real: leitura de `callClaude`: `"--tools", ""`, `"--strict-mcp-config"`, `cwd` em `os.MkdirTemp`; comentário "sem ferramentas, sem MCP".

Como interfere no resultado final: o `PARITY_MATRIX.json` do `n02` vem do texto do modelo sobre o inventário que entrou no prompt (se entrou), sem leitura dos arquivos. É evidência por infêrncia, não por leitura. Para `via: 9router` a rota passa por `callRouter`, também sem ferramentas.

Como eliminar, passo a passo:
1. Trocar o `n02` por `script` determinístico (`legoloop reversa aprofundar`) que lê cada arquivo do inventário e grava as evidências.
2. Se mantiver o modelo, injetar no prompt o conteúdo lido (em lotes) e validar a saída por schema.
3. Teste: matriz que cita arquivo não listado em `FILE_INVENTORY.json` reprova.

### G05 • ALTO • `n03` roda `go test` em worktree de HEAD, onde `internal/reversa` não existe (não rastreado)

O gap encontrado: `n03` é `isolated`; o motor cria `git worktree add --detach <tmp> HEAD`. `internal/reversa/` e `processos/legoloop-reversa-app/` estão como `??` (não commitados). O `go test ./internal/reversa` não acha o pacote. O mesmo vale para `n01` e para a perda das saídas em `projetos/` (`.gitignore:68`).

Onde está: `internal/runner/isolated.go:46,81,298`; `git status --short` (seção 0).

Evidência real: `git status --short processos/legoloop-reversa-app internal/reversa` → duas linhas `??`.

Como interfere no resultado final: `n03` falha com "directory not found" (por código) ou roda cópia antiga. Quando o pacote for commitado, o teste ainda não valida o alvo (G02).

Como eliminar, passo a passo:
1. Commitar o processo e o pacote (com autorização do operador) ou usar `execution.mode: inline` nos três nós.
2. Teste de contrato: todo caminho citado em `command`/`ref` está rastreado.

### G06 • ALTO • Base legal (Gate 1) e anti-vendor-lock sem nó nem parada humana

O gap encontrado: a descrição fala em "Gate 1 (base legal)", mas nenhum nó é `stop_gate` e `upstream_signatures.base_legal` é só texto. A base legal vem de `MODO.json` (G01). Engenharia reversa de binário/APK/IPA com `--quebrar-vendor-lock` não exige aprovação humana registrada no DAG.

Onde está: `pipeline.dag.json` (`upstream_signatures`, nenhum nó `stop_gate`); `skills/legoloop-reversa-app/SKILL.md`; `internal/reversa/reversa.go:149` (`ValidarPedido`).

Evidência real: `grep -c stop_gate pipeline.dag.json` → 0.

Como interfere no resultado final: o risco legal fica no CLI; o processo não prova quem autorizou nem quando.

Como eliminar, passo a passo:
1. Inserir `n00_base_legal` (`stop_gate`) com `prompt(...)` mostrando alvo, base legal e `--quebrar-vendor-lock`.
2. Gravar `AUTORIZACAO_REVERSA.json` (quem, quando, base) e colocá-lo em `context_in` do `n01`.
3. Teste: DAG sem a autorização não executa o `n01`.

### G07 • ALTO • Variáveis não declaradas; `max_attempts` ignorado

O gap encontrado: `$ONDA` não é declarada; variável ausente vira vazia (`backends.go:290`). `limits.max_attempts` (1 e 2) não é lido; o motor repete até 2 vezes: o `n02` (modelo, 900 s) roda 2 vezes, o que coincide com o `2` declarado por acaso, e `n01`/`n03` rodam 2 vezes apesar do `1`.

Onde está: `pipeline.dag.json`; `internal/orchestrix/backends.go:290`; `internal/runner/retry.go:11,27`.

Evidência real: `grep -rn "MaxAttempts|max_attempts" internal --include=*.go` (sem testes) → zero linhas.

Como interfere no resultado final: `--onda ""` faz o `preparar-onda` recusar só dentro do CLI; extração (`craft-anything-cli --deep`) pode repetir em alvos grandes.

Como eliminar, passo a passo:
1. `retry.go` ler `n.Limits.MaxAttempts`.
2. Declarar variáveis obrigatórias e recusar vazias em `backends.go:290`.
3. Testes correspondentes.

### G08 • MÉDIO • Inconsistências internas do DAG e da SKILL

O gap encontrado:
- `n01` tem `output.gate: file_exists('EVIDENCE_ENVELOPE.json')` e `verification.gate: exit_code == 0`: dois gates diferentes no mesmo nó. O `n02` usa `file_exists` nos dois; só o `n01` diverge.
- `n01` e `n02` listam `PARITY_MATRIX.json` e `EVIDENCE_ENVELOPE.json` em `context_out`; o `n02` reescreve o envelope do `n01` (mesmo nome), sem versionar.
- `triagem.json`: `artefatos_ativos: null`; os slashes `/legoloop-reversa-app-evidencias` e `-validar` não têm arquivo (`comandos/` só tem `legoloop-legoloop-reversa-app.md`). O `flag_cli` `--etapa n02_...` não existe no `studio-apps iniciar`.
- `supervision_level: micro` e `max_parallel_subagents: 1`, enquanto `subagents_allowed: false`.
- SKILL: o comando principal (`studio-apps iniciar --origem reversa ...`) não executa o DAG; o final da SKILL manda `legoloop exec legoloop-reversa-app`, que falha (G01).

Onde está: `pipeline.dag.json` (`n01`, `execution_strategy`); `triagem.json`; `SKILL.md`.

Evidência real: leitura dos três arquivos; `ls skills/legoloop-reversa-app/comandos`.

Como interfere no resultado final: gates divergentes confundem a auditoria; o roteamento cai no vazio.

Como eliminar, passo a passo:
1. Unificar `output.gate` e `verification.gate` (o mais forte) e renomear o envelope do `n02` (`EVIDENCE_ENVELOPE.v2.json`).
2. Preencher `artefatos_ativos` e criar os slashes ou removê-los.
3. Corrigir `supervision_level`/`max_parallel_subagents` ou o texto.

### G09 • MÉDIO • Faltam `anticorpos.json` e `memoria_execucao.json`; um anticorpo só; nada versionado

O gap encontrado: o processo tem 1 anticorpo em Markdown (AC-REV-01) e nenhum arquivo estruturado, ao contrário dos demais processos. Todo o processo e o pacote `internal/reversa` estão sem commit.

Onde está: `processos/legoloop-reversa-app/` (3 arquivos); `git status`.

Evidência real: `ls processos/legoloop-reversa-app` → `ANTICORPOS.md pipeline.dag.json triagem.json`.

Como interfere no resultado final: o motor não injeta anticorpos; a retomada não tem memória.

Como eliminar, passo a passo:
1. Criar os dois JSON pelo CLI (`legoloop anticorpos registrar legoloop-reversa-app ...`).
2. Acrescentar anticorpos para G02 e G03.
3. Commitar (com autorização do operador).

## 3. Melhorias e sugestões

### M01 • Subcomando `legoloop reversa` com as 3 etapas determinísticas
Qual é a melhoria: `reversa extrair|validar` com saída em arquivos, sem LLM.
Onde: `internal/cli/reversa.go` + `internal/reversa`.
Como vai interferir: os gates passam a valer sobre o alvo real (G02, G03).
Plano: 1. Comando. 2. Chamar `ValidarEnvelopeEstrito`/`ValidarMatrizParidadeEstrita`. 3. Teste de reprovação.

### M02 • Ligar ao `fabricar-apps`
Qual é a melhoria: o ramo `origem=reversa` da cadeia chamar este DAG e entregar `PARITY_MATRIX.json` ao `studio-apps`.
Onde: `processos/legoloop-fabricar-apps`.
Como vai interferir: torna real o que a SKILL promete.
Plano: 1. Corrigir G01-G05. 2. `inputs` e `sub_artifact`. 3. Teste de contrato.

### M03 • Matriz de rastreabilidade com status migrado/adiado/descartado
Qual é a melhoria: usar o formato do guia (tabela feature original → destino, com motivo).
Onde: `PARITY_MATRIX.json` (`schemas/parity_matrix.v1.json`).
Como vai interferir: evita recorte reduzido declarado como completo.
Plano: 1. Esquema. 2. `output.schema`. 3. Teste.

## 4. Hipóteses a verificar

- H1: `craft-anything-cli.exe` existe e responde. Provar: `LocalizarCraftCLI()` (`motor_craft.go:29`) em teste com `--version`.
- H2: `go test` no worktree falha por pacote ausente. Provar: `git worktree add --detach %TEMP%\x HEAD` e `ls internal/reversa` (remover depois).
- H3: o `n02` recebe o inventário no prompt. Provar: ler `prepareSkillPrompt` e o prompt gerado em modo seco.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | `MODO.json` arquivo fantasma | pipeline.dag.json n01, runner.go:129 |
| G02 | CRÍTICO | Gates 2 e 3 nunca aplicados | reversa.go:280,359 |
| G03 | CRÍTICO | Artefatos são stdout alheio | backends.go:261 |
| G04 | ALTO | `n02` sem ferramentas | backends.go:177-184 |
| G05 | ALTO | `go test` em HEAD sem o pacote | isolated.go:46,81 |
| G06 | ALTO | Base legal sem parada humana | pipeline.dag.json |
| G07 | ALTO | Variáveis; `max_attempts` ignorado | retry.go:11 |
| G08 | MÉDIO | Inconsistências DAG/SKILL/triagem | pipeline.dag.json, triagem.json |
| G09 | MÉDIO | Sem anticorpos.json/memória; nada commitado | processos/legoloop-reversa-app/ |

Contagem: CRÍTICO 3 • ALTO 4 • MÉDIO 2 • BAIXO 0 • Melhorias 3.
