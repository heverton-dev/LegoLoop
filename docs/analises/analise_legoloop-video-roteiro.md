# Análise • processo `legoloop-video-roteiro`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido: `processos/legoloop-video-roteiro/` (`pipeline.dag.json`, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`), `skills/legoloop-video-roteiro/SKILL.md` e os 2 arquivos de `comandos/`.
Não existe `processos/legoloop-video-roteiro.processo.json` (`ls` → "No such file").
Lido também: os 3 filhos (`-entrevista`, `-descoberta`, `-redacao`), `internal/orchestrix/orchestrix.go`, `prompt.go`, `backends.go`, `subloop.go`, `internal/runner/runner.go:129`, `retry.go`, `internal/dag/provenance.go`, `internal/studiodoc/ports.go`, `internal/cli/diorama_roteiro.go`, `internal/video/roteiro/processo.go`, `acervo.go`, `sonda.go`, `schemas.go`.
Comandos de leitura executados: `bin/legoloop.exe validate processos/legoloop-video-roteiro/pipeline.dag.json` → `✓ legoloop-video-roteiro v1.0.0 — 3 nós válidos, sem ciclos` (camadas sub01_entrevista, sub02_descoberta, sub03_redacao); `bin/legoloop.exe video-roteiro --help`; `bin/legoloop.exe video-roteiro sonda-fontes --flaginvalida`; `grep`, `ls`, `git status --short` (vazio para este processo e a skill).
Upstream conferido: INTENT, PLAN, ROUTE e SPEC de `2026-11-24_*_CRIAR_O_PROCESSO_CANONIZADO_LE` existem em `docs/` (`ls` sem erro); `AC-E02.1` existe na SPEC (`grep -c` = 2).
Não verificado por execução: o composto não rodou de ponta a ponta (exige modelo via 9router/chave, rede e humano). Onde a prova vem do código, o texto diz "por código".

## 1. Como o processo funciona hoje (resumo)

Composto com 3 nós `subprocesso` sequenciais: `sub01_entrevista` → `sub02_descoberta` → `sub03_redacao` (`pipeline.dag.json:30-182`).
Cada nó roda `runSubloop` (`subloop.go:17-43`): pasta temporária estéril, cópia só de `inputs`, execução do filho, leitura de UM artefato e `RemoveAll`.
Cada filho tem 2 nós: o trabalho (`skill` na entrevista e na redação; `script` na descoberta) e um `stop_gate` de aprovação humana.
O pai declara `context_in/context_out`, que o motor não usa para mover dados entre pai e filho.
Quem chama: `legoloop exec legoloop-video-roteiro` e o ciclo `legoloop-video-animado`. O produto final (`script.json`) alimenta `legoloop-video-ativos`.

## 2. Gaps, erros, bugs e defeitos

### G01 • CRÍTICO • O primeiro nó exige `projeto.json` e `marca.json`, que ele mesmo deveria criar
O gap encontrado: `sub01_entrevista` declara `context_in: [projeto.json, marca.json]`, mas a entrevista é quem produz esses arquivos.
Onde está: `pipeline.dag.json:32-38`; `internal/dag/provenance.go:21-32`; `internal/runner/runner.go:129`.
Evidência real: `checkNodeInputs` falha com "arquivo fantasma" quando o arquivo não existe e nenhum ancestral o gera (`provenance.go:29-31`). O nó não tem ancestral. `runner.Run` chama `d.ValidateProvenance(opts.Workdir)` antes de qualquer nó (`runner.go:129`). Por código, num projeto novo a execução aborta antes da entrevista.
Como interfere no resultado final: o processo só parte se o operador já tiver `projeto.json` e `marca.json`, o que anula a entrevista.
Como eliminar, passo a passo:
1. Remover `context_in` do `sub01_entrevista` (`pipeline.dag.json:32-35`) e deixar só `context_out: [projeto.json, marca.json]`.
2. Acrescentar o `sub_artifact` correto (G02).
3. Verificar: `legoloop exec legoloop-video-roteiro` numa pasta vazia não aponta "arquivo fantasma" (`legoloop exec --help` não tem `--dry-run`).

