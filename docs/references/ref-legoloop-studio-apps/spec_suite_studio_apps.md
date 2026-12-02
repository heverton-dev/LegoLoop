# Especificação Mestre — Studio Apps (Suíte Studio & Design System V5)

**Autor:** Heverton Eduardo Peres

**Licença Padrão:** MIT (`© 2026 Desenvolvido por Heverton Eduardo Peres • Licença MIT`)

**Nome do padrão:** Studio Apps (antes chamado "Kraften"; ver seção 2)

**Versão do documento:** 6.4 (substitui `spec_suite_studio_kraften_v5.md`)

**Última atualização:** 30 de Novembro de 2026

**Produção do Launcher:** `https://laucher.vpsconexao.org`

---

## 0. Como usar este documento (leia primeiro)

Este arquivo é a fonte única de verdade para criar ou alterar qualquer app da suíte Studio Apps.
Ele serve para qualquer agente de IA, em qualquer harness e em qualquer sistema operacional.

Ordem de leitura para um agente novo:

1. Seções 1 a 3: o que é a suíte, nomes e leis que nunca se quebram.
2. Seções 4 a 8: visual, layout, cabeçalho, widget e gaveta.
3. Seções 9 a 11: backend, login único e contrato mínimo de um app novo.
4. Seções 12 e 13: integração entre apps, API, MCP e Code Mode.
5. Seções 14 a 19: empacotamento, deploy, GitHub, instalador, anticorpos e protocolos de processo.
6. Seções 20 a 24: catálogo, paleta, checklist, handoff, prompt-mestre e decisões pendentes.

Convenção de status usada neste documento:

- **[EM PRODUÇÃO]**: implementado, testado e publicado.
- **[ALVO]**: decidido, mas ainda não implementado. O agente NÃO pode fingir que existe.
- **[PENDENTE DO USUÁRIO]**: depende de decisão ou ação do Heverton.

Regra de ouro: README, PRD e este documento são pistas e contratos. O código real do alvo é a fonte da verdade quando se faz engenharia reversa (seção 18.5).

---

## 1. Visão Geral e Pilares

A **Suíte Studio Apps** é um ecossistema modular de aplicações utilitárias independentes.
Todas compartilham a mesma linguagem visual, o mesmo motor backend em **Go 1.22+** (binário único, sem dependências externas), a mesma governança por **Anticorpos** e **Quality Gates**, e a orquestração central do **Studio Launcher**.

Todo app novo nasce obedecendo a oito pilares:

1. **Entrega dupla desde o dia 1:** VPS (Docker Swarm + Traefik v3 + Studio Launcher) e Desktop (binário único + instalador `.exe` para Windows; macOS/Linux por `build.sh`).
2. **Estética acromática 85/15 com contraste WCAG AAA (`>= 7:1`):** 85% neutros (claro padrão e escuro `#09090b`) e 15% para a cor única do app (`--kf-app-brand`).
3. **Modais 100% próprios (`AC-MODAL-001`):** nunca `alert()`, `confirm()`, `prompt()` nem diálogo nativo.
4. **PWA real e mobile-first:** instalável sem loja, cookie assinado (nunca HTTP Basic), alvos de toque `>= 40px` no mobile, `safe-area-inset-bottom`, inputs `16px` no mobile.
5. **Zero dependências externas no backend:** só biblioteca padrão do Go (`CGO_ENABLED=0`, `//go:embed web`), imagem Docker ~12 MB, RAM 8–15 MB.
6. **CRUD estrito e determinístico:** exclusão purga tudo que for associado (logs, alertas, históricos, jobs); edição persiste todos os campos de forma atômica.
7. **Conta única:** o usuário cria a conta uma vez no Studio Launcher e entra em todos os apps com ela (seção 10).
8. **Apps que conversam:** apps podem chamar outros apps por rede privada, em JSON, por contrato declarado (seções 12 e 13).
9. **Computação descentralizada no cliente (Edge PWA):** tarefas de processamento pesado de mídia, áudio, renderização e acesso a sensores de hardware executam no navegador do dispositivo do usuário via **WebAssembly (WASM)**, **WebCodecs** e **Web APIs nativas** (Web Speech para síntese de voz, AudioContext para alarmes/bips, Canvas/WebGPU para desenho gráfico). O backend em Go atua estritamente como orquestrador e persistência leve (8–15 MB RAM), garantindo que uma VPS modesta suporte centenas de instâncias ativas simultâneas.

---

## 2. Marca, Nomes e Identificadores Técnicos

Decisão (2026-11-28): o padrão deixa de se chamar "Kraften" e passa a se chamar **Studio Apps**. A pasta do Menu Iniciar do Windows passa a ser **"Studio Apps"**. O Publisher do instalador é **"Studio Apps"**.

### 2.1 Taxonomia Universal dos Apps (`AC-TAXONOMY-001`)

Decisão (2026-11-30): **Padronização taxonômica estrita e sem exceções.**  
Todas as aplicações existentes e futuras seguem a fórmula canônica:

- **Nome Visível:** rigorosamente **Studio [UmaPalavra]** (ex.: **Studio** `Ponto`, **Studio** `Cart`, **Studio** `Sales`, **Studio** `Rota`, **Studio** `Direct`, **Studio** `Orça`, **Studio** `QR`, **Studio** `SEO`).
  - No cabeçalho: 1ª palavra (**Studio**) em peso `900`, 2ª palavra em peso `300`.
- **Slug Técnico:** rigorosamente `studio-[palavra]` em minúsculas (ex.: `studio-ponto`, `studio-cart`, `studio-sales`, `studio-rota`, `studio-direct`, `studio-orca`, `studio-qr`, `studio-seo`, `studio-flight`, `studio-agenda`, `studio-assina`).
- **Nome do Pacote (.zip):** rigorosamente `studio-[palavra].zip` (ex.: `studio-rota.zip`, `studio-cart.zip`, `studio-sales.zip`, `studio-ponto.zip`). Proibido zips com sufixos de versão soltos como `-v5.zip` ou nomes sem o prefixo `studio-`.
- **Cookie de Sessão:** `studio_[palavra]_session`.
- **Exceções antigas revogadas:** "Direct Hub" e "Rota Azul" passam a ser formalmente **Studio Direct** (`studio-direct`) e **Studio Rota** (`studio-rota`).

### 2.2 O que NÃO se renomeia (identificadores técnicos do framework)

Mudar estes quebraria apps instalados, cookies, atalhos e integrações. Mantenha:

- Prefixo de tokens CSS: `--kf-*`.
- Cabeçalhos HTTP: `X-KF-SSO-Secret`, `X-KF-Client-IP` e os `X-Kraften-*` existentes.
- Variáveis de ambiente: `KF_LAUNCHER_URL`, `KF_SSO_SECRET`, `KF_DRAWER_APPS`, `KF_E2E`, `KF_APPS_SMOKE`, `KF_ZIPS_DIR`.
- Objeto global do widget: `window.KF` (`window.KF.registerUrl()`).
- Cookie do Launcher: `kf_launcher_session`.
- Instalador Windows: pasta `%LOCALAPPDATA%\KraftenSuite\<slug>`, chave de desinstalação `Uninstall\Kraften_<slug>`, arquivo `<slug>-KraftenSetup.exe`, perfil `Kraften\profile`.
- Em texto visível ao usuário (UI, README, mensagens, rodapés, `<title>`), use sempre "Studio Apps" e nunca "Kraften".

### 2.3 Licença e rodapé

Todo app exibe: `© 2026 Desenvolvido por Heverton Eduardo Peres • Licença MIT`.

---

## 3. Leis Invioláveis do Design System

| Lei | Nome | Regra obrigatória |
| ----- | ----- | ----- |
| **Lei 1** | Determinismo de tokens | Toda cor, borda ou métrica vem de tokens `--kf-*` (`tokens/tokens.json` e `tokens/tokens.css`). Hex solto em componente é vetado. |
| **Lei 2** | Etching vetorial | Zero emojis. Só SVG inline de traço fino (`0.75px` a `1.6px`, `fill="none"`, `stroke-linecap="round"`). |
| **Lei 3** | Neutralidade 85/15 e semáforo | Base neutra. Cor viva só para a identidade do app (`--kf-app-*`) e para o semáforo (`--kf-status-ok/warn/crit`). |
| **Lei 4** | Bloqueio de segredos | Zero chaves de API, senhas, `.env` reais, `.pem`, `.key` ou `*_data.json` em `.zip` ou repositório Git. |
| **Lei 5** | Qualidade binária | Validação com saída `0` (aprovado) ou `1` (bloqueado): tokens, contraste, ícones, linter, anticorpos, modais nativos, SHA-256. |
| **Lei 6** | Repouso acromático e hover sólido | Em cards de catálogo, o squircle e o card ficam acromáticos em repouso (`currentColor`) e acendem na cor do app só em `:hover` (`0.18s ease`), borda sólida `0.9px`. |
| **Lei 7** | Modais proprietários (`AC-MODAL-001`) | Proibido `alert()`, `confirm()`, `prompt()`. Toda confirmação, exclusão, entrada de dado e feedback usa componente próprio: `role="dialog"`, foco preso, `Esc` fecha, clique no fundo fecha, scrollbar invisível, `<select>` contido. |
| **Lei 8** | Paginação por viewport e scrollbars finas | Listas calculam itens por página pela altura (`dvh`) e recalculam no `resize`. Scrollbar `<= 3px` no app inteiro; invisível em modais; zero rolagem horizontal em logs. |
| **Lei 9** | Zero borda lateral espessa (`AC-SLOP-001`) | Proibido `border-left`/`border-inline-start` colorido de `>= 2px`. Use 4 bordas simétricas de `0.8px` e ícone vetorial fino ou badge. |

Leis adicionais de interface (decididas em 2026-11-27, graves):

