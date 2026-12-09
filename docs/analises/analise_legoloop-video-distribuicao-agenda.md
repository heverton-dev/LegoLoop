# Análise • processo `legoloop-video-distribuicao-agenda`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-video-distribuicao-agenda/` (`pipeline.dag.json`, `triagem.json`, `anticorpos.json`, `ANTICORPOS.md`, `memoria_execucao.json`). Não existe `.processo.json`.
- `skills/legoloop-video-distribuicao-agenda/SKILL.md` e `comandos/legoloop-legoloop-video-distribuicao-agenda.md`.
- O pai `legoloop-video-distribuicao` (DAG, SKILL, `anticorpos.json`) e os irmãos `-revisao`, `-vitrine`, `-aprendizado`.
- Motor: `internal/orchestrix/orchestrix.go` (Execute, `writeArtifact`), `backends.go:243` (`runScript`, `sterileEnv`), `subloop.go`, `internal/runner/runner.go` e `retry.go`, `internal/studiodoc/ports.go`.
- Domínio: `internal/cli/video_distribuicao.go` (`distAgenda`, `agendaEntradas`, `distPublicar`, `distEnviar`), `internal/video/distribuicao/agenda.go` (`Planejar`, `Aplicar`, `GerarReels`), `publicar.go` (`PedidoEnvio`, `Enviar`), `docs/specs/2026-11-27_SPEC_VIDEO_DISTRIBUICAO.md`.

Comandos reais (leitura, com `timeout` e `< /dev/null`):
- `bin/legoloop.exe validate processos/legoloop-video-distribuicao-agenda/pipeline.dag.json` → `✓ legoloop-video-distribuicao-agenda v1.0.0 — 2 nós válidos, sem ciclos`.
- Em pasta vazia (scratchpad), sem rede: `bin/legoloop.exe video-distribuicao publicar --projeto .` → `video-distribuicao publicar --projeto: --projeto é obrigatório`, `exit=2`.
- `grep` por `agendamento`, `agendamento_confirmado`, `agenda\.json` em `internal/video/distribuicao` e no CLI (sem testes): 0 linhas.
- `bin/legoloop.exe exec --help`: sem `--etapa`.

Limites: não executei o processo e não chamei o Postiz. Nunca li `.env*`. Pontos sem prova estão na seção 4.

## 1. Como o processo funciona hoje (resumo)

Dois nós: `n01_agendar_postiz` (`type: script`, `legoloop video-distribuicao publicar --projeto .`, artefato `agendamento.json`) e `n02_stop_gate_agenda` (`stop_gate`, artefato `agendamento_confirmado.json`, gate `file_exists`).

Descrição: "agenda publicação no Postiz (privado por padrão, trava dupla para público)". Entrada declarada: `vitrine/copys.json`. Requisito: `legoloop` no PATH.

Quem chama: o pai (`sub03_agenda`, artefato `agenda.json`), o pré-voo agregado (`internal/prevoo/agregador.go:77`) e o operador.

O que o CLI faz de verdade: `video-distribuicao agenda --projeto D [--config ARQ] [--agora RFC3339] [--aplicar]` (`video_distribuicao.go`, `distAgenda`): lê `acervo/acervo.json`, gera reels derivados, calcula o plano quente/perene (`Planejar`), imprime o plano em JSON (stdout) e, com `--aplicar`, grava `status: agendado` e a data no acervo. Não chama o Postiz. O envio ao Postiz é `publicar enviar` (campo `quando` do `PedidoEnvio`).

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • O nó chama `video-distribuicao publicar --projeto .`, que termina com exit 2; o comando correto é `agenda`

O gap encontrado: `publicar` exige um verbo (`canais` ou `enviar`) e lê `--projeto` como verbo. O nó que deveria agendar nunca executa a agenda.

Onde está: `pipeline.dag.json`, nó `n01_agendar_postiz` (`command`, `ref`); `internal/cli/video_distribuicao.go` (`distPublicar`, `subDist`).

