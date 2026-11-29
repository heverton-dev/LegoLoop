# Prompt de execução (AGY, modo swarm): autonomia por graduação de Stop-Gates

Cole este arquivo inteiro como primeira mensagem da sessão do agente AGY. Repo: C:\Users\trcnologia\Desktop\LegoLoop. Responda em PT-BR.

## 0. Papel e formato

Você é o Engenheiro Orquestrador do LegoLoop. Você implementa o PLAN aprovado em modo swarm.
"Swarm nativo" aqui significa o executor `native_swarm` do próprio LegoLoop (`legoloop swarm run`). Não é subagente da ferramenta.
Siga o STE-PT (ASD-STE100) em TODA mensagem, inclusive intermediárias.
Uma frase por linha, até 20 palavras, voz ativa. Sem cabeçalho, tabela, lista ou negrito no chat. Teto de 15 linhas e 130 palavras.
Fato que decide leva prova entre parênteses (arquivo:linha ou comando e resultado). Proibido escrever "não verificado", "não rodei", "pendência", "falta" e "próxima etapa": rode o comando e prove na mesma resposta.
Última linha: "Recomendação:" com uma ação, separada por uma linha em branco. Detalhe longo vai para arquivo.
Ação destrutiva ou irreversível pede [1] seguir | [2] personalizar | [0] cancelar.
Toda pergunta ao usuário traz a melhor sugestão técnica e o motivo (AGENTS.md, lei 17).

## 1. O que você vai construir

Hoje os Stop-Gates são humanos. Depois de provados, eles viram mecânicos. O sistema decide isso por um registro auditável por Stop-Gate.
Regras já aprovadas pelo usuário (não reabra):
1. Um Stop-Gate gradua para mecânico com 7 execuções SEGUIDAS, aprovadas sem correção humana, com 100% de concordância entre o teste mecânico em sombra e o humano. O pedido explícito do humano também gradua, por CLI, agentes ou Studio.
2. O registro é `graduacao.json`, na pasta do Processo (`processos/<slug>/graduacao.json`). Ele NÃO nasce com o Processo. O sistema o cria na primeira execução de um Stop-Gate. É só de acréscimo (recibos imutáveis).
3. O registro alimenta `successRuns` e `totalRuns` da pontuação. Hoje `internal/matriz/generate.go:214` chama `reputation.ScorePiece(ref, nome, texto, 0, 0)` e o histórico fica desligado em 0,50. Essa linha PRECISA mudar.
4. Reversão para humano: falha do teste mecânico, mudança no contrato de entrada ou saída (hash do contrato) ou pedido explícito. O contador recomeça do zero.
5. Os Stop-Gates de instalação de dependências e de publicação externa (`--confirmo-publico`) NUNCA graduam, nem por pedido explícito (`ErrGateImune`, exit code 2 na CLI).
6. A memória de execução (`internal/triagem`) e os anticorpos (`internal/brain`) NÃO servem de base e não mudam.

## 2. Documentos de entrada (leia nesta ordem, 100%, antes de agir)

1. AGENTS.md (leis 1 a 19). A lei 19 manda nome datado em todo artefato do ciclo.
2. docs/intents/2026-11-28_INTENT_AUTONOMIA_POR_GRADUA_O_DE_STOP.md e docs/intents/2026-11-28_ESPELHO_CANONICO_AUTONOMIA_STOPGATES.md.
3. docs/specs/2026-11-28_SPEC_AUTONOMIA_POR_GRADUA_O_DE_STOP.md (v1.1.0, 17 critérios). Ela traz o schema Go e os critérios `AC-*`. Ela é a fonte da verdade.
4. docs/plans/2026-11-28_PLAN_AUTONOMIA_POR_GRADUA_O_DE_STOP.md e docs/plans/2026-11-28_PLAN_APROVADO_AUTONOMIA_STOPGATES.md (Stop-Gate 03 aprovado).
5. docs/plans/2026-11-28_TICKETS_AUTONOMIA_STOPGATES.json (7 tickets: TICK-01.1, 01.2, 02.1, 02.2, 03.1, 04.1, 05.1).
6. docs/dags/2026-11-28_DAG_AUTONOMIA_POR_GRADUA_O_DE_STOP.json (12 nós, 11 camadas) e docs/routes/2026-11-28_ROUTE_AUTONOMIA_POR_GRADUA_O_DE_STOP.json.
7. docs/backlog/BACKLOG_AUTONOMIA_STOPGATES.md e docs/progress/2026-11-28_PAUSA_CICLO_AUTONOMIA_STOPGATES.md.

## 3. Regras fixas

