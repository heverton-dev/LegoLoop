---
name: legoloop-layers-to-landing
description: Transforma layers exportadas de PSD (ou artes-base) em uma landing page responsiva premium em binario unico Go com Super Admin Studio (/studio-admin), servidor MCP nativo (POST /mcp), metricas com mapa de calor, LGPD, captacao obrigatoria de leads e pacote Docker Swarm pronto para deploy, orquestrado segundo os conceitos de DAG v5 do LegoLoop. Use sempre que o usuario enviar camadas de PSD, pastas com artes, pedir para criar landing page de lancamento/combos a partir de PSD, ou solicitar empacotamento Docker Swarm com MCP nativo.
version: 1.1.0
license: MIT
consumes: Artifact:ExtractedLayersManifest
produces: Artifact:LandingPackage
artifact: out/06_gauntlet.json
gate: file_exists('out/06_gauntlet.json') && has_pattern('out/06_gauntlet.json', '"exit_code":\s*0')
suggested_model: sonnet
load: lazy
execution_modes: [cli, agente, estudio]
os_support: [windows, linux, macos]
harness_support: [any]
compatibility: harness-agnostic, agent-agnostic (Claude Code, Cursor, Codex, OpenCode, Antigravity, Gemini, Windsurf, LegoLoop)
---

# legoloop-layers-to-landing

Processo deterministico orientado a **LegoLoop DAG v5** (agnostico a harness e a agente de IA) que transforma camadas exportadas de um PSD (PNGs + `manifest.json`) em uma aplicacao web completa em binario unico Go (`CGO_ENABLED=0`, stdlib pura, `//go:embed all:web`) pronta para deploy em 1 clique via Docker Swarm + Traefik (`docker-stack.yml`), incluindo Estudio Visual (`/studio-admin`), Metricas com Mapa de Calor, Base de Leads ultraleve e Servidor MCP Nativo (`POST /mcp`).

## Quando Usar

- O usuario envia camadas exportadas de um PSD (pasta local ou link de nuvem) e pede uma landing page de produto, servico ou combos.
- O usuario pede uma landing page 100% editavel via painel exclusivo Super Admin com preview ao vivo (Mobile, Tablet e Desktop) e controle completo por agentes de IA via MCP nativo.
- O usuario quer empacotar uma landing page no padrao Docker Swarm + Traefik (`docker-stack.yml`).

## Arquitetura DAG v5 (Isolamento de Nos e Contratos)

O Processo executa 6 nos encadeados conforme o grafo em `assets/`. Cada no possui contrato explicito de entrada (`consumes`), saida (`produces`), orcamento enxuto de contexto (`2k-5k` tokens) e gate deterministico de saida. Se qualquer gate falhar, acione o **Andon Cord (Jidoka)** e corrija a causa raiz antes de avancar.

### No 1 (`N1_INGEST_LAYERS`): Coleta e Grounding de Entradas

- Confirme apenas os parametros essenciais ausentes: origem das layers/artes, dominio alvo, numero de WhatsApp, pergunta de qualificacao do lead (quando aplicavel) e credenciais do Super Admin.
- Se um arquivo `.psd` bruto for grande demais para o ambiente, solicite a exportacao das camadas em PNG + `manifest.json`.
- Extraia 100% dos textos, titulos, diferenciais e composicoes diretamente das artes oficiais, sem inventar especificacoes.

### No 2 (`N2_PREPARE_MEDIA`): Otimizacao de Assets e Palco Unificado

- Gere todas as camadas do palco da Hero no **mesmo canvas unificado (`960x835`, WebP)** (`stage-bg.webp`, imagem de cada combo/variacao e equipamento principal) para impedir sobreposicao entre texto e produto ou desproporcionalidade entre dispositivos.
- Gere `web/assets/favicon.png` (256x256 full-bleed sem margem excessiva) e `web/favicon.ico` (16/32/48/64px), sempre referenciados com cache-busting (`?v=2`), alem de `web/assets/og-cover.jpg` (1200x630).
- Inspecione visualmente as composicoes geradas antes de avancar.

### No 3 (`N3_BUILD_CONFIG_AND_LANDING`): Landing Page Dinamica + Design Cirurgico

- Estruture `web/site-config.json` como fonte unica da verdade cobrindo marca, SEO, paleta, fontes Google Fonts, vinheta (`0.42`), borda da Hero (`0.7px`), contato/WhatsApp, LGPD, navegacao e array ordenado `sections[]`.
- Construa `web/index.html` 100% dirigido por `site-config.json` (com fallback embutido para preview offline e listener `postMessage` para preview ao vivo no `/studio-admin`, ignorando LGPD e telemetria quando `?preview=1`).
- Aplique obrigatoriamente todos os invariantes visuais e de UX:

1. **Contraste WCAG AAA (`>= 7.0:1`):** valide matematicamente todos os pares de cor (ex.: texto secundario `#A3B1C6` em fundos escuros `#06080D`/`#0C1018`/`#121722`).
2. **Zero Layout Shift (Hero e Dobra X-Ray):** use grid travado de 2 colunas no desktop (`minmax(420px, 0.86fr) minmax(0, 1.14fr)`), borda fina de destaque (`0.7px`), vinheta suave (`0.42`) e `min-height` fixo na headline, resumo da Hero e painel X-Ray para zero deslocamento vertical ao alternar itens.
3. **Bordas uniformes:** itens selecionados (abas, pills, paineis) usam borda uniforme sutil de `1px` na cor de destaque, nunca barra lateral ou inferior grossa.
4. **Faixa Infinita (Spec Ribbon):** renderize os diferenciais em marquee horizontal continuo de faixa dupla com mascara suave nas bordas, pausa no `:hover` e suporte a `prefers-reduced-motion`.
5. **FAQ em largura total:** mantenha `.faq-list` em `width: 100%; max-width: 100%` no desktop para alinhar exatamente com as demais dobras.
6. **Simetria cirurgica no Mobile (`<= 767px`):** centralize titulos/subtitulos, use arranjo `2x2` simetrico nos pills X-Ray (ultimo item impar ocupa largura total) e largura `100%` (`min-height: 44px-48px`) em filtros e botoes CTA, mantendo tablet e desktop intactos.
7. **Tipografia limpa:** proibido usar travessoes (`em-dash` ou `en-dash`) em qualquer texto; substitua sempre por circulo (`•`). Aplique funcao anti-orfas garantindo `>= 3` palavras na ultima linha de subtitulos/paragrafos e permitindo palavra isolada em titulos apenas se tiver `>= 10` letras.
8. **Scrollbars e limpeza de tela:** scrollbars de no maximo `3px` sem setas no desktop e completamente invisiveis (`0px`) no mobile; inclua bloqueador CSS + `MutationObserver` para ocultar qualquer botao flutuante externo de launcher injetado pelo proxy/host.
9. **LGPD, Lead Obrigatorio e Telemetria:** exiba modal LGPD bloqueante na primeira visita; exija preenchimento do formulario de lead em 100% dos CTAs antes de liberar o WhatsApp; registre pageviews, dispositivo/OS/navegador, local/fuso, tempo por dobra (`IntersectionObserver`), mapa de calor `(x%, y%)` e compartilhamentos auditaveis (`?ref=SH-...`).

### No 4 (`N4_BUILD_ADMIN_AND_MCP`): Backend Go, Super Admin Studio e MCP Nativo

- Implemente `main.go` (Go 1.22+ stdlib pura) com persistencia ultraleve em memoria (`sync.RWMutex`) + arquivos append-only em `/data` (`site-config.json`, `leads.jsonl`, `telemetry.jsonl`, `uploads/`, `backups/`).
- **Isolamento de credenciais:** use variaveis de ambiente com prefixo proprio do app (`<APP>_ADMIN_EMAIL`, `<APP>_ADMIN_PASSWORD`) e nunca interpole senhas com `#` no YAML do Swarm para evitar truncamento ou colisao com variaveis mestras do `.env`.
- **Migracao automatica de volume:** no boot (`loadInitialState`), migre automaticamente campos obsoletos no `/data/site-config.json` persistido (favicon antigo, cores abaixo de WCAG AAA, travessoes) para garantir atualizacao imediata em redeploys.
- Implemente `web/admin.html` na rota exclusiva `/studio-admin` (`X-Robots-Tag: noindex, nofollow`) com 4 modulos: **Estudio Visual** (mockups Desktop/Tablet/Mobile ao vivo, upload de imagens, editor visual de pontos numerados por clique na imagem, reordenar/ocultar/criar dobras e restaurar backups), **Metricas e Auditoria** (KPIs, graficos, heatmap visual, auditoria de shares), **Base de Leads** (busca, filtro, CSV) e **MCP e Agentes** (endpoint, Bearer token rotacionavel, JSON pronto para colar e log de chamadas).
- Implemente `mcp.go` expondo servidor **MCP Nativo (`POST /mcp`, JSON-RPC 2.0 `2025-03-26`)** autenticado por `Authorization: Bearer <token>` (`/data/mcp-token.txt`), com tools granulares cobrindo 100% das mutacoes e leituras (marca, tema, fontes, vinheta, borda, nav, contato, LGPD, dobras, combos, faixa de diferenciais, hotspots, FAQ, midia base64, backups, leads, CSV e metricas), alem de MCP Resources e Prompts. Toda mutacao MCP gera backup automatico e log de auditoria.

### No 5 (`N5_BUILD_SWARM_STACK`): Padrao Docker Swarm + Traefik