Evidência real:
- `bin/legoloop.exe video-distribuicao publicar --projeto .` → `video-distribuicao publicar --projeto: --projeto é obrigatório` e `exit=2`.
- `distPublicar` chama `subDist("publicar", args, d)`, que devolve `args[0]` (`--projeto`) como verbo e passa `["."]` a `lerOpcoesDist`.
- A agenda real é `agenda` (`usoVideoDistribuicao`: `agenda [--config ARQ] [--agora RFC3339] [--aplicar]`).

Como interfere no resultado final: o nó falha (exit 2, duas tentativas inúteis pelo retry fixo, `retry.go:11`). Nenhum item vira `agendado` no acervo. `runScript` (`backends.go:243`) ainda grava stdout vazio como `agendamento.json` se o arquivo não existir, deixando um resíduo vazio.

Como eliminar, passo a passo:
1. No n01: `command` = `["legoloop","video-distribuicao","agenda","--projeto","${PROJETO}","--aplicar"]`; `ref` = `legoloop video-distribuicao agenda`. O plano impresso no stdout vira `agendamento.json` pelo fallback do `runScript`.
2. `legoloop validate processos/legoloop-video-distribuicao-agenda/pipeline.dag.json`.
3. Teste em `internal/cli/video_distribuicao_test.go`: o `command` do n01 tem exit ≠ 2 com acervo válido.

### G02 • CRÍTICO • O nó se chama "agendar no Postiz", mas nada no processo fala com o Postiz; o agendamento no Postiz (`quando`) nunca acontece

O gap encontrado: `agenda --aplicar` só marca o acervo local. Para o Postiz receber a data, é preciso `publicar enviar` com `quando` no `PedidoEnvio`. Nenhum nó do processo chama `enviar`.

Onde está: `pipeline.dag.json` (`name` do n01, `description`); `internal/video/distribuicao/agenda.go:220-235` (`Aplicar`); `internal/video/distribuicao/publicar.go:180-190` (`Quando *time.Time`) e `:210-240` (`Enviar`).

Evidência real:
- `Aplicar` só altera `it.Status` e `it.Agendado` em memória (`agenda.go:227-229`) e `distAgenda` grava o acervo; não há chamada de rede.
- `grep -c 'enviar' processos/legoloop-video-distribuicao-agenda/pipeline.dag.json`: 0.
- `Enviar` monta `modo = "agendado <data>"` só se `p.Quando != nil` (`publicar.go:~215`).

Como interfere no resultado final: o operador acredita que o vídeo está agendado no Postiz. O que existe é uma linha no `acervo.json`. Na data prevista nada é publicado.

Como eliminar, passo a passo:
1. Renomear o nó e a descrição para "plano de agenda no acervo" e acrescentar nó `n02_enviar_dryrun` (`publicar enviar --id ${ID} --arquivo pedido_envio.json`, dry-run).
2. Só depois do Stop-Gate humano, nó `n04_enviar_real` (`... --executar`), com `quando` vindo do plano.
3. Teste: dry-run do `enviar` imprime `modo: agendado ...` quando o pedido tem `quando`.

### G03 • CRÍTICO • O acervo não entra no sub-loop e o resultado (`--aplicar`) é apagado

O gap encontrado: o pai não declara `inputs`. O sub-loop roda numa pasta estéril vazia. `agenda` lê `acervo/acervo.json` e `--aplicar` grava nele. A pasta é apagada ao fim.

Onde está: pai `sub03_agenda` (`context_in: [vitrine.json]`, sem `inputs`); `internal/orchestrix/subloop.go:22,26,127,243`; `internal/studiodoc/ports.go:86`.

Evidência real:
- `collectSubloopInputs` copia só `n.Inputs`; sem eles usa `Consumes` do catálogo. `grep -n 'video-distribuicao' internal/graph/*.go`: 0 linhas → por código `AnyArtifact`, nada copiado.
- A SPEC (`docs/specs/2026-11-27_SPEC_VIDEO_DISTRIBUICAO.md:12`, `AC-E01.1`) diz "Acervo ausente e vazio": `CarregarAcervo` não falha sem arquivo.
- `finalizeSubloop` promove um único arquivo; `acervo/acervo.json` não sobe.