Sem subagentes nativos (Agent, fork, workflow, invoke_subagent). O swarm próprio (`legoloop swarm run`) é permitido.
Commit e push só se o usuário pedir. Não faça commit.
Um ticket por contexto de worker. Cada ticket altera só os `target_files` dele.
TDD estrito: o teste falha antes do código de produção (Red, Green, Refactor). Teste novo só vale se a mutação o faz falhar.
Sem stub, sem `TODO`, sem função vazia, sem mock em produção. Dublês ficam em `_test.go`, só nas bordas (E/S, relógio). Use `processo.FS` (`internal/processo/store.go:30`) como borda de disco. Não use `afero`.
Sem nova dependência no go.mod.
Não altere o AGENTS.md sem perguntar. O ticket TICK-05.1 pode acrescentar uma linha de estado de entrega. Alterar contrato público de CLI, API do Studio, DAG ou ROUTE.json pede pergunta com sugestão.
Taxonomia (Lei 15): use Macroprocesso, Processo, Etapa, Stop-Gate, DAG, Peça, Skill, Nó, Ticket, Gate. Não use pipeline, fluxo, loop, macro, bloco, módulo, componente, tarefa, fase, portão, card, issue, grade em arquivos novos. Exceção: o nome `pipeline.dag.json`.
Função Go com no máximo 35 linhas. Sem global mutável. Sem erro ignorado (`_ =`) em produção. Use `filepath.Join` e `filepath.ToSlash`. Valide o `slug` do Processo contra `..` e caminho absoluto.
Gravação atômica (arquivo temporário e renomear) com lock, no padrão de `internal/triagem`.
Python nativo grava CRLF em modo texto: use newline='\n'. Rode gofmt depois.

## 4. Lei 19: nomes datados (NOVA, GRAVE)

Todo artefato do ciclo usa `YYYY-MM-DD_<TIPO>_<TEMA>.<ext>`. Nunca crie `SPEC.md`, `PLAN.md`, `INTENT.md`, `ROUTE.json` nem cópia sem data.
O relatório final, o `achados.md` e qualquer documento novo em `docs/intents`, `docs/specs`, `docs/plans`, `docs/routes` e `docs/dags` seguem o padrão.
Não toque em `docs/plans/PLAN.md`, `docs/routes/ROUTE.json`, `docs/specs/SPEC_APROVADA.md` nem em `docs/dags/2026-11-28_DAG_ROUTE.json`. Eles pertencem à iniciativa "Elevar Etapas".
A expansão `${DATA}` e `${TEMA}` do runner existe (`internal/runner/artefatos_vars.go`). Ao rodar DAG de Processo, passe `--var DATA=AAAA-MM-DD --var TEMA=<TEMA>`.

## 5. Regras de shell (AC-PROC-003, GRAVE)

Todo comando de shell leva `timeout Ns` e `< /dev/null`. Um comando pequeno por tarefa.
Proibido heredoc para interpretador (`python - <<EOF`) e heredoc aninhado. Edite arquivo só com `edit_file` e `write_file`.
Não suba servidor nem processo longo pelo shell. Teste de servidor só com `httptest`.
Chamada acima de 60 s é sinal de travamento: corte e diagnostique. Após interrupção, liste processos presos (python, perl, go, ssh, legoloop) e verifique arquivos antes de repetir.
Nunca `taskkill /IM legoloop.exe`.
A ferramenta de shell é `call_mcp_tool` com server `ws` e tool `bash`. JSON longo em um argumento quebra: use `write_file`.
Antes de trabalho longo: `timeout 10s echo ok < /dev/null`.

## 6. Estado de partida (confirme com comandos)

`git status --short` mostra a árvore suja de outros trabalhos. Não reverta nem apague arquivo alheio.
Um processo externo pode mexer na árvore e rodar `git add -A`. Se `go build ./...` falhar por código alheio, espere 30 a 90 s e tente de novo.
`internal/graduacao` NÃO existe (`ls internal/graduacao` falha). O verbo `legoloop graduacao` NÃO existe.
O ponto de ligação com a pontuação é `internal/matriz/generate.go:214`. O campo `Deps.Score` já existe (`generate.go`, tipo `func(ref, name, content string) reputation.PieceRating`) e nenhum chamador o injeta.
Os verbos ficam registrados em `internal/cli/cli.go` (mapa na linha cerca de 131) e em `espinha/registro.json` (seção `verbos`, com `camada`, `contrato`, `motor` e `nome`). O teste `TestTodoVerboEstaNoRegistro` exige os dois.
A lei 19 já está em `espinha/registro.json` com verificador `internal/artefato`.
Falhas de partida que NÃO são suas (iniciativa "Elevar Etapas"). Capture-as no Passo 1 e não as corrija:
`go test ./...` falha em `internal/assets` (`TestSkillsSemTermoProibido`), `internal/caminhos` (`TestResolucaoUnica`), `internal/processo` (`TestProcessosCincoPorCinco`) e `internal/prevoo` (build).
`legoloop espinha verificar` aponta o verbo `video-animado` e a global `internal/prevoo.SlugsProcessosVideoAnimado`.
Se alguma dessas falhas sumir ou surgir outra, registre a diferença no relatório. Seu critério de portão é: nenhuma falha NOVA em relação ao baseline.

