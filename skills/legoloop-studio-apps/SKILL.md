---
name: legoloop-studio-apps
description: Macroprocesso composto da Suíte Studio que encadeia preparação da sessão Chrome 9222 (legoloop-browser-automation), descoberta e auditoria de especificações (legoloop-studio-discovery), fabricação automatizada (legoloop-studio-creator) e publicação em produção (legoloop-studio-deploy), agora com gate do architect, três auditorias, smoke test e catálogo local.
consumes: Artifact:Home
produces: Artifact:DeployReceipt
artifact: DEPLOY_RECEIPT.json
gate: file_exists('DEPLOY_RECEIPT.json')
---

# Skill `legoloop-studio-apps`

## Quando usar
Use esta Skill para executar uma onda da Suíte Studio do início ao fim: escolher o modo, descobrir e auditar as especificações, fabricar o pacote `.zip`, auditar, publicar, conferir em produção e registrar no catálogo local.

## Origens e dois modos (MODO.json)
- `legoloop studio-apps iniciar [--origem descoberta|processo|reversa] [--processo SLUG] [--alvo-reversa CAMINHO_OU_URL] [--base-legal software_proprio|interoperabilidade_licenca|pesquisa_autorizada] [--quebrar-vendor-lock] [--modo automacao|harness] [--chat ID] [--conta NOME] [--json] [--onda NOME | --dest DIR]` grava `MODO.json`. Sem `--origem` ou `--modo`, o comando pergunta (também no LegoLoop Studio via A2UI e no agente via exit 3).
- `origem=descoberta`: cria aplicativo do zero via `studio-discovery`.
- `origem=processo`: lista Processos canonizados com DAG e SPEC válidos, grava os hashes SHA-256 em `MODO.json` e prepara a SPEC Studio via adaptador.
- `origem=reversa`: aciona engenharia reversa profunda (`legoloop-reversa-app` com Craft Anything CLI `--deep --json`, inventário SHA-256, gates anti-casca e quebra opcional de vendor-lock) para legado, repositório GitHub, binário, Electron, Tauri, APK, IPA, imagem ou URL.
- `automacao`: o DAG em `processos/legoloop-studio-apps/` fabrica o app no chat do navegador (Chrome 9222).
- `harness`: o DAG em `processos/legoloop-studio-apps-harness/` fabrica o app com o `legoloop-studio-architect`, sem navegador.
- `legoloop studio-apps preparar-onda --onda NOME [--categoria PALAVRA] [--vertical TEXTO] [--ancora TEXTO] [--alvo local|chrome] [--json]` é o nó `n01`: lê `MODO.json`, confere os hashes e despacha adaptação de Processo, extração determinística de Engenharia Reversa ou `studio-discovery`.
- `legoloop studio-apps harness --onda NOME --bastao ARQ [--manifesto ARQ] [--specs DIR] [--aprovar-specs]` roda o modo harness, um app por vez, e grava `HARNESS_RECEIPT.json`.
- `legoloop studio-apps confirmar --modo MODO --onda NOME` é o nó `n00`: reprova se `MODO.json` indicar o outro modo ou tiver SPEC/DAG adulterados.
- `legoloop studio-apps adaptar-spec [--processo SLUG | --spec ARQ --dag ARQ] [--nome NOME] [--categoria PALAVRA] [--catalogo ARQ] [--onda NOME | --dest DIR] [--json]` converte a SPEC e o DAG de um Processo em SPEC Studio, `wave_manifest.json`, handoff e `DISCOVERY_RECEIPT.json` aprovados.

## Regra para agentes: pergunta pendente (exit 3)
Agente roda `legoloop studio-apps iniciar --json --onda NOME`. Sem `--origem`, `--processo` (quando `origem=processo`), `--alvo-reversa` e `--base-legal` (quando `origem=reversa`), `--modo`, `--chat` ou `--conta`, o comando devolve `{"pendente": {...}}` e sai com **3**. Isso não é erro.
1. Mostre ao operador o `texto` e as `opcoes` do JSON, com a `sugestao`.
2. Espere a resposta do operador. Nunca escolha por ele.
3. Rode de novo com a resposta: `--origem descoberta|processo|reversa`, depois `--processo SLUG` (se processo) ou `--alvo-reversa ALVO --base-legal BASE [--quebrar-vendor-lock]` (se reversa), depois `--modo automacao|harness`, depois `--chat ID` e `--conta NOME` (se automação). Repita até sair com 0.

## Regra para agentes: aprovação das especificações no harness (exit 3)
O `studio-apps harness` precisa da aprovação do operador para a especificação de cada app. Agente não tem teclado, então o comando sai com **3** e imprime o comando exato. Isso não é erro.
1. **Caminho padrão: aprovação no chat.** Pergunte ao operador, em uma frase, se aprova as especificações do lote. Com o sim dele, rode o mesmo comando com `--aprovar-specs`. Nunca use essa flag sem o sim dele.
2. Nunca mande o operador digitar S no terminal dentro de um comando `legoloop exec` seu: o seu terminal não tem teclado. Nunca rode `legoloop exec legoloop-studio-architect` na mão; use sempre o `studio-apps harness`.
3. Se o operador preferir, ele roda o comando impresso no terminal dele. O harness pergunta **uma vez** e segue sozinho. Com `n`, o harness cancela sem fabricar nada.
4. O architect não tem Stop-Gate: o n02 usa modelo, e o aprovo do operador entra no n03 pela variável `APROVADO_POR`, que o harness só passa depois do sim. Se um Stop-Gate aparecer num `legoloop exec` qualquer, o aviso "Agente sem teclado" diz o mesmo: pergunte no chat e, com o sim do operador, rode de novo com `--yes`.