- **AC-UI-001 / AC-UI-002:** além da Lei 7, antes de entregar rode `grep -nE "alert\(|confirm\(|prompt\("` no front: o resultado deve ser zero. Densidade desktop-first compacta: botão 28–32 px, fonte 12–13 px; mobile só por `@media`. Alternador de tema com 32 px e ícone sol/lua com troca real. Rodapé sempre no fim da página (flex em coluna, `min-height:100vh`), nunca flutuando. Validar visualmente em 1280 px e 390 px.
- **AC-UI-003:** toda tela cabe em `100dvh` sem rolagem da página; conteúdo longo rola em painel interno; rodapé de créditos fixo na base. Barra de rolagem transparente ou com no máximo 3 px. Preview em moldura sem rolagem. Um artefato por tela, cada um com preview próprio (ex.: Link Tree do colaborador, da empresa, cartão de visita, assinatura, foto de perfil). Todo seletor de cor sugere cores AAA calculadas de verdade, com razão e selo; cores de gradiente lado a lado.
- **Campo de senha:** todo campo de senha tem botão de olho (mostrar/ocultar), em qualquer tela.
- **Melhorias a cada ticket:** ao fim de cada ticket, o agente traz sugestões de melhoria ao usuário.

---

## 4. Tokens CSS Canônicos

O **modo claro** é sempre o padrão de início. O **modo escuro** liga manualmente por `[data-theme="dark"]` no `<html>`.

```css
:root {
  --kf-surface-canvas: #F8F9FA;   /* fundo global */
  --kf-surface-subtle: #F3F4F6;   /* inputs, cabeçalho de tabela, badges neutras, tracks */
  --kf-surface-card:   #FFFFFF;   /* cards, cabeçalho, modais, gaveta, botões secundários */
  --kf-surface-hover:  #E5E7EB;
  --kf-border-subtle:  #E5E7EB;   /* todas as bordas: 0.8px solid */
  --kf-border-focus:   #9CA3AF;
  --kf-border-strong:  #111827;   /* botão primário em repouso */
  --kf-text-primary:   #111827;
  --kf-text-secondary: #4B5563;
  --kf-text-tertiary:  #6B7280;
  --kf-text-faint:     #9CA3AF;
  --kf-status-ok:      #10B981;
  --kf-status-warn:    #F59E0B;
  --kf-status-crit:    #EF4444;
  --kf-app-brand:      #A3E635;   /* trocar pelo hex oficial do app */
}

[data-theme="dark"] {
  --kf-surface-canvas: #09090b;
  --kf-surface-subtle: #111114;
  --kf-surface-card:   #18181b;
  --kf-surface-hover:  #27272a;
  --kf-border-subtle:  rgba(255, 255, 255, 0.08);
  --kf-border-focus:   rgba(255, 255, 255, 0.22);
  --kf-border-strong:  #fafafa;
  --kf-text-primary:   #fafafa;
  --kf-text-secondary: #a1a1aa;
  --kf-text-tertiary:  #71717a;
}
```

---

## 5. Cor do App, Contraste AAA e Paleta

### 5.1 Regra da cor única

- Cada app tem **uma única cor de identidade** (`--kf-app-brand`), nunca repetida em outro app.
- Antes de escolher, consulte `PALETA_CORES_SUITE.md` (e a seção 20) e **marque a cor escolhida lá**.
- Nunca pinte o cabeçalho inteiro nem o fundo de cards estruturais com a cor do app.

### 5.2 Onde a cor do app entra

1. **Squircle do logo** (`34×34px`, `border-radius:8px`) e assets PWA (`favicon.svg`, `icon-192.png`, `icon-512.png`, `apple-touch-icon.png`): fundo na cor do app, um único ícone vetorial (`fill="none"`, `stroke="#18181B"` ou `#09090b`, `stroke-width` 1.4–1.6, `viewBox="0 0 24 24"`), contraste `>= 7:1`.
2. **Botão primário (`.btn-primary`):** repouso acromático (`background:var(--kf-border-strong)`, `color:var(--kf-surface-card)`). No `:hover`: `background` e `border-color` na cor do app, e `color:var(--kf-brand-ink)` em `0.18s ease`.
3. **Aba ativa:** `border-bottom:2px solid var(--kf-app-brand)` no desktop; `color` na cor do app na barra inferior mobile.
4. **Foco e hover:** inputs/selects em `:focus` e cards/`.icon-btn` em `:hover` recebem `border-color:var(--kf-app-brand)`.
5. **Controles e gráficos:** `accent-color`, série principal de gráfico, destaque do card principal.

### 5.3 Marca escura: regras de contraste (decididas em 2026-11-26)

- **Nunca** fixe `color:#111827` no hover de `.btn-primary`. Use `color:var(--kf-brand-ink)`, calculado por luminosidade. Marca escura com texto escuro fixo vira texto escuro sobre fundo escuro.
- Quando a cor do app virar `color` de texto ou ícone sobre fundo neutro (não sólido), crie `--kf-app-brand-text`: igual à marca no claro; no escuro, clareada (mix com branco) até `>= 7:1` contra `--kf-surface-card` escuro. Calcule o tint de verdade e confirme com script de contraste real. Não estime.
- `--kf-app-brand` crua fica só para fundos sólidos e bordas. Nunca a use como texto direto quando a marca é escura.
- Exemplo real: Studio Linktree usa `#034C8C` (escuro) e depende destas regras.

---

## 6. Componentes Padrão

| Elemento | Especificação |
| ----- | ----- |
| **Modal próprio** | Overlay `rgba(9,9,11,0.55)` com `backdrop-filter:blur(2px)`. Card `.kf-modal`: `background:var(--kf-surface-card)`, `border:0.8px solid var(--kf-border-subtle)`, `border-radius:10px`, `max-width:92vw`. Cabeçalho com título e botão fechar SVG. Corpo com `scrollbar-width:none`. Rodapé com ações à direita: cancelar (secundário) e confirmar (primário ou crítico `--kf-status-crit` em exclusões). Fecha por `Esc` e clique no fundo. `role="dialog"` e foco preso. |
| **Toast** | Canto inferior direito (topo no mobile). 4 bordas de `0.8px` (proibido borda lateral espessa). Ícone SVG fino semântico (`ok`, `warn`, `crit`). Some sozinho. Substitui todo `alert()`. |
| **Badge OK** | fundo `rgba(16,185,129,0.09)`, texto `#059669`, borda `0.8px solid rgba(16,185,129,0.22)` |
| **Badge Warn** | fundo `rgba(245,158,11,0.09)`, texto `#d97706`, borda `0.8px solid rgba(245,158,11,0.22)` |
| **Badge Crit** | fundo `rgba(239,68,68,0.09)`, texto `#dc2626`, borda `0.8px solid rgba(239,68,68,0.22)` |
| **Select em modal** | `min-width:0; max-width:100%; overflow:hidden; text-overflow:ellipsis;` |
| **Campo de senha** | Botão de olho dentro do campo (`.kfw-eye` no widget). Alterna `type="password"` e `type="text"`. |
| **Alternador de tema** | 32 px, ícone sol/lua com troca real. |
| **`<title>`** | Separador exclusivo `•` (ex.: `Studio Sales • Monitor de Ofertas`). Nunca `-` ou `—`. |
| **Rodapé do app** | `© 2026 Desenvolvido por Heverton Eduardo Peres • Licença MIT`, fixo na base. |
| **Rodapé de PDF** | Linha única: MIT à esquerda e `Página X de Y` à direita; logo white-label no topo direito com proporção nativa. |

---

## 7. Layout, Densidade e Paginação

### 7.1 Tela em 100dvh

- A página nunca rola. A tela cabe em `100dvh`. Conteúdo longo rola em painel interno com barra de no máximo 3 px.
- Estrutura: `body{display:flex;flex-direction:column;min-height:100dvh}`, cabeçalho de 56 px, área central `flex:1; min-height:0; overflow:auto`, rodapé fixo na base.
- Validação obrigatória em 1280 px e 390 px (Chrome headless; para telas menores que 500 px use `iframe`).

### 7.2 Cards e paginação (padrão do Launcher, replique em listas de cards)

Decisão de 2026-11-28, depois de o usuário ver 6 cards numa página e 9 em outra:

- Cada card tem **altura fixa** por faixa de largura (192 / 152 / 128 px).
- A página tem **capacidade fixa** (colunas × linhas), calculada pela área útil. Nunca deixe a quantidade de itens variar com o conteúdo.
- A faixa de seção tem altura fixa.
- Registros de listas administrativas têm altura fixa (`--rec-h`: apps 130/212 px, usuários 112/156 px) e função de capacidade própria (`adminCapacity`).
- Resultado exigido: mesmas dimensões de card em qualquer página, em qualquer aba.

### 7.3 Barra de ferramentas do Launcher [EM PRODUÇÃO]

- Segmentos (todos, favoritos, etc.), chips de categoria e ordenação numa barra única e compacta.
- Cabeçalho de **Apps & Deploy** compacto; abaixo de 1200 px as ações extras vão para o menu **"Mais ações"**.

### 7.4 Categorização e Badges em Palavra Única (`AC-CAT-001`)

Decisão de 2026-11-29/30:
- **Uma única palavra:** toda categoria atribuída a um app deve ser composta por estritamente **uma palavra** (ex.: `Estudante`, `Produtividade`, `Documentos`, `Vendas`, `Finanças`, `Compras`, `Ferramentas`). É proibido usar duas palavras ou conectivos como "Documentos & Privacidade" ou "MEI & Vendas".
- **Identificação no Card:** o card exibe a categoria no espaço reservado à direita em badge compacta e estética. Caso o app pertença a mais de uma categoria, as palavras devem aparecer empilhadas verticalmente (uma embaixo da outra), mantendo a restrição de uma palavra por linha.
- **Definição no Deploy:** todo app nasce com sua categoria definida já no manifesto (`studio-app.json` no campo `category`), no `.env.example` ou selecionada na tela de novo deploy.

---

## 8. Cabeçalho, Widget Universal e Gaveta

### 8.1 Cabeçalho padrão (`flex-nowrap`)