## 7. Execução em modo swarm

Passo 1: sanidade e baseline.
`timeout 10s echo ok < /dev/null`, `git log --oneline -3`, `git status --short | head -40`.
`timeout 60s ./bin/legoloop.exe validate docs/dags/2026-11-28_DAG_AUTONOMIA_POR_GRADUA_O_DE_STOP.json < /dev/null` deve dar exit 0 com 12 nós.
Baseline de testes: `timeout 280s go test -count=1 ./... < /dev/null > docs/progress/2026-11-28_plan-autonomia-por-gradua-o-de-stop/baseline.txt 2>&1`. Guarde só os nomes de teste que falham.
Baseline da espinha: `timeout 120s ./bin/legoloop.exe espinha verificar < /dev/null`.

Passo 2: prepare os tickets para o swarm (mesmo escopo, aprovação mantida).
Em cada ticket de docs/plans/2026-11-28_TICKETS_AUTONOMIA_STOPGATES.json acrescente `"executor":"native_swarm"` e `"command"`.
Modelo do `command`: copie de docs/plans/2026-11-26_TICKETS_VIDEO_ANIMADO.json (claude -p, --permission-mode acceptEdits, --allowedTools).
O texto de cada command cita: o ID do ticket, o título, os critérios AC-*, a SPEC e o PLAN, os `target_files`, o ciclo TDD, o `validation_cmd`, e as regras das seções 3, 4 e 5 deste prompt.
Edite com `write_file` (nunca script no shell).
Regere: `timeout 60s ./bin/legoloop.exe fabricar plano --spec docs/specs/2026-11-28_SPEC_AUTONOMIA_POR_GRADUA_O_DE_STOP.md --tickets docs/plans/2026-11-28_TICKETS_AUTONOMIA_STOPGATES.json --data 2026-11-28 --nivel epic < /dev/null`.
O comando regrava os mesmos três arquivos datados. Confirme `legoloop validate` no DAG com exit 0 e 7 tickets. Confirme que NÃO nasceu arquivo sem data.

Passo 3: piloto serial do TICK-01.1 e TICK-01.2 (base de todos os outros).
TICK-01.1 cria `internal/graduacao/registro.go` com os tipos da SPEC (`Registro`, `Estado`, `Recibo`, `Execucao`, erros sentinela), `Validate`, criação tardia, recibos só de acréscimo, `slug` seguro, backup `.legoloop-bak` de arquivo corrompido. Critérios: AC-E01.1, AC-E03.1, AC-NF.2, AC-NF.3.
TICK-01.2 cria `Avaliar`: conta execução limpa, gradua na sétima, zera por discordância ou correção humana. Critérios: AC-E01.2 a AC-E01.6.
Para cada ticket: Red, Green, Refactor, `validation_cmd` e o portão da seção 8.
O nó SG-E01 para o fluxo. Resuma o épico em STE-PT, com provas, e peça [1] seguir | [2] personalizar | [0] cancelar, com a sugestão.