## Pasta única de artefatos (regra inegociável)
Tudo que o macroprocesso gera fica em **uma pasta só**: `projetos/studio-apps/<onda>/<nó>/` (ignorada pelo git). Nunca grave na raiz do repositório, nem em `harness_out`, `onda_*`, `research`, `pacotes` ou `saida-gemini`.
- Passe `--onda NOME` (minúsculas, números e hífen) em todo comando. Ele escolhe a subpasta do nó: `n00_confirmar_modo`, `n01_studio_discovery`, `n02_studio_architect/studio-<slug>`, `n03_studio_creator`, `n08_studio_deploy/em-producao` e `recibos/<slug>`. O catálogo é `projetos/studio-apps/CATALOGO_SUITE.json`.
- `--dest`, `--dir`, `--saida` e afins só valem dentro de `projetos/studio-apps` (ou da pasta temporária, com caminho absoluto). `.`, `..` e qualquer outra pasta saem com exit 2.
- Scripts e anotações do agente vão em `projetos/studio-apps/<onda>/_scripts_do_agente/`.

## Memória da onda e retomada (não gaste token de novo)
Cada onda (projeto) tem a sua memória volátil: `projetos/studio-apps/<onda>/MEMORIA.json`. Ela nasce no primeiro comando com `--onda` e registra cada passo (`iniciado`, `concluido` ou `falhou`, com tentativas). Cada projeto tem a sua, então vários agentes rodam o mesmo Processo em ondas diferentes sem se misturar.
1. **Antes de qualquer passo, leia o estado:** `legoloop studio-apps estado --onda NOME [--json]`. Ele mostra o que já está pronto e a linha `Próximo:` com o comando exato. Retome dali. Nunca recomece do nó inicial.
2. O harness retoma sozinho: app aprovado com o zip intacto (mesmo SHA-256) não volta ao architect. `studio-apps harness --refazer` força tudo de novo.
3. Se o agente cair, outro lê `estado` e continua no mesmo ponto.
4. **Encerrar:** só quando o operador disser que a demanda terminou ("encerramos"), rode `legoloop studio-apps encerrar --onda NOME --confirmar`. Isso apaga só a memória; os artefatos ficam. Nunca encerre por conta própria.

## Os 12 nós da automação (o harness segue a mesma ordem a partir de n05; o `n07b` fica entre `n07` e `n08`)
1. `n00_confirmar_modo`: `studio-apps confirmar`.
2. `n01_browser_automation`: sessão Chrome 9222 e conta Google (`BROWSER_SESSION.json`).
3. `n02_studio_discovery`: onda e `DISCOVERY_RECEIPT.json`.
4. `n03_studio_creator`: `studio-creator` com `--prompts-afunilamento docs/references/ref-legoloop-studio-apps/prompts_afunilamento.json` (caminho explícito, pois o padrão só resolve a partir da raiz).
5. `n04_gate_architect`: `studio-architect gate` sobre o zip extraído.
6. `n05_auditoria_uiux`, `n06_auditoria_ciber`, `n07_auditoria_estresse`: `studio-audit <uiux|ciber|estresse> --dest DIR --slug SLUG --zip ZIP`. Cada um grava `AUDITORIA_<TIPO>.json` com o SHA-256 do zip.
7. `n07b_caderno_auditoria`: depois das três auditorias e ANTES do deploy. `studio-caderno gerar --onda NOME --slug SLUG` sobe o app, tira prints reais no Chrome headless e grava `docs/caderno-auditoria.html` na pasta do app, fora do zip. Grava também `CADERNO_RECEIPT.json` na pasta de recibos, com o SHA-256 do zip auditado. Gerar o caderno depois do deploy não serve: ele descreve o pacote que vai para produção.
   **Aprovação do operador (obrigatória):** depois de gerar, diga ao operador onde está o caderno e pergunte no chat se ele aprova ou se pede ajuste. Só com o sim dele, rode `legoloop studio-caderno aprovar --onda NOME --slug SLUG --por OPERADOR`. Se ele pedir ajuste, itere com o prompt do caderno e gere de novo: a rodada sobe e a aprovação antiga deixa de valer. O agente nunca aprova por ele. Caderno com pendência técnica não se aprova.
