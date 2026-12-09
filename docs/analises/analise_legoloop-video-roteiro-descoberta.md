# Análise • processo `legoloop-video-roteiro-descoberta`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido: `processos/legoloop-video-roteiro-descoberta/` (`pipeline.dag.json`, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`), `skills/legoloop-video-roteiro-descoberta/SKILL.md` e `comandos/legoloop-legoloop-video-roteiro-descoberta.md`.
Não existe `processos/legoloop-video-roteiro-descoberta.processo.json` (`ls` → "No such file").
Lido também: o pai `legoloop-video-roteiro`, `internal/orchestrix/orchestrix.go`, `backends.go` (`runScript`), `subloop.go`, `internal/runner/retry.go`, `internal/cli/diorama_roteiro.go`, `internal/video/roteiro/sonda.go`, `acervo.go`, `processo.go`, `schemas.go`.
Comandos de leitura executados: `bin/legoloop.exe validate processos/legoloop-video-roteiro-descoberta/pipeline.dag.json` → `✓ legoloop-video-roteiro-descoberta v1.0.0 — 2 nós válidos, sem ciclos`; `bin/legoloop.exe video-roteiro sonda-fontes --projeto <pasta vazia>` → `map[erro:open ...\projeto.json: The system cannot find the file specified. ok:false]`; `bin/legoloop.exe video-roteiro sonda-fontes --flaginvalida` → exit 0 (ver G06); `grep`, `ls`, `git status --short` (vazio).
Não executado de propósito: `sonda-fontes` com projeto real, porque dispara requisições HTTP a fontes externas.

## 1. Como o processo funciona hoje (resumo)

Dois nós sequenciais (`pipeline.dag.json:12-52`).
`n01_sonda_fontes` (`script`) roda `legoloop video-roteiro sonda-fontes --projeto .` e espera `acervo/temas.json`.
`n02_stop_gate_pauta` (`stop_gate`) espera `pauta.json`.
Entrada declarada: `projeto.json`, produzido por `legoloop-video-roteiro-entrevista` (`pipeline.dag.json:3-9`).
A descrição diz "sonda fontes gratuitas e bloqueia temas repetidos para escolha da pauta".
Quem chama: o nó `sub02_descoberta` do pai e o operador via `legoloop exec legoloop-video-roteiro-descoberta`.

## 2. Gaps, erros, bugs e defeitos

### G01 • CRÍTICO • O processo não descobre pauta nenhuma: ele só testa se as fontes respondem
O gap encontrado: o nó chama `sonda-fontes`, que verifica HTTP 200 das fontes. A coleta de pautas, o filtro antirrepetição e a escolha estão em `coletar`, que o DAG não chama.
Onde está: `pipeline.dag.json:13-34`; `internal/video/roteiro/sonda.go:12-30`; `internal/cli/diorama_roteiro.go:86-111, 183-198`.
Evidência real: `RelatorioSondaFontes` tem só `Ativas`, `Falhas` e `TotalOk` (`sonda.go:12-16`); `SondarFontes` faz `GET` e confere `200` (`sonda.go:19-32, 36-51`). `cmdDioramaColetar` chama `ColetarPautas` e `CombinarPautasComFila` (`diorama_roteiro.go:99-112`). `grep -rn '"coletar"' processos/*/pipeline.dag.json` devolve zero linhas. `grep -rn 'pauta.json' internal/video/roteiro/*.go` (sem testes) devolve zero linhas.
Como interfere no resultado final: o `stop_gate` pede `pauta.json`, que nenhum código cria. A etapa 1 do vídeo (escolher pauta nova) não acontece.
Como eliminar, passo a passo:
1. Manter `sonda-fontes` como gate de entrada (nó `n01`) e acrescentar `n01b_coletar_pautas` (`script`: `legoloop video-roteiro coletar --projeto . --json`), que exige `marca.json` além de `projeto.json` (`carregarConfigDiorama`, `diorama_roteiro.go:213-223`).
2. Criar `video-roteiro escolher-pauta --slug <slug>` que grava `pauta.json` a partir da lista (o humano informa o slug).
3. Declarar `marca.json` em `entradas` (`pipeline.dag.json:3-9`).
4. Verificar: teste de CLI; `legoloop validate`.