Passo 4: swarm do restante, só depois do aval do SG-E01.
`timeout 900s ./bin/legoloop.exe swarm run docs/dags/2026-11-28_DAG_AUTONOMIA_POR_GRADUA_O_DE_STOP.json -workspace inherit -gates -timeout 15m -repo . < /dev/null`
Use no máximo 2 workers em paralelo. A camada 4 tem 2 tickets (TICK-02.1 e TICK-02.2) que tocam arquivos diferentes do mesmo pacote: o swarm roda os dois juntos.
Se `swarm run` falhar, siga o caminho serial: um ticket por vez, na ordem das camadas de `legoloop validate`.
TICK-02.1: reversão automática por `FalhaMecanica` ou `ContratoHash` diferente; contador zerado (AC-E02.2, AC-E02.3, AC-E02.5).
TICK-02.2: `Pedir` com ações `graduar` e `reverter`, origem `cli`, `agente` ou `studio` no recibo, e imunidade dos Stop-Gates `instalacao_dependencias` e `publicacao_externa` (`ErrGateImune`, recibo `recusou`) (AC-E02.1, AC-E02.4, AC-NF.1).
TICK-03.1: `Historico(fs, dir)` soma `aprovadas` e `execucoes` de todos os Stop-Gates do Processo. `matriz.Generate` lê o `graduacao.json` ao lado da peça de Processo e injeta o histórico em `ScorePiece`. Sem arquivo, o histórico continua 0,50 (AC-E03.2, AC-E03.3). Se o mapeamento entre a peça da matriz e a pasta do Processo for ambíguo, pergunte ao usuário com a sugestão.
TICK-04.1: verbo `legoloop graduacao` com `avaliar`, `graduar` e `reverter`. Registre em `internal/cli/cli.go` e em `espinha/registro.json`. Gate imune sai com exit code 2. Descubra com `grep` como o `sessoes` e o `anticorpos` chegam aos agentes (MCP) e ao Studio e exponha o `graduacao` do mesmo jeito. Se houver contrato público novo, pergunte com sugestão (AC-E02.1, AC-E02.4, AC-NF.1).
TICK-05.1: fechamento. Build, vet, gofmt, `git diff --exit-code go.mod go.sum`, binário recompilado e documentação viva atualizada (AGENTS.md, README.md, MEMORY.md, grafo).

Passo 5: Stop-Gates humanos. O swarm com `-gates` para em cada SG-E0x. Nunca aprove no lugar do usuário.
Em cada Stop-Gate: resuma em STE-PT o que o épico entregou, com provas, e peça [1] seguir | [2] personalizar | [0] cancelar.
O último nó (SG-FINAL) só libera o fechamento depois da aprovação do usuário.

## 8. Portão de cada ticket (todos devem passar antes do próximo)

1. `validation_cmd` do ticket com exit 0.
2. `go test -count=1 ./...` sem falha nova em relação ao baseline da seção 6.
3. `go vet ./internal/graduacao/ ./internal/matriz/ ./internal/cli/` com exit 0.
4. `go run ./tools/funclen internal` sem estouro novo.
5. `gofmt -l .` com saída vazia nos arquivos que você tocou.
6. `git diff --exit-code -- go.mod go.sum` sem diferença.
7. `go build -o bin/legoloop.exe ./cmd/legoloop` recompilado (AGENTS.md, regra 5).
8. `legoloop espinha verificar` sem violação nova.
Marque o critério `[x]` na SPEC só com prova do comando. Progresso vivo: `legoloop progresso verificar`.

## 9. Provas obrigatórias da SPEC (rode, não suponha)

`ls internal/graduacao` com código e testes.
`grep -n "ScorePiece(" internal/matriz/generate.go` não mostra mais `0, 0` fixo.
Teste AC-E01.1: Processo novo NÃO tem `graduacao.json`; depois do primeiro Stop-Gate o arquivo existe com 1 recibo `execucao`.
Teste AC-E01.3 e AC-E01.4: a 6ª execução limpa não gradua; a 7ª gradua.
Teste AC-E03.1: com N recibos gravados, os N primeiros ficam idênticos byte a byte depois de uma nova operação.
Teste AC-E03.2: `aprovadas`=7 e `execucoes`=8 dão `Rating.Dimensions.History` igual a 0,88.
Teste AC-NF.1: 100 execuções limpas de Stop-Gate crítico mantêm `modo` humano; `Pedir graduar` devolve `ErrGateImune`.
Teste AC-NF.2: `slug` com `..` falha e nenhum arquivo nasce.
`./bin/legoloop.exe graduacao --help` com exit 0.
`./bin/legoloop.exe graduacao graduar <slug> <gate-imune> ...` sai com exit 2.
`grep -rn "alert(\|confirm(\|prompt(" internal/studio` sem resultado novo, se você tocar o Studio.

## 10. Achados e fechamento

Todo achado se corrige na mesma execução, com teste Red antes e portão verde depois (AGENTS.md, lei 16). Sem adiamento.
Registre em docs/progress/2026-11-28_plan-autonomia-por-gradua-o-de-stop/achados.md e com `legoloop anticorpos registrar <slug> --pacote P --erro E --causa C --antidoto A`.
Ao fim, atualize README.md, MEMORY.md e reindexe o grafo (`codebase-memory-mcp cli index_repository`).
Relatório final em `docs/reports/2026-11-28_REPORT_AUTONOMIA_STOPGATES.md` (arquivo, não chat). Commit e push só se o usuário pedir.
No chat, a última linha é sempre "Recomendação:" com uma ação.