8. `n08_studio_deploy`: depende dos três recibos e do caderno aprovado. Sem a aprovação do operador para o mesmo zip e a mesma rodada, o deploy para antes de tocar a VPS (`--sem-caderno MOTIVO` dispensa, com o motivo no stderr). Com `--onda`, o deploy lê recibos e caderno de `recibos/<slug>`. Sem recibo aprovado ou com o zip alterado, o deploy para (`--sem-auditoria MOTIVO` dispensa, com o motivo no stderr).
9. `n09_smoke_producao`: `studio-deploy smoke --slug SLUG --url https://HOST/` confere HTTPS 200 sem redirecionamento, certificado com 7 dias ou mais e a rota Traefik. Grava `SMOKE_RECEIPT.json`.
10. `n10_catalogo`: `studio-catalogo registrar --slug SLUG --dest DIR` acrescenta ou atualiza o item em `pacotes/CATALOGO_SUITE.json`.

## O caderno de auditoria (AC-REA-005 e AC-SEP-001)
Todo app da suíte, novo ou refatorado, ganha `docs/caderno-auditoria.html` depois das três auditorias e antes do deploy. O arquivo é um HTML só, sem recurso externo, e abre por `file://`. Ele fica fora do zip: pôr o caderno dentro do zip mudaria o SHA-256 que as auditorias leram.
- Capa com o **Pacote auditado**: o nome do zip e o início do SHA-256. O recibo guarda o SHA-256 inteiro. Sem o zip, vira pendência técnica.
- A capa mostra também os **Checks dispensados** que o gate aceitou com motivo (por exemplo `govulncheck`). Eles contam como aprovados e ficam à vista do auditor. O recibo os lista em `checks_dispensados`.
- Cabeçalho fixo com logo, nome (`Studio` 900 e a palavra 300), contador de folhas, barra de rotas e botão Imprimir PDF. O favicon SVG do app vai na aba.
- Capa para leigos com a seção **Passo a Passo para Inicialização Local**: o comando exato para subir o binário, a porta, o `DATA_DIR` e as credenciais de teste.
- Uma folha por rota real (página `.html` ou rota de hash). Cada folha tem o alternador `Desktop 1280px` e `Mobile 390px`, prints reais e zoom por clique (`Esc` fecha). O layout usa duas colunas `1fr 1fr` com `gap` de 20px.
- Faixa de métricas medidas por rota: peso em KB, contraste WCAG, status do `studio-gate` e resultado do `go test`. Sem evidência, o valor sai como "sem evidência" e vira pendência. Nada é presumido.
- Painel de auditoria em cada folha: `Aprovada`, `Requer Iteração`, anotação, `Incluir Anotação no Prompt` e `Ver Prompt Final`. O estado fica no armazenamento local do navegador, com a chave versionada por rodada (`ROUND_ID`: `r1`, `r2`, ...). Rodada nova nasce limpa.
- Última aba **Plano & Prompt**, com o plano (Iniciativa, Épico, Microticket, Nanoticket) e o botão `Copiar Prompt`, com fallback para `file://`. Sem pendência técnica e sem anotação, a área do prompt mostra "Nenhuma iteração a ser feita • Aplicação 100% funcional e aprovada no Studio Gate." e o botão fica desabilitado.
- Separador único •. Travessão em texto visível é proibido (AC-SEP-001). Nada de `alert`, `confirm` ou `prompt` nativos.

O comando valida o contrato antes de gravar. Caderno inválido nunca vai para o disco. Print que falha vira pendência; nenhum print é erro (exit 1). Os prints precisam do Chrome ou do Edge na máquina (`CHROME_PATH` aponta outro). A captura usa perfil descartável e nunca a porta 9222. `studio-caderno validar --onda NOME --slug SLUG` confere um caderno que já existe. `studio-caderno aprovar` grava `CADERNO_APROVACAO.json` com a rodada, o SHA-256 do zip e o nome de quem aprovou.

## Quando algo reprova
- Auditoria reprovada: o comando grava `CORRECOES_<slug>.md`, sai com 1 e sugere `legoloop anticorpos registrar`. Reenvie com `legoloop studio-creator --perfil ID --conta NOME --correcoes ARQ` (0 rodadas, salvo `--rodadas` explícito).
- Smoke reprovado: `legoloop studio-deploy reverter --slug SLUG --zip NOME.zip --em-producao DIR --para-deploy DIR` roda `docker service rollback`, devolve o zip a `pacotes/para-deploy/` e grava `SMOKE_RECEIPT.json` com `status: revertido`. Os dois comandos aceitam `--dry-run`.

## Invariantes
- Pasta oficial de referências normativas: `docs/references/ref-legoloop-studio-apps` (`spec_suite_studio_apps_v8.md`, `PROMPT_MESTRE_NOVO_APP.md`, `INCLUIR_TODO_PROMPT_NOVO.md`).
- Nunca pule a auditoria do `legoloop-studio-discovery` antes de fabricar pacotes.
- Nunca exponha senhas ou tokens no chat. `MODO.json`, perfis, cardápio e recibos não guardam credencial.
- Toda chamada `ssh` usa `BatchMode=yes`, `ConnectTimeout=8`, `ServerAliveInterval=5`, `ServerAliveCountMax=2` e prazo de execução.
- O catálogo de produção do Launcher nunca é tocado: `studio-catalogo` escreve só no arquivo local.
