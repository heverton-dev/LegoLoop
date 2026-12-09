# Análise • processo `legoloop-video-distribuicao-aprendizado`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-video-distribuicao-aprendizado/` (`pipeline.dag.json`, `triagem.json`, `anticorpos.json`, `ANTICORPOS.md`, `memoria_execucao.json`). Não existe `.processo.json`.
- `skills/legoloop-video-distribuicao-aprendizado/SKILL.md` e `comandos/legoloop-legoloop-video-distribuicao-aprendizado.md`.
- O pai `legoloop-video-distribuicao` (DAG, SKILL, anticorpos) e os irmãos `-revisao`, `-vitrine`, `-agenda`.
- Motor: `internal/orchestrix/orchestrix.go`, `backends.go:243` (`runScript`), `subloop.go`, `internal/runner/runner.go` e `retry.go`, `internal/studiodoc/ports.go`.
- Domínio: `internal/cli/video_distribuicao.go` (`distAprendizado`, `distComentarios`, `distComentarioMudar`, `distPublicar`), `internal/video/distribuicao/aprendizado.go` (`Metrica`, `GerarAprendizado`, `GravarAprendizado`), `comentarios.go`, `docs/specs/2026-11-27_SPEC_VIDEO_DISTRIBUICAO.md`, `docs/manuals/2026-11-27_MANUAL_VIDEO_DISTRIBUICAO.md`.

Comandos reais (leitura, com `timeout` e `< /dev/null`):
- `bin/legoloop.exe validate processos/legoloop-video-distribuicao-aprendizado/pipeline.dag.json` → `✓ legoloop-video-distribuicao-aprendizado v1.0.0 — 2 nós válidos, sem ciclos`.
- Em pasta vazia (scratchpad), sem rede: `bin/legoloop.exe video-distribuicao publicar --projeto .` → `video-distribuicao publicar --projeto: --projeto é obrigatório`, `exit=2`.
- `grep -rln 'aprendizado\.md' internal skills processos docs/specs`: 12 arquivos, nenhum em `internal/video/roteiro`.
- `grep -rn 'comments\|/reply\|Responder' internal/video/distribuicao/*.go` (sem testes): 0 linhas.
- `bin/legoloop.exe exec --help`: sem `--etapa`.

Limites: não executei o processo e não chamei redes sociais nem Postiz. Pontos sem prova estão na seção 4.

## 1. Como o processo funciona hoje (resumo)

Dois nós: `n01_coletar_metricas` (`type: script`, `legoloop video-distribuicao publicar --projeto .`, artefato `respostas.json`) e `n02_stop_gate_aprendizado` (`stop_gate`, artefato `aprendizado.md`, gate `file_exists`).

Descrição: "Etapas 12 e 13 do vídeo animado: coleta comentários e atualiza aprendizado.md com insights". Entrada declarada: `agendamento.json`. Requisito: `legoloop` no PATH.

Quem chama: o pai (`sub04_aprendizado`, artefato `acervo/aprendizado.md`), o pré-voo agregado (`internal/prevoo/agregador.go:77`) e o operador.

O que o CLI faz de verdade, em dois comandos separados:
- Etapa 12: `comentarios listar --entrada ARQ`, `comentarios rascunhar --entrada ARQ --id ID --texto T`, `comentarios decidir --id ID (--aprovar|--ignorar)`. Os três gravam e leem `acervo/respostas.json`. Nada coleta comentários das redes: a entrada é um arquivo `comentarios.json` (`comentarios.go:20`, `Comentario`).
- Etapa 13: `aprendizado --metricas ARQ` (`distAprendizado`): lê um arquivo JSON de `Metrica`, exige no mínimo 3 medidas (`MinimoMetricas = 3`, `aprendizado.go:12`) e grava `acervo/aprendizado.md`.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • O nó chama `video-distribuicao publicar --projeto .`, que termina com exit 2; os comandos corretos são `comentarios` e `aprendizado`

O gap encontrado: `publicar` exige o verbo `canais` ou `enviar` e lê `--projeto` como verbo. O nó chamado "coleta de métricas" não executa nem comentários nem aprendizado.

Onde está: `pipeline.dag.json`, nó `n01_coletar_metricas` (`command`, `ref`); `internal/cli/video_distribuicao.go` (`distPublicar`, `subDist`).