### G02 • CRÍTICO • Nomes de artefato divergem entre pai e filho (`pautas.json` × `pauta.json`)
O gap encontrado: o pai espera `pautas.json` (plural); o filho `descoberta` produz `pauta.json`. O filho `entrevista` termina em `marca.json` e o pai lê `projeto.json`; o filho `redação` termina em `plano.md` e o pai lê `script.json`.
Onde está: `pipeline.dag.json:107-110` (`pautas.json`); `processos/legoloop-video-roteiro-descoberta/pipeline.dag.json:42-45` (`pauta.json`); `legoloop-video-roteiro-entrevista/pipeline.dag.json:42-45`; `legoloop-video-roteiro-redacao/pipeline.dag.json:42-45`.
Evidência real: `grep -c sub_artifact processos/legoloop-video-roteiro/pipeline.dag.json` = 0, então `subArtifact(n)` = `output.artifact` do pai (`subloop.go:225-230`). `finalizeSubloop` lê `pautas.json` na pasta do filho (`subloop.go:243-247`); o filho grava `pauta.json`. `grep -rn 'pautas.json' --include=*.go --include=*.json .` fora dos DAGs: zero linhas. Falha esperada: `artefato final "pautas.json" não produzido pelo sub-loop`.
Como interfere no resultado final: o composto trava no segundo nó mesmo que a descoberta funcione.
Como eliminar, passo a passo:
1. Padronizar o nome `pauta.json` (usado por `legoloop-video-roteiro-redacao` em `entradas`, `pipeline.dag.json:3-9`) e corrigir o pai (`artifact`, `context_out`, `context_in`, `gate`).
2. Acrescentar `sub_artifact` explícito em cada nó do pai.
3. Criar teste que compare `subArtifact` do pai com `DerivePorts(filho).Artifact`.
4. Verificar: `go test ./internal/artefato` e `legoloop validate`.

### G03 • CRÍTICO • As entradas do pai não chegam aos filhos
O gap encontrado: nenhum nó do pai tem `inputs`; o motor copia só `inputs` (ou `Consumes` derivados).
Onde está: `pipeline.dag.json:82-84, 133-135` (`context_in`); `subloop.go:127-159, 188-190`.
Evidência real: `collectSubloopInputs` usa `n.Inputs` e, se vazio, `DerivePorts(...).Consumes` (`subloop.go:141-157`); o catálogo não tem estes refs (`grep -n 'video-roteiro' internal/graph/*.go` = zero linhas), então o resultado é `Artifact:Any`, descartado (`subloop.go:149`). `copySubloopInput` ignora arquivo ausente (`subloop.go:188-190`). `parseSubDAG` não repassa `entradas` do filho (`subloop.go:70-83`).
Como interfere no resultado final: a descoberta roda sem `projeto.json` (`sonda-fontes` lê `projeto.json`, `internal/cli/diorama_roteiro.go:225-232`); a redação roda sem a pauta.
Como eliminar, passo a passo:
1. Acrescentar `inputs` aos nós `sub02_descoberta` (`projeto.json`) e `sub03_redacao` (`pauta.json`, `projeto.json`, `marca.json`).
2. Fazer `copySubloopInput` falhar quando falta entrada declarada.
3. Verificar: teste com executor fake que confere os arquivos na pasta estéril.

### G04 • CRÍTICO • Os 3 Stop-Gates dos filhos não têm quem aprove
O gap encontrado: cada `stop_gate` só testa `file_exists` de `marca.json`, `pauta.json` e `plano.md`. Nenhum nó, comando ou código grava a aprovação.
Onde está: `n02_stop_gate_*` dos 3 filhos; `internal/orchestrix/orchestrix.go:116-118`; `internal/dag/parse.go:200`.
Evidência real: `Execute` do `stop_gate` não faz nada (`orchestrix.go:116-118`). `marca.json` não é gravado pelo nó `n01_entrevista` (que só grava `projeto.json`), `plano.md` não é gravado pelo `n01_redacao_roteiro` (só `script.json`) e `pauta.json` não é gravado por `sonda-fontes`. `grep -rn '"pauta.json"\|"plano.md"' internal/video/roteiro/*.go` só acha `plano.md` em `processo.go:138` (caminho da CLI `executar`, que não roda, ver G07).
Como interfere no resultado final: o composto nunca conclui; o humano não consegue aprovar dentro da pasta temporária (`subloop.go:22-26`).
Como eliminar, passo a passo:
1. Criar `legoloop video-roteiro aprovar --gate <etapa0|etapa1|etapa2>` que grava o arquivo com `aprovado_por`, data ISO e hash do artefato aprovado.
2. Trocar cada gate para `file_exists(...) && has_pattern(..., "aprovado_por")`.
3. Mover a aprovação para o pai (fora da pasta estéril).
4. Verificar: teste de CLI e do filho com executor fake.