- `position:sticky; top:0; height:56px; padding:0 14px; background:var(--kf-surface-card); border-bottom:0.8px solid var(--kf-border-subtle); display:flex; align-items:center; justify-content:space-between; flex-wrap:nowrap;`.
- **Esquerda:** squircle `34×34px` na cor do app + nome curto (2 palavras, pesos 900/300).
- **Centro (`>= 768px`):** abas com `height:56px` e indicador de 2 px. Abaixo de 768 px as abas vão para a **barra inferior fixa** com `padding-bottom:env(safe-area-inset-bottom)`.
- **Direita (sempre em linha):** controles rápidos do app + 3 botões `.icon-btn` quadrados (`36×36` desktop, `40×40` mobile, `border-radius:6px`, `border:0.8px solid var(--kf-border-subtle)`): **Tema**, **Roteador 3×3 do Launcher**, **Menu** (abre a gaveta do app).

### 8.2 `widget.js` do Studio Launcher [EM PRODUÇÃO]

Cada app inclui uma linha antes de `</body>`:

```html
<script src="https://laucher.vpsconexao.org/widget.js" data-app="<slug-do-app>"></script>
```

O Launcher injeta e atualiza essa linha sozinho em `install-zip` e `update-zip`.

Comportamento do widget:

- **Botão único no cabeçalho.** O widget procura o gatilho nesta ordem: `[data-kf-launcher]`, `[data-studio-launcher-trigger]`, `#suiteSwitcherBtn` e uma heurística de grade 3×3. O botão flutuante só aparece como **último recurso** (fallback), nunca junto com o do cabeçalho (erro anterior: botão duplicado).
- **Estados bloqueados:** apps em **Manutenção**, **Em construção** e **Uso restrito** aparecem na gaveta bloqueados e não abrem. O Launcher não deixa marcar "Uso restrito" como estado de gaveta.
- **Favoritos primeiro.** O último app favoritado aparece em primeiro lugar.
- **Navegação PWA-safe:** desktop abre em nova aba; mobile e PWA instalado (`display-mode: standalone`) navegam na própria janela.
- **`window.KF.registerUrl()`:** devolve a URL de cadastro do Launcher (usada pelo botão "Criar conta no Studio Launcher").
- **Interface de login único:** o widget lê `/api/auth/sso-config` do app e, se o login único estiver ativo, esconde "Criar conta" e "Criar conta grátis", mostra o texto sutil "Use a mesma conta que você criou no Studio Launcher." e o botão "Criar conta no Studio Launcher". Também adiciona botão de olho nas senhas.

### 8.3 Gaveta lateral direita do app (440 px)

- Overlay `rgba(9,9,11,0.55)` à direita + painel `.drawer` (`width:440px; max-width:100vw; height:100%; padding:18px; overflow-y:auto; background:var(--kf-surface-card); border-left:0.8px solid var(--kf-border-subtle)`). Esta é a borda do painel, não um componente decorativo: é o único `border-left` permitido, com `0.8px`.
- Abas compactas (`.btn .btn-sm`, ativa em `.btn-primary`): **Manual**, **Configurações / API**, **Conta & Backup** (sessão, exportar/importar `.json`, Sair), **Admin** (só superadmin: usuários, ativar/bloquear, reset de senha, exclusão por modal próprio).

### 8.4 Gaveta inteligente do Launcher (quais apps aparecem no roteador 3×3) [EM PRODUÇÃO]

- Cada app do catálogo tem `DrawerApps` (quais apps aparecem na gaveta dele) e `DrawerDisabled` (desliga a gaveta naquele app).
- `DrawerSource` indica a origem: `manual` (admin definiu), `auto` (o Launcher detectou no código por `DetectDrawer`) ou `manifest` (o app declarou no `.env.example` com `KF_DRAWER_APPS`).
- Exemplo: Studio Sales mostra Rota Azul na gaveta; a gaveta duplicada foi removida.
- O app novo pode declarar no `.env.example`: `KF_DRAWER_APPS=rota-azul,studio-flight`.

---

## 9. Stack, Backend e Persistência

- **Go 1.22+**, `CGO_ENABLED=0`, biblioteca padrão pura: `net/http` com roteamento `METHOD /path/{param}`, `embed`, `crypto/hmac`, `crypto/sha256`, `sync`.
- **Frontend embutido:** `//go:embed web`. Sem `node_modules`, sem servidor estático separado.
- **Persistência atômica:** JSON em `DATA_DIR` (`/data/<app>_data.json` no Docker), escrita em arquivo temporário + `os.Rename` sob `sync.RWMutex`.
- **Rotas padrão:** `GET /health`, `GET /manifest.webmanifest`, `GET /icon.svg`, `GET /favicon.svg`, `GET /icon-192.png`, `GET /icon-512.png`, `GET /apple-touch-icon.png`, `GET /sw.js`, `GET /api/auth/me`, `POST /api/auth/register`, `POST /api/auth/login`, `POST /api/auth/logout`, `GET /api/admin/users`.
- **Variáveis de ambiente:** `PORT`, `DATA_DIR`, `ADMIN_USER`, `ADMIN_PASS`, `KF_LAUNCHER_URL`, `KF_SSO_SECRET`.
- **Dados em JSON:** formato de troca padrão entre apps, entre front e back e com o Launcher. Datas em RFC 3339; valores monetários em inteiros de centavos ou string decimal explícita (nunca `float` para dinheiro); codificação UTF-8 sem BOM.
- **Isolamento:** todo registro tem `ownerId`. Usuário comum só acessa o que é seu. Superadmin enxerga tudo.
- **Descentralização de carga pesada (Edge Client Computing):** o backend em Go nunca realiza transcodificação pesada de vídeo ou áudio em CPU de servidor. Quando o app exige processamento de mídia (ex.: cortar vídeo, sintetizar áudio, converter formatos), o código client-side embutido (`web/`) executa WebAssembly (ex.: `ffmpeg.wasm`) e a API nativa `WebCodecs` (`VideoEncoder`/`AudioEncoder`), transferindo o consumo de CPU e GPU inteiramente para o celular ou desktop do usuário.
- **Acesso a recursos nativos do dispositivo via PWA:** recursos de hardware do celular são acessados pelo frontend em conformidade com as Web APIs do W3C:
  - *Síntese de voz e acessibilidade para idosos:* `window.speechSynthesis` (Web Speech API).
  - *Sinais sonoros, alarmes e bips determinísticos:* `AudioContext` (Web Audio API) e `navigator.vibrate` (Vibration API).
  - *Captura e aceleradores gráficos:* `Canvas 2D`, `WebGL` e `WebGPU`.
- **Segurança de sessão:** cookie `HttpOnly; SameSite=Lax; Path=/; Max-Age=2592000`, `Secure` atrás do Traefik (`X-Forwarded-Proto: https`), assinado com HMAC-SHA256 (`sessionSecret` persistido em `/data`). Senha com hash iterado SHA-256, salt de 16 bytes e `subtle.ConstantTimeCompare`. Nunca HTTP Basic na rota `/`.

---

## 10. Conta Única e Login nos Apps

### 10.1 Conta no Launcher [EM PRODUÇÃO]

- **Cadastro aberto:** `POST /api/auth/register` com nome (2–60), e-mail e senha (4–128; superadmin: mínimo 6).
- Tela com abas **Entrar / Criar conta**. `?register=1` abre direto no cadastro. Se o usuário veio de "Abrir app", o aviso lembra o destino (`next`).
- **Proteções:** campo-isca `website` (honeypot); 5 contas por hora por IP; 20 falhas por IP e 10 por e-mail em 15 minutos; resposta `429` ao estourar.
- **Grupo padrão** para contas novas e **chave abrir/fechar cadastro** na aba Usuários.
- **`?next=`** só aceita `https` dentro do domínio da suíte.
- **Cookie `kf_launcher_session`:** `Domain` da suíte para usuário comum; host-only para superadmin.

### 10.2 Login único nos apps (Fase 2) [EM PRODUÇÃO nos 20 apps com cadastro]

- O app recebe o adaptador `kfsso.go` (cópia de `internal/ssokit/ssokit.go`, `package main`) e `kfsso_config.go`.
- Os handlers originais de login e cadastro ficam em um mux privado (`kfInternal`). As rotas públicas passam a ser:
  - `POST /api/auth/login`: tenta o Launcher primeiro (`POST /api/sso/verify` com `appSlug`, cabeçalhos `X-KF-SSO-Secret` e `X-KF-Client-IP`).
  - `POST /api/auth/register`: responde `403` com `registerUrl` (o cadastro é só no Launcher).
  - `GET /api/auth/sso-config`: informa ao widget se o login único está ativo.
- **Ordem de tentativa no login:** (1) conta local com a senha digitada (admin local continua entrando); (2) senha derivada `HMAC-SHA256(KF_SSO_SECRET, slug+":local-pass:"+email)[:40]`; (3) cadastro original do app.
- **Conta antiga com outra senha:** `409`.
- **Launcher fora do ar:** cai para o login local.
- **Sem `KF_SSO_SECRET`:** comportamento antigo, sem login único.
- **`kfSafeUser`:** quando o app só aceita nomes de usuário simples (ex.: Studio Flight, `[a-z0-9_-]{3,32}`, e o token `usuario.assinatura` quebra com ponto), gere usuário limpo `<e-mail limpo ≤23>-<hash8>`. Nunca use o nome cru.
- **Variáveis mestras:** `KF_LAUNCHER_URL` e `KF_SSO_SECRET` são geradas em `/data/master.env` do Launcher e propagadas a cada deploy.
- **Exceção:** Direct Hub não tem cadastro. Recebeu só a troca de nome.

### 10.3 Contrato mínimo para um app novo receber o login único

O app deve ter:

1. `POST /api/auth/login` e `POST /api/auth/register` em JSON com suporte universal a payload (`AC-AUTH-001`). O endpoint `/api/auth/login` DEVE aceitar indiferentemente os campos `email`, `username` ou `identifier` como chave de identificação do usuário, e aceitar tanto `password` quanto `senha`. O cadastro cria a conta e abre a sessão; e-mail já existente devolve `409`.
2. `GET /api/auth/me` (ou rota autenticada equivalente).
3. Cookie de sessão próprio: `studio_<app>_session`.
4. Admin semeado de `ADMIN_USER` e `ADMIN_PASS`.
5. `PORT` e `DATA_DIR`.
6. `.env.example` com `KF_LAUNCHER_URL=` e `KF_SSO_SECRET=` (vazios).
7. `Dockerfile` e `docker-stack.yml` (com injeção das variáveis `KF_LAUNCHER_URL` e `KF_SSO_SECRET`).
8. A linha do `widget.js` com `data-app="<slug>"`.