Como interfere no resultado final: a agenda calcula sobre acervo vazio (plano sem decisões, exit 0) e o gate passa por inércia: `agendamento.json` existe com um plano vazio. Nada é agendado, e o acervo real continua igual.

Como eliminar, passo a passo:
1. No pai, `sub03` com `inputs: ["acervo/acervo.json", "agenda_config.json"]` e reter `acervo/acervo.json` (opção `retain_artifacts`, ver `analise_legoloop-video-render.md` G04) ou rodar no diretório do projeto (M01).
2. Gate do n01: `has_pattern('agendamento.json','"acao"')` (plano com pelo menos uma decisão) ou `output.schema`.
3. Falhar o nó se o plano vier sem decisões e sem alertas.
4. Teste: acervo com 1 item pronto → plano com 1 decisão; acervo ausente → nó reprova.

### G04 • ALTO • A "trava dupla para público" e a autorização não estão modeladas; o `stop_gate` testa um arquivo fantasma

O gap encontrado: a descrição promete "privado por padrão, trava dupla para público". As travas reais estão em `acervo autorizar` (`Acervo.Autorizar`) e em `confirmo_publico` do pedido de envio. O nó `n02_stop_gate_agenda` testa `agendamento_confirmado.json`, que nada grava, sem pergunta ao operador.

Onde está: `pipeline.dag.json`, nó `n02_stop_gate_agenda`; `internal/video/distribuicao/publicar.go:204` (`case p.Visibilidade == VisPublico && !p.ConfirmoPublico`); `internal/cli/video_distribuicao.go` (`distAcervoMudar`, case `autorizar`); `internal/orchestrix/orchestrix.go` (`case dag.TypeStopGate`: `Execute` não faz nada); `internal/runner/runner.go:577`, `:598`.

Evidência real: `grep -rn 'agendamento_confirmado' internal cmd --include=*.go`: 0 linhas. O `Prompter` só é consultado por gates com pergunta; com `file_exists`, `exec --yes` não muda o resultado. Nenhum nó chama `acervo autorizar`.

Como interfere no resultado final: por código, o nó reprova por arquivo ausente ou, com o arquivo criado à mão, "confirma" sem decisão humana. A autorização de publicação (`autorizado: true`) não fica gravada.

Como eliminar, passo a passo:
1. Trocar o gate por pergunta ao operador, listando os itens do plano e a visibilidade de cada um.
2. Depois da aprovação, nó `script` com `acervo autorizar --id ${ID}` e gravação de `agendamento_confirmado.json` (quem, quando, hash do plano).
3. Item público: gate adicional exige `confirmo_publico` explícito.
4. Teste do runner com `Prompter` fake: negar → `gate_failed`.

### G05 • MÉDIO • Entrada declarada errada e não verificada; artefato do pai diferente do do filho

O gap encontrado: `entradas` lista `vitrine/copys.json` (produzido por `legoloop-video-distribuicao-vitrine`). A agenda lê `acervo/acervo.json` e, opcionalmente, `--config`. O pai espera `agenda.json`; o filho produz `agendamento.json`. O campo `entradas` não é consumido por `legoloop exec`.

Onde está: `pipeline.dag.json` (`entradas`, `output.artifact`); pai `sub03_agenda` (`output.artifact: agenda.json`); `internal/cli/video_distribuicao.go` (`distAgenda`, `agendaEntradas`).

Evidência real: `grep -rn 'Entradas:' internal cmd --include=*.go` (sem testes): nenhum chamador monta `prevoo.Config.Entradas` a partir do DAG; `grep -n 'prevoo' internal/cli/exec.go`: 0 linhas. `grep -rn 'agenda\.json' internal/video/distribuicao internal/cli/video_distribuicao.go` (sem testes): 0 linhas. Sem `output.sub_artifact`, o `finalizeSubloop` procura `agenda.json` na pasta do filho (`subloop.go:225,243`).