### G05 • ALTO • A entrevista e a redação são chamadas de modelo únicas, sem dados e com SKILL vazia
O gap encontrado: os nós `skill` dos filhos montam um prompt de "executor de tarefa única, sem histórico" com a SKILL do filho, que só diz `legoloop exec <processo>`. O nó não tem `context_in`, então o modelo não recebe pauta, projeto nem marca.
Onde está: `processos/legoloop-video-roteiro-entrevista/pipeline.dag.json:13-34`; `...-redacao/pipeline.dag.json:13-34`; `skills/legoloop-video-roteiro-entrevista/SKILL.md:1-15`; `internal/orchestrix/prompt.go:24-40, 58-74`.
Evidência real: o cofre de skills do `exec` é `~/.aidd/canonical` (`legoloop exec --help`, opção `-skills`); `wc -c` das SKILLs de `entrevista` (453 bytes) e `redação` (399 bytes) nesse cofre e em `skills/` dá o mesmo tamanho e `cmp` diz IGUAL. `buildPrompt` escreve "Você é um executor de tarefa única, sem histórico. Responda SOMENTE com o conteúdo final do artefato" (`prompt.go:31`). `appendContextIn` ignora em silêncio arquivo ilegível (`prompt.go:67-70`). `buildSkillResult` grava o texto bruto no artefato (`orchestrix.go:104-111`).
Como interfere no resultado final: o modelo inventa `projeto.json` e `script.json` sem entrevista e sem fonte; o roteiro não tem lastro.
Como eliminar, passo a passo:
1. Reescrever as SKILLs das etapas com o schema de `projeto.json`/`script.json` (campos de `internal/video/roteiro/schemas.go`) e as regras epistêmicas.
2. Declarar `context_in` e `inputs` nos nós `skill`.
3. Trocar a entrevista por nó interativo (A2UI `sessao_criar` → `sessao_aguardar`) e validar a saída com `legoloop video-roteiro validar-config`.
4. Verificar: `legoloop validate` e teste que lê o prompt montado.

### G06 • ALTO • Pré-voo, coleta e validação epistêmica não estão no DAG
O gap encontrado: a SKILL define 4 nós (`n01_validar_config`, `n02_prevoo_modular`, `n03_coletar_pautas`, `n04_validar_roteiro`). Nenhum nó do DAG chama `validar-config`, `prevoo`, `coletar` ou `validar-roteiro`.
Onde está: `skills/legoloop-video-roteiro/SKILL.md:46-60`; `pipeline.dag.json:30-182`.
Evidência real: `grep -rn 'validar-roteiro\|validar-config\|"coletar"' processos/legoloop-video-roteiro*/pipeline.dag.json` devolve zero linhas. Os subcomandos existem (`internal/cli/diorama_roteiro.go:32-43`).
Como interfere no resultado final: o gate epistêmico (1 fonte A ou 2 fontes B, bloqueio de nível C, no máximo 2 correções) não roda. Um roteiro sem fonte passa com `file_exists('script.json')`.
Como eliminar, passo a passo:
1. Acrescentar ao filho `entrevista` um nó `script` `validar-config --json`.
2. Acrescentar ao filho `descoberta` o nó `coletar --json`.
3. Acrescentar ao filho `redação` o nó `validar-roteiro --json`.
4. Verificar: `legoloop validate` e `grep` dos 4 comandos nos DAGs.