O script `scripts/apply_sso.js` do repositório do Launcher aplica o adaptador (tabela `CONFIG` por app: `ident`, `name`, `safeUser`, `me`, `meText`; detecta `cmd/server`). Para app novo que já nasce no padrão, o agente cria direto com o adaptador.

---

## 11. Estados de App, Grupos e Permissões [EM PRODUÇÃO]

- **Estados:** `active`, `restricted` (Uso restrito), `building` (Em construção), `maintenance` (Manutenção), `hidden` (Oculto).
- **Precedência:** usuário > grupo > global. Implementação: `MergeGroup` e `ApplyUserOverride`; checagem final em `UserCanAccessApp`.
- **Superadmin (God):** acessa tudo.
- Estados bloqueantes aparecem bloqueados na gaveta (seção 8.2).

---

## 12. Integração Entre Apps

### 12.1 Princípio

Alguns apps têm ligação com outros. Exemplo decidido: **Studio Flight** monitora passagens aéreas. Quando o usuário compra uma passagem, um botão dentro do Flight **lança a despesa no Studio Rota (Rota Azul)**.

Regras de base:

- A comunicação padrão acontece por **rede**, de preferência a **rede privada** do Docker (`network_conexao`).
- O formato de troca é **JSON**.
- Um app **nunca** lê o arquivo de dados de outro. Só chama a API dele.
- Cada app continua funcionando sozinho se o vizinho estiver fora do ar. A integração degrada com aviso (toast), nunca quebra a tela.

### 12.2 Como é hoje [EM PRODUÇÃO, nível 1]

Padrão já existente: duas URLs por variável de ambiente, uma interna e uma pública.

- Exemplo: Studio Sales usa `ROTA_AZUL_INTERNAL_URL` (rede privada) e `ROTA_AZUL_URL` (pública, para o navegador).
- Studio AutoDoc tem `RotaAzulURL` e a função `openRotaAzul(...)`. Studio Flight expõe `rota_azul_url` em `/api/me`.
- Convenção de nomes: `<APP>_INTERNAL_URL` para servidor-a-servidor e `<APP>_URL` para o navegador.
- Observação honesta: o nível 1 foi levantado por leitura de nomes e variáveis. Antes de mexer num vínculo existente, o agente lê o código do vínculo e confirma se ele é *deep link* no navegador ou chamada servidor-a-servidor.

### 12.3 Níveis de integração

| Nível | Nome | Descrição | Status |
| ----- | ----- | ----- | ----- |
| 1 | Deep link | O navegador abre o outro app com parâmetros na URL (`?prefill=...`). Sem confiança entre servidores. | [EM PRODUÇÃO] (parcial) |
| 2 | Chamada servidor-a-servidor | O servidor do app A chama a API do app B pela rede privada, em JSON, com token de serviço e identidade do usuário. | [ALVO] |
| 3 | Contrato declarado | O app B declara a operação em manifesto (`studio-app.json`); o Launcher gera OpenAPI, ferramenta MCP e tipos de Code Mode. | [ALVO] |

### 12.4 Caso de uso de referência: Flight → Rota Azul [ALVO nível 2]

Fluxo desejado:

1. O usuário clica em **"Lançar despesa no Rota Azul"** no Flight.
2. O front do Flight chama o **próprio** backend (`POST /api/integrations/rota-azul/expense`). O navegador nunca chama o Rota Azul direto.
3. O backend do Flight chama `POST {ROTA_AZUL_INTERNAL_URL}/api/v1/expenses` pela rede privada, com cabeçalhos de serviço (seção 13.5) e o corpo JSON abaixo.
4. O Rota Azul valida, cria a despesa para o usuário certo e responde `201` com `id`.
5. O Flight guarda o `id` devolvido (evita lançar duas vezes) e mostra toast de sucesso com link "Abrir no Rota Azul" (`ROTA_AZUL_URL`).

Corpo de exemplo:

```json
{
  "idempotencyKey": "flight:booking:7f3a9c",
  "description": "Passagem GRU-SSA (LATAM)",
  "amountCents": 84990,
  "currency": "BRL",
  "date": "2026-12-20",
  "category": "viagem",
  "source": { "app": "studio-flight", "ref": "booking:7f3a9c" }
}
```

Regras:

- **Idempotência:** `idempotencyKey` obrigatório. Repetir a mesma chave devolve o mesmo resultado, sem duplicar.
- **Falha do vizinho:** o Flight mostra toast de aviso, guarda o lançamento como "pendente" e oferece "Tentar de novo". Nada de perder o dado.
- **Identidade:** a conta é a mesma (login único). O vizinho resolve o usuário pelo e-mail enviado no cabeçalho de serviço.

---

## 13. API, MCP e Code Mode por App [ALVO — contrato normativo]

Tudo nesta seção é **[ALVO]**. Nada disso está implementado hoje. O agente que implementar segue o prompt `docs/PROMPT_AGENTE_API_MCP_APPS.md`.

### 13.1 Decisão de arquitetura

Pergunta do usuário: precisamos de um MCP e de uma API REST para cada app, e o Launcher pode gerar tudo isso e atualizar a cada update?

Resposta decidida:

- **Sim, é possível e é a direção correta.** Mas o app **não** escreve MCP nem OpenAPI à mão.
- Cada app tem **uma única fonte**: um **manifesto declarativo** (`studio-app.json`) dentro do `.zip`, com as operações, os esquemas JSON e os escopos.
- O **app implementa só a API REST em JSON** (`/api/v1/...`). É a implementação real e o único código que o app precisa.
- O **Studio Launcher lê o manifesto** no `install-zip` e no `update-zip` (ele já abre o `.zip`) e **gera**:
  1. o **OpenAPI** do app;
  2. o catálogo de **ferramentas MCP** do app, servido por um **gateway MCP central** do Launcher (não um servidor MCP por app);
  3. as **tipagens TypeScript** para **Code Mode**.
- A cada atualização do app, o Launcher relê o manifesto e regenera tudo. O contrato nasce com o app e se atualiza com o app.

### 13.2 O que é Code Mode (esclarecimento)

- O nome correto da abordagem da Cloudflare é **Code Mode**, não "CodeCP". Na descrição pública que conheço, ela **não é um protocolo novo**: é um **padrão sobre MCP/OpenAPI**.
- Ideia: em vez de o modelo escolher entre dezenas de ferramentas MCP, o Launcher entrega ao modelo uma **API TypeScript tipada** e o modelo **escreve código** que chama os apps. O código roda em uma **sandbox isolada** (sem rede livre, sem segredos), que só alcança o gateway.
- Vantagens: menos contexto gasto e encadeamento de vários apps num único passo (ex.: buscar passagem no Flight e lançar no Rota Azul).
- Nota de honestidade: confirmado na documentação oficial da Cloudflare (`@cloudflare/codemode`), que define dois padrões sobre MCP/OpenAPI: `codeMcpServer()` (ferramenta única com definições TypeScript sob `codemode`) e `openApiMcpServer()` (`search` + `execute`), rodando em Worker/V8 isolate sem FS nem rede livre.

### 13.3 Manifesto `studio-app.json` (esquema proposto)

```json
{
  "schema": "studio-app/1",
  "slug": "rota-azul",
  "name": "Rota Azul",
  "version": "5.2.0",
  "category": "Financas",
  "api": { "basePath": "/api/v1", "health": "/health" },
  "scopes": [
    { "id": "expenses:write", "description": "Criar despesas" },
    { "id": "expenses:read",  "description": "Ler despesas" }
  ],
  "operations": [
    {
      "id": "createExpense",
      "title": "Lançar despesa",
      "description": "Cria uma despesa para o usuário.",
      "method": "POST",
      "path": "/expenses",
      "scope": "expenses:write",
      "idempotent": true,
      "input":  { "$ref": "#/schemas/Expense" },
      "output": { "$ref": "#/schemas/ExpenseCreated" }
    }
  ],
  "schemas": {
    "Expense": {
      "type": "object",
      "required": ["idempotencyKey", "description", "amountCents", "currency", "date"],
      "properties": {
        "idempotencyKey": { "type": "string", "maxLength": 120 },
        "description":    { "type": "string", "maxLength": 200 },
        "amountCents":    { "type": "integer", "minimum": 1 },
        "currency":       { "type": "string", "pattern": "^[A-Z]{3}$" },
        "date":           { "type": "string", "format": "date" },
        "category":       { "type": "string" }
      }
    },
    "ExpenseCreated": {
      "type": "object",
      "required": ["id"],
      "properties": { "id": { "type": "string" } }
    }
  },
  "mcp":   { "expose": ["createExpense"] },
  "codemode": { "namespace": "rotaAzul" }
}
```

Regras do manifesto (`AC-MANIFEST-001`):

- **Campos permitidos na raiz (estrito):** o validador Go usa `DisallowUnknownFields()`. A raiz de `studio-app.json` aceita **exclusivamente**: `schema`, `slug`, `name`, `version`, `category` (opcional), `tags` (opcional), `api`, `scopes`, `operations`, `schemas`, `mcp` e `codemode`. Qualquer outro campo na raiz (como `description`, `color`, `icon`, `url`) causa erro imediato `json: unknown field` e rejeição no deploy.
- **Categoria em palavra única:** se informado, o campo `category` deve conter exatamente uma palavra (`AC-CAT-001`).
- `operations[].id` é estável: renomear quebra quem usa. Mudança incompatível exige `version` maior e período de convivência.
- Só opera o que estiver em `mcp.expose` no MCP. Nada de exposição por padrão.
- Operações que mudam dados e podem repetir devem ser `idempotent:true` e exigir `idempotencyKey`.
- O Launcher **rejeita** o `.zip` cujo manifesto não valide, com mensagem clara na tela de deploy.

### 13.4 Endpoints do Launcher gerados

