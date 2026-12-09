# Análise • processo `legoloop-mega-pipeline`

Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido: `processos/legoloop-mega-pipeline/` (`pipeline.dag.json`, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`), `skills/legoloop-mega-pipeline/SKILL.md` (21 801 bytes, lido inteiro), `comandos/legoloop-legoloop-mega-pipeline.md` (nome).
Lido do motor: `internal/dag/provenance.go` (1-84), `internal/runner/runner.go:112-135`, `internal/orchestrix/prompt.go:126-141`, `internal/orchestrix/subloop.go:45-56`, `internal/orchestrix/unit_retention.go`, `internal/orchestrix/unit.go`, `internal/studiodoc/store.go:27-40`, `internal/cli/commands.go:94-99 e 343-352`, `internal/runner/mutation.go:61`.
Comandos executados (leitura): `bin/legoloop.exe validate processos/legoloop-mega-pipeline/pipeline.dag.json` (✓ 7 nós válidos, sem ciclos), `bin/legoloop.exe fabricar entrevista` (sem argumento), `sha256sum` de 3 documentos, `ls` de refs e artefatos, `grep`, `git log`.
Limite: não executei o processo (LLM, gates). Falhas de execução vêm de código e estão marcadas "por código".

## 1. Como o processo funciona hoje (resumo)

Sétima camada, 7 nós lineares. l1-concepcao (`script` `legoloop fabricar entrevista`), l2-design (`skill` impeccable → `DESIGN.md`), l3-triade (`skill` aidd-spec → SPEC), l3b-swarm (`skill` legoloop-swarm → `docs/reports/SWARM_RUN_REPORT.json`), l4-tdd (`skill` aidd-tdd → `docs/reports/TDD_REPORT.md`), l5-homologue (`skill` aidd-homologue → `docs/reports/REPORT_FINAL.md`), l6-fechar-canonico (`subprocesso` `fechar` → `bin/legoloop.exe`).
O motor resolve `ref: skills/<x>` no cofre `~/.aidd/canonical` (`prompt.go:131`, `commands.go:94-99`): `ls ~/.aidd/canonical/skills/{impeccable,aidd-spec,aidd-tdd,aidd-homologue,legoloop-swarm}` existem (verificado). Os 5 nós `skill` resolvem.
O nome do DAG é `mega-processo`; a pasta e a SKILL se chamam `legoloop-mega-pipeline`. O arquivo não tem `id`.

## 2. Gaps, erros, bugs e defeitos

### G01 • CRÍTICO • `context_in: ["docs/specs/"]` do l1 é um diretório sem produtor: a partida aborta por "arquivo fantasma"

O gap encontrado: o nó l1 é o primeiro nó (sem `depends_on`) e declara como entrada o diretório `docs/specs/`. A validação de proveniência só aceita arquivo regular ou arquivo produzido por nó ancestral.
Onde está: `pipeline.dag.json` nó `l1-concepcao` (`context_in`); `internal/dag/provenance.go:21-40`; `internal/runner/runner.go:129`.
Evidência real: `provenance.go:36-40` `fileExists` devolve `err == nil && !st.IsDir()`; `ls -d docs/specs` confirma que existe como diretório. `searchAncestors` (`provenance.go:47-69`) não acha nada para nó sem `depends_on`. `provenance.go:30` devolve `arquivo fantasma`. `grep -rn ValidateProvenance internal/cli/*.go` não acha nada: `legoloop validate` NUNCA chama essa checagem, por isso o `validate` deu ✓.
Como interfere no resultado final: `legoloop exec` aborta antes do l1. O mega processo não roda nenhum nó. Além disso, l1 (INTENT) depender de `docs/specs/` inverte a ordem lógica INTENT → SPEC.
Como eliminar:
1. Em `pipeline.dag.json` l1, trocar `context_in` por `[]` (o l1 não consome arquivo) e declarar `inputs` com a ideia (`docs/ideias/${DATA}_IDEIA_${TEMA}.md`).
2. Fazer `legoloop validate` chamar `ValidateProvenance(".")` (`internal/cli/validate*.go`) e avisar.
3. Teste em `internal/dag/provenance_test.go`: `context_in` com diretório e sem produtor falha.
4. Verificação: `bin/legoloop.exe validate processos/legoloop-mega-pipeline/pipeline.dag.json` passa a falhar com o DAG antigo e passar com o novo.

### G02 • CRÍTICO • l1 chama `legoloop fabricar entrevista` sem subcomando nem sessão: o comando sai com código 2

O gap encontrado: `command` do l1 é `["legoloop","fabricar","entrevista"]`. O uso exige `iniciar "<ideia>"`, `responder`, `concluir`, `intent` ou `ui`. A entrevista é interativa e multi-turno; um nó `script` não conversa.
Onde está: `pipeline.dag.json` nó `l1-concepcao` (`command`).
Evidência real: `bin/legoloop.exe fabricar entrevista` → `Uso: legoloop fabricar entrevista iniciar "<ideia>", responder <sessao> "<texto>", concluir <sessao>, intent <sessao> ou ui.` e `exit=2`. `runScript` (`backends.go:261-262`) grava o stdout como artefato se o arquivo não existir: o texto de uso viraria `docs/intents/${DATA}_INTENT_${TEMA}.md`, e o gate `file_exists` passaria.
Como interfere: no melhor caso o nó falha; no pior, a INTENT é o texto de uso do comando e o resto do pipeline constrói sobre lixo.
Como eliminar:
1. Trocar l1 por nó `skill` (`skills/legoloop-concepcao`) com gate `has_pattern(..., 'Resultado Esperado')`, ou por nó `script` `legoloop fabricar entrevista intent $SESSAO` depois de uma entrevista feita no chat.
2. Gate com `word_count >= 100` e `!has_pattern('Uso:')`.
3. Verificação: executar o comando isolado e conferir exit 0.

### G03 • CRÍTICO • O nó l6 usa `ref: fechar`; não existe sub-loop com esse id e o artefato `bin/legoloop.exe` não nasce na pasta estéril

O gap encontrado: `type: subprocesso`, `ref: fechar`. O Studio Store procura `fechar.studio.json`, `fechar/fechar.studio.json` ou o arquivo antigo; a pasta do processo se chama `legoloop-fechar`. O artefato final (`bin/legoloop.exe`) e o gate `file_exists('bin/legoloop.exe')` esperam um binário compilado dentro do sub-loop estéril.
Onde está: `pipeline.dag.json` nó `l6-fechar-canonico` (`ref`, `output.artifact`); `internal/orchestrix/subloop.go:45-54`; `internal/studiodoc/store.go:27-40`.
Evidência real: `ls processos | grep -E '^(fechar|legoloop-fechar)$'` → só `legoloop-fechar`; `ls processos/fechar*` → `No such file or directory`. `subloop.go:50` devolve `sub-loop %q não encontrado`. Mesmo que o id fosse `legoloop-fechar`, `finalizeSubloop` (`subloop.go:243-267`) lê `bin/legoloop.exe` na pasta temporária e a copia para o pai: um executável também não é "copiado" para a pasta estéril via `inputs`.
Como interfere: o fechamento canônico (manual, livro, build) falha na partida do nó. O mega processo termina sem fechar e a "recompilação obrigatória" da SKILL é apenas texto.
Como eliminar:
1. Trocar `ref` por `legoloop-fechar` e declarar `inputs` (`docs/reports/REPORT_FINAL.md`, slug).
2. Trocar o artefato final por `out/fechamento_result.json` e o gate por `has_pattern('"etapas_concluidas"')`.
3. Mover a compilação (`go build -o bin/legoloop.exe ./cmd/legoloop`) para nó `script` no pai, após o filho.
4. Verificação: `bin/legoloop.exe validate`, `ls bin/legoloop.exe` após o nó script.

### G04 • ALTO • O processo não tem nenhum Stop-Gate humano, embora a SKILL declare 4 (mais 1 por épico)

O gap encontrado: a SKILL exige Stop-Gates 01 a 04 e por épico ("intransponível"). O DAG tem 7 nós e zero `stop_gate`.
Onde está: `SKILL.md` seções 1, 3 e 8; `pipeline.dag.json`.
Evidência real: `grep -c stop_gate processos/legoloop-mega-pipeline/pipeline.dag.json` → 0.
Como interfere: a lei "nunca inicie o Build sem a Tríade" e "nunca ignore um Stop-Gate" não é imposta por nó nenhum. O l4 (TDD) pode rodar logo após o l3, sem aprovação da SPEC.
Como eliminar:
1. Inserir `sg1_intencao` (após l1), `sg2_spec` (após l3), `sg3_triade` (antes do l4) e `sg4_entrega` (antes do l6), todos `type: stop_gate` com `prompt(...)`.
2. Repassar `Prompter` ao sub-loop (ver `analise_legoloop-fabricar-processos.md` G04) para o l6.
3. Verificação: `legoloop validate` e teste de ordem dos nós.

### G05 • ALTO • A SKILL promete subprocessos que o DAG não tem (Tríade PLAN+ROUTE, épicos, REA, canonize)

O gap encontrado: a SKILL descreve 5 subprocessos (Concepção, REA/Design, SPEC+PLAN+ROUTE, TDD por Épico, Homologação), tabela de roteamento por nível e comandos `/canonize`. O DAG tem 7 nós: l3-triade só grava a SPEC (não grava PLAN nem ROUTE) e l4-tdd roda uma skill, sem loop por épico.
Onde está: `SKILL.md` seção 3; `pipeline.dag.json` nó `l3-triade` (`output.artifact` = SPEC).
Evidência real: `l3-triade` `context_out: ["docs/specs/${DATA}_SPEC_${TEMA}.md"]` (um arquivo); a SKILL exige "Tríade Inegociável" de 3 arquivos. `ls docs/routes/2026-11-07_ROUTE_MEGA_PROCESSO.json` → `No such file or directory` (a rota citada em `upstream_signatures`).
Como interfere: a regra "Build só com ROUTE no disco" não é imposta; o l4 constrói sem rota.
Como eliminar: acrescentar nós `l3c-plano` e `l3d-rota` com gates (`file_exists` + `legoloop validate docs/routes/...`) e `depends_on` correto; ou reduzir a SKILL ao que o DAG faz.

### G06 • ALTO • `verification.command` e `test_seam` são campos mortos; TDD e `go test ./...` não rodam em nó nenhum

O gap encontrado: os 7 nós declaram `verification.command: "go test -count=1 ./..."` e `test_seam: {type, target}`; o `tdd_enforced: true` do DAG não tem nó de teste.
Onde está: `pipeline.dag.json` (todos os nós); `internal/orchestrix/unit_retention.go:32-56`; `internal/orchestrix/unit.go:19 e 85`.
Evidência real: `grep -rn 'Verification\[' internal --include=*.go` só acha `unit_retention.go` (chaves `diagnostic_command`, `diagnostic_args`, `diagnostic`), usadas só por nó `unit_no`. `test_seam` é lido só nas chaves `file` e `signature` (`unit.go:19`, `85`); aqui as chaves são `type` e `target`.
Como interfere: os nós "passam" por `file_exists`; ninguém executa `go test`. O l4-tdd é uma skill que só precisa gravar `TDD_REPORT.md`.
Como eliminar:
1. Acrescentar nó `script` `l4b_testes` (`go test -count=1 ./...`) com gate `exit_code == 0` após l4, e outro (`go vet ./...`).
2. Remover `verification.command` morto ou mudar para o formato lido pelo motor.
3. Verificação: `go test -count=1 ./internal/dag` após adicionar teste que rejeita `verification.command` em nó não `unit_no`.

### G07 • ALTO • Gates `file_exists` aprovam relatórios vazios; artefatos com nome fixo e na raiz

O gap encontrado: os 7 gates são `file_exists`. `DESIGN.md`, `docs/reports/SWARM_RUN_REPORT.json`, `docs/reports/TDD_REPORT.md` e `docs/reports/REPORT_FINAL.md` não têm data nem tema.
Onde está: `pipeline.dag.json` (`output.artifact`, `verification`).
Evidência real: leitura; `ls DESIGN.md` → não existe hoje, então qualquer `DESIGN.md` futuro seria desta execução ou de outro projeto. A SKILL regra 6 manda `YYYY-MM-DD_<NOME>.<ext>`.
Como interfere: viola a Lei de datação ISO; duas execuções sobrescrevem `REPORT_FINAL.md`; o gate não detecta relatório de execução anterior.
Como eliminar: renomear para `docs/reports/${DATA}_REPORT_TDD_${TEMA}.md` etc.; gate `has_pattern` de seção e `word_count`; teste de nomes.

### G08 • MÉDIO • `upstream_signatures` com hashes soltos que não batem com nenhum arquivo, e rota inexistente

O gap encontrado: `intent`, `plan`, `spec` são 3 sha256 sem caminho; `route` é caminho sem hash.
Onde está: `pipeline.dag.json` `upstream_signatures`.
Evidência real: `sha256sum` dos documentos `*MEGA*` existentes em `docs/` → `93e33dbe…`, `35e8e514…`, `33a34a27…`; os hashes do DAG são `9812a677…`, `ec6576b2…`, `2b6b66e1…`: nenhum bate. `docs/routes/2026-11-07_ROUTE_MEGA_PROCESSO.json` não existe (existe só `2026-11-16_ROUTE_MEGA_PLANO_PRODUCAO.json`).
Como interfere: rastro de assinatura não verificável; qualquer verificação de integridade falharia, ou passaria por não existir.
Como eliminar: usar `{path, sha256}` e conferir na partida; atualizar para os documentos reais ou remover.

### G09 • MÉDIO • `rollback_strategy: git_reset` e `checkpoint_commit` não têm implementação e conflitam com a política do projeto

O gap encontrado: todos os nós declaram `rollback_strategy: git_reset`; a política diz `git_strategy: checkpoint_commit`, `commit_on_node_pass: true`.
Onde está: `pipeline.dag.json` `execution_strategy.rollback_policy` e nós.
Evidência real: `grep -rn 'git_reset\|checkpoint_commit' internal --include=*.go` (sem testes) não acha nada. O único `git reset --hard` do motor está em `internal/runner/mutation.go:61`, aplicado a diretório isolado.
Como interfere: o contrato promete checkpoint e rollback; nada acontece. Se alguém implementar como está, o motor faria commit automático, o que contraria a regra do projeto (commit só a pedido do usuário).
Como eliminar: remover os campos ou registrar a decisão no DAG (`rollback_strategy: abort_and_pause`); teste que rejeita valor sem implementação.

### G10 • MÉDIO • `limits.max_attempts: 3` e `timeout_seconds: 300` não são lidos; l4/l6 precisam de mais

O gap encontrado: todo nó declara `max_attempts: 3`; o motor repete 2 vezes. O l4 (TDD completo) e o l6 (fechamento com build) têm 300 s.
Onde está: `pipeline.dag.json` `limits`; `internal/runner/retry.go:11`.
Evidência real: `const MaxNodeRetries = 2`; `grep -rn 'max_attempts' internal --include=*.go` não aparece em `retry.go`.
Como interfere: o contrato diz 3, o real é 2; 300 s é pouco para `go test ./...`.
Como eliminar: ler `Limits.MaxAttempts`; subir o timeout do l4 e l6 (>= 1800 s).

### G11 • MÉDIO • Nome divergente em 5 lugares

O gap encontrado: DAG `name: mega-processo`, triagem `processo: mega-processo`, ANTICORPOS `processo: mega-processo`, comandos `/mega-processo-*`, pasta e SKILL `legoloop-mega-pipeline`, comando `/legoloop-mega-processo` na triagem. O DAG não tem `id`.
Onde está: `pipeline.dag.json:name`, `triagem.json:processo`, `ANTICORPOS.md`, `SKILL.md` (`name:`).
Evidência real: leitura dos 4 arquivos; `espinha/registro.json:486` registra `legoloop-mega-pipeline`. `ls skills/legoloop-mega-pipeline/comandos` → `legoloop-legoloop-mega-pipeline.md` (nome duplicado; nenhum `mega-processo-*.md`).
Como interfere: o roteador de triagem aponta para `/mega-processo-concepcao` etc. (7 slashes), que não existem; ferramentas que indexam por `name` encontram outro processo.
Como eliminar: padronizar em `legoloop-mega-pipeline` nos 5 arquivos; criar ou remover slash commands; teste de nomes.

### G12 • MÉDIO • `anticorpos.json` vazio e `memoria_execucao.json` parada em 2026-11-14; sem classificação de erros reais

O gap encontrado: `dominio: []`, `globais: []`. A pasta tem histórico de 3 commits de sincronização e nenhuma regra aprendida.
Onde está: `anticorpos.json`, `memoria_execucao.json`.
Evidência real: leitura; `git log -3 -- processos/legoloop-mega-pipeline` → `89b4166`, `d8994f3`, `9decf76` ("chore: sincronizar").
Como interfere: os erros G01..G03 deste relatório não ficam registrados e voltam.
Como eliminar: registrar anticorpos ("`context_in` com diretório", "script interativo sem subcomando") e referenciar em `ANTICORPOS.md`.

### G13 • BAIXO • Dados de roteamento inconsistentes com a SKILL

O gap encontrado: l4 usa `fallback: "llama3.1:8b"` (modelo local não listado no mapeamento da SKILL); l2/l3/l5/l6 usam `mode: auto` com `combo`; l3b usa `fallback: code-free`.
Onde está: `pipeline.dag.json` `routing`.
Evidência real: leitura; a SKILL seção 4 lista `flash`/`flash-lite` como fallback e `t-*` como modelo.
Como interfere: ruído; o motor tenta modelo fora do inventário (`legoloop doctor`).
Como eliminar: alinhar com `legoloop doctor --json` e a tabela da SKILL.

## 3. Melhorias e sugestões

### M01 • `legoloop validate` rodar a checagem de proveniência
Qual é a melhoria/sugestão: chamar `ValidateProvenance` (e verificar refs de skill/sub-loop, comandos de script e artefatos finais) no `validate`.
Onde deve ser implementada: `internal/cli/validate*.go` e `internal/dag/provenance.go`.
Como vai interferir: pega G01 e G03 antes da execução.
Plano: 1. chamar `d.ValidateProvenance(".")`; 2. checar `ref` de `subprocesso` via Store; 3. teste; 4. `go test ./internal/dag ./internal/cli`.

### M02 • Teste de contrato SKILL × DAG
Qual é a melhoria/sugestão: comparar nós, stop-gates e artefatos citados na SKILL com o DAG.
Onde deve ser implementada: `internal/artefato/`.
Como vai interferir: evita G04, G05, G11.
Plano: 1. extrair IDs da SKILL; 2. comparar; 3. teste.

### M03 • Dividir o mega processo em fases com checkpoint
Qual é a melhoria/sugestão: separar Concepção/Planejamento (l1..l3) de Construção (l4..l6); usar `fabricar-pecas`, `fabricar-processos` e `cadeia-fabricacao` onde coubesse.
Onde deve ser implementada: `processos/legoloop-mega-pipeline/pipeline.dag.json`.
Como vai interferir: reduz a duplicação com `legoloop-cadeia-fabricacao` (mesmo objetivo, estrutura diferente).
Plano: 1. mapear nós duplicados; 2. decidir qual processo permanece; 3. aposentar o outro.

### M04 • Loop por Épico com Stop-Gate
Qual é a melhoria/sugestão: implementar o l4 como loop (`foreach` sobre os épicos da SPEC) com `stop_gate` por épico.
Onde deve ser implementada: `pipeline.dag.json` l4 e `internal/runner`.
Como vai interferir: cumpre a lei da SKILL.
Plano: 1. extrair épicos da SPEC; 2. gerar nós; 3. teste.

## 4. Hipóteses a verificar

H1: `legoloop exec` aborta no l1 com `arquivo fantasma`. Provar com `legoloop exec legoloop-mega-pipeline --var DATA=2026-12-08 --var TEMA=teste` em pasta temporária e executor fake.
H2: o Store não acha `fechar`. Provar com `legoloop list` e `go test ./internal/studiodoc`.
H3: l1 grava o texto de uso como INTENT. Provar executando o nó com executor fake e conferindo o arquivo.
H4: os hashes de `upstream_signatures` pertencem a versões antigas dos documentos. Provar com `git log -S <hash>` e `git show`.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | `context_in` com diretório sem produtor (arquivo fantasma) | pipeline.dag.json l1; provenance.go:36-40 |
| G02 | CRÍTICO | `fabricar entrevista` sem subcomando (exit 2) | pipeline.dag.json l1 |
| G03 | CRÍTICO | `ref: fechar` inexistente; binário na pasta estéril | pipeline.dag.json l6; subloop.go:45-54 |
| G04 | ALTO | zero stop-gates contra 4+ da SKILL | pipeline.dag.json; SKILL.md |
| G05 | ALTO | Tríade/épicos prometidos não existem | SKILL.md; l3-triade |
| G06 | ALTO | `verification.command` e `test_seam` mortos | unit_retention.go:32-56 |
| G07 | ALTO | gates `file_exists`, nomes sem data | pipeline.dag.json |
| G08 | MÉDIO | assinaturas sem arquivo/hash que bata | pipeline.dag.json |
| G09 | MÉDIO | `git_reset`/`checkpoint_commit` sem implementação | pipeline.dag.json |
| G10 | MÉDIO | `max_attempts` ignorado; timeouts curtos | retry.go:11 |
| G11 | MÉDIO | nome divergente em 5 lugares | vários |
| G12 | MÉDIO | anticorpos vazios | anticorpos.json |
| G13 | BAIXO | roteamento fora do inventário | pipeline.dag.json |

Contagem: CRÍTICO 3 • ALTO 4 • MÉDIO 5 • BAIXO 1 • Melhorias 4.