### G07 • ALTO • O caminho `legoloop video-roteiro executar` não consegue gerar roteiro
O gap encontrado: `executar` cria `roteiro.Processo{}` sem `GerarRoteiro`; `gerarEValidar` falha com "gerador de roteiro nao configurado". Antes disso, o fluxo já consultou a rede e gravou `acervo/fila_perene.json`.
Onde está: `internal/cli/diorama_roteiro.go:167`; `internal/video/roteiro/processo.go:73, 107-110, 76-89`.
Evidência real: `grep -rn 'GerarRoteiro' internal cmd --include=*.go` (sem testes) acha só a declaração e o uso em `processo.go:42, 108, 113`; nenhum código de produção atribui o campo. `SalvarAcervoTemas` tem um único chamador, `processo.go:147`, dentro de `persistirAprovado`, que depende de `GerarRoteiro`. Os filhos citam `legoloop video-roteiro executar` como produtor de `script.json` (`entradas` de `legoloop-video-ativos-elenco/pipeline.dag.json:3-9`).
Como interfere no resultado final: o tema aprovado nunca entra em `acervo/temas.json` e a regra "não repetir tema" nunca se alimenta em produção.
Como eliminar, passo a passo:
1. Injetar um `GerarRoteiro` real (chamada de modelo com o schema) em `cmdDioramaExecutar` (`diorama_roteiro.go:167`).
2. Ou remover `executar` da CLI e das `entradas` dos filhos de ativos.
3. Acrescentar um nó final de registro de tema após o stop-gate de redação.
4. Verificar: teste `Executar` com `GerarRoteiro` fake grava `acervo/temas.json`; `legoloop video-roteiro executar --json` não devolve o erro de gerador.

### G08 • ALTO • `max_attempts` ignorado; o nó `skill` repete chamada paga ao modelo
O gap encontrado: o DAG declara `max_attempts: 3` e `timeout_seconds: 600`; o motor não lê nenhum.
Onde está: `pipeline.dag.json:49-52` (padrão repetido nos 3 nós); `internal/runner/retry.go:11,19`.
Evidência real: `grep -rn 'MaxAttempts\|max_attempts\|timeout_seconds' internal --include=*.go` (sem testes) devolve zero linhas; `MaxNodeRetries = 2` fixo (`retry.go:11`).
Como interfere no resultado final: o valor declarado (3) é falso; o real é 2 tentativas por nó, com custo de tokens a cada uma.
Como eliminar, passo a passo:
1. Ler `n.Limits.MaxAttempts` em `ExecuteWithAndon` (padrão 2).
2. Verificar: teste com executor fake que falha e conta chamadas.

### G09 • MÉDIO • Gates `file_exists` aprovam texto de modelo ou de CLI sem validar conteúdo
O gap encontrado: todos os gates do pai e dos filhos são `file_exists`.
Onde está: `pipeline.dag.json:57, 77, 108, 128, 160, 180`.
Evidência real: `runScript` grava stdout como artefato quando falta (`backends.go:261-263`); os nós `skill` gravam o texto bruto (`orchestrix.go:110`). Não há `output.schema` nos DAGs.
Como interfere no resultado final: `script.json` pode sair como texto livre (ou com cerca de código Markdown) e passar.
Como eliminar, passo a passo:
1. Usar `output.schema` (`runner.go:608-628`) com `schemas/projeto.v2.json`, `pauta.v1.json` e `script.v1.json`.
2. Verificar: teste com texto livre devolve `gate_failed`.

### G10 • MÉDIO • A SKILL descreve interface A2UI, nós e artefatos que o DAG não tem
O gap encontrado: a SKILL promete escolha A2UI/CLI, 4 nós `n01..n04`, e `acervo/temas.json`/`fila_perene.json`; o DAG tem 3 subprocessos sem A2UI.
Onde está: `skills/legoloop-video-roteiro/SKILL.md:26-60`.
Evidência real: `grep -rn 'sessao_criar\|a2ui' processos/legoloop-video-roteiro*/pipeline.dag.json` = zero linhas.
Como interfere no resultado final: o operador lê uma SKILL que descreve outro fluxo.
Como eliminar, passo a passo:
1. Reescrever a SKILL a partir do DAG real depois de G01 a G07.
2. Verificar: os IDs da SKILL existem no DAG (`grep`).