- `GET /api/apps/{slug}/openapi.json`: OpenAPI do app. **[EM PRODUÇÃO]**
- `POST /mcp` (gateway MCP central): lista e executa as ferramentas de todos os apps liberados ao chamador. Nome da ferramenta: `<slug>.<operationId>`. **[EM PRODUÇÃO]**
- `GET /api/apps/{slug}/codemode.d.ts`: tipagens TypeScript do app. **[EM PRODUÇÃO]**
- `GET /api/contracts`: índice de contratos (versão, hash do manifesto, data de geração). Mostra no painel de Apps & Deploy se o contrato está atualizado. **[EM PRODUÇÃO]**

### 13.5 Autenticação serviço-a-serviço **[EM PRODUÇÃO]**

- Tráfego pela rede privada Docker (`network_conexao`). O app **não** expõe `/api/v1` ao mundo sem autenticação.
- Cada chamada leva:
  - `X-KF-Service-From: <slug-de-origem>`;
  - `X-KF-Service-To: <slug-de-destino>`;
  - `X-KF-Timestamp: <unix>`;
  - `X-KF-Service-Token: <HMAC-SHA256(KF_SSO_SECRET, "svc:"+from+":"+to+":"+timestamp+":"+sha256(corpo))>`;
  - `X-KF-User-Email: <e-mail do usuário em nome de quem se age>`.
- O destino rejeita: timestamp com mais de 60 s de diferença, token inválido, `to` diferente de si, escopo não concedido.
- O Launcher decide quais pares `origem → destino` e quais escopos são permitidos (lista de concessões, editável pelo superadmin). Sem concessão, o destino responde `403`.
- Segredo nunca vai a log, a resposta ou a front.

### 13.6 O que o app precisa fazer para entrar no contrato

1. Incluir `studio-app.json` na raiz do `.zip` e validá-lo no próprio teste do app.
2. Implementar `/api/v1/...` conforme o manifesto, em JSON, com a verificação da seção 13.5 (um pacote de apoio `internal/svckit`, cópia do adaptador, como o `ssokit`).
3. Responder erros em JSON padrão: `{ "error": { "code": "invalid_input", "message": "...", "details": [] } }`.
4. Registrar `GET /api/v1/ping` (sem dados do usuário) para o Launcher testar a saúde do contrato.

### 13.7 Segurança do MCP e do Code Mode

- O gateway aplica o **escopo do usuário chamador** (grupo e estados da seção 11). Um app em manutenção ou restrito não aparece como ferramenta.
- A sandbox do Code Mode não tem acesso à rede livre nem a segredos. Só chama o gateway.
- Toda chamada de ferramenta que muda dados exige `idempotencyKey` e é registrada em log de auditoria (quem, qual app, qual operação, quando; nunca o corpo com dados sensíveis).
- Limite de taxa por usuário e por ferramenta.

### 13.8 Fases de implementação sugeridas [ALVO]

1. **Fase A:** manifesto + validação no deploy + OpenAPI gerado + painel de contratos. **[EM PRODUÇÃO]**
2. **Fase B:** `svckit` (autenticação de serviço) + concessões + integração Flight → Rota Azul como piloto. **[EM PRODUÇÃO]**
3. **Fase C:** gateway MCP central. **[EM PRODUÇÃO]**
4. **Fase D:** tipagens + sandbox Code Mode.
5. **Fase E:** aplicar o manifesto aos demais apps, um por vez, com teste de fumaça. **[EM PRODUÇÃO]**

---

## 14. Empacotamento (.zip) e Deploy

### 14.1 Conteúdo do `.zip` do app e Contrato Swarm/Traefik (`AC-STACK-001`)

- `main.go` (ou `cmd/server`), `go.mod`, `kfsso.go`, `kfsso_config.go`, `studio-app.json`, `web/index.html` (+ assets PWA e `tokens/`), `Dockerfile`, `docker-stack.yml`, `.env.example`, `build.bat`, `build.sh`, `COMO_INSTALAR.md`.
- **Raiz única no `.zip`:** `Dockerfile` e `docker-stack.yml` devem ficar **na mesma pasta raiz do `.zip`** (preferencialmente na raiz direta, sem pasta wrapper). O Launcher usa o diretório do `Dockerfile` como `buildDir` para ler `docker-stack.yml` e `.env.example`.
- **Nunca:** `.env` real, `master.env`, `*.key`, `*.pem`, `*.pfx`, `*_data.json`. O harness de teste (`_kf_harness.html`) é excluído pelo `make_zips`.
- **`.env.example` obrigatório:** declarar `PORT=8080`, `DATA_DIR=/data`, `APP_HOST=<subdominio>.vpsconexao.org`, `ADMIN_USER=`, `ADMIN_PASS=`, `KF_LAUNCHER_URL=`, `KF_SSO_SECRET=` (vazios no `.env.example` para receberem a fusão do `master.env`, e nunca apontando URL privada fixa).

#### Regras invioláveis do `docker-stack.yml` (Docker Swarm + Traefik v3)

Falhas recorrentes de subdomínio inacessível (`404 page not found` no Traefik ou serviço morto) ocorrem quando o agente gera `docker-stack.yml` em estilo Docker Compose. Todo app **DEVE** seguir exatamente este contrato:

1. **Labels sempre dentro de `deploy.labels:`:** o Docker Swarm **ignora** `services.<app>.labels:`. Todas as labels `traefik.*` ficam obrigatoriamente dentro de `services.<slug>.deploy.labels:`. O Launcher rejeita pacotes com labels Traefik fora de `deploy.labels`.
2. **Regra `Host(...)` literal e única:** declare exatamente **uma** ocorrência de `traefik.http.routers.<slug>.rule=Host(\`<subdominio>.vpsconexao.org\`)` (sem `${...}` e sem múltiplos routers), para o SSOT do Launcher reescrever o subdomínio com segurança.
3. **Rede explícita no Traefik e no serviço:** inclua `traefik.docker.network=network_conexao` em `deploy.labels`, anexe `networks: [network_conexao]` no serviço e declare `networks.network_conexao.external: true` na raiz.
4. **Nome do serviço e imagem literais:** nome da chave em `services:` igual ao `<slug>` (ex.: `studio-consulta:`) e `image: <slug>:latest` literal (nunca `${APP_IMAGE:-...}`), com `PORT=8080` idêntico a `loadbalancer.server.port=8080` e `EXPOSE 8080` no `Dockerfile`.
5. **TLS e estabilidade:** inclua `traefik.http.routers.<slug>.entrypoints=websecure`, `traefik.http.routers.<slug>.tls=true`, `traefik.http.routers.<slug>.tls.certresolver=letsencryptresolver`, `placement.constraints: ["node.role == manager"]` e `restart_policy.condition: on-failure`.

Template canônico de `docker-stack.yml` (troque apenas `<slug>`, `<subdominio>` e `<volume_data>`):

```yaml
version: "3.8"

services:
  <slug>:
    image: <slug>:latest
    environment:
      - PORT=8080
      - DATA_DIR=/data
      - TZ=America/Sao_Paulo
      - ADMIN_USER=${ADMIN_USER:-admin}
      - ADMIN_PASS=${ADMIN_PASS:-troque-no-env}
      - KF_LAUNCHER_URL=${KF_LAUNCHER_URL:-}
      - KF_SSO_SECRET=${KF_SSO_SECRET:-}
    volumes:
      - <volume_data>:/data
    networks:
      - network_conexao
    deploy:
      mode: replicated
      replicas: 1
      placement:
        constraints:
          - node.role == manager
      restart_policy:
        condition: on-failure
      labels:
        - "traefik.enable=true"
        - "traefik.http.routers.<slug>.rule=Host(`<subdominio>.vpsconexao.org`)"
        - "traefik.http.routers.<slug>.entrypoints=websecure"
        - "traefik.http.routers.<slug>.tls=true"
        - "traefik.http.routers.<slug>.tls.certresolver=letsencryptresolver"
        - "traefik.http.services.<slug>.loadbalancer.server.port=8080"
        - "traefik.docker.network=network_conexao"

volumes:
  <volume_data>:

networks:
  network_conexao:
    external: true
```

### 14.2 Pipeline do Launcher

1. **Extração anti-ZipSlip**; preserva `.env` existente e valida presença e estrutura Swarm/Traefik do `docker-stack.yml` (`AC-STACK-001`).
2. **Fusão do `.env` (`AC-ENV-001`):** `.env.example` + `.env` local + `/data/master.env` (inclui `ADMIN_USER`/`ADMIN_PASS`, `EVOLUTION_*`, `TRAEFIK_*`, `POSTGRES_*`, `N8N_*`, `KF_LAUNCHER_URL`, `KF_SSO_SECRET`).
3. **Reescrita do `docker-stack.yml`:** label `Host(...)` do Traefik (exige 1 ocorrência) e rede compartilhada.
4. **DNS síncrono na Cloudflare (`AC-DNS-001`):** CNAME para `server.vpsconexao.org` (`proxied:false`, nuvem cinza). Falha na API Cloudflare aborta o deploy com erro explícito; se a Cloudflare não estiver configurada, o job registra `warning` visível e nunca grava `DeployedHost` nem exibe check verde enganoso.
5. **Sincronização GitHub (`AC-GH-001`)** (seção 15).
6. **Build e Swarm:** `docker build --no-cache`, `docker stack deploy -c docker-stack.yml` (sempre aplicado para manter `deploy.labels` e redes atualizadas), `docker service update --force` (quando o serviço já existia) e verificação de estabilidade `Running` após 3 s.
7. **Injeção do `widget.js`** e detecção da gaveta (`DetectDrawer`).
8. **Contrato da suíte (`studio-app.json`):** leitura, validação e regeneração de OpenAPI/MCP/CodeMode (seção 13). **[EM PRODUÇÃO]**

### 14.3 Deploy do próprio Launcher

- Fonte na VPS: `/root/studio-launcher-src-v2`. Envio por `tar` via `ssh`.
- Comandos: `docker build` e `docker service update --force studio-launcher_studio-launcher`.
- **Rollback:** a imagem anterior fica como `studio-launcher:prev`.
- Antes de qualquer deploy, o agente pede confirmação do usuário (`[1] seguir | [2] personalizar | [0] cancelar`).
- Se mudar de VPS: o GitHub continua com o código; o `.env`/segredos não estão nele, então o usuário precisa levar `/data/master.env` (nunca para o Git).