### G02 • CRÍTICO • O motor grava a saída da sonda (texto não JSON) como `acervo/temas.json` e corrompe o acervo
O gap encontrado: o nó declara `acervo/temas.json` como artefato, sem `--json`. Quando o arquivo não existe, `runScript` grava o stdout nele. A CLI imprime `%v` de uma struct Go, que não é JSON.
Onde está: `pipeline.dag.json:24-27`; `internal/orchestrix/backends.go:261-263`; `internal/cli/diorama_roteiro.go:245-253` (`responderDiorama`).
Evidência real: `runScript`: `if !artifactExists(root, n.Output.Artifact) { err = writeArtifact(root, n.Output.Artifact, out) }` (`backends.go:261-263`). `responderDiorama` com `emJSON=false` faz `fmt.Fprintf(d.Stdout, "%v\n", payload)` (`diorama_roteiro.go:251`). Prova real do formato: `sonda-fontes --projeto <vazia>` imprimiu `map[erro:... ok:false]`; com projeto válido o texto seria `{[...] [...] N}` (struct `RelatorioSondaFontes`). `CarregarAcervoTemas` faz `json.Unmarshal` e devolve erro se o JSON for inválido (`acervo.go:64-67`); `cmdDioramaColetar` aborta nesse erro (`diorama_roteiro.go:99-102`).
Como interfere no resultado final: rodado direto na pasta do projeto, na primeira execução o nó cria um `acervo/temas.json` inválido. A partir daí `coletar`, `prevoo` e `executar` falham ao ler o acervo, e a regra "não repetir tema" quebra. O gate `file_exists` aprova o arquivo corrompido.
Como eliminar, passo a passo:
1. Trocar o artefato do `n01` para `acervo/sonda_fontes.json` e acrescentar `--json` ao `command` (`pipeline.dag.json:14-27`).
2. Fazer `runScript` gravar stdout só quando o nó declarar `output.from_stdout: true` (`backends.go:261`).
3. Nunca declarar `acervo/temas.json` como saída de nó de descoberta: o dono único é `SalvarAcervoTemas` após a aprovação final.
4. Verificar: teste com projeto fixture e `json.Unmarshal` do artefato; `grep -rn 'acervo/temas.json' processos/` não acha saída de nó.

### G03 • CRÍTICO • O Stop-Gate da pauta não tem quem escolha nem quem aprove
O gap encontrado: `n02_stop_gate_pauta` só testa `file_exists('pauta.json')`. Não há comando que liste candidatas, receba a escolha e grave o arquivo.
Onde está: `pipeline.dag.json:35-51`; `internal/orchestrix/orchestrix.go:116-118`; `internal/dag/parse.go:200`.
Evidência real: `Execute` do `stop_gate` não faz nada (`orchestrix.go:116-118`). `EscolherPauta` só existe como campo de `roteiro.Processo` (`processo.go:43`) e não é atribuído em código de produção (`grep -rn 'EscolherPauta' internal cmd --include=*.go` sem testes acha só `processo.go`). Dentro do pai a pasta é temporária (`subloop.go:22-26`).
Como interfere no resultado final: o filho nunca conclui; o humano não escolhe a pauta.
Como eliminar, passo a passo:
1. Criar `video-roteiro escolher-pauta` (G01 passo 2) com `aprovado_por`, data ISO e `slug`.
2. Trocar o gate para `file_exists('pauta.json') && has_pattern('pauta.json', 'aprovado_por')`.
3. Verificar: teste de CLI.

### G04 • ALTO • `coletar` grava `fila_perene.json` e, na pasta estéril do pai, o estoque se perde
O gap encontrado: `coletar` mescla e salva `acervo/fila_perene.json`. No subloop essa pasta é apagada ao fim; só 1 artefato volta ao pai.
Onde está: `internal/cli/diorama_roteiro.go:116-132`; `internal/orchestrix/subloop.go:26, 243-260`.
Evidência real: `sincronizarFilaPerene` chama `roteiro.SalvarFilaPerene` quando há pautas (`diorama_roteiro.go:127-130`); `finalizeSubloop` grava só `n.Output.Artifact` (`subloop.go:254`).
Como interfere no resultado final: o "estoque automático de pautas perenes" prometido pela SKILL do pai (`skills/legoloop-video-roteiro/SKILL.md:34`) não persiste quando o composto roda.
Como eliminar, passo a passo:
1. Fazer o subloop devolver `acervo/` ao pai (opção `retain` do nó `subprocesso`).
2. Ou rodar a descoberta fora do subloop, na pasta do projeto.
3. Verificar: após execução fake, `acervo/fila_perene.json` existe na pasta do pai.