Como interfere no resultado final: o pai reprova por contrato (`artefato final "agenda.json" não produzido pelo sub-loop`), mesmo que o filho funcione.

Como eliminar, passo a passo:
1. `entradas`: `acervo/acervo.json` (produzido por `acervo adicionar`/`vitrine`), com `comando` real.
2. Pai `sub03`: `output.sub_artifact` = `agendamento.json` e `artifact` igual (ou renomear nos dois lados).
3. Ligar `entradas` ao pré-voo do `exec`.
4. Teste de contrato pai↔filho (M02).

### G06 • MÉDIO • Planejamento depende do relógio e o nó não fixa `--agora`; retry e reexecução não são reproduzíveis

O gap encontrado: sem `--agora`, `agendaEntradas` usa `time.Now().UTC()`. O DAG não passa `--agora` nem `--config`. A segunda tentativa do retry (`retry.go`) pode produzir plano diferente da primeira.

Onde está: `internal/cli/video_distribuicao.go` (`agendaEntradas`: `if o.agora == "" { return cfg, time.Now().UTC(), nil }`); `pipeline.dag.json` (`command`).

Evidência real: leitura de `agendaEntradas`; `ConfigAgenda.comPadroes` (`agenda.go:42-49`) fixa horários `14:00`, `19:00`, teto 2, estoque 3, 14 dias à frente. O DAG não permite alterar esses valores.

Como interfere no resultado final: o plano muda conforme a hora de execução e não dá para repetir/auditar o resultado. Configuração de cadência do canal fica fixa nos padrões.

Como eliminar, passo a passo:
1. Gravar o instante usado (`agora`) no plano (`Plano.GeradoEm`) e aceitar `${AGORA}` do DAG.
2. Declarar `agenda_config.json` como entrada versionada do projeto.
3. Teste: mesmo acervo e `--agora` fixo → mesmo plano (já existe cobertura por AC no domínio; confirmar em H3).

### G07 • MÉDIO • SKILL manda rodar sem `--allow-scripts`; triagem e comandos inexistentes

O gap encontrado: a SKILL manda `legoloop exec legoloop-video-distribuicao-agenda`, mas o nó é `script`. A triagem tem `--etapa` e slashes que não existem. `comandos/` tem um arquivo com nome duplicado (`legoloop-legoloop-...`). A SKILL (12 linhas) não tem `consumes/produces/artifact/gate`.

Onde está: `skills/legoloop-video-distribuicao-agenda/SKILL.md`; `triagem.json` (`flag_cli: --etapa n01_agendar_postiz`, `slash_command: /legoloop-video-distribuicao-agenda-n01_agendar_postiz`); `internal/orchestrix/backends.go:243-246`.

Evidência real: `runScript` devolve `"rode com --allow-scripts se confia neste processo"` sem a flag; `bin/legoloop.exe exec --help` não tem `-etapa`; `ls skills/legoloop-video-distribuicao-agenda/comandos` lista 1 arquivo.

Como interfere no resultado final: o comando oficial falha na primeira chamada; a triagem roteia para vazio; um agente que lê a SKILL não sabe o que entra e o que sai.

Como eliminar, passo a passo:
1. Corrigir SKILL e comando: `legoloop exec legoloop-video-distribuicao-agenda --allow-scripts --workdir <projeto>`.
2. Remover `flag_cli`/`slash_command` falsos ou implementar `--etapa`.
3. Reescrever a SKILL com entradas, saídas e as regras quente/perene (`AC-E02.1..E02.5`).

### G08 • BAIXO • Configuração e requisitos

O gap encontrado: `routing: sonnet` em nós sem modelo; `anticorpos.json` vazio (os anticorpos de visibilidade privada e rótulo de IA do pai são relevantes aqui); `memoria_execucao.json` vazia; requisito único `legoloop` (circular: o próprio `legoloop` já está rodando).