Evidência real:
- `bin/legoloop.exe video-distribuicao publicar --projeto .` → `video-distribuicao publicar --projeto: --projeto é obrigatório` e `exit=2`.
- `distPublicar` passa `args[0]` (`--projeto`) como verbo; `lerOpcoesDist` recebe `["."]` e não acha `--projeto`.
- `usoVideoDistribuicao`: `aprendizado --metricas ARQ  grava acervo/aprendizado.md`.

Como interfere no resultado final: o nó falha (exit 2, duas tentativas inúteis, `retry.go:11`). `runScript` (`backends.go:243`) grava o stdout vazio como `respostas.json` se ele não existir, deixando resíduo vazio. O aprendizado nunca é gerado.

Como eliminar, passo a passo:
1. Dividir em dois nós `script`: `n01_comentarios` (`video-distribuicao comentarios listar --projeto ${PROJETO} --entrada comentarios.json`) e `n03_aprendizado` (`video-distribuicao aprendizado --projeto ${PROJETO} --metricas metricas.json`).
2. `legoloop validate processos/legoloop-video-distribuicao-aprendizado/pipeline.dag.json`.
3. Teste em `internal/cli/video_distribuicao_test.go`: cada `command` do DAG tem exit ≠ 2 com entradas válidas.

### G02 • CRÍTICO • Artefatos errados e ordem invertida: o gate final testa o arquivo que o comando é quem cria, e nenhum nó o cria

O gap encontrado: o nó 1 declara `respostas.json` (raiz); o CLI grava `acervo/respostas.json`. O `stop_gate` testa `aprendizado.md` (raiz); o CLI grava `acervo/aprendizado.md`. O pai espera `acervo/aprendizado.md`. Nenhum nó do filho roda `aprendizado`.

Onde está: `pipeline.dag.json` (n01 `output.artifact`, n02 `output.artifact`); pai `sub04_aprendizado` (`output.artifact: acervo/aprendizado.md`); `internal/video/distribuicao/comentarios.go:44` (`CaminhoRespostas`) e `aprendizado.go:99`.

Evidência real:
- `comentarios.go:44`: `filepath.Join(projDir, "acervo", "respostas.json")`; `aprendizado.go:99`: `filepath.Join(projDir, "acervo", "aprendizado.md")`.
- Sem `output.sub_artifact`, o pai procura `acervo/aprendizado.md` na pasta do filho (`subloop.go:225,243`), onde o filho só teria `aprendizado.md` na raiz, se alguém o criasse.
- `grep -c 'aprendizado --\|"aprendizado"' processos/legoloop-video-distribuicao-aprendizado/pipeline.dag.json`: nenhum `command` chama `aprendizado`.

Como interfere no resultado final: o `stop_gate` reprova por arquivo ausente. Se alguém criar `aprendizado.md` à mão para passar, o processo aprova sem aprendizado real, e o pai não acha `acervo/aprendizado.md`.

Como eliminar, passo a passo:
1. Corrigir os caminhos: n01 `acervo/respostas.json`; nó de aprendizado `acervo/aprendizado.md`.
2. Colocar o nó de `aprendizado` antes do gate e mover o gate humano para revisar o `acervo/aprendizado.md` gerado.
3. Pai `sub04`: `output.sub_artifact: acervo/aprendizado.md`.
4. Teste de contrato pai↔filho (M02).

### G03 • CRÍTICO • As entradas não chegam ao sub-loop e `acervo/aprendizado.md` é apagado ao fim

O gap encontrado: o pai declara `context_in: [agenda.json]` e nenhum `inputs`. O sub-loop roda em pasta estéril vazia. Os comandos precisam de `metricas.json`, `comentarios.json` e do estado em `acervo/respostas.json`. O resultado `acervo/aprendizado.md` fica na pasta temporária, apagada ao fim.

Onde está: pai `sub04_aprendizado`; `internal/orchestrix/subloop.go:22,26,127,243`; `internal/studiodoc/ports.go:86`.

Evidência real:
- `collectSubloopInputs` copia só `n.Inputs`; sem eles usa `Consumes` do catálogo. `grep -n 'video-distribuicao' internal/graph/*.go`: 0 linhas → por código `AnyArtifact`, nada copiado.
- `finalizeSubloop` grava no pai só `n.Output.Artifact`, depois do `defer os.RemoveAll`.
- A SKILL do pai diz que `acervo/aprendizado.md` é lido pela descoberta de pautas do roteiro; isso exige o arquivo persistente no projeto.