### G05 • ALTO • Entrada incompleta e sem `inputs` no pai
O gap encontrado: `entradas` lista só `projeto.json`; `coletar` também lê `marca.json` e o acervo. O pai não declara `inputs` para este nó.
Onde está: `pipeline.dag.json:3-9`; `legoloop-video-roteiro/pipeline.dag.json:81-131`; `internal/cli/diorama_roteiro.go:213-223`; `subloop.go:70-83, 127-159, 188-190`.
Evidência real: `collectSubloopInputs` copia só `inputs`/`Consumes` (`subloop.go:141-157`); o catálogo não tem este `ref` (`grep -n 'video-roteiro' internal/graph/*.go` = zero linhas); `copySubloopInput` ignora arquivo ausente (`subloop.go:188-190`). `parseSubDAG` descarta `entradas` (`subloop.go:70-83`).
Como interfere no resultado final: dentro do pai a sonda roda numa pasta vazia e falha em `projeto.json` (`map[erro:open ...projeto.json ... ok:false]`).
Como eliminar, passo a passo:
1. Acrescentar `inputs` (`projeto.json`, `marca.json`, `acervo/temas.json`) ao nó `sub02_descoberta` do pai.
2. Fazer `copySubloopInput` falhar para entrada declarada e ausente (exceto o acervo, opcional).
3. Verificar: teste com executor fake.

### G06 • MÉDIO • Flag inválida faz `sonda-fontes` sair com código 0
O gap encontrado: a falha de `flag.Parse` em `sonda-fontes` devolve 0 (nos outros subcomandos devolve 2).
Onde está: `internal/cli/diorama_roteiro.go:185-186`.
Evidência real: `bin/legoloop.exe video-roteiro sonda-fontes --flaginvalida` → `exit_sonda_flag_invalida=0`; `coletar --flaginvalida` → `exit_coletar_flag_invalida=2`.
Como interfere no resultado final: um erro de digitação em argumento do nó passa como sucesso e o stdout de ajuda vira artefato (G02).
Como eliminar, passo a passo:
1. Trocar `return 0` por `return 2` (`diorama_roteiro.go:186`; o mesmo defeito está em `:159`).
2. Teste de CLI para flag inválida.
3. Verificar: `bin/legoloop.exe video-roteiro sonda-fontes --x; echo $?` = 2.

### G07 • MÉDIO • Retry repete chamadas de rede e `max_attempts` não existe
O gap encontrado: o motor repete nós com falha até 2 vezes; o DAG não declara limite nem prazo.
Onde está: `internal/runner/retry.go:11,19`; `pipeline.dag.json` (sem `limits`, sem `timeout_sec`).
Evidência real: `MaxNodeRetries = 2` (`retry.go:11`); `grep -rn 'MaxAttempts\|max_attempts' internal --include=*.go` (sem testes) = zero linhas. `legoloop exec --help` mostra `-timeout` padrão `30m0s` por nó. A sonda faz até 8 s por fonte, em sequência (`sonda.go:21-33`).
Como interfere no resultado final: uma queda de rede repete todas as sondas; sem teto por nó o tempo é difícil de prever.
Como eliminar, passo a passo:
1. Ler `limits.max_attempts` em `retry.go` e declarar `timeout_sec` no nó.
2. Sondar as fontes em paralelo com limite (`SondarFontes`).
3. Verificar: teste com `http.Client` falso.

### G08 • MÉDIO • SKILL é esqueleto e a descrição promete o que o nó não faz
O gap encontrado: a SKILL tem 15 linhas e repete a descrição "bloqueia temas repetidos". Não há contrato de I/O nem regras (`perfis_fonte`, fontes gratuitas, nível das fontes).
Onde está: `skills/legoloop-video-roteiro-descoberta/SKILL.md:1-15`; `pipeline.dag.json:4`.
Evidência real: `cat -n` do arquivo; as regras estão em `skills/legoloop-video-roteiro/SKILL.md:64-72`. O bloqueio de temas repetidos está em `ColetarPautas` (que recebe `acervo`), não em `sonda-fontes`.
Como interfere no resultado final: o leitor acredita que a descoberta bloqueia repetição; não bloqueia.
Como eliminar, passo a passo:
1. Reescrever a SKILL a partir do DAG corrigido (G01).
2. Verificar: `grep -c 'NUNCA'` ≥ 1.

### G09 • MÉDIO • Anticorpos vazios e sem rastreabilidade
O gap encontrado: `anticorpos.json` tem `"dominio":[]`; o DAG não traz `spec_ref`, `upstream_signatures`, `execution_strategy` nem `schema_version`.
Onde está: `anticorpos.json:1`; `ANTICORPOS.md:4-6`; `pipeline.dag.json:1-72`.
Evidência real: leitura dos arquivos; `memoria_execucao.json` tem `sessoes: {}`. O pai usa `AC-E02.1` (`legoloop-video-roteiro/pipeline.dag.json:122`), que existe na SPEC (`grep -c` = 2).
Como interfere no resultado final: nenhum aprendizado (por exemplo, G02) fica registrado; o filho não liga a nenhum critério.
Como eliminar, passo a passo:
1. Registrar G02 como anticorpo ("nunca declarar `acervo/temas.json` como saída de nó").
2. Acrescentar `spec_ref` e `upstream_signatures`.
3. Verificar: `grep -c assinatura anticorpos.json`.