Onde está: `pipeline.dag.json`, `anticorpos.json`, `memoria_execucao.json`.

Evidência real: `runScript` e o `case dag.TypeStopGate` não chamam `o.routes`; `anticorpos.json`: `"dominio":[]`. `spec_ref` correto `AC-E02.1` já usado no pai para este filho (confirmado em `SPEC_VIDEO_DISTRIBUICAO.md:15`), mas o filho não o declara.

Como interfere no resultado final: ruído; nenhum aprendizado acumulado.

Como eliminar, passo a passo:
1. `routing: {mode: manual, model: none}`.
2. Copiar para este filho os anticorpos 1 e 3 do pai (visibilidade privada, rótulo de IA).
3. `spec_ref: AC-E02.1..E02.5` nos nós do filho.

## 3. Melhorias e sugestões

### M01 • Executar no diretório real do projeto
Qual é a melhoria: modo de nó que usa o diretório do pai com `write_boundary: strict`.
Onde deve ser implementada: `internal/orchestrix/subloop.go`.
Como vai interferir: o acervo persiste entre execuções e a regra de originalidade passa a valer (ver `analise_legoloop-video-distribuicao.md` M01).
Plano: 1) `execution.workspace: project`. 2) Usar `workdir` do pai. 3) Teste com executor fake.

### M02 • Teste de contrato pai ↔ filho ↔ CLI
Qual é a melhoria: teste que garante verbo, artefato e `spec_ref` por nó.
Onde deve ser implementada: `internal/cli/video_distribuicao_test.go`.
Como vai interferir: pega G01, G05 antes da execução.
Plano: 1) Ler os DAGs. 2) Para cada `command`, chamar com `--projeto` de teste. 3) Comparar artefatos.

### M03 • Plano de agenda com resumo para o operador
Qual é a melhoria: `agendamento.json` com campos `item`, `canal`, `quando`, `visibilidade`, `motivo` e alertas de estoque, e um `agendamento.md` legível para o Stop-Gate.
Onde deve ser implementada: `internal/video/distribuicao/agenda.go` e o nó do DAG.
Como vai interferir: decisão humana informada, antes de autorizar.
Plano: 1) Serializar `Plano` + `Alertas`. 2) Gerar o `.md`. 3) Apontar o prompt do gate para ele.

## 4. Hipóteses a verificar

H1 • `CarregarAcervo` sem arquivo devolve acervo vazio e `agenda` sai com 0. Provar: `legoloop video-distribuicao agenda --projeto <pasta vazia>` e ler a saída e o exit code.
H2 • O sub-loop do pai não copia o acervo. Provar: `studiodoc.DerivePorts` do filho em teste.
H3 • Dois cálculos com o mesmo `--agora` dão o mesmo plano. Provar: `go test -run Planejar ./internal/video/distribuicao`.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | Nó chama `publicar --projeto .` (exit 2); o certo é `agenda` | `pipeline.dag.json`, `video_distribuicao.go` |
| G02 | CRÍTICO | "Agendar no Postiz" não fala com o Postiz | `pipeline.dag.json`, `agenda.go:220` |
| G03 | CRÍTICO | Acervo não entra e o resultado é apagado; plano vazio passa | `subloop.go:26,127` |
| G04 | ALTO | Trava dupla e autorização não modeladas; gate fantasma | `pipeline.dag.json` n02 |
| G05 | MÉDIO | Entrada errada e não verificada; `agenda.json` ≠ `agendamento.json` | `pipeline.dag.json` |
| G06 | MÉDIO | Plano depende do relógio; `--agora` e config não fixos | `video_distribuicao.go` (`agendaEntradas`) |
| G07 | MÉDIO | SKILL sem `--allow-scripts`; triagem inexistente | `SKILL.md`, `triagem.json` |
| G08 | BAIXO | Configuração e anticorpos vazios | `pipeline.dag.json`, `anticorpos.json` |

Contagem: CRÍTICO 3 • ALTO 1 • MÉDIO 3 • BAIXO 1 • Melhorias 3.