Como interfere no resultado final: `aprendizado` falha por `metricas.json` ausente. Mesmo que passasse, o arquivo não sobe ao projeto, e o ciclo de aprendizado entre vídeos não fecha.

Como eliminar, passo a passo:
1. No pai, `sub04` com `inputs: ["metricas.json", "comentarios.json", "acervo/respostas.json"]` e retenção de `acervo/aprendizado.md` e `acervo/respostas.json` (opção `retain_artifacts`, ver `analise_legoloop-video-render.md` G04) ou execução no diretório do projeto (M01).
2. Teste com executor fake: depois de `sub04`, `acervo/aprendizado.md` existe no pai.

### G04 • ALTO • Nada produz `metricas.json` e `comentarios.json`; a entrada declarada (`agendamento.json`) não é usada

O gap encontrado: o filho se chama "coleta de métricas" e "coleta comentários", mas o CLI só lê arquivos prontos. A SKILL do pai (seção 4) admite: "Coleta automática de comentários e de métricas pelas APIs das redes: o Processo lê arquivos JSON". O DAG não declara essas duas entradas; declara `agendamento.json`, que o aprendizado não lê.

Onde está: `pipeline.dag.json` (`entradas`, nomes dos nós); `internal/cli/video_distribuicao.go` (`distAprendizado` lê `o.metricas`; `distComentarioMudar` lê `o.entrada`); `skills/legoloop-video-distribuicao/SKILL.md` seção 4; `docs/manuals/2026-11-27_MANUAL_VIDEO_DISTRIBUICAO.md:44`.

Evidência real: `distAprendizado`: `lerArquivoJSON(o.metricas, &ms)`; `Metrica` exige `item_id`, `tema`, `formato`, `duracao_s`, `retencao` (0 a 1), `alcance`, `hora_utc`, `novos_seguidores` (`aprendizado.go:14-31`). Nenhum nó, comando ou processo da lista gera esse arquivo.

Como interfere no resultado final: o operador precisa montar `metricas.json` à mão, sem contrato no DAG, sem validação prévia. O nome do nó sugere automação que não existe.

Como eliminar, passo a passo:
1. Declarar `entradas`: `metricas.json` e `comentarios.json`, com `produzido_por: operador` e descrição do formato.
2. Criar `schemas/metricas.v1.json` (campos de `Metrica`) e usar `output.schema`/gate de entrada.
3. Renomear nós para "registrar métricas" e "processar comentários".
4. Longo prazo: nó de importação por API (M03).

### G05 • ALTO • "Só a resposta aprovada sai", mas nenhum comando envia resposta e o DAG não tem a aprovação por resposta

O gap encontrado: o guardrail "PROIBIDO responder comentário sem aprovação" e o texto "só a aprovada sai" não têm saída: nenhum código posta resposta nas redes. O DAG não tem nó para `comentarios decidir`. O `stop_gate` testa `aprendizado.md`, não a decisão por resposta.

Onde está: `pipeline.dag.json` (n02); `internal/video/distribuicao/comentarios.go:28` (`Resposta`, `Aprovadas`), `:109` (`Decidir`); `internal/cli/video_distribuicao.go` (`distComentarios`); `SKILL.md` do pai (seção 2, n08; seção 3).

Evidência real: `grep -rn 'comments\|/reply\|Responder' internal/video/distribuicao/*.go` (sem testes): 0 linhas. `distComentarios` só chama `Rascunhar` e `Decidir` e grava `acervo/respostas.json`. O `stop_gate` não chama o `Prompter` (`file_exists`).

Como interfere no resultado final: o operador lê "resposta aprovada sai" e nada sai: ele precisa copiar o texto manualmente para a rede. A aprovação fica registrada só no JSON local.

Como eliminar, passo a passo:
1. Declarar no DAG e na SKILL que o processo apenas gera e aprova rascunhos (resposta manual), ou implementar `comentarios enviar` (dry-run por padrão, `--executar` depois do gate).
2. Nó `comentarios decidir` com gate humano por pergunta (lista dos pendentes, `Pendentes`, `comentarios.go:140`).
3. Teste: `Decidir` sem aprovar não entra em `Aprovadas()`.

### G06 • MÉDIO • O ciclo "aprendizado → próximo roteiro" não tem consumidor no código

O gap encontrado: o comentário de `GravarAprendizado` (`aprendizado.go:93`) e a SKILL do pai dizem que `acervo/aprendizado.md` é "lido pela descoberta de pautas do `legoloop-video-roteiro`". Nenhum código de `internal/video/roteiro` o lê.