### 14.4 Envio em massa

- A aba Apps & Deploy aceita **Envio em massa** de vários `.zip` em fila.
- Recomendação: testar com 2 ou 3 `.zip` antes de enviar todos.

---

## 15. GitHub: Repositório Agregador `studio-apps` [EM PRODUÇÃO]

- Um repositório **privado** `studio-apps` em cada conta pessoal (Heverton-web e heverton-dev).
- Estrutura: `apps/<studio-nome>/`, `apps/index.json` e `README`.
- **Um commit por envio**, sem `force`.
- Nome padrão por app: `studio-<nome>` (função `RepoNameFor`). Exceções: `agenda` e `assina` sem prefixo; Studio Orça é `studio-or-a`.
- Botão **"Sincronizar GitHub"** (`POST /api/admin/github/sync-all` e `GET`) sincroniza todos os apps de uma vez.
- Bloqueio de segredos (`isSafePublicGitPath`) e `.gitignore` blindado antes de qualquer push.
- Repositórios antigos: **arquivar, não apagar**, depois de conferir **[PENDENTE DO USUÁRIO]**.
- Credenciais: os tokens do GitHub têm escopos muito amplos. Rotacionar **[PENDENTE DO USUÁRIO]**.

---

## 16. Instalador Desktop (Windows)

- `build.bat` (`-ldflags="-H windowsgui -s -w"`) e `build.sh` geram o binário.
- Assistente `.exe` com identidade visual do app (cor, ícone vetorial, contraste AAA).
- Pasta do Menu Iniciar: **"Studio Apps"**. O instalador remove o atalho antigo "Suite Kraften".
- Publisher: **"Studio Apps"**.
- Nomes técnicos mantidos (seção 2.2): `%LOCALAPPDATA%\KraftenSuite\<slug>`, `Uninstall\Kraften_<slug>`, `<slug>-KraftenSetup.exe`, perfil `Kraften\profile`.

---

## 17. Anticorpos (Memória Imunológica)

| ID | Título | Defesa |
| ----- | ----- | ----- |
| **AC-001** | UTF-8 BOM (PowerShell) | Gravar UTF-8 sem BOM (`UTF8Encoding($false)`); ler JSON com `utf-8-sig`. |
| **AC-002** | Hex fora do SSOT | Nenhuma cor literal em CSS de componente fora de `var(--kf-*)`. |
| **AC-003** | Traço SVG fora do padrão | `stroke-width <= 2.0px` e sem preenchimento pesado. |
| **AC-004 (`AC-MODAL-001`)** | Modais nativos | Proibido `alert()`, `confirm()`, `prompt()`. |
| **AC-005 (`AC-ICON-001`)** | Squircle monocromático em repouso | Em catálogos, remover `<rect>` de fundo e usar `stroke="currentColor"`; cor só no `:hover`. |
| **AC-006 (`AC-SLOP-001`)** | Borda lateral espessa | Proibida `border-left` colorida `>= 2px`. |
| **AC-DNS-001** | Cache negativo de DNS | CNAME síncrono antes de HTTP 200; só atualizar `DeployedHost` após `dnsSynced == true`. |
| **AC-ENV-001** | `.env` mestre POSIX | Fundir `.env.example` + `.env` + `master.env` com escape POSIX em todo deploy. |
| **AC-GH-001** | Segredos em Git | Bloquear arquivos sensíveis e injetar `.gitignore` blindado antes do push. |
| **AC-GO-001** | Go limpo | Zero variável ou import órfão; `go vet` limpo. |
| **AC-LAYOUT-001** | Layout em `100dvh` | `min-height:100dvh` e rodapé ancorado na base. |
| **AC-CACHE-001** | Cache do PWA | Versionar `sw.js` e assets; atualização não pode servir tela velha. |
| **AC-PROC-002** | Servidor pelo shell da ferramenta | Nunca subir servidor ou processo longo pelo shell. Teste de servidor só com Go: `httptest`, ou `exec.CommandContext` com timeout, saída em arquivo e kill no fim. |
| **AC-PROC-003** | Travamento de shell | Ver seção 18. |
| **AC-HTTP-001** | Loop 301 de `http.FileServer` | Nunca reescreva `/` para `/index.html` antes de `http.FileServer` (o Go responde `301 Location: ./` em loop). Sirva `r.URL.Path = "/"` ou leia `index.html` direto com `fs.ReadFile`. |
| **AC-STACK-001** | Contrato Swarm/Traefik e DNS real | Labels do Traefik sempre dentro de `deploy.labels` (nunca no nível do serviço), com `traefik.docker.network=network_conexao`, `Host(...)` literal único, `PORT=8080` igual a `loadbalancer.server.port=8080` e falha explícita no Launcher se DNS ou stack falharem. |
| **AC-MANIFEST-001** | Manifesto estrito studio-app.json | A raiz aceita exclusivamente: `schema`, `slug`, `name`, `version`, `category`, `tags`, `api`, `scopes`, `operations`, `schemas`, `mcp`, `codemode`. Proibido campos desconhecidos (`DisallowUnknownFields`). |
| **AC-AUTH-001** | Payload universal de login | O endpoint `/api/auth/login` DEVE ler `email`, `username` ou `identifier` e aceitar `password` ou `senha`. |
| **AC-CAT-001** | Categoria em palavra única | Toda categoria no catálogo, cards e manifesto usa estritamente uma única palavra sem conectivos. |
| **AC-TAXONOMY-001** | Taxonomia canônica universal | Nome `Studio <Palavra>`, slug `studio-<palavra>` e pacote `studio-<palavra>.zip`. Proibido slugs soltos sem prefixo `studio-` e nomes com mais de uma palavra pós-prefixo. |
| **AC-PHONE-001** | Sanitização e links de WhatsApp | Sanitizar não-dígitos; números de celular brasileiros possuem 10 ou 11 dígitos; nunca duplicar o dígito '9' no início do número (ex.: DDD 19 com 988371587 resulta em 19988371587 gerando link `https://wa.me/5519988371587`). Máscara visual: `(00) 00000-0000`. |
| **AC-WHITELABEL-001** | Nascimento White-Label e Prefixo Empresarial | Toda aplicação já nasce White-Label em runtime: prefixo técnico parametrizado pela empresa (`<empresa>-<palavra>`, padrão `studio`), nome visível livre (1ª palavra peso `900`, demais `300`), cor foco com contraste AAA automático, logos/favicon/ícones PWA/manifest dinâmicos e rótulos das abas editáveis pelo superadmin, usando o Studio Identity Vault compartilhado da empresa. |
| **AC-BADGE-001** | Badges sem quebra e grids compactos | Toda `.badge` exige `white-space: nowrap; flex-shrink: 0;`; toda grade de botões/chips exige `align-content: start` e altura fixa para não esticar quando houver poucos itens. |
| **AC-MAP-001** | Contraste de mapas e anti-colisão de pins | Mapas vazios usam preenchimento nítido (`#CBD5E1` claro / `#2E3440` escuro, `opacity: 1`); pins usam repulsão anti-sobreposição e rótulos em pills com detecção de colisão (jamais texto cobrindo ponto). |
| **AC-WCAG-001** | Seletor de cor com bloqueio e sugestão AAA | Seletor White-Label calcula WCAG 2.1 real, bloqueia `< 7:1`, sugere tons claro/escuro AAA da mesma matiz e sincroniza CSS, `/favicon.svg`, `theme-color` e `/manifest.webmanifest`. |
| **AC-REA-001** | Gates binários e humanos na Forja REA | Refatoração de legado exige base legal (Gate 1), `studio-forge validate-evidence` 100% (Gate 2), `validate-parity` aprovado (Gate 3) e `studio-gate` `exit 0` (Gate 4). |
| **AC-UI-001/002/003** | Regras de design ao reconstruir | Ver seção 3. |

---

## 18. Protocolos de Processo para Qualquer Agente

### 18.1 Nunca travar o shell (AC-PROC-002 e AC-PROC-003, graves)

Causas reais já vistas: `.exe` de servidor que mantém o terminal preso; `Start-Process` que travou o canal duas vezes; heredoc de interpretador (`python3 - <<EOF`) mal formado que esperou stdin.

- Todo comando do shell usa `timeout Ns` e `< /dev/null`. Vale para `grep`, `go`, `ssh`, `curl`, `tar` e `docker`.
- Proibido subir servidor ou processo longo pelo shell da ferramenta. Proibido `Start-Process`, `nohup`, `start /B` e `&`.
- Teste de servidor só por Go (`httptest`, ou `exec.CommandContext` com timeout, saída em arquivo e kill no fim).
- Proibido heredoc para interpretador e heredoc aninhado. Edite arquivo só com ferramentas de edição de arquivo. Heredoc só em `cat >> arquivo`.
- Um comando pequeno por tarefa. Nunca junte edição, build, teste e deploy numa chamada.
- `ssh` sempre com `-o BatchMode=yes -o ConnectTimeout=8 -o ServerAliveInterval=5 -o ServerAliveCountMax=2` e `timeout`.
- Antes de trabalho longo: `timeout 10s echo ok < /dev/null`. Chamada acima de ~60 s é sinal de travamento: corte e diagnostique.
- Depois de interrupção, não repita às cegas. Liste processos presos (python, perl, go, ssh, slt), encerre e verifique os arquivos.
- Se o shell não responder, use só leitura e escrita de arquivo.

### 18.2 Comunicação com o usuário (ASD-STE100 em PT-BR)

- Uma frase por linha, até 20 palavras, voz ativa. Sem cabeçalho, tabela, lista ou negrito na resposta.
- Teto de 15 linhas e 130 palavras. Detalhe longo vai para arquivo.
- Fato que decide leva prova entre parênteses (arquivo:linha, ou comando e resultado).
- Última linha: `Recomendação:` com uma ação.
- Antes de ação destrutiva ou irreversível, peça: `[1] seguir | [2] personalizar | [0] cancelar`.
- Resposta `1`, `sim` ou `seguir`: execute e reporte, sem reapresentar o plano.

### 18.3 Deploy

Nunca faça deploy sem pausa `[1]/[2]/[0]`. Uma ação por chamada. Guarde a imagem anterior para rollback.