- Crie `Dockerfile` multi-stage (`golang:1.22-alpine` -> `alpine:3.20`) copiando `go.mod`, `main.go`, `mcp.go` e `web/` com `CGO_ENABLED=0` e `HEALTHCHECK` em `/health`.
- Crie obrigatoriamente **`docker-stack.yml`** (nunca `docker-compose.yml`), usando a rede externa configurada para o Traefik (padrao `network_conexao`), labels Traefik (`websecure`, `letsencryptresolver`, `traefik.docker.network`, porta `8080`), `replicas: 1`, `order: start-first` e volume persistente em `/data`.
- Inclua `.env.example` sem variaveis que colidam com credenciais do Super Admin.

### No 6 (`N6_GAUNTLET_PACKAGE`): Gate Deterministico e Entrega Dupla

- Execute `python3 scripts/gauntlet_validate.py <pasta_build>` antes de empacotar para auditar:

1. Presenca de `docker-stack.yml` (e ausencia de `docker-compose.yml`), `network_conexao` e `letsencryptresolver`.
2. Validade de `web/site-config.json`, zero travessoes literais e contraste WCAG AAA (`>= 7.0:1`) em todos os pares de cor.
3. Ausencia de erros classicos em `main.go` e `mcp.go` (ex.: `io.MaxBytesReader`).
4. Geracao do `<app>-preview.html` autocontido (assets embutidos em base64) e `<app>-vps.zip` com pasta raiz unica.
5. Nunca exponha senhas em texto puro nas respostas ao usuario.

## Armadilhas Comuns (Andon Cord)

- **Nome do manifesto Swarm:** gerenciadores Swarm como o Studio Launcher rejeitam o pacote sem `docker-stack.yml` na pasta de build.
- **Rede Traefik:** usar `network_public` em vez de `network_conexao` quebra o roteamento externo.
- **Volume `/data` persistente:** mudancas em `site-config.json` no novo `.zip` nao sobrescrevem `/data/site-config.json` existente sem migracao explicita no `loadInitialState` do `main.go`.
- **Senhas com `#` no YAML/`.env`:** caracteres `#` sem aspas sao truncados como comentario; mantenha a autenticacao isolada em `<APP>_ADMIN_PASSWORD`.
- **Travessoes em regex JS:** use escapes Unicode (`\u2014`, `\u2013`) para nao violar o gate de zero travessoes literais.

## Guardrails (NEVER / Zero Stubs)

- NEVER invente texto, preço ou especificação que não conste nas artes oficiais das layers.
- NEVER entregue o pacote sem rodar `scripts/gauntlet_validate.py` com exit code 0.
- NEVER crie `docker-compose.yml`. O único manifesto aceito é `docker-stack.yml`.
- NEVER grave senha em texto puro na resposta, no `.env.example` ou no YAML.
- NEVER deixe stub, `TODO` ou função vazia em `main.go` e `mcp.go` (Zero Stubs).
- NEVER use travessão (em-dash ou en-dash) em texto visível da landing.
- Escreva só dentro da pasta de build do app. Fora dela, a skill para e pergunta.

## Comandos de Teste (Terminal)

```bash
python3 scripts/gauntlet_validate.py <pasta_build>
go vet ./... && CGO_ENABLED=0 go build -o app .
legoloop validate "$DAG_DO_PROCESSO"
```

A variável `$DAG_DO_PROCESSO` aponta para o DAG canônico em `processos/legoloop-layers-to-landing/`.

## Posição no Macro Processo

Terceira peça da cadeia: `legoloop-conexao-artes` (artes) → `legoloop-layers-extract` (camadas) → `legoloop-layers-to-landing` (aplicação) → deploy pelo Launcher (`legoloop-studio-deploy`).

## Stop-Gates (critério de parada)

- Pare e peça aprovação humana quando faltar domínio, WhatsApp ou credencial do Super Admin.
- Pare se `manifest.json` trouxer `errors` maior que zero.
- Pare se o gauntlet reprovar. Corrija a causa raiz e rode de novo, sem pular o gate.

## Contrato de I/O

```json
{
  "consumes": ["manifest.json", "layers/*.png"],
  "produces": ["output/<app>-preview.html", "output/<app>-vps.zip"],
  "gate": "scripts/gauntlet_validate.py retorna exit code 0"
}
```

## Mapa de Nós do DAG Canônico

O DAG canônico em `processos/legoloop-layers-to-landing/` usa estes IDs. Cada ID corresponde a um nó descrito acima.

- `n01_e01_ingest`: N1, coleta das layers e contrato da campanha.
- `n02_e02_media`: N2, otimização WebP e palco unificado 960x835.
- `n03_e03_landing`: N3, configuração dinâmica e frontend com contraste AAA.
- `n04_e04_backend`: N4, backend Go, Studio Admin e servidor MCP nativo.
- `n05_e05_swarm`: N5, Dockerfile e `docker-stack.yml` para o Launcher.
- `n06_e06_gauntlet`: N6, gate determinístico e entrega dupla.