Onde está: `internal/video/distribuicao/aprendizado.go:93`; `internal/video/roteiro/`.

Evidência real: `grep -rn 'aprendizado' internal/video/roteiro --include=*.go` (sem testes): 0 linhas. `grep -rln 'aprendizado\.md' internal skills processos docs/specs` lista 12 arquivos, nenhum em `internal/video/roteiro` ou em `processos/legoloop-video-roteiro-descoberta`.

Como interfere no resultado final: o aprendizado semanal é gravado e não influencia o próximo vídeo. A promessa de retroalimentação fica falsa (a confirmar se a leitura é feita por agente, ver H2).

Como eliminar, passo a passo:
1. Fazer o nó de descoberta de pautas de `legoloop-video-roteiro-descoberta` declarar `acervo/aprendizado.md` em `context_in`/`inputs` (arquivo opcional).
2. Ou corrigir o texto da SKILL para "leitura manual pelo operador".
3. Teste de contrato: todo artefato declarado como "lido por" tem um nó consumidor.

### G07 • MÉDIO • Sem contrato de entrada para métricas e comentários; regra de 3 medidas só aparece em runtime

O gap encontrado: `GerarAprendizado` recusa menos de 3 medidas (`MinimoMetricas = 3`) e valida cada campo. O DAG e a SKILL do filho não dizem isso. O gate `file_exists` não detecta métrica inválida.

Onde está: `internal/video/distribuicao/aprendizado.go:11-12,26-31,68-70`; `skills/legoloop-video-distribuicao-aprendizado/SKILL.md` (sem contrato).

Evidência real: `aprendizado.go:69-70`: `if len(ms) < MinimoMetricas { return "", fmt.Errorf("%w: %d medidas; minimo %d", ErrPedidoInvalido, len(ms), MinimoMetricas) }`.

Como interfere no resultado final: o nó falha com mensagem de negócio só na execução, depois do retry inútil; o operador não sabe o que preparar.

Como eliminar, passo a passo:
1. Documentar na SKILL o formato e o mínimo de 3 medidas, com exemplo.
2. Gate de entrada com schema (G04) e contagem de itens.
3. Teste: `metricas.json` com 2 itens reprova antes do nó `aprendizado`.

### G08 • MÉDIO • `spec_ref` errado, `max_attempts` ignorado, SKILL sem `--allow-scripts`, triagem inexistente

O gap encontrado:
- O pai usa `spec_ref: AC-E02.1` (agenda); os ACs deste filho são `AC-E06.1` e `AC-E06.2`.
- `limits.max_attempts: 3` do pai não é lido; o retry é fixo em 2.
- A SKILL manda `legoloop exec legoloop-video-distribuicao-aprendizado` sem `--allow-scripts`, e o nó é `script`.
- A triagem tem `--etapa` e slashes inexistentes; `comandos/` tem arquivo com nome duplicado.

Onde está: pai `pipeline.dag.json` (`spec_ref`, `limits`); `skills/legoloop-video-distribuicao-aprendizado/SKILL.md`; `triagem.json`; `internal/orchestrix/backends.go:243-246`; `internal/runner/retry.go:11`.

Evidência real: `SPEC_VIDEO_DISTRIBUICAO.md:34-35` (`AC-E06.1`, `AC-E06.2`); `grep -rn 'max_attempts\|MaxAttempts' internal --include=*.go` (sem testes): 0 linhas; `runScript` devolve `"rode com --allow-scripts se confia neste processo"` sem a flag; `bin/legoloop.exe exec --help` não tem `-etapa`.

Como interfere no resultado final: rastro de spec falso; comando oficial falha; triagem roteia para vazio.

Como eliminar, passo a passo:
1. `spec_ref: AC-E06.1,AC-E06.2` no pai e nos nós do filho.
2. `ExecuteWithAndon` ler `n.Limits.MaxAttempts` (ver `analise_legoloop-video-distribuicao.md` G09).
3. Corrigir SKILL e comando para `... exec legoloop-video-distribuicao-aprendizado --allow-scripts --workdir <projeto>`.
4. Remover `flag_cli`/`slash_command` falsos ou implementar `--etapa`.

### G09 • BAIXO • Configuração

O gap encontrado: `routing: sonnet` em nós sem modelo; `anticorpos.json` e `memoria_execucao.json` vazios; requisito único `legoloop` (circular); nó e SKILL descrevem duas etapas (12 e 13) como uma.