### 18.4 Teste e validação

- `go vet ./...` e `KF_E2E=1 go test ./... -race`.
- Teste de fumaça de apps: `KF_APPS_SMOKE` (sobe o app de verdade por Go e testa login único).
- Validação dos `.zip`: `KF_ZIPS_DIR` (extrai como o Launcher faz e checa nomes antigos, segredos e estrutura).
- Interface: Chrome headless em 1280 px e 390 px (`file://`; `iframe` para telas menores que 500 px).
- Contraste: script que calcula a razão de verdade. Não estime.
- Falha intermitente: rode várias vezes, ache a causa e corrija. Não aceite "passou na segunda".

### 18.5 Engenharia reversa (REA): sempre bit a bit

Erro grave cometido em 2026-11-26: um REA lido só em `package.json`, README e topo do schema levou a um backend novo com 2 de 9 módulos administrativos.

- Antes de escrever qualquer linha nova, abra e leia 100% dos arquivos de rota, componente e interface do alvo.
- Produza a tabela **"feature original → destino na refatoração"** com status: *migrado*, *adiado com motivo*, *descartado com motivo*.
- Nunca entregue recorte reduzido chamando de "MVP completo". Declare o que ficou de fora e por quê.

### 18.6 Retomar um projeto

Ao retomar o Studio LinkTree, leia `HANDOFF.md` do projeto primeiro. Ao retomar sessão, procure e encerre `.exe` e `powershell` presos.

---

## 19. Operação e Pendências do Usuário (estado em 2026-11-28)

A cada entrega ao usuário, o agente lista também sugestões de melhoria (AC-UI-003).

Ações que só o usuário pode fazer **[PENDENTE DO USUÁRIO]**:

1. Clicar em **"Sincronizar GitHub"** no Launcher.
2. Enviar os 21 `.zip` de `22 APPS\login-unico\` pelo **Envio em massa** (testar 2 ou 3 antes).
3. Trocar nomes no catálogo (Studio Direct, Studio Rota, Studio Orça/Orca).
4. Arquivar (não apagar) os repositórios antigos, depois de conferir.
5. Decidir a cor do Studio Sales (seção 20.3).
6. Rotacionar credenciais (tokens GitHub com escopos amplos).
7. Rota Azul e Cart têm 5 contas locais cada: risco de `409` no primeiro login único. Conferir.

---

## 20. Catálogo e Paleta

### 20.1 Fontes vivas

- Catálogo real: `https://laucher.vpsconexao.org/api/public/catalog`.
- Cores: `PALETA_CORES_SUITE.md` (esta pasta e `docs/PALETA_CORES_SUITE.md` no repositório do Launcher).
- Andamento dos 22 apps novos: arquivo de handoff mais recente (seção 22).
- Este documento não duplica o estado vivo. Em caso de divergência, vale o catálogo e o arquivo de paleta.

### 20.2 Apps da suíte já existentes (referência)

| Aplicativo | Slug | Cor | Subdomínio | Propósito |
| ----- | ----- | ----- | ----- | ----- |
| Studio Launcher | `studio-launcher` | `#96A0F8` | `laucher.vpsconexao.org` | Hub, deploy `.zip`, Cloudflare DNS, login único, `widget.js`, instalador, GitHub |
| Direct Hub | `direct-hub` | `#FB923C` | `direct-hub.vpsconexao.org` | Redirecionamentos 302, links curtos, QR rápido (sem cadastro) |
| Studio QR | `qr-studio` | `#2DD4BF` | `qr.vpsconexao.org` | QR vetorial ISO/IEC 18004, impressão técnica, telemetria |
| Studio Cart | `my-cart` | `#22C55E` | `my-cart.vpsconexao.org` | Lista de compras multimoeda, comparador de orçamentos, monitor, WhatsApp |
| Studio Flight | `flight` | `#66A6FA` | `flight.vpsconexao.org` | Radar de passagens, alertas de queda, WhatsApp; lança despesa no Rota Azul |
| Rota Azul | `rota-azul` | `#38BDF8` | `rota-azul.vpsconexao.org` | Finanças pessoais, parcelas de cartão, planejamento de viagens |
| Studio SEO | `seo` | `#C494FC` | `seo.vpsconexao.org` | Auditoria SEO, PageSpeed, `llms.txt`, JSON-LD, PDF |
| Studio AutoDoc | `autodoc` | `#FB7C89` | `auto-doc.vpsconexao.org` | Catálogo, histórico e garagem técnica automotiva |
| Studio Cert | `studio-cert` | `#F88BC4` | `cert.vpsconexao.org` | Emissão e validação de certificados |
| Studio Sales | `sales` | `#A3E635` (catálogo) | `sales.vpsconexao.org` | Monitor de ofertas e preços; usa Rota Azul |
| Studio Linktree | `studio-linktree` | `#034C8C` | projeto separado | Link Tree, cartão de visita, assinatura (fora da grade) |

Outros apps já empacotados: Studio Orça, PDF, Racha, Scan, CLT, Assina, Ponto, Tarja, Agenda, Contrato, EAN, Precifica, Imóvel, entre outros. As cores deles estão em `PALETA_CORES_SUITE.md` e no handoff.

### 20.3 Grade oficial de cores (22 livres) e situação

Todas validadas com contraste `>= 7:1` contra `#111827`.

- **Em uso na grade (8 em 2026-11-28):** #01 Cyan `#22D3EE` (Orça), #02 Lime `#A3E635` (Sales **e** Tarja), #03 Teal `#5EEAD4` (Scan), #05 Mint 2 `#86EFAC` (CLT), #11 Indigo `#A5B4FC` (Assina), #15 Coral `#FDA4AF` (PDF), #16 Peach `#FDBA74` (Racha), #19 Gold `#FACC15` (Ponto).
- **Livres (14):** #04 Emerald `#6EE7B7`, #06 Sage `#A7F3D0`, #07 Chartreuse `#BEF264`, #08 Aqua `#67E8F9`, #09 Sky `#7DD3FC`, #10 Periwinkle `#93C5FD`, #12 Lavender `#D8B4FE`, #13 Orchid `#F0ABFC`, #14 Rose `#F9A8D4`, #17 Apricot `#FED7AA`, #18 Amber `#FCD34D`, #20 Sand `#FDE047`, #21 Sun `#FDE68A`, #22 Slate `#CBD5E1`.
- **Mais distintas das que já existem, em ordem:** Slate, Emerald, Orchid, Periwinkle. Evite as parecidas com cores em uso (Chartreuse x Lime, Aqua x Cyan, Sky x Rota Azul, Lavender x SEO, Rose x Cert, Apricot x Racha, Amber/Sand/Sun x Ponto).
- **Conflito aberto [PENDENTE DO USUÁRIO]:** Lime está repetida em Sales e Tarja. Correção sugerida: devolver ao Sales a cor `#F59E0B` (Amber escuro) que a grade já lista como dele. Afeta `--kf-app-brand`, `theme-color`, `theme_color` e a cor no catálogo.
- **Regra:** antes de escolher a cor de um app novo, marque-a em `PALETA_CORES_SUITE.md`.

---

## 21. Checklist de Aceite (Definition of Done)

Antes de empacotar qualquer app novo ou atualização, valide todos os itens:

- [ ] **Tokens e visual:** tokens `--kf-*` exatos, modo claro padrão, 85/15, zero emojis, contraste AAA (inclui squircle e ícones PWA), `--kf-brand-ink` e `--kf-app-brand-text` quando a marca for escura.
- [ ] **Cor única:** cor não repetida; marcada em `PALETA_CORES_SUITE.md`.
- [ ] **Modais próprios:** `grep -nE "alert\(|confirm\(|prompt\("` no front dá zero; selects contidos; scrollbars `<= 3px` (invisíveis em modais).
- [ ] **Layout:** tela em `100dvh` sem rolagem da página; rodapé na base; cards e registros de altura fixa; capacidade fixa por página; recálculo no `resize`.
- [ ] **Validação visual:** 1280 px e 390 px.
- [ ] **Identidade e PWA:** `<title>` com `•`, `favicon.svg`, `icon-192.png`, `icon-512.png`, `apple-touch-icon.png`, `manifest.webmanifest`, `sw.js`.
- [ ] **Cabeçalho:** 56 px `flex-nowrap`, nome em 2 palavras (900/300), 3 `.icon-btn`, `widget.js` com `data-app`, barra inferior mobile com safe-area. Sem botão flutuante duplicado.
- [ ] **Gaveta do app:** 440 px, abas Manual, Configurações, Conta & Backup, Admin (superadmin). `KF_DRAWER_APPS` no `.env.example` se tiver gaveta própria.
- [ ] **Auth e CRUD:** sem HTTP Basic; cookie `studio_<app>_session` `HttpOnly; SameSite=Lax`; admin por `.env`; isolamento por `ownerId`; exclusão sem órfãos; olho em todo campo de senha.
- [ ] **Login único e flexível (`AC-AUTH-001`):** contrato da seção 10.3 (`kfsso.go` + `kfsso_config.go`); `/api/auth/login` aceita `email`, `username` ou `identifier`, aceita `password` ou `senha`; `KF_LAUNCHER_URL=` e `KF_SSO_SECRET=` no `.env.example`; teste de fumaça passa.
- [ ] **Categoria em palavra única (`AC-CAT-001`):** categoria com uma única palavra declarada em `studio-app.json` (ou `.env.example`).
- [ ] **Taxonomia Universal (`AC-TAXONOMY-001`):** nome rigorosamente `Studio <Palavra>`, slug `studio-<palavra>`, pacote `studio-<palavra>.zip`, cookie `studio_<palavra>_session`. Proibido slugs e pacotes sem prefixo `studio-`.
- [ ] **Telefone e WhatsApp (`AC-PHONE-001`):** se houver cadastro de celular, aplicar máscara visual `(00) 00000-0000`, sanitizar não-dígitos e garantir link WhatsApp `https://wa.me/55...` sem duplicar o nono dígito.
- [ ] **Integração e Contrato (`AC-MANIFEST-001`):** se o app fala com outro, usa `<APP>_INTERNAL_URL` e `<APP>_URL`, idempotência e degradação com aviso (seção 12). `studio-app.json` estrito na raiz (sem campos extras fora de `schema`, `slug`, `name`, `version`, `category`, `tags`, `api`, `scopes`, `operations`, `schemas`, `mcp`, `codemode`) e `GET /api/v1/ping` protegido por HMAC (seção 13.6). **[EM PRODUÇÃO]**
- [ ] **Empacotamento e Swarm (`AC-STACK-001`):** `.zip` sem segredos, `Dockerfile` e `docker-stack.yml` na raiz do `.zip`, labels Traefik dentro de `deploy.labels` (nunca fora de `deploy`), `traefik.docker.network=network_conexao`, `traefik.http.routers.<slug>.tls=true`, 1 único `Host(...)` literal, serviço `<slug>`, imagem `<slug>:latest`, `PORT=8080` igual a `loadbalancer.server.port=8080`, `APP_HOST=` no `.env.example` e `COMO_INSTALAR.md`.
- [ ] **Build e testes:** `go vet` limpo; testes passam com `-race`; `GET /` retorna `200` (nunca `301` de `FileServer`, `AC-HTTP-001`).
- [ ] **Rodapé:** `© 2026 Desenvolvido por Heverton Eduardo Peres • Licença MIT`.
- [ ] **Entrega ao usuário:** resposta curta em STE-PT, com sugestões de melhoria e atualização do bastão de handoff.