### G11 • MÉDIO • Flags inválidas fazem `sonda-fontes` e `executar` saírem com código 0
O gap encontrado: nos dois subcomandos, a falha de `flag.Parse` devolve 0; os demais devolvem 2.
Onde está: `internal/cli/diorama_roteiro.go:158-159` (`executar`) e `:185-186` (`sonda-fontes`).
Evidência real: `bin/legoloop.exe video-roteiro sonda-fontes --flaginvalida` → `exit_sonda_flag_invalida=0`; `... coletar --flaginvalida` → `exit_coletar_flag_invalida=2`.
Como interfere no resultado final: um nó `script` com erro de digitação em argumento passa como sucesso (e grava stdout de ajuda como artefato, G09).
Como eliminar, passo a passo:
1. Trocar `return 0` por `return 2` nas duas linhas.
2. Teste de CLI para flag inválida.
3. Verificar: `bin/legoloop.exe video-roteiro sonda-fontes --x; echo $?` = 2.

### G12 • MÉDIO • Anticorpos fora do domínio
O gap encontrado: os 2 anticorpos são de A2UI/MCP (`internal/studio`, `internal/mcp`); nenhum é de `internal/video/roteiro`.
Onde está: `ANTICORPOS.md:7-12`; `anticorpos.json:6-23`.
Evidência real: leitura dos arquivos; os nós do pai são `subprocesso`, que não injetam anticorpos (`orchestrix.go:156` só em `skill`). `memoria_execucao.json` tem `sessoes: {}`.
Como interfere no resultado final: o aprendizado do domínio não existe e o das interfaces mora no processo errado.
Como eliminar, passo a passo:
1. Mover os 2 anticorpos para o processo dono da A2UI.
2. Registrar erros reais de roteiro (G05, G07) como anticorpos.
3. Verificar: `grep -c assinatura anticorpos.json`.

### G13 • BAIXO • Comandos, triagem, graduação e roteamento
O gap encontrado: a triagem usa `/legoloop-video-roteiro-sub01_entrevista`, `-sub02_descoberta`, `-sub03_redacao`; `comandos/` só tem `legoloop-legoloop-video-roteiro.md` e `legoloop-video-roteiro.md` (idênticos). Não há `graduacao.json`. Os 3 nós `subprocesso` declaram `routing: sonnet/haiku via 9router`, sem uso.
Onde está: `triagem.json:18, 27, 36`; `pipeline.dag.json:61-68`.
Evidência real: `ls skills/legoloop-video-roteiro/comandos` = 2 arquivos; `runSubloop` não chama `o.routes` (`subloop.go:17-43`).
Como interfere no resultado final: slash por etapa leva a comando inexistente; falsa expectativa de modelo.
Como eliminar, passo a passo:
1. Gerar os comandos por etapa ou limpar a triagem; apagar o duplicado.
2. Trocar `routing` por `model: none` nos 3 nós.
3. Rodar a graduação.
4. Verificar: `legoloop validate`.

### G14 • BAIXO • Sem teste do DAG
O gap encontrado: nenhum teste lê este DAG e `tdd_enforced: true` não tem teste de processo.
Onde está: `pipeline.dag.json:26`; `internal/`.
Evidência real: `grep -rln 'legoloop-video-roteiro' internal --include=*_test.go` acha só `internal/graduacao/registro_test.go`, `internal/prevoo/prevoo_test.go`, `internal/videorea/curator_test.go` (nenhum cobre este DAG).
Como interfere no resultado final: G01 a G04 passam em `validate` sem alerta (`✓ ... 3 nós válidos`).
Como eliminar, passo a passo:
1. Criar `internal/artefato/video_roteiro_test.go` com os contratos pai→filho e a provação de `context_in`.
2. Verificar: `go test ./internal/artefato -run VideoRoteiro`.

## 3. Melhorias e sugestões