Onde está: `pipeline.dag.json`, `anticorpos.json`, `memoria_execucao.json`.

Evidência real: `runScript` e o `case dag.TypeStopGate` não chamam `o.routes`; `anticorpos.json`: `"dominio":[]`.

Como interfere no resultado final: ruído e falsa expectativa de custo.

Como eliminar, passo a passo:
1. `routing: {mode: manual, model: none}`.
2. Registrar o primeiro anticorpo real (ex.: G02) quando houver execução.

## 3. Melhorias e sugestões

### M01 • Executar no diretório real do projeto
Qual é a melhoria: modo de nó que usa o diretório do pai com `write_boundary: strict`.
Onde deve ser implementada: `internal/orchestrix/subloop.go`.
Como vai interferir: o aprendizado persiste e pode ser lido pelo roteiro (ver `analise_legoloop-video-distribuicao.md` M01).
Plano: 1) `execution.workspace: project`. 2) Usar `workdir` do pai. 3) Teste com executor fake.

### M02 • Teste de contrato pai ↔ filho ↔ CLI
Qual é a melhoria: afirmar verbo, caminhos de artefato e `spec_ref` por nó.
Onde deve ser implementada: `internal/cli/video_distribuicao_test.go`.
Como vai interferir: pega G01, G02 antes da execução.
Plano: 1) Ler os DAGs. 2) Lista central de artefatos por verbo. 3) `go test ./internal/cli`.

### M03 • Importação de métricas por arquivo exportado das redes
Qual é a melhoria: comando `aprendizado importar --origem csv|json` que converte exportações das redes em `metricas.json` válido.
Onde deve ser implementada: `internal/video/distribuicao/aprendizado.go` e `internal/cli/video_distribuicao.go`.
Como vai interferir: tira a digitação manual e reduz erro de contrato.
Plano: 1) Definir mapeamento por rede. 2) Validar com `Metrica.validar`. 3) Teste com exportações de exemplo.

### M04 • `aprendizado.md` com rastro de origem
Qual é a melhoria: incluir no `.md` a lista de `item_id` usados, a data e o hash de `metricas.json`.
Onde deve ser implementada: `GerarAprendizado` (`aprendizado.go:68`).
Como vai interferir: o roteiro e o operador sabem de onde vem cada recomendação.
Plano: 1) Receber hash/IDs. 2) Emitir cabeçalho. 3) Teste com 3 medidas.

## 4. Hipóteses a verificar

H1 • `legoloop video-distribuicao aprendizado --projeto <demo> --metricas <3 medidas válidas>` grava `acervo/aprendizado.md`. Provar: executar em cópia descartável de projeto.
H2 • Algum agente ou skill de roteiro lê `acervo/aprendizado.md` por instrução de prompt (fora de `internal/`). Provar: ler as skills `legoloop-video-roteiro*` e o `processos/legoloop-video-animado/pipeline.dag.json` (que cita o arquivo).
H3 • O sub-loop do pai não copia entradas. Provar: `studiodoc.DerivePorts` do filho em teste.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | Nó chama `publicar --projeto .` (exit 2) | `pipeline.dag.json`, `video_distribuicao.go` |
| G02 | CRÍTICO | Artefatos errados; gate final testa o que nenhum nó cria | `pipeline.dag.json`, `aprendizado.go:99` |
| G03 | CRÍTICO | Entradas não chegam; `acervo/aprendizado.md` apagado | `subloop.go:26,127` |
| G04 | ALTO | Nada produz `metricas.json`/`comentarios.json` | `pipeline.dag.json` |
| G05 | ALTO | "Só aprovada sai", mas nada envia; sem aprovação por resposta | `comentarios.go`, `pipeline.dag.json` |
| G06 | MÉDIO | Ciclo aprendizado → roteiro sem consumidor no código | `aprendizado.go:93` |
| G07 | MÉDIO | Sem contrato para métricas; mínimo de 3 só em runtime | `aprendizado.go:69` |
| G08 | MÉDIO | `spec_ref`, retry, `--allow-scripts`, triagem | `pipeline.dag.json`, `SKILL.md`, `triagem.json` |
| G09 | BAIXO | Configuração | `pipeline.dag.json` |

Contagem: CRÍTICO 3 • ALTO 2 • MÉDIO 3 • BAIXO 1 • Melhorias 4.