---

## 22. Bastão de Handoff entre Sessões

O usuário constrói os 22 apps novos um por vez, cada um por um agente. Ao fim de cada app, o agente atualiza o arquivo de bastão `roadmap_suite_studio_22_apps_handoff_<N>_<proximo-app>.md`.

Conteúdo mínimo do bastão:

- **Progresso atual:** `N / 22 concluídas`.
- **Última sessão concluída:** app, slug e versão, com data.
- **Próxima aplicação:** número, nome e slug.
- **Status e cores:** para cada app concluído: nome, slug, URL, **cor aplicada** (token e hex), contraste, pacote `.zip` e **entregas validadas**.
- **Cores usadas:** lista atualizada, para o próximo agente não repetir.
- **Pendências e decisões abertas.**

Estado em 2026-11-28: bastão `roadmap_suite_studio_22_apps_handoff_14_assinaturas.md` indica 13/22 concluídos (último: Studio Imóvel) e próxima app **#14 Studio Assinaturas** (`studio-assinaturas`).

Observação: os bastões antigos citam "Kraften V5" no texto. É histórico. Novos bastões usam "Studio Apps".

---

## 23. Prompt-Mestre Reutilizável

Cole no início de qualquer sessão de criação de app:

```
Crie o app [NOME_DO_APP] seguindo rigorosamente a especificação em
@"C:\Users\trcnologia\Desktop\APPS\10 APPS Estudantes\spec_suite_studio_apps.md"

Dados do app:
- Nome visível: Studio [UmaPalavra] (AC-TAXONOMY-001: rigorosamente duas palavras, a primeira Studio).
- Slug: studio-[palavra] (AC-TAXONOMY-001: minúsculas, sempre com prefixo studio-).
- Subdomínio: https://[SUBDOMINIO].vpsconexao.org/ (ou https://[palavra].hevertonperes.org/)
- Cor (--kf-app-brand): [HEX]. Confira PALETA_CORES_SUITE.md, escolha uma cor livre e marque lá. Contraste AAA >= 7:1; se a cor for escura, crie --kf-brand-ink e --kf-app-brand-text.
- Categoria: [CATEGORIA_UMA_PALAVRA] (AC-CAT-001: uma única palavra, ex.: Estudante, Dados, Vendas, etc.).
- Propósito: [DESCRIÇÃO CURTA].
- Integra com: [LISTA DE APPS, OU "nenhum"] (seção 12).

Obrigatório (resumo; o texto completo manda):
- Leis 1 a 9 e AC-UI-001/002/003: zero alert/confirm/prompt, zero emoji, SVG fino, sem borda lateral espessa, tela em 100dvh sem rolagem da página, cards e registros de altura fixa com capacidade fixa por página, botão 28-32 px, fonte 12-13 px, olho em toda senha, rodapé fixo na base, validar em 1280 e 390 px.
- Cabeçalho 56 px, 3 .icon-btn, widget.js com data-app, gaveta de 440 px com abas Manual, Configurações, Conta & Backup e Admin.
- Go 1.22+ stdlib pura, //go:embed web, JSON atômico em DATA_DIR, cookie studio_[slug]_session, ADMIN_USER/ADMIN_PASS, isolamento por ownerId.
- Login único (seção 10.3): rotas POST /api/auth/login e /api/auth/register (AC-AUTH-001: aceitar email, username ou identifier, e aceitar password ou senha), GET /api/auth/me (via kfsso.go), .env.example com APP_HOST=, KF_LAUNCHER_URL= e KF_SSO_SECRET=.
- Categoria e telefone: categoria em palavra única (AC-CAT-001); se tiver celular, máscara (00) 00000-0000 e link wa.me sem duplicar dígito 9 (AC-PHONE-001).
- Contrato de API (AC-MANIFEST-001): incluir studio-app.json estrito na raiz (campos permitidos: schema, slug, name, version, category, tags, api, scopes, operations, schemas, mcp, codemode; zero campos extras devido a DisallowUnknownFields) e GET /api/v1/ping protegido por HMAC-SHA256 (svckit).
- Entrega em pacote .zip no padrão AC-TAXONOMY-001 (nome studio-[palavra].zip, sem segredos, sem pasta wrapper): Dockerfile e docker-stack.yml na raiz seguindo o template Swarm da seção 14.1 (AC-STACK-001: labels dentro de deploy.labels, traefik.docker.network=network_conexao, tls=true, 1 único Host(...) literal, serviço e imagem studio-[palavra]:latest, PORT=8080 == loadbalancer.server.port=8080), build.bat, build.sh, COMO_INSTALAR.md.
- Processo: todo comando do shell com timeout e < /dev/null; nunca subir servidor pelo shell; teste de servidor só com Go; sem heredoc de interpretador; um comando pequeno por tarefa.
- Comunicação: STE-PT, curta, com Recomendação na última linha. Traga sugestões de melhoria no fim.
- Ao terminar: atualize o bastão de handoff e marque a cor em PALETA_CORES_SUITE.md.

Livre arbítrio criativo: implemente abas, features e inovações dentro da proposta do app que agreguem valor e que não estejam no pedido.
```

---

## 24. Decisões Pendentes e Perguntas Abertas

1. **Cor do Studio Sales** (Lime duplicada com Tarja): aprovar `#F59E0B`?
2. **Nomes finais no catálogo:** Studio Direct / Studio Rota / Studio Orça: confirmar.
3. **Integração entre apps (seções 12 e 13):** aprovar as Fases A–E e escolher o piloto (sugestão: Flight → Rota Azul).
4. **Granularidade das concessões entre apps:** por par de apps e escopo (sugestão) ou por usuário?
5. **Code Mode:** confirmar a abordagem na documentação oficial antes de implementar (esta sessão não tinha acesso à internet).
6. **Apps de terceiros sem manifesto:** exigir manifesto para todos ou só para os que integram?

---

## 25. Histórico de Versões deste Documento

| Versão | Data | Mudança |
| ----- | ----- | ----- |
| 5.x | 2026-11-27 | `spec_suite_studio_kraften_v5.md`: leis, tokens, widget, gaveta, pipeline, anticorpos. |
| 6.0 | 2026-11-28 | Renomeado para `spec_suite_studio_apps.md`. Inclui: rebranding Studio Apps; conta única e login nos apps; estados e precedência; gaveta inteligente; layout 100dvh e cards fixos; paleta de 22 cores; contraste de marca escura; GitHub agregador; instalador; protocolos AC-PROC e STE-PT; REA bit a bit; integração entre apps; contrato de API, MCP e Code Mode (alvo); bastão de handoff. |
| 6.1 | 2026-11-29 | Adicionado `AC-STACK-001` na seção 14.1/14.2/17/21/23: template canônico de `docker-stack.yml` (Swarm `deploy.labels`, `traefik.docker.network=network_conexao`, `tls=true`, 1 `Host(...)` literal, `PORT=8080`), `.env.example` com `APP_HOST=`, validação no Launcher e falha explícita em erros de DNS/stack. |
| 6.2 | 2026-11-30 | Adicionados `AC-CAT-001` (seção 7.4: categorias em palavra única no catálogo e cards), `AC-AUTH-001` (seção 10.3: payload universal de login `email`/`username`/`identifier` e `password`/`senha`) e `AC-PHONE-001` (seção 17/21: sanitização de celular BR e link WhatsApp sem duplicação de nono dígito). |
| 6.3 | 2026-11-30 | Adicionado `AC-MANIFEST-001` (seção 13.3/17/21/23): inclusão de `category` (palavra única) e `tags` no schema `studio-app/1`; veto explícito a campos desconhecidos na raiz devido a `DisallowUnknownFields()`. |
| 6.4 | 2026-11-30 | Adicionado `AC-TAXONOMY-001` (seção 2.1/17/21/23): padronização universal obrigatória de nomes `Studio <Palavra>`, slugs `studio-<palavra>`, cookies `studio_<palavra>_session` e pacotes `studio-<palavra>.zip`. Revogadas as exceções de Direct Hub e Rota Azul. |
| 6.5 | 2026-12-01 | Adicionado `AC-WHITELABEL-001` (seção 17): toda aplicação nasce White-Label em runtime com prefixo empresarial (`<empresa>-<palavra>`, padrão `studio`), nome livre (1ª palavra 900, demais 300), cor foco AAA, logos/PWA dinâmicos e rótulos de abas editáveis pelo superadmin. |
| 6.6 | 2026-12-01 | Adicionados `AC-BADGE-001` (badges sem quebra e grids compactos), `AC-MAP-001` (contraste de mapas vazios e anti-colisão de pins/rótulos SVG), `AC-WCAG-001` (seletor White-Label com bloqueio e sugestão AAA + favicon/manifest dinâmicos) e `AC-REA-001` (gates binários e humanos da Forja REA). |