### G10 • BAIXO • Comandos, triagem, graduação e roteamento
O gap encontrado: a triagem usa `/legoloop-video-roteiro-descoberta-n01_sonda_fontes` e `-n02_stop_gate_pauta`; `comandos/` só tem `legoloop-legoloop-video-roteiro-descoberta.md` (prefixo duplicado); não há `graduacao.json`; os 2 nós declaram `routing: manual/sonnet`, sem uso.
Onde está: `triagem.json:18, 27`; `pipeline.dag.json:29-32, 46-49`.
Evidência real: `ls` mostra 1 arquivo de comando e 5 arquivos no processo; `Execute` não roteia modelo para `script`/`stop_gate` (`orchestrix.go:104-118`).
Como interfere no resultado final: slash de etapa leva a comando inexistente; ruído de custo.
Como eliminar, passo a passo:
1. Renomear o comando e criar os de etapa (ou limpar a triagem).
2. Remover o `routing` dos nós.
3. Rodar a graduação.
4. Verificar: cada `slash_command` tem arquivo.

## 3. Melhorias e sugestões

### M01 • Subcomando `video-roteiro escolher-pauta` com lista e aprovação
Qual é a melhoria/sugestão: listar as pautas candidatas com pontuação e fonte e gravar `pauta.json` com a escolha.
Onde deve ser implementada: `internal/cli/diorama_roteiro.go`.
Como vai interferir no resultado final: fecha G01 e G03.
Plano passo a passo: 1. Persistir a lista de `coletar` em `acervo/pautas_candidatas.json`. 2. Criar o subcomando. 3. Gravar `aprovado_por` e data ISO. 4. Teste de CLI.

### M02 • Sonda em paralelo e com cache curto
Qual é a melhoria/sugestão: sondar fontes em paralelo (limite 4) e guardar o resultado por alguns minutos.
Onde deve ser implementada: `internal/video/roteiro/sonda.go`.
Como vai interferir no resultado final: menos tempo e menos tráfego em retry.
Plano passo a passo: 1. Usar `errgroup` com limite. 2. Cache em `acervo/sonda_fontes.json`. 3. Teste com `httptest`.

### M03 • Teste do filho com `httptest`
Qual é a melhoria/sugestão: executar os 2 nós num teste Go com servidor falso de fontes.
Onde deve ser implementada: `internal/artefato/video_roteiro_descoberta_test.go`.
Como vai interferir no resultado final: prova G01 e G02 sem rede.
Plano passo a passo: 1. `httptest.Server` com 2 fontes. 2. Executor real do `script`. 3. Afirmar JSON válido e `acervo/temas.json` intacto.

## 4. Hipóteses a verificar

H1 • Com projeto real, a saída sem `--json` é `{[...] [...] N}`. Provar: `legoloop video-roteiro sonda-fontes --projeto <fixture>` com um `httptest` local no catálogo.
H2 • O catálogo padrão pode ter fontes que respondem com redirecionamento (301/302), que a sonda conta como falha porque exige `200` (`sonda.go:51`). Provar: `curl -I` em cada URL do catálogo (não executado).
H3 • Se o projeto já tem `acervo/temas.json` válido, o motor não o sobrescreve (`artifactExists`). Provar: rodar com o arquivo válido e conferir o hash.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
| --- | --- | --- | --- |
| G01 | CRÍTICO | Só sonda fontes, não descobre pauta | sonda.go:12; diorama_roteiro.go:86 |
| G02 | CRÍTICO | stdout não JSON corrompe `acervo/temas.json` | backends.go:261 |
| G03 | CRÍTICO | Stop-Gate sem escolha nem aprovação | orchestrix.go:116 |
| G04 | ALTO | `fila_perene.json` se perde no subloop | subloop.go:26,254 |
| G05 | ALTO | Entrada incompleta, sem `inputs` | subloop.go:70,188 |
| G06 | MÉDIO | Flag inválida sai com código 0 | diorama_roteiro.go:185 |
| G07 | MÉDIO | Retry de rede, sem limite por nó | retry.go:11 |
| G08 | MÉDIO | SKILL esqueleto e descrição enganosa | SKILL.md:1-15 |
| G09 | MÉDIO | Anticorpos vazios, sem rastreio | anticorpos.json:1 |
| G10 | BAIXO | Comandos, triagem, graduação, roteamento | triagem.json:18 |

Contagem: CRÍTICO 3 • ALTO 2 • MÉDIO 4 • BAIXO 1 • Melhorias 3.