### M01 • Verificador de contratos pai→filho no `legoloop validate`
Qual é a melhoria/sugestão: conferir `sub_artifact`, `inputs`, provenance e timeouts de todo nó `subprocesso`.
Onde deve ser implementada: `internal/dag` (novo arquivo) e `internal/cli` (validate).
Como vai interferir no resultado final: pega G01, G02 e G03 antes da execução.
Plano passo a passo: 1. Carregar filho por `studiodoc.Store`. 2. Comparar contratos. 3. Falhar por nó. 4. Teste.

### M02 • Teste de ponta a ponta com executor fake
Qual é a melhoria/sugestão: rodar o composto com modelo e rede falsos.
Onde deve ser implementada: `internal/artefato/video_roteiro_e2e_test.go`, com `roteiro.Processo{GerarRoteiro, EscolherPauta, AprovarHumano}` já injetáveis e `http.Client` falso.
Como vai interferir no resultado final: prova o fluxo sem custo.
Plano passo a passo: 1. Fixture de projeto. 2. Fakes. 3. Afirmar `script.json`, `plano.md` e `acervo/temas.json`.

### M03 • Comando `video-roteiro aprovar` com trilha de auditoria
Qual é a melhoria/sugestão: gravar quem aprovou, quando e o hash do artefato.
Onde deve ser implementada: `internal/cli/diorama_roteiro.go`.
Como vai interferir no resultado final: aprovação rastreável e verificável pelo gate.
Plano passo a passo: 1. Criar o subcomando. 2. Gravar JSON com data ISO. 3. Ajustar os 3 gates.

### M04 • Nó final de registro de tema
Qual é a melhoria/sugestão: `video-roteiro registrar-tema` após a aprovação final.
Onde deve ser implementada: `internal/cli/diorama_roteiro.go` e o DAG do pai.
Como vai interferir no resultado final: a regra antirrepetição passa a funcionar.
Plano passo a passo: 1. Expor `SalvarAcervoTemas` num subcomando. 2. Chamar após o stop-gate. 3. Teste.

## 4. Hipóteses a verificar

H1 • O `exec` pode rodar a partir da pasta do projeto, onde `projeto.json` já existe (G01 não ocorreria). Provar: `legoloop exec legoloop-video-roteiro` com `-allow-scripts` numa pasta vazia e noutra com os 2 arquivos, e comparar a primeira mensagem de erro.
H2 • O modelo pode devolver o JSON dentro de cerca Markdown. Provar: executar o nó `skill` com modelo real e inspecionar o artefato.
H3 • O tempo de 600 s pode ser curto para a descoberta em fontes lentas (cada sondagem até 8 s, `sonda.go`). Provar: medir `sonda-fontes` real.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
| --- | --- | --- | --- |
| G01 | CRÍTICO | Primeiro nó exige o que ele deveria criar | pipeline.dag.json:32; provenance.go:29 |
| G02 | CRÍTICO | `pautas.json` × `pauta.json` e finais divergentes | pipeline.dag.json:107 |
| G03 | CRÍTICO | Entradas não chegam aos filhos | subloop.go:127,188 |
| G04 | CRÍTICO | Stop-Gates sem escritor | orchestrix.go:116 |
| G05 | ALTO | `skill` única, sem dados, SKILL vazia | prompt.go:31 |
| G06 | ALTO | Validações não estão no DAG | SKILL.md:46-60 |
| G07 | ALTO | `executar` sem `GerarRoteiro` | diorama_roteiro.go:167 |
| G08 | ALTO | `max_attempts` ignorado | retry.go:11 |
| G09 | MÉDIO | Gates aprovam texto sem conteúdo | backends.go:261 |
| G10 | MÉDIO | SKILL diverge do DAG | SKILL.md:26-60 |
| G11 | MÉDIO | Flag inválida sai com código 0 | diorama_roteiro.go:158,185 |
| G12 | MÉDIO | Anticorpos fora do domínio | anticorpos.json |
| G13 | BAIXO | Comandos, triagem, graduação, roteamento | triagem.json:18 |
| G14 | BAIXO | Sem teste do DAG | pipeline.dag.json:26 |

Contagem: CRÍTICO 4 • ALTO 4 • MÉDIO 4 • BAIXO 2 • Melhorias 4.
