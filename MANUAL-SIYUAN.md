# Manual de Uso Completo do SiYuan

> Versão instalada: **SiYuan 3.8.12** (Windows 11, instalador `B3log.SiYuan` via winget).
> Fonte deste manual: guia oficial que acompanha o aplicativo (`resources/guide`, edição em inglês) e o README do repositório https://github.com/siyuan-note/siyuan.
> Convenções: `Ctrl` vale para Windows/Linux; no macOS use `⌘`. Caminhos de menu aparecem como **Configurações → Editor → Comportamento**.

---

## Sumário

1. [O que é o SiYuan](#1-o-que-é-o-siyuan)
2. [Instalação e primeiros passos](#2-instalação-e-primeiros-passos)
3. [Conceitos centrais: blocos de conteúdo](#3-conceitos-centrais-blocos-de-conteúdo)
4. [Tipos de bloco](#4-tipos-de-bloco)
5. [Referências, backlinks, grafo e embeds](#5-referências-backlinks-grafo-e-embeds)
6. [Atributos, nomes, aliases e memorandos](#6-atributos-nomes-aliases-e-memorandos)
7. [Editor e formatação](#7-editor-e-formatação)
8. [Seleção e operação de blocos](#8-seleção-e-operação-de-blocos)
9. [Gráficos, diagramas, fórmulas e mídia](#9-gráficos-diagramas-fórmulas-e-mídia)
10. [Mapas mentais](#10-mapas-mentais)
11. [Pesquisa e consultas](#11-pesquisa-e-consultas)
12. [Marcadores (bookmarks) e tags](#12-marcadores-bookmarks-e-tags)
13. [Assets (anexos), OCR](#13-assets-anexos-ocr)
14. [Importar e exportar](#14-importar-e-exportar)
15. [Notas diárias](#15-notas-diárias)
16. [Modelos (templates)](#16-modelos-templates)
17. [Anotação de PDF](#17-anotação-de-pdf)
18. [Recorte da web, hiperlink de bloco, referência virtual](#18-recorte-da-web-hiperlink-de-bloco-referência-virtual)
19. [Flashcards (repetição espaçada)](#19-flashcards-repetição-espaçada)
20. [Banco de dados](#20-banco-de-dados)
21. [Janelas, abas e navegação](#21-janelas-abas-e-navegação)
22. [Atalhos de teclado](#22-atalhos-de-teclado)
23. [Aparência: temas, ícones, snippets, widgets e plugins](#23-aparência-temas-ícones-snippets-widgets-e-plugins)
24. [Inteligência artificial](#24-inteligência-artificial)
25. [Histórico de dados, snapshots e backup](#25-histórico-de-dados-snapshots-e-backup)
26. [Sincronização e serviços em nuvem](#26-sincronização-e-serviços-em-nuvem)
27. [Caixa de entrada (Inbox) e Atalho rápido (Shorthand)](#27-caixa-de-entrada-inbox-e-atalho-rápido-shorthand)
28. [Notebook criptografado e segurança](#28-notebook-criptografado-e-segurança)
29. [Uso em navegador, rede, Docker, publicação e kernel remoto](#29-uso-em-navegador-rede-docker-publicação-e-kernel-remoto)
30. [Autenticação: senha de bloqueio, token de API e OIDC](#30-autenticação-senha-de-bloqueio-token-de-api-e-oidc)
31. [Linha de comando (CLI), API e parâmetros do kernel](#31-linha-de-comando-cli-api-e-parâmetros-do-kernel)
32. [Aplicativo móvel](#32-aplicativo-móvel)
33. [Editor Markdown independente](#33-editor-markdown-independente)
34. [Estatísticas, workspace, desempenho, manutenção e FAQ](#34-estatísticas-workspace-desempenho-manutenção-e-faq)

---

## 1. O que é o SiYuan

O SiYuan é um sistema de gestão de conhecimento pessoal com foco em privacidade. Ele combina edição Markdown WYSIWYG com referências em nível de bloco.

Recursos principais (README oficial):

- **Blocos de conteúdo**: referência em nível de bloco, links bidirecionais, atributos personalizados, embed por consulta SQL, protocolo `siyuan://`.
- **Editor**: estilo de blocos, Markdown WYSIWYG, outline em lista, zoom de bloco, documentos enormes, fórmulas, gráficos, fluxogramas, Gantt, diagramas de sequência, partituras, recorte da web, links de anotação em PDF.
- **Exportação**: Markdown padrão com assets, PDF, Word, HTML, cópia para WeChat MP, Zhihu e Yuque.
- **Banco de dados** (vistas de tabela, lista, calendário, kanban e galeria).
- **Flashcards** com repetição espaçada.
- **IA** (edição, agente, busca semântica, MCP, memória de longo prazo).
- **OCR** de imagens.
- Várias abas, divisão de tela por arrastar e soltar.
- Modelos, snippets JavaScript/CSS.
- Apps Android, iOS e HarmonyOS, implantação em Docker, API, mercado da comunidade.

A maioria dos recursos é gratuita, inclusive para uso comercial. Alguns recursos exigem assinatura (ver página de preços do projeto).

---

## 2. Instalação e primeiros passos

### 2.1 Instalação no Windows (já realizada nesta máquina)

O SiYuan foi instalado com o gerenciador de pacotes do Windows:

```powershell
winget install --id B3log.SiYuan -e --source winget --silent --accept-package-agreements --accept-source-agreements
```

Verificação:

```powershell
winget list --id B3log.SiYuan
```

O instalador grava o programa em `%LOCALAPPDATA%\Programs\SiYuan` e adiciona o diretório do kernel ao `PATH` (comando `siyuan` da CLI; abra um terminal novo depois de instalar).

Outras formas oficiais de instalar:

- Microsoft Store (`9P7HPMXP73K4`), App Store, Google Play, F-Droid.
- Pacotes de instalação: https://b3log.org/siyuan/en/download.html e https://github.com/siyuan-note/siyuan/releases.
- Docker (`b3log/siyuan`), Kubernetes (chart HelmForge), Unraid e TrueNAS (ver seção 29).

### 2.2 Atualização

1. **Configurações → Sobre → Versão atual → Verificar atualização**.
2. Ative **Baixar automaticamente o pacote de atualização** para receber o instalador pronto.
3. Com winget: `winget upgrade --id B3log.SiYuan`.
4. Mantenha o workspace **fora do diretório de instalação**: a atualização limpa os arquivos da instalação.
5. Canais de teste (Beta/Alpha): **Configurações → Sobre → Canal de atualização** (exige acesso ao GitHub).

### 2.3 Primeiro uso (passo a passo)

1. Abra o SiYuan pelo menu Iniciar. Escolha o idioma e a pasta do **workspace** (padrão no Windows: `%USERPROFILE%\SiYuan`).
2. O **Guia do Usuário** aparece como um notebook. Ele é apagado ao fechar o app; reabra por **Menu principal → Guia do usuário**.
3. Crie um notebook: no painel de documentos, menu **⋮ → Novo notebook** (no celular: barra lateral direita → Criar).
4. Crie um documento dentro do notebook (`Ctrl+N`).
5. No editor, digite `/` para abrir o **menu de funções** (slash menu).
6. Leia as seções 8 (seleção de blocos), 21 (janelas e abas) e 22 (atalhos).

### 2.4 Layout da interface

- **Barra superior**: menu do workspace (à esquerda), botões de navegação, Diário, Flashcards, Histórico de dados, Layout.
- **Docks (painéis laterais)**: Documentos (`Alt+1`), Outline (`Alt+2`), Marcadores (`Alt+3`), Tags (`Alt+4`), Diário (`Alt+5`), Inbox (`Alt+6`), Backlinks (`Alt+7`), Grafo do documento (`Alt+8`), Grafo global (`Alt+9`), Flashcards (`Alt+0`).
- **Área de edição** com abas, divisão de tela e janelas múltiplas.
- **Barra de status** (rodapé): estatísticas do documento. Oculte-a e use **Configurações → Aparência → Interface → Mostrar a barra de status oculta ao passar o mouse** para exibi-la só no canto inferior direito.
- **Modo compacto**: **Configurações → Aparência → Interface → Modo compacto** reduz o espaçamento de barras, abas, menus e diálogos (desktop).
- **Configurações**: `Alt+P`. Em **Configurações → App → Abrir configurações em janela separada** você escolhe uma janela independente.

---

## 3. Conceitos centrais: blocos de conteúdo

Um **bloco de conteúdo** é a unidade que você pode editar, referenciar e organizar de forma independente.

- Cada bloco recebe um **ID único** automático, como `20200825000000-a1b2c3d` (timestamp de 14 dígitos `YYYYMMDDHHMMSS`, hífen e 7 caracteres aleatórios).
- **Parágrafos** são o bloco mais comum. **Títulos, listas, tabelas e citações** expressam estruturas diferentes.
- Blocos que contêm outros blocos (listas, citações) são **blocos contêiner**.
- O **documento inteiro também é um bloco**. Você pode referenciar um documento ou um parágrafo sem transformar o parágrafo em documento.

### 3.1 Navegar entre blocos

- **Links**: hiperlinks URL comuns (abrem no navegador) e links de bloco por referência (bidirecionais dentro do SiYuan).
- **Foco (Zoom in)**: no menu do bloco, escolha **Foco**; ou `Ctrl+Clique` no ícone do bloco; ou `Alt+→`. Saia com **Sair do foco** (ou `Alt+←`). O breadcrumb (trilha) no topo do editor permite subir de nível.
- **Breadcrumb global**: **Configurações → Editor → Comportamento → Breadcrumb global** mostra notebook e documentos pais antes do bloco atual. Ative **Ocultar ícones do breadcrumb** se preferir.
- **Grafo**: documento (a partir do documento atual, links diretos e reversos) e global (todos os notebooks). Clique em um nó para abrir; `Ctrl+Clique` abre uma prévia flutuante.
- **Backlinks**: calculados no nível do documento. Passe o mouse sobre o documento de origem ou o ícone do bloco para ver prévia. Use **Filtrar fontes de backlinks** para filtrar por notas diárias, notebook, exclusão do documento atual ou colapsar por tipo de bloco.
- **Menções**: o SiYuan procura o nome do bloco, alias, texto âncora de referências e nome do documento como palavras-chave. Escolha as fontes em **Configurações → Pesquisa → Menções de backlinks**.
- **Backlinks no fim do documento**: **Configurações → Editor → Links bidirecionais → Mostrar o painel de backlinks no fim do documento**.

### 3.2 Converter entre documento, título e item de lista

O ID do bloco é preservado, então as referências existentes continuam funcionando.

**Documento → bloco de título**
1. No painel de documentos, selecione o documento.
2. Segure `Alt` e arraste o documento até a posição desejada em uma aba do editor.
3. Se soltar sobre um título, o documento entra abaixo dele como nível desse título. Se soltar sobre bloco que não é título, entra como filho do título ao qual o bloco pertence.
4. O nome do documento vira o nome do título; os títulos internos são ajustados ao nível da posição de inserção.

**Título → documento**
1. Na aba do editor, segure o ícone do bloco de título.
2. Arraste-o até o painel de documentos.
3. O nome do título vira o título do documento; os subtítulos são reajustados (o maior nível vira nível 2).

**Item de lista → documento**
1. Segure o ícone do item de lista (não da lista inteira).
2. Arraste até o painel de documentos.
3. O conteúdo do primeiro sub-bloco vira o título; o item completo (com sub-itens, tipo, estado de tarefa e atributos) é preservado no novo documento; o ID do item vira o ID do documento.

---

## 4. Tipos de bloco

Passe o mouse sobre um bloco para ver seu ícone à esquerda. Clique no ícone para abrir o menu do bloco.

| Tipo | Categoria | Observações |
|---|---|---|
| Parágrafo | Folha | `Enter` cria novo parágrafo |
| Título (1 a 6) | Folha | Recomenda-se usar o nível 2 como topo no texto |
| Fórmula matemática | Folha | LaTeX (KaTeX) |
| Bloco de código | Folha | Realce de sintaxe por linguagem |
| Tabela | Folha | Mesclar células, múltiplos cabeçalhos, largura/altura |
| Embed (consulta) | Folha | Ver seção 5.4 |
| HTML | Folha | Filtrado por segurança por padrão |
| Banco de dados | Folha | Ver seção 20 |
| Lista não ordenada / ordenada / de tarefas | Contêiner | Só contém itens de lista |
| Mapa mental / item de mapa mental | Contêiner | Ver seção 10 |
| Item de lista | Contêiner | Base do outline |
| Citação (blockquote) | Contêiner | Não é referência de bloco |
| Callout | Contêiner | Note, Tip, Important, Warning, Caution |
| Contêiner de abas / item de aba | Contêiner | Abas no topo ou à esquerda |
| Super bloco | Contêiner | Agrupa blocos e permite layout horizontal |
| Documento | Contêiner | O documento é um bloco |
| Bloco customizado | — | Fornecido por plugins |

### 4.1 Detalhes importantes

- **Títulos**: clique no triângulo à esquerda para dobrar/expandir. `Alt+Clique` no triângulo dobra/expande os subtítulos diretos; `Alt+Clique` no ícone do bloco dobra/expande títulos irmãos.
- **Tabela**:
  - Para usar `|` dentro de célula, escape como `\|`.
  - Quebra de linha na célula: `Shift+Enter`.
  - `Tab` / `Shift+Tab` alternam células.
  - Congele a primeira coluna pelo menu do bloco; ative o cabeçalho fixo para rolagem vertical.
  - Arraste a borda inferior da linha para ajustar altura; use **Ajustar altura da linha automaticamente** para voltar ao automático.
  - Células aceitam parágrafos, títulos, listas, citações, código e matemática. Não aceitam tabelas aninhadas, bancos de dados, super blocos, abas, callouts, embeds, HTML, vídeo/áudio ou widgets.
- **Bloco HTML**: o código passa por filtro de segurança. Só desative o filtro (**Configurações → Editor → ...**) se tiver certeza de que o HTML é seguro (risco de XSS). Envolva o HTML em `<div>` e remova linhas em branco.
- **Lista**: `Tab` indenta, `Shift+Tab` recua; `Shift+Enter` quebra linha dentro do item. Itens podem ser movidos entre listas.
- **Callout**: cinco tipos (Note, Tip, Important, Warning, Caution). `Alt+Enter` define ícone, tipo e título. É possível atribuir atalhos próprios em **Configurações → Atalhos → Editor → Elemento**.
- **Abas (tabbed container)**: digite `/` e escolha **Contêiner de abas**. Clique no título para trocar de aba, arraste para reordenar, dê duplo clique para renomear. Use o menu ao lado das abas para adicionar, duplicar, excluir, reordenar e escolher layout (topo ou esquerda). O menu do item de aba oferece **Zoom in** para focar um único item.
- **Super bloco**: digite `/` e busque “columns”/“colunas” para criar dois parágrafos lado a lado ou empilhados. No menu do super bloco, adicione parágrafos vazios nas extremidades do layout. Arrastar o ícone do bloco também monta layout horizontal.
- **Título do documento**: aceita `/` ASCII (ex.: `A/B` é um título, diferente do documento B dentro de A) e elementos inline (negrito, imagens, links, tags, referências, fórmulas inline, memorandos). Renomeie com `F2`. Não aceita quebra de linha suave.
- **Imagem, vídeo, iframe, widget**: passe o mouse para ver as alças nas bordas e arraste para redimensionar.

### 4.2 Regras de contenção

- Lista: só itens de lista.
- Item de lista, citação, callout, super bloco e documento: qualquer bloco que não seja documento.
- Contêiner de abas: só itens de aba.
- Mapa mental: só itens de mapa mental.

---

## 5. Referências, backlinks, grafo e embeds

### 5.1 Criar uma referência de bloco

1. No editor, digite `((` ou `[[` e a palavra-chave.
2. Use `↑`/`↓` para escolher o bloco e `Enter` para inserir.
3. Alternativa: selecione texto e pressione `Alt+[` (usa o texto selecionado como âncora estática).
4. Alternativa: arraste o ícone do bloco com `Alt` pressionada para gerar a referência.

**Criar documento e referenciar**: digite `((` ou `[[` + título e escolha **Novo documento** nas sugestões; é possível escolher raiz do notebook ou documento pai (**Escolher local e criar documento**). Atalhos: `F3` (usa a seleção como nome do novo documento e referencia), `Ctrl+F3` (segue o local configurado), `F4` (usa seleção/bloco como conteúdo do novo documento).

**Fechamento automático**: ative em **Configurações → Editor → Links bidirecionais**; ao digitar `[[`, o `]]` é inserido. Ao completar com `]]`, o SiYuan procura documento com título exato, depois sem diferenciar caixa, depois nota diária, e por fim cria o documento no local configurado.

### 5.2 Âncora

- **Âncora estática**: texto fixo. Para definir, edite o texto dentro do elemento de referência ou clique com o botão direito e edite.
- **Âncora dinâmica**: acompanha o texto do bloco definido (tamanho máximo configurável em **Configurações → Editor → Links bidirecionais**). Limpe a âncora no menu de clique direito para voltar a dinâmica.
- Na lista de busca, `Enter` usa âncora dinâmica; `Ctrl+Enter` ou `Ctrl+Clique` usa estática.
- Sintaxe direta para ferramentas externas: `((id "âncora estática"))` e `((id 'âncora dinâmica'))`.

### 5.3 Filtros e direção de links

- **Forward link (link direto)**: quais blocos o bloco atual usa.
- **Backlink**: quais blocos usam o bloco atual.
- Filtre backlinks por campos de banco de dados em **Filtrar fontes → Banco de dados**.
- Ao excluir ou recortar, o SiYuan checa referências e vínculos de banco; cancele na janela de progresso se demorar.

### 5.4 Embed de blocos (consulta)

O embed mostra, na posição atual, os blocos retornados por uma consulta.

1. Digite `{{` no editor (ou use `/` → Embed).
2. Escreva a consulta SQL em linha própria, por exemplo:

```sql
SELECT * FROM blocks WHERE content LIKE '%palavra%' AND type = 'p' ORDER BY updated DESC LIMIT 7
```

3. Para tarefas não concluídas, use o campo `markdown` em vez de `content`, por exemplo: `SELECT * FROM blocks WHERE markdown LIKE '%[ ]%' AND subtype = 't' AND type = 'i'`.
4. No menu do embed, converta o resultado em **cópias independentes** ou em **referências dinâmicas** (ambas as conversões podem ser desfeitas).
5. **Embed com JavaScript**: comece o conteúdo com `//!js` e retorne um array de IDs de bloco (síncrono ou Promise). Variáveis disponíveis incluem `fetchSyncPost`, o elemento do embed e a instância do editor. Scripts ficam desativados no modo seguro e em kernel remoto. Limite de 4 níveis de aninhamento.
6. **Configurações → Editor → Embed** controla breadcrumbs e caminho do documento pai nos embeds; o menu do bloco permite sobrescrever por bloco (Ativar, Desativar, Padrão).

---

## 6. Atributos, nomes, aliases e memorandos

- **Atributos nativos**: `name` (nome), `alias` (aliases), `memo` (memorando), `bookmark` (marcador).
- Abra o painel de atributos: menu do bloco → **Atributos** (`Ctrl+Alt+A`, ou `Shift+Clique` no ícone do bloco).
- **Aliases**: clique em **Adicionar alias**, separe vários por vírgula, arraste para reordenar. `Enter` salva, `Esc` cancela.
- **Atributos personalizados**: o nome deve começar com letra minúscula e conter letras minúsculas, dígitos e hífens (ex.: `doing`, `day1`, `project-id`). O SiYuan grava com o prefixo `custom-`.
- Exibir nomes/aliases/memorandos no editor: **Configurações → Editor → Comportamento → Ícone de canto do bloco de conteúdo**.
- Consultar por atributo (SQL):

```sql
SELECT * FROM blocks WHERE id IN (
  SELECT block_id FROM attributes AS a
  WHERE (a.name = 'custom-progress' AND a.value = '30')
     OR (a.name = 'custom-priority' AND a.value = '2')
  GROUP BY block_id HAVING count(block_id) = 2
);
```

- Regras: um nome por bloco (nomes podem repetir entre blocos); aliases separados por vírgula inglesa; memorando só aceita texto simples.

---

## 7. Editor e formatação

O editor é baseado em blocos, com Markdown WYSIWYG, outline em lista (com ou sem indentação de sub-níveis), foco em bloco, carregamento dinâmico (evita travar em documentos grandes) e layout horizontal arrastando o ícone do bloco.

### 7.1 Menu de funções (slash) e barra de ferramentas

1. Digite `/` em um parágrafo vazio para abrir o menu de funções e busque pelo nome (título, lista, tabela, código, banco de dados, modelo, widget, emoji, “AI writing” etc.).
2. No celular, o menu `/` vem desligado por padrão: ative em **Configurações → Aparência → Visibilidade e ordem de menus e botões** (categoria *menu slash*).
3. **Perfis personalizados**: nessa mesma tela, duplique um perfil interno (Simples ou Completo; os internos são somente leitura), arraste a alça de seis pontos para reordenar, use o interruptor para ocultar itens, confirme e ative o perfil. Perfis ficam apenas no dispositivo.
4. Em **Editor → Ref**, oculte individualmente *Novo documento*, *Criar subdocumento* e *Escolher local e criar documento* nas sugestões de referência.

### 7.2 Elementos inline

Selecione texto para abrir a barra flutuante ou use os atalhos:

| Elemento | Atalho |
|---|---|
| Referência de bloco | `Alt+[` (com seleção), `((` ou `[[` |
| Hiperlink | `Ctrl+K` |
| Imagem | Colar/arrastar para enviar; arraste as alças para redimensionar |
| Negrito / Itálico / Sublinhado | `Ctrl+B` / `Ctrl+I` / `Ctrl+U` |
| Tachado | `Ctrl+Shift+S` |
| Marca (destaque) | `Alt+D` |
| Sobrescrito / Subscrito | `Ctrl+H` / `Ctrl+J` |
| Tecla (kbd) | `Ctrl+'` |
| Tag | `Ctrl+T` |
| Código inline | `Ctrl+G` |
| Fórmula inline | `Ctrl+M` |
| Memorando (nota inline) | pela barra de formatação |
| Cor / estilo de fonte | `Ctrl+Alt+X`; últimas fontes: `Alt+X` |
| Emoji | digite `:` seguido de letras |

Detalhes:

- No limite de sobrescrito/subscrito, `←`/`→` movem o cursor para dentro ou fora do formato.
- Gerencie cores (combinadas, de fonte, de fundo) em **Configurações → Aparência → Conteúdo → Gerenciar cores**.
- Campos de cor aceitam HEX de 3 ou 6 dígitos (com ou sem `#`) e RGB de 0 a 255.
- Sintaxes Markdown estendidas (sobrescrito `^x^`, subscrito `~x~`, tag `#x#`, fórmula `$x$`) são ligadas em **Configurações → Editor → Sintaxe Markdown**.

### 7.3 Listas, tarefas e outline

- Lista não ordenada: digite `* ` ou `- `. Ordenada: `1. `. Tarefa: `[]` ou `Ctrl+L`.
- `Ctrl+Shift+L` alterna os estados de tarefa: A fazer → Em andamento → Concluído → Cancelado.
- `Alt+Enter` insere o último filho do item.
- Para virar título: selecione a lista ou itens e use `Ctrl+Alt+1..6` (ou menu do bloco → **Transformar em**). Use **Remover lista** para manter o conteúdo sem marcadores.
- Misturar título e lista permite montar um outline hierárquico (ver “Heading and list layout” no guia).

### 7.4 Blocos de código

1. Digite ```` ``` ```` + nome da linguagem + `Enter` (ou `Ctrl+Shift+K`).
2. Linguagens como `go`, `java`, `python`, `js`, `bash`, `json`, `yml`, `xml`, `css`, `html` são realçadas.
3. `Alt+Enter` define a linguagem; `Tab` indenta; `Shift+Tab` recua.
4. A linguagem `siyuan-template` (ou `template`) realça sintaxe de modelos.
5. O SiYuan detecta recuo consistente (2, 4, 6 ou 8 espaços, ou tabs) e usa **Configurações → Editor → Comportamento → Número de espaços de tab** quando não há evidência.

### 7.5 Otimizar tipografia

1. Abra o menu **⋮** no canto superior direito do editor e escolha **Otimizar tipografia**.
2. O SiYuan insere espaços ao redor de código inline e fórmulas inline, e entre texto chinês e ocidental em negrito, itálico, marca, tachado, âncoras de links e texto normal.
3. Atua só no documento aberto (não há lote). O original é salvo antes no **Histórico de dados** (pasta `-format`).

### 7.6 Outros recursos do editor

- **Corretor ortográfico**: **Configurações → Editor → Verificação ortográfica**. No desktop, clique com o botão direito (sem Shift) na palavra sublinhada para ver sugestões ou adicionar ao dicionário.
- **Direção do texto**: **Configurações → Aparência → Direção automática do texto** (RTL/LTR por bloco; atalhos RTL/LTR configuráveis).
- **Alinhamento**: esquerda `Alt+L`, centro `Alt+C`, direita `Alt+R`.
- **Tela cheia do editor**: `Alt+Y`. **Alternar modo WYSIWYG e Prévia de exportação**: `Ctrl+Alt+9`.
- **Colar**: `Ctrl+V` copia como asset; `Ctrl+Shift+V` insere como link absoluto `file://`. Ao colar/importar, `\(...\)` e `\[...\]` são reconhecidos como fórmulas LaTeX (pode desligar em **Editor → Comportamento**).
- **Copiar o conteúdo do editor** gera Markdown padrão. Marcadores de tarefa como `[/]` (em andamento) e `[-]` (cancelado) são preservados na cópia.
- **Editar título de imagem**: clique no título abaixo da imagem; `Enter`/`Tab` salvam, `Esc` cancela. Isso não renomeia o arquivo.

---

## 8. Seleção e operação de blocos

O modo de seleção de blocos permite operar blocos pelo teclado sem voltar à edição de texto.

1. Coloque o cursor em um bloco e pressione `Esc` para entrar no modo. Um contorno claro marca o bloco atual.
2. `↑`/`↓` trocam o bloco atual.
3. `Espaço` marca/desmarca o bloco atual (permite selecionar blocos não contíguos). `Shift+↑`/`Shift+↓` criam seleção contígua.
4. Com blocos marcados, copiar, excluir, recortar e mover agem **só nos marcados**. Sem marcados, agem no bloco atual.
5. `Delete`/`Backspace` excluem. `Ctrl+Shift+↑` / `Ctrl+Shift+↓` movem blocos contíguos. Blocos não contíguos podem ser movidos juntos para outro documento pelo comando **Mover**.
6. Teclas `A` e `B` (sem modificador) inserem bloco **depois** e **antes**; equivalentes com modificador: `Ctrl+Shift+A` e `Ctrl+Shift+B`.
7. `Enter` sai do modo e leva o cursor ao fim do bloco. `Esc` de novo sai e limpa as marcas.
8. Depois de selecionar texto atravessando blocos, `Esc` converte o intervalo em seleção de blocos (funciona também em modo somente leitura).

Outros comandos úteis: duplicar bloco `Ctrl+D`; recortar/copiar sem seleção recorta/copia o bloco; copiar referência `Ctrl+Shift+C`; copiar embed `Ctrl+Shift+E`; copiar hiperlink do bloco `Ctrl+Shift+H`; pular para bloco pai `Ctrl+Shift+J`; próximo/anterior irmão `Ctrl+Shift+N` / `Ctrl+Shift+M`.

---

## 9. Gráficos, diagramas, fórmulas e mídia

Crie com ```` ``` ```` + nome do tipo, ou pelo menu `/`.

| Tipo | Linguagem/entrada |
|---|---|
| Fórmula (bloco) | `$$ ... $$` (LaTeX) |
| Fluxograma, sequência, Gantt, classes, jornada, git graph, ER, ZenUML, mindmap | `mermaid` (sintaxe Mermaid) |
| Gráfico | `echarts` (JSON, objeto JS ou função IIFE com kernel local; só JSON estrito com kernel remoto) |
| Partitura | `abc` (abcjs; primeira linha opcional `%%params {...}`) |
| Graphviz | `graphviz` |
| Fluxograma flowchart.js | `flowchart` |
| PlantUML | `plantuml` |
| Áudio / Vídeo / IFrame | inserir pelo menu `/` ou arrastar arquivo |
| Nota de rodapé | sintaxe `[^nota]` |

Dicas: no Mermaid, arraste a alça da borda direita para ajustar a largura e use **Layout → Centralizar** no menu do bloco. Para o layout *tidy tree* do mindmap Mermaid, defina o atributo personalizado `mermaid-layout` como `tidy-tree`.

---

## 10. Mapas mentais

O **bloco de mapa mental** é um tipo próprio. Você pode converter uma lista (não ordenada, ordenada ou de tarefas) em mapa mental e voltar à lista; o conteúdo, a numeração e o estado das tarefas são preservados. Atribua um atalho em **Configurações → Atalhos → Editor** para inserir/converter.

### 10.1 Navegação na tela

1. Clique no mapa (toque uma vez no celular) para ativar a interação da tela. Antes disso, a roda do mouse rola o documento.
2. Pan: roda do mouse, ou arrastar com botão direito, ou ferramenta Mão (**Mais → Ferramenta Mão**), ou botão do meio.
3. Zoom: `Ctrl+roda` (pointer), painel de zoom na barra (controle deslizante, **Redefinir** para 100%, **Ajustar à tela**).
4. `Esc` sai do canvas e devolve a rolagem ao documento. Tela cheia mantém o canvas ativo até sair dela.
5. **Bloquear vista** impede edição, zoom e pan (o estado fica salvo no bloco). **Layout do documento** (em tela cheia) permite definir o quadro que será aplicado ao documento.

### 10.2 Editar nós

| Ação | Atalho |
|---|---|
| Editar nó selecionado | `Espaço` (ou digitar direto para substituir) |
| Criar filho | `Tab` (selecionado) |
| Criar irmão | `Enter` (selecionado) |
| Criar irmão (editando ou selecionado) | `Ctrl+Enter` |
| Criar filho (editando ou selecionado) | `Ctrl+Shift+Enter` |
| Recuar/avançar ramo | `Tab` / `Shift+Tab` (editando) |
| Quebra suave | `Shift+Enter` |
| Mesclar com anterior/seguinte | `Backspace` no início / `Delete` no fim |
| Excluir nó ou conexão | `Delete` / `Backspace` |
| Navegar | `←` pai, `→` primeiro filho, `↑`/`↓` mesmo nível |
| Terminar edição | `Esc` |
| Copiar/recortar/colar ramos | `Ctrl+C` / `Ctrl+X` / `Ctrl+V` (como filhos) / `Ctrl+Shift+V` (como irmãos) |
| Dobrar/expandir irmãos | `Alt+Clique` no botão de dobrar |

- Largura do nó: arraste a alça lateral ou use o painel **Largura** (valor em pixels; **Restaurar larguras originais**).
- Imagens em nó: digite `/` → **Inserir imagem ou arquivo**, ou cole.
- Seleção múltipla: arraste em área vazia, `Ctrl+Clique`, ou **Multi-selecionar** no celular.

### 10.3 Aparência, conectores, relações e resumos

- **Aparência → Estilo de conector**: Curvo (fork), Ortogonal, Curvo (leque), Ortogonal arredondado. É possível sobrescrever por nó e escolher **Forma do nó** (Sublinhado, Retângulo, Cápsula).
- **Aparência → Tema**: 47 temas de cor. **Fundo do canvas**: cor sólida ou padrão. **Limpar cores manuais** restaura paleta/padrão.
- **Linhas de relação** (fora da hierarquia): selecione o nó de origem, clique no botão de conectar e escolha o nó de destino. Ajuste caminho (automático, reta, Bézier, ortogonal arredondada), padrão (contínua, tracejada curta/longa, pontilhada) e direção da seta (frente, trás, ambas, nenhuma). Arraste os círculos das extremidades para mudar o ponto de conexão.
- **Resumos**: selecione nós e clique em **Resumo** na barra inferior. Irmãos consecutivos formam um resumo. Duplo clique edita o texto (`Enter` salva, `Esc` cancela).
- **Tamanho do canvas**: arraste as alças da moldura (direita = largura, inferior = altura, canto = ambos).
- **Busca**: em **Configurações → Pesquisa**, *Bloco de mapa mental* (ligado por padrão) permite achar o mapa pelo texto dos nós; *Item de mapa mental* (desligado por padrão) acha ramos individuais.

---

## 11. Pesquisa e consultas

### 11.1 Pesquisa global

1. Abra com `Ctrl+P`.
2. Escolha o **método**: palavra-chave, sintaxe de consulta, expressão regular, SQL ou semântica (depois de configurar o modelo de embedding).
3. Use filtros de tipo de bloco, notebook e caminho do documento (incluindo subdocumentos), além de ordenação e agrupamento por documento (**Mais → Resultados agrupados**: expandir/colapsar por padrão).
4. Navegação: `↑`/`↓`/`PageUp`/`PageDown`, `Enter` abre, `Alt+.` ou `Alt+Clique` abre à direita, `Esc` fecha, `Alt+↓` mostra histórico de buscas.
5. Salve e redefina condições de consulta pelos botões da janela (no celular, menu **Mais**).

Limites por método:

- Palavra-chave e sintaxe de consulta: filtros, ordenação, agrupamento e substituição.
- Regex: mesmos filtros e substituição; sem ordenação por relevância.
- SQL: usa filtros/ordem escritos no próprio SQL; sem substituição. Colar várias linhas é aceito; `Enter` insere nova linha. A janela exige colunas completas de bloco (ex.: `SELECT b.* FROM blocks b`).
- Semântica: só filtros; ordenação por relevância semântica; sem substituição.

**Substituir**: no diálogo, clique no ícone de substituir (`Ctrl+R` no editor/painel). Escolha o escopo (texto, nome, alias, memorando). **↵ Substituir** age no item selecionado; **Substituir tudo** age em todos os resultados. `Ctrl+Z` não desfaz; o SiYuan grava histórico antes (pasta `-replace`), então reverta pelo Histórico de dados.

### 11.2 Opções

- **Diferenciar maiúsculas**: **Configurações → Pesquisa → Diferenciar maiúsculas** (desligado por padrão). Aguarde a reconstrução do índice.
- **Distinguir simplificado/tradicional**: ligado por padrão.
- **Número de resultados exibidos**: padrão de 64 sem `LIMIT`.
- **Pesquisar em arquivos de assets**: ver seção 13.

### 11.3 Sintaxe de consulta (FTS5)

- Strings sem aspas: letras, números, `_` e caracteres não ASCII. Com espaços ou `-`, use aspas duplas.
- Frase: strings unidas por `+`.
- Operadores: `AND`, `OR`, `NOT`; use parênteses para prioridade (ex.: `(one OR two) NOT three`). Termos separados por espaço equivalem a `AND`.
- Filtro por coluna: `{content name alias memo}:foo`.

### 11.4 Tabelas SQL e tipos

Tabelas públicas: `blocks`, `spans`, `assets`, `attributes`, `refs`, `file_annotation_refs`. Colunas principais de `blocks`: `id`, `parent_id`, `root_id`, `box`, `path`, `hpath`, `name`, `alias`, `memo`, `content`, `fcontent`, `markdown`, `length`, `type`, `subtype`, `ial`, `sort`, `created`, `updated`.

Valores de `type`: `d` documento, `h` título, `l` lista, `i` item de lista, `b` citação, `callout`, `s` super bloco, `p` parágrafo, `c` código, `m` fórmula, `t` tabela, `av` banco de dados, `query_embed`, `video`, `audio`, `widget`, `iframe`, `html`, `tb` linha divisória, `mindmap`, `mindmap_item`, `tabs`, `tab`, `custom`.

Valores de `subtype`: listas `o`/`u`/`t`; títulos `h1`..`h6`; callouts `NOTE`, `TIP`, `IMPORTANT`, `WARNING`, `CAUTION`.

No diálogo, **Tipo de pesquisa** permite expandir Título, Lista ou Item de lista e escolher níveis/subtipos independentemente.

### 11.5 Ignorar indexação e pesquisa

- **Ignorar indexação** (documento fica totalmente não pesquisável): edite `workspace/data/.siyuan/indexignore` (sintaxe gitignore; um caminho por linha). Depois, reconstrua o índice.
- **Ignorar pesquisa global**: `workspace/data/.siyuan/searchignore`. **Ignorar pesquisa de referência**: `workspace/data/.siyuan/refsearchignore`. Cada linha é uma condição SQL completa (linhas combinam com AND), por exemplo `box != '20210808180117-czj9bvb'`. Demora ~30 s para valer.

---

## 12. Marcadores (bookmarks) e tags

**Marcadores**
1. No menu do bloco, abra **Atributos** e preencha o marcador.
2. Veja os marcadores no painel `Alt+3`.
3. Para remover, limpe o atributo do bloco ou use excluir no painel (o bloco permanece).

**Tags**
1. Digite a tag entre dois `#`: `#Tag#`. Hierarquia com `/`: `#A/B/C#`.
2. Abra o painel de tags (`Alt+4`). Clique em uma tag para pesquisar no global; `Ctrl+Clique` seleciona várias.
3. **Ordenar → Ordenação personalizada** permite arrastar tags irmãs; **Adicionadas recentemente** ordena por inclusão mais recente.
4. **Renomear** no menu do painel renomeia a tag e as subtags em todos os documentos (desfazer a partir de qualquer documento afetado).

Evite símbolos especiais em marcadores e tags (`* _ [ ] ! \ ` < > & ~ $ ( ) { } = #`), pois impedem busca global, renomear e excluir pelos painéis.

---

## 13. Assets (anexos), OCR

### 13.1 Inserir imagens e arquivos

1. Cole (`Ctrl+V`) ou arraste a imagem/arquivo ao editor. O arquivo vai para `workspace/data/assets/`, sem compressão.
2. `Ctrl+Shift+V` (ou `Alt+arrastar`, ou copiar arquivo → colar como texto simples) cria link com caminho absoluto `file://`.
3. Imagens com título mostram legenda abaixo.
4. Opções em **Configurações → Editor → Imagens**: *Mostrar nomes dos arquivos de imagem* (clique no nome para renomear e atualizar todos os links) e *Mostrar texto de dica da imagem*.
5. Abertura de recursos por clique/Ctrl/Alt/Shift: **Configurações → Editor → Comportamento → Abertura de recursos**.
6. Formatos especiais: TIFF mostra o primeiro quadro (limite de 64 MiB); Live Photos no iOS preservam foto e vídeo.
7. No celular: **Compartilhar** (Android/HarmonyOS), **Exportar** (iOS) e **Salvar na Galeria** (Android).

### 13.2 Limpar assets não referenciados

1. **Configurações → Assets**: veja a lista de não referenciados e limpe de uma vez ou individualmente. O SiYuan grava histórico (`-clean`); recupere por Histórico → Assets.
2. Uma pasta de assets referenciada precisa terminar em `/` (ex.: `[x](assets/pasta/)`), assim tudo dentro conta como referenciado.
3. Para proteger arquivos (de plugins, por exemplo), crie `data/.siyuan/assets-cleanup-ignore` (UTF-8, uma regra por linha, sintaxe go-gitignore).
4. Caminhos absolutos não entram no cálculo.
5. Veja **assets ausentes** na mesma tela; para buscar caminhos de assets, ative **Configurações → Pesquisa → Índice → Caminho do asset**.
6. Assets no nível do notebook: crie manualmente uma pasta `assets` ao lado do documento. Não é recomendado (não aparece no histórico, não permite pesquisa por `/Assets` nem renomear).

### 13.3 OCR de imagens

1. **Configurações → OCR**: escolha **Tesseract**, **PaddleOCR** ou **IA** e configure o reconhecimento automático.
2. PaddleOCR vem com o modelo PP-OCRv6 Tiny offline (padrão para novos usuários, com OCR automático desligado). Você pode importar outros modelos (arquivos ONNX e `inference.yml`).
3. Tesseract exige instalação separada e o diretório no `PATH`. Variáveis: `SIYUAN_TESSERACT_ENABLED=false`, `SIYUAN_TESSERACT_LANGS=chi_sim+eng`, `SIYUAN_TESSERACT_MAX_SIZE` (bytes; padrão 2 MB).
4. Limiares do PaddleOCR (detecção, caixa e reconhecimento) são editáveis; ficam por dispositivo.
5. **OCR com IA**: menu da imagem → **OCR → Executar OCR com IA** (precisa de modelo com entrada de imagem; pode gerar custo).
6. O texto extraído é pesquisável. Ajuste resultados no menu da imagem → **OCR**, ou edite `workspace/data/assets/ocr-texts.json` com o SiYuan fechado.
7. Notebooks criptografados não participam do OCR.

### 13.4 Pesquisar conteúdo de assets

1. No canto superior direito da janela de pesquisa (`Ctrl+P`), mude para **Pesquisar conteúdo de arquivos de assets**.
2. Formatos suportados: arquivos de texto (`.txt`, `.md`, `.markdown`, `.json`, `.log`, `.sql`, `.html`, `.xml`, código-fonte como `.java`, `.go`, `.py`, `.js`, `.css`, `.sh`, entre outros, além de `.epub`), `.docx`, `.pptx`, `.xlsx` e `.pdf`.
3. Limites: texto até 4 MB; PDF até 1024 páginas e, por padrão, 128 MB (ajustável por `SIYUAN_PDF_ASSET_CONTENT_INDEX_MAX_SIZE`, em bytes). Android e iOS não pesquisam PDF.
4. Na CLI: `siyuan search "frase" --asset --ext pdf --ext docx -w <workspace>`.

---

## 14. Importar e exportar

### 14.1 Importar

**Markdown**
1. No painel de documentos, abra o menu do notebook/documento e escolha **Importar → Markdown** (arquivo ou pasta).
2. Imagens com caminho relativo local (`images/a.png`) viram assets; caminhos começando com `.` não são convertidos.
3. Notas de rodapé `[^nota]:` viram itens numerados e referências sobrescritas.
4. Para sintaxes estendidas, ligue os interruptores em **Configurações → Editor → Sintaxe Markdown**.

**.sy.zip** (formato nativo): selecione o notebook/documento e use **Importar → SiYuan .sy.zip**. Preserva conteúdo, subdocumentos, assets e atributos.

**Dados** (workspace inteiro): **Configurações → App → Dados → Importar dados**. Só aceita o ZIP gerado por **Exportar dados**. Arquivos duplicados são **sobrescritos**; arquivos novos são adicionados. Com notebooks criptografados em conflito, escolha *Ignorar conflitos* (padrão), *Sobrescrever* ou *Cancelar*. Arquivos de recuperação ficam em `conf/data-imports/`.

### 14.2 Exportar

1. Selecione o documento no painel (botão direito → **Exportar**) ou use **⋮ → Exportar** na aba do editor.
2. Formatos: **Markdown**, **PDF**, **HTML**, **Word (.docx)**, **.sy.zip**, **imagem** (com opção *Exportar imagem de título*, cópia como PNG), **Modelo** (ver seção 16) e **Dados**.
3. **PDF (desktop)**: na janela de prévia, ative **Paginado** e escolha níveis em *Iniciar títulos em nova página*; escolha como exportar referências (*Apenas texto âncora* etc.); o diálogo de salvar usa o título como nome.
4. **Configurações → Exportar** controla numeração automática de títulos no Markdown (desligada por padrão), inclusão de subdocumentos e outras opções.
5. **Copiar HTML**: alterne para **Prévia de exportação** (`Ctrl+Alt+9`) e copie.
6. **Hospedagem de assets na nuvem** (copiar para WeChat MP, Zhihu, Yuque): **⋮ → Enviar arquivos de assets para a nuvem**, alternar para Prévia de exportação e clicar no botão do destino. Exige conta (ver seção 26).
7. **Compartilhar na comunidade**: **⋮ → Compartilhar na comunidade** (exige conta; assets enviados não podem ser excluídos; limite por arquivo: 3 MB gratuito, 10 MB assinante).

---

## 15. Notas diárias

1. Abra com o botão **Diário** na barra superior ou `Alt+5`. Se o documento do dia não existir, é criado a partir do caminho de salvamento configurado.
2. **Configurar**: clique com o botão direito no notebook → **Configurações**, em *Diário*:
   - **Caminho de salvamento** (com variáveis), por exemplo `/daily note/{{now | date "2006/01/2006-01-02"}}`.
   - **Caminho do modelo** (opcional): documento usado como conteúdo inicial.
3. **Referência por data**: digite `[[today`, `[[tomorrow` ou `[[25 sept` para ver candidatos de nota diária; datas completas `[[2026-09-25` também funcionam. Datas ambíguas como `03/04` não geram candidato.
4. Cada notebook pode ter caminho e modelo próprios. Use embeds no modelo para agregar tarefas.

---

## 16. Modelos (templates)

**Criar**: escreva o conteúdo, escolha **Exportar → Modelo** no menu do documento e defina nome e local (arquivos `.md` em `data/templates/`).

**Inserir**: no editor, digite `/`, busque o modelo e pressione `Enter`.

**Gerenciar**: o botão **Mais** ao lado do modelo/pasta permite renomear, mover e excluir. A tela mostra código-fonte e prévia (com contexto de documento escolhido).

**Sintaxe**: modelos usam Go `text/template` com delimitadores `.action{ ... }` no lugar de `{{ }}`, mais funções Sprig. Data: formato fixo de Go `2006-01-02 15:04:05`. Exemplo: `.action{now | date "2006-01-02 15:04:05"}`.

Variáveis e funções adicionais: `title`, `id`, `name`, `alias`, `getHPathByID`, `queryBlocks`, `getBlock`, `querySpans`, `querySQL`, `statBlock` (`RuneCount`, `WordCount`, `LinkCount`, `ImageCount`, `RefCount`, `BlockCount`), `runeCount`, `wordCount`, `parseTime`, `Weekday`, `WeekdayCN`, `ISOWeek`, `ISOMonth`, `ISOYear`, `ISOWeekDate`, `pow`, `powf`, `log`, `logf`, `markdown2text`, `markdown2content`, `countif`.

---

## 17. Anotação de PDF

1. Insira o PDF pelo editor. Ele vai para `assets/` e vira link `[nome](assets/nome.pdf)`. Clique no link para abrir a prévia no SiYuan.
2. Para abrir em página específica: `[nome](assets/nome.pdf?page=7)`.
3. **Destacar texto**: selecione o texto, escolha uma das 7 cores na barra; a referência de anotação é copiada automaticamente e pode ser colada no documento.
4. **Anotação de área**: clique no botão de anotação de área e arraste um retângulo (preenchido ou só borda).
5. Clique em uma anotação para: mudar a cor, alternar o estilo, excluir, **copiar novamente** a referência ou **relacionar bloco** (informar o ID).
6. Referências têm formato `<<assets/xxx.pdf/ID "texto">>` e são bidirecionais: clicar abre o PDF na página; passar o mouse na anotação lista os blocos que a citam.
7. As anotações ficam em um arquivo `.sya` com o mesmo nome do PDF, na mesma pasta.
8. Atalhos no PDF: retângulo com borda `Ctrl+D`, retângulo `Alt+D`, busca `Ctrl+F`, próximo resultado `Ctrl+G`, zoom `Ctrl+=` / `Ctrl+-`, tela cheia `Ctrl+Alt+P`, página `Ctrl+Alt+G`, anterior `P`/`K`, próxima `J`/`N`, início `Home`, fim `End`, texto `S`, mão `H`, girar `R` / `Shift+R`, barra lateral `F4`.

---

## 18. Recorte da web, hiperlink de bloco, referência virtual

**Recorte da web**
1. Sem baixar imagens: copie no navegador e cole no SiYuan.
2. Com download de imagens: instale a extensão Chrome/Edge do SiYuan, informe o token de API (**Configurações → Autenticação → Login e tokens → Token de API**), selecione o trecho, use **Copiar para o SiYuan** no menu de contexto e cole. Para o artigo inteiro, use **Enviar para o SiYuan** na extensão.
3. No celular, use compartilhamento do sistema com o Atalho rápido (seção 27).

**Hiperlink de bloco `siyuan://`**
- Formato: `siyuan://blocks/{id}`; parâmetros `focus=1` (modo foco) e `fullscreen=1`.
- Copie por **menu do bloco → Copiar → Copiar hiperlink do bloco** (`Ctrl+Shift+H`).
- No Windows e macOS o protocolo é registrado ao iniciar. No Linux, edite `siyuan.desktop` (`MimeType=x-scheme-handler/siyuan;`, `%u` no `Exec`) e rode `update-desktop-database` e `xdg-mime default siyuan.desktop x-scheme-handler/siyuan`.

**Referência virtual**
1. Ligue **Configurações → Editor → Links bidirecionais → Referência virtual**.
2. O SiYuan marca no texto palavras que coincidem com âncoras existentes, nomes e aliases, com prévia flutuante, sem criar referência real.
3. Ajuste o escopo em **Configurações → Pesquisa → Referência virtual**. Não atualiza na hora: espere o índice, recarregue o documento.

---

## 19. Flashcards (repetição espaçada)

Usam o algoritmo **FSRS**.

**Criar**: no menu do bloco, escolha **Fazer cartão rápido** (`Ctrl+Alt+F`). Regras padrão (ajustáveis em **Configurações → Flashcard**):

- Elementos *marca* (destaque) viram lacunas de preencher.
- Super bloco: o primeiro filho é a pergunta, os demais são a resposta.
- Lista ou item de lista: a lista pai é a pergunta, sublistas são a resposta.
- Citação: primeiro filho é a pergunta.
- Callout: o título é a pergunta, o conteúdo é a resposta.
- Título: o título é a pergunta; os blocos abaixo, a resposta.

**Revisar** (escolha o escopo):
1. Documento (e filhos): botão direito no documento → **Flashcard → Repetição espaçada**, ou `Alt+F`.
2. Notebook inteiro: botão direito no notebook.
3. Todos os vencidos: **Flashcard** na barra superior (`Alt+0`).

Durante a revisão, clique em **Mostrar resposta** (`Espaço`/`Enter`) e avalie:

| Avaliação | Teclas |
|---|---|
| Again (errei) | `1` / `j` / `a` |
| Hard (difícil) | `2` / `k` / `s` |
| Good (bom) | `3` / `l` / `d` (ou `Espaço`/`Enter` após mostrar a resposta) |
| Easy (fácil) | `4` / `;` / `f` |

**Limites por documento**: atributos personalizados `riff-new-card-limit` e `riff-review-card-limit` (independentes por documento). Cartões ficam inválidos se o bloco for excluído ou mudar de ID. O recurso de *baralhos* (decks) está obsoleto.

---

## 20. Banco de dados

Um banco de dados organiza **entradas** em **campos**. Uma entrada pode estar **vinculada a um bloco de conteúdo** existente ou ser **independente**. As vistas **Tabela, Lista, Calendário, Kanban e Galeria** mostram os mesmos dados, cada uma com filtro, ordenação e agrupamento próprios.

### 20.1 Criar e preencher

1. No editor, digite `/Database` (Banco de dados). A vista padrão é Tabela.
2. Adicione campos (coluna **+**). Clique com o botão direito no cabeçalho para editar, excluir ou ocultar.
3. Adicione entradas:
   - **Independentes**: clique na linha em branco ao fim da tabela ou no botão **+**.
   - **Vinculadas a bloco**: arraste o bloco para a vista ou use **menu do bloco → Adicionar ao banco de dados**.
4. Adicione várias vistas ao mesmo banco: todas compartilham dados, mas têm filtro/ordenação independentes.
5. Clique no início da linha para abrir os detalhes da entrada; arraste linhas para reordenar; botão direito para excluir, duplicar ou mover para outro banco.
6. No celular, toque no nome da vista atual para alternar. Com a edição bloqueada, a troca de vista é temporária.
7. Em **Configurações → Editor → Banco de dados**: *Mostrar ícones de entrada de chave primária*, *Mostrar ícones de relação e rollup* e *Layout do painel de campos* (Uma coluna, Duas colunas por linha, Duas colunas por coluna).

### 20.2 Vistas

- **Tabela**: linhas e colunas (como planilha). Arraste a borda para redimensionar colunas; a chave primária não pode ser oculta em Tabela, Lista e Calendário.
- **Lista**: uma entrada por linha, sem cabeçalho; uma vista nova mostra só a chave primária. Em **Campos**, mostre os demais.
- **Calendário**: por mês ou semana. Em **Layout**, escolha um campo de data, criado ou atualizado. Clique em **+** em um dia para criar entrada, arraste para mover datas, arraste as pontas para ajustar intervalos; **Sem data** lista as entradas sem data para arrastar a um dia. Navegue com anterior/próximo, Hoje e seletor de data (inclui número de semana ISO). O número de linhas visíveis por dia pode ser 3, 5, 10 ou todas.
- **Kanban**: colunas por grupo. Com campo select/multi-select, arrastar o cartão entre colunas muda a opção. O agrupamento é obrigatório. O **+** no fim da coluna cria cartão já na coluna.
- **Galeria**: grade de cartões para prévia visual. Clique abre detalhes ou o bloco vinculado.
- Em Calendário, Kanban e Galeria, ligue **Layout → Exibir nome do campo** para mostrar o nome dos campos ao lado dos valores.
- **Cores condicionais**: **Configurações da vista → Cores condicionais**; escolha campo, condição, cor e alvo (entrada inteira ou propriedade). Regras são avaliadas por campo (não combinam com AND); arraste para mudar a prioridade; a primeira regra que casa vence por propriedade.

### 20.3 Filtro, ordenação e agrupamento

**Filtro** (menu da vista → **Filtro → Adicionar filtro**)
- Texto/URL/e-mail/telefone: `=`, `≠`, contém, não contém, começa com, termina com, vazio, não vazio.
- Número: `=`, `≠`, `>`, `≥`, `<`, `≤`, vazio, não vazio.
- Data/Criado/Atualizado: `=`, depois de, a partir de, antes de, até, entre, vazio, não vazio.
- Select: `=`, `≠`, vazio, não vazio. Multi-select: contém, não contém, vazio, não vazio.
- Checkbox: verdadeiro/falso. Relação: contém, não contém, vazio, não vazio. Rollup: filtros por itens do banco relacionado.
- Várias condições: `AND` por padrão, alternável para `OR`, com grupos aninhados. O campo de número de linha não aceita filtro.
- **Filtro de contexto** (barra do bloco): fixa a condição *Contém qualquer item → Documento atual* usando um campo de relação. O documento atual precisa estar vinculado a uma entrada do banco final.

**Ordenação** (**Ordenar**): várias regras na ordem em que foram adicionadas; clique para alternar crescente/decrescente. Select/multi-select ordenam pela ordem das opções. Com a edição bloqueada, o ícone de ordenação aplica ordenação temporária (**Restaurar ordenação padrão** limpa).

**Agrupamento** (**Agrupar**): texto/select/multi-select/URL/e-mail/telefone/checkbox/relação/template agrupam por valor; números por faixa; datas por data relativa. Rollup, número de linha e localização não agrupam. Em Tabela, Lista e Galeria escolha **Nenhum** para remover; no Kanban não é possível remover.

### 20.4 Tipos de campo

| Campo | Uso | Notas |
|---|---|---|
| Texto | Títulos, descrições | `Shift+Enter` quebra linha; respeita a sintaxe Markdown inline |
| Número | Valores, quantidades | Formatos: número, porcentagem, moeda |
| Data | Prazos, aniversários | Com hora, intervalo, calendário gregoriano e lunar; aceita digitar `2027-11-22`, `2027/8/6`, `20271122` etc. |
| Select | Status, categoria | Opções com cor |
| Multi-select | Tags | Sufixo de template `_str` |
| URL / E-mail / Telefone | Contatos e links | Clique abre navegador, cliente de e-mail ou discador |
| Checkbox | Sim/não | |
| Chave primária (Bloco) | Conteúdo da entrada | Um por banco; vincula ou desvincula bloco; excluir o bloco exclui a entrada |
| Asset | Anexos, imagens | Arrastar arquivos, botão de upload; prévia em miniatura |
| Relação | Liga bancos | Uni ou bidirecional; escolha o banco alvo |
| Rollup | Estatísticas sobre relação | Soma, média, máx, mín, contagem etc. |
| Template | Valor calculado de campos da mesma entrada | Mesma sintaxe de modelos (`.action{.campo}`) |
| Criado em / Atualizado em | Automáticos | Não editáveis |
| Número de linha | Posição na vista | Não ordena, não filtra, não agrupa |
| Localização | Lugares e coordenadas | |

Referências de template: `.action{.campo}` (valor formatado), `.action{.campo_str}` (multi-select como texto), `.action{.campo_end}` (fim de data), `.action{.campo_created}` (criação do bloco da chave primária), `.action{.campo_raw}` (valor bruto), `.action{index . "entryCreated"}`, `.action{index . "entryUpdated"}`.

### 20.5 Recursos avançados

- **Cálculos de tabela**: clique na barra no rodapé da coluna e escolha o método (contagem total/não vazio/distinto, porcentagem vazio/não vazio, soma, média, mediana, mínimo, máximo, intervalo; checkbox marcado/desmarcado; data mais antiga/recente). **Template** permite fórmula própria com `.values`, `.strings`, `.raw`, `.count`, `.sum`, `.avg`, `.min`, `.max`, `.median`.
- **Visibilidade de campos no painel**: clique no nome do campo e escolha *Sempre mostrar*, *Ocultar quando vazio* ou *Sempre ocultar*.
- **Ícones de entrada**: entradas independentes aceitam ícone próprio; ao vincular a bloco o ícone é herdado quando não há ícone no bloco.
- **Modelos de entrada**: menu ao lado do botão de nova entrada → **Novo modelo** (tipo, ícone, chave primária, valores, local, modelo de conteúdo). Defina um padrão e escolha se abre após criar (não abrir, painel atual ou dividir à direita).
- **Banco espelho**: copiar e colar um bloco de banco cria um espelho; mudanças sincronizam entre os espelhos.
- **Relação e Rollup**: ligue dois bancos (ex.: Autores e Livros). Ative **Mostrar tabela relacionada** na configuração do campo para ver uma vista do banco relacionado nos detalhes. O seletor de relação oferece criar novo item com o modelo padrão ou com o texto digitado.
- **Copiar hiperlink do item**: gera `siyuan://` com `avItemID`, `avViewID`, `avGroupID`.
- **Atalhos configuráveis**: *Entrada anterior/próxima do banco* (**Configurações → Atalhos → Geral**); linhas e colunas: inserir acima/abaixo/esquerda/direita (a configurar), mover linha `Ctrl+Alt+T`/`B`, mover coluna `Ctrl+Alt+L`/`R`, excluir linha `Ctrl+-`, excluir coluna `Ctrl+Shift+-`.

---

## 21. Janelas, abas e navegação

### 21.1 Desktop

**Abas**
- Abrir: clique em um documento no painel (abre em nova aba). Fechar: `Ctrl+W`. Reabrir: `Ctrl+Shift+T`.
- Alternar: `Ctrl+Shift+[` / `Ctrl+Shift+]`; ir direto: `Ctrl+1..8`; última aba: `Ctrl+9`; próxima/anterior: `Ctrl+Tab` / `Ctrl+Shift+Tab`.
- Reordene arrastando. Mover documentos: ao arrastar do painel, segure `Shift` e solte nas zonas *Mesmo nível* ou *Documento filho* que aparecem na aba.
- **Seletor de abas** (switcher): atribua atalho em **Atalhos → Geral → Switcher**; `↑`/`↓` escolhem, `Enter` troca, `Esc` fecha.

**Divisão de tela**
- Arraste uma aba para a borda superior/inferior/esquerda/direita, ou use o menu de contexto da aba (Dividir e mover, Dividir à direita, Dividir abaixo, **Desdividir**, **Desdividir tudo**).
- Arraste a borda para redimensionar. Todas as abas sincronizam em tempo real quando o mesmo documento está aberto em várias abas.

**Várias janelas**
- Botão direito na aba → **Mover para nova janela**, ou arraste a aba para fora da janela. Abas podem ser transferidas entre janelas.
- **Layouts salvos**: *Layouts da janela principal* (**Salvar**, **Usar**, **Atualizar**) e *Layouts de nova janela* (salvos automaticamente; **Abrir/Alternar**, **Renomear**, **Excluir**). Use o botão **Salvar como layout de nova janela** ao lado de **Manter janela no topo**. Abas de notebooks criptografados não entram nos layouts.

**Navegação**
- Botões avançar/voltar na barra. **Documentos recentes**: `Ctrl+E` (aba de abertos, vistos e fechados; **Limpar** zera os três registros locais).
- Botão **Localizar** no topo do painel de documentos leva ao documento aberto.
- Na árvore de documentos: `Home`/`End`, `Shift+↑/↓`, `Ctrl+Clique` e `Shift+Clique` para seleção múltipla; `F2` renomeia; `Delete` exclui.
- **Configurações → Documento → Restaurar última posição de leitura**; por documento, use **Mais → Posição de abertura do documento**.

### 21.2 Celular

Toque no botão de abas para abrir a visão geral: trocar, voltar/avançar, criar documento, fechar uma aba ou todas pelo menu.

---

## 22. Atalhos de teclado

Os valores abaixo são os padrões (Windows/Linux; no macOS troque `Ctrl` por `⌘` e `Alt` por `⌥`). Personalize em **Configurações → Atalhos**: vários atalhos por ação, clique direito em um atalho (exceto o primeiro) para torná-lo principal. Uma tecla sozinha, ou com `Shift`, não pode ser atalho.

### 22.1 Geral

| Ação | Atalho |
|---|---|
| Menu principal | `Alt+\` |
| Paleta de comandos | `Alt+Shift+P` |
| Novo documento | `Ctrl+N` |
| Documentos recentes | `Ctrl+E` |
| Pesquisa global | `Ctrl+P` |
| Pesquisar / Substituir | `Ctrl+F` / `Ctrl+R` |
| Alternar modo de edição | `Ctrl+Shift+G` |
| Fechar aba / Reabrir | `Ctrl+W` / `Ctrl+Shift+T` |
| Enviar ao Agente | `Ctrl+Enter` |
| Painel Documentos / Outline / Marcadores / Tags | `Alt+1` / `Alt+2` / `Alt+3` / `Alt+4` |
| Diário / Inbox | `Alt+5` / `Alt+6` |
| Backlinks / Grafo do doc / Grafo global / Flashcards | `Alt+7` / `Alt+8` / `Alt+9` / `Alt+0` |
| Configurações | `Alt+P` |
| Zoom da interface: redefinir / aumentar / diminuir | `Ctrl+0` / `Ctrl+=` / `Ctrl+-` |
| Ocultar/mostrar janela | `Alt+M` |
| Bloquear tela | `Alt+N` |
| Menu de contexto | `Ctrl+/` |
| Focar breadcrumb | `Alt+Shift+B` |

A **paleta de comandos** (`Alt+Shift+P`) lista as ações do app. Alguns comandos não têm atalho padrão (dividir/desdividir abas, mostrar/ocultar docks, mover documento, localizar documento aberto, adicionar ao banco de dados, tamanho da fonte do editor): atribua em **Atalhos**.

### 22.2 Editor

| Ação | Atalho |
|---|---|
| Selecionar tudo (duplo = todo o carregado) | `Ctrl+A` |
| Desfazer / Refazer | `Ctrl+Z` / `Ctrl+Y` |
| Duplicar bloco | `Ctrl+D` |
| Copiar referência / embed / hiperlink de bloco | `Ctrl+Shift+C` / `Ctrl+Shift+E` / `Ctrl+Shift+H` |
| Atributos do bloco | `Ctrl+Alt+A` |
| Fazer cartão rápido | `Ctrl+Alt+F` |
| Renomear | `F2` |
| Atualizar editor | `F5` |
| Abrir local do arquivo | `Alt+A` |
| Outline / Backlinks / Grafo / Flashcards / Histórico | `Alt+O` / `Alt+B` / `Alt+G` / `Alt+F` / `Alt+H` |
| Tela cheia | `Alt+Y` |
| Alinhar esquerda / centro / direita | `Alt+L` / `Alt+C` / `Alt+R` |
| Alternar WYSIWYG e Prévia de exportação | `Ctrl+Alt+9` |
| Modo de seleção de blocos | `Esc` |
| Inserir bloco vazio antes / depois | `Ctrl+Shift+B` / `Ctrl+Shift+A` |
| Mover bloco para cima / baixo | `Ctrl+Shift+↑` / `Ctrl+Shift+↓` |
| Dobrar / expandir | `Ctrl+↑` / `Ctrl+↓` |
| Dobrar/expandir recursivamente | `Ctrl+Alt+↑` |
| Zoom in / Zoom out no bloco | `Alt+→` / `Alt+←` |
| Selecionar blocos em sequência | `Shift+Alt+↑/↓` |
| Selecionar vários blocos | `Shift+Clique` |
| Referência de bloco | `((`, `[[`, `Alt+[` |
| Embed de bloco | `{{` |
| Menu de funções / menu | `/` / `Ctrl+/` |
| Abrir referência/link/asset | `Alt+,` |
| Abrir em aba de fundo / à direita / abaixo | `Ctrl+Shift+.` / `Alt+.` / `Ctrl+Alt+.` |
| Pular para próximo / anterior / pai | `Ctrl+Shift+N` / `Ctrl+Shift+M` / `Ctrl+Shift+J` |
| Rolar uma tela | `PageUp` / `PageDown` (com `Alt` mantém o cursor) |

**Títulos**: parágrafo `Ctrl+Alt+0`; níveis 1 a 6 com `Ctrl+Alt+1` a `Ctrl+Alt+6`.

**Listas**: indentar `Tab`; recuar `Shift+Tab` ou `Backspace` no início; ciclo de estado de tarefa `Ctrl+Shift+L`; último filho `Alt+Enter`.

**Tabela** (`Ctrl+O`): `Tab`/`Shift+Tab` entre células, `Esc` termina edição, `Shift+Enter` quebra suave.

### 22.3 Teclas modificadoras com clique/arrasto

| Contexto | Ação |
|---|---|
| Ícone do bloco | Clique: menu; `Ctrl+Clique`: zoom in; `Alt+Clique`: dobrar/expandir; `Shift+Clique`: atributos; arrastar: mover; `Ctrl+arrastar`: duplicar; `Alt+arrastar`: gerar referência; `Shift+arrastar`: gerar embed |
| Lista (marcador/ícone do item) | Clique: menu; `Ctrl+Clique`: zoom; `Alt+Clique`: dobrar irmãos; `Shift+Clique`: atributos; clique no ícone de dobra: dobra nível atual; `Alt+Clique` no ícone de dobra: dobra sub-níveis |
| Referência de bloco / nó do grafo | Clique: abrir aba; `Ctrl+Clique`: aba de fundo (nó do grafo: prévia); `Alt+Clique`: direita; `Shift+Clique`: abaixo; `Shift+Hover`: ver todas as referências |
| Painel de documentos | Clique: abrir; `Ctrl+Clique`: seleção múltipla; `Shift+Clique`: intervalo; `Alt+Clique`: direita; `Ctrl+Shift+Clique`: abaixo; `Ctrl+Alt+Clique` ou botão do meio: nova aba; arrastar: gerar referência; `Alt+arrastar`: mover |
| Painel de tags | `Ctrl+Clique`: pesquisa múltipla |
| Lista de pesquisa | Clique: abrir; `Alt+Clique`: direita; `Alt+↓`: histórico |
| Assets locais / anotação de PDF | Clique: aba; `Ctrl+Clique`: abrir pasta; `Shift+Clique`: programa local |
| Embed | `Alt+Clique`: abrir à direita |
| Upload de assets | `Ctrl+C` → `Ctrl+V`: copiar como asset; arrastar: copiar e inserir; `Alt+arrastar`: link `file://` |

---

## 23. Aparência: temas, ícones, snippets, widgets e plugins

### 23.1 Tema

**Snippets de código** (CSS e JS)
1. Abra **Configurações → Aparência → Snippet de código → Configurações**.
2. Escolha a aba **CSS** ou **JS**, clique em **+**, dê um título e escreva o código. Exemplo de CSS:

```css
html[data-light-theme="daylight"][data-theme-mode="light"] {
    --b3-theme-primary: red;
}
html[data-dark-theme="midnight"][data-theme-mode="dark"] {
    --b3-theme-primary: blue;
}
```

3. Ative o snippet (cada um tem interruptor; há interruptores globais de CSS e JS no topo) e clique em **Confirmar**.
4. JS executa ao iniciar o app. Desativar um snippet JS não desfaz o que ele já fez: desative e recarregue a interface. Há busca por nome/conteúdo.

**Pacote de tema**
- **Mercado**: **Configurações → Mercado → Tema** → instalar/atualizar.
- **Manual**: descompacte o tema, **Configurações → Aparência → Tema → Abrir pasta de temas**, copie para lá e, após reiniciar, selecione em **Aparência → Tema**.
- **Desenvolver**: crie uma pasta (ex.: `alice`) em `data/themes/` com `theme.css` e `theme.json` (exemplo: repositório `siyuan-note/theme-sample`). Use as ferramentas do desenvolvedor para localizar estilos; **Configurações → App → Manutenção → Atualizar interface** força recarga.
- Filtros do mercado: ocultar pacotes que exigem versão mais nova do app e pacotes incompatíveis com a plataforma; ordenar por data de lançamento.

### 23.2 Ícones

- **Mercado**: **Configurações → Mercado → Ícone**.
- **Manual**: **Configurações → Aparência → Ícone → Abrir pasta de ícones**, copie o pacote, reinicie e selecione.
- **Desenvolver**: pasta com `icon.js` e `icon.json` (exemplo: `siyuan-note/icon-sample`).

### 23.3 Widgets

Widgets são pequenas ferramentas web embutidas no documento (iframe), servidas pelo kernel e capazes de usar APIs.
1. Instale pelo mercado de widgets (ficam em `workspace/data/widgets/`).
2. No editor, digite `/`, busque o widget e selecione.
3. Redimensione pelas alças das bordas.

### 23.4 Plugins

Plugins estendem menus, painéis, interações do editor e podem fornecer blocos customizados.
1. Instale pelo mercado (**Configurações → Mercado**). Ficam em `workspace/data/plugins/`.
2. Ative/desative em **Mercado → Baixados → Plugin**.
3. Se um plugin exige versão mais nova do SiYuan, o mercado mostra a versão necessária e o plugin não carrega naquele dispositivo.
4. Em **Atualizações**, ative **Ignorar Atualizar tudo** para um pacote específico.
5. Plugins com acesso a segredos podem ler valores em texto: instale apenas de fontes confiáveis.

Para publicar no mercado (tema, ícone, modelo, widget ou plugin), siga o repositório `siyuan-note/bazaar`. Para desenvolver extensões, veja a página *Extension development* do guia e a API de plugins (`siyuan-note/petal`).

---

## 24. Inteligência artificial

O SiYuan oferece **edição por IA**, **agente de IA**, **busca semântica**, **serviço MCP**, **modelo de decisão** e **memória de longo prazo**. Texto de documentos, imagens e consultas podem ser enviados ao provedor configurado e gerar custos. Guarde bem as chaves de API e revise as alterações antes de aplicá-las.

### 24.1 Configuração básica

1. **Configurações → Inteligência artificial → Provedor de API**: ative um provedor e ao menos um modelo. Em provedores oficiais a URL base é somente leitura; agregadores, serviços locais e provedores personalizados permitem editar o endereço.
2. Conta ChatGPT: abra a configuração do provedor e selecione/salve uma conta para o workspace neste dispositivo. Credenciais ficam no dispositivo e não entram em exportações.
3. Escolha os modelos usados por **Editor**, **Agente**, **Geração de imagem**, **OCR** e **Memória de longo prazo** nas respectivas seções.

### 24.2 Edição por IA

1. Selecione texto e escolha **Edição por IA** na barra de seleção, ou use `/` → *AI writing*, ou o menu do bloco.
2. Digite uma instrução pontual no campo superior e clique em **Usar** (`Enter` executa, `Shift+Enter` quebra linha). Para reutilizar, escolha **Ação personalizada...** e salve.
3. Use ações comuns: continuar, resumir, traduzir, polir.
4. Copie o resultado, insira após a fonte, tente de novo ou pare a geração. Trocar modelo ou esforço de raciocínio no painel regenera a tarefa atual.
5. Arraste o cabeçalho para mover o painel, arraste o canto para redimensionar, dê duplo clique no cabeçalho para restaurar. Use **Continuar no chat do agente** para refinar o resultado.

### 24.3 Agente de IA

O agente usa o contexto do editor e ferramentas (internas, skills, MCP, plugins) para pesquisar, ler, organizar, criar e modificar conteúdo. Pede confirmação antes de alterar dados.

1. Configure o modelo em **Configurações → Inteligência artificial → Agente** (modelo com chamadas de ferramenta confiáveis e contexto grande).
2. Abra o **Agente** no dock direito (desktop) ou no menu principal (celular).
3. Dê contexto: arraste blocos para o campo, digite `[[` e busque blocos, selecione blocos e use **Adicionar ao chat do agente**, ou selecione texto e use **Citar no chat do agente**.
4. Envie com `Ctrl+Enter` (configurável). O botão de parar interrompe a tarefa (não desfaz ações concluídas).
5. Enquanto a sessão local roda, você pode enfileirar mensagens (revise e cancele na fila). Fila vive só na memória do frontend.
6. **Frases rápidas**: compartilhadas com a edição por IA; `{{input}}` representa o rascunho.
7. **Instruções personalizadas**: **Agente → Instruções personalizadas** (arquivo `data/storage/ai/AGENTS.md`, até 32 KiB, sincroniza com o workspace).
8. **Confirmações**: aprove, rejeite ou use **Permitir na sessão** para operações comuns (capacidades marcadas como exigir confirmação e mudanças em snippets continuam exigindo aprovação).
9. **Sessões**: criar, buscar, alternar, renomear, excluir; edite e reenvie mensagens ou regenere respostas (isso não desfaz ações já executadas: use snapshots).
10. **Modelos e esforço de raciocínio**: controles abaixo do campo. O controle de uso de contexto mostra a porcentagem e tenta compactar quando o limite se aproxima.
11. **Skills**: pastas com `SKILL.md` em `workspace/data/storage/ai/agent/skills/` (também skills somente leitura de `~/.agents/skills/`). Digite `/` para buscar skills. Peça ao agente para listar, criar, atualizar, renomear, remover ou instalar skills (`owner/repo`, URL do GitHub, `SKILL.md` bruto ou ZIP; limite de 10 MB). Instale apenas de fontes confiáveis.
12. **Serviços MCP externos**: **Configurações → Inteligência artificial → Serviço MCP do agente** (stdio ou HTTP; comandos, argumentos, variáveis de ambiente, URL, cabeçalhos, tempo limite). As ferramentas carregam sob demanda.
13. **Busca e leitura na web**: **Configurações → Inteligência artificial → Busca e leitura na web**. Padrão: busca Exa e leitura direta. DeepSeek exige chave própria. Falhas não trocam de provedor automaticamente.
14. **Imagens**: o agente analisa imagens dos documentos (conforme o modelo); para gerar imagens configure um modelo de saída de imagem em **Geração de imagem**.
15. **Notificações**: confirmações pendentes e respostas prontas podem gerar notificações do sistema quando o app perde o foco (no Windows, clicar na notificação restaura a janela e destaca o cartão).
16. **Proteção contra repetição**: chamadas repetidas com o mesmo resultado levam o modelo a mudar de estratégia (3 repetições) e interrompem o uso de ferramentas (5).

### 24.4 Busca semântica

1. **Configurações → Inteligência artificial → Modelo de embedding**: ative, informe URL base, chave, modelo, dimensão do vetor (0 = padrão do modelo) e tempo limite. Use **Testar conexão**.
2. (Opcional) **Modelo de rerank** para reordenar candidatos.
3. Os vetores são gerados em segundo plano; acompanhe indexados/pendentes/falhos/ignorados. Use **Tentar novamente** para falhas e **Reconstruir índice de embedding** após mudar modelo, dimensão ou regras (gera custo).
4. Em `Ctrl+P`, escolha **Busca semântica** como método e descreva o conteúdo em linguagem natural.
5. Excluir documentos do embedding: `workspace/data/.siyuan/embeddingignore` (gitignore). Não disponível para notebooks criptografados. Blocos com menos de 7 bytes ou mais de 12000 bytes não são vetorizados.

### 24.5 Serviço MCP (clientes externos acessando o SiYuan)

- Endpoint `http://127.0.0.1:6806/mcp` (Streamable HTTP). Cabeçalho `Authorization: Token {Token de API}` (token em **Configurações → Autenticação → Login e tokens → Token de API**).

```json
{
  "mcpServers": {
    "siyuan": {
      "url": "http://127.0.0.1:6806/mcp",
      "headers": { "Authorization": "Token {Seu Token de API}" }
    }
  }
}
```

- Ferramentas cobrem pesquisa, documentos, blocos, notebooks, bancos de dados, assets, histórico, importação/exportação e sincronização. O token é acesso de administrador: conecte só clientes confiáveis. O modo somente leitura rejeita POST/DELETE.
- **OAuth** (**Configurações → Inteligência artificial → MCP**): desligado por padrão; exige senha de bloqueio ou OIDC e uma origem HTTPS pública. Registre o cliente com a URL de retorno exata; o segredo aparece uma vez. Tokens de acesso expiram em 1 hora; refresh tokens duram até 30 dias.

### 24.6 Modelo de decisão

**Configurações → Inteligência artificial → Modelo de decisão**: ligue o interruptor global e configure um provedor (TypeSafe System One/Jev ou OpenAI Decisions API) com endpoint, chave, modelo e tempo limite (padrão 30 s). Serve para classificação, filtro e pontuação repetitivos com critérios explícitos (lotes de 1 a 32 itens). **Salvar** guarda; **Salvar e usar** também seleciona. O **teste de conexão** usa uma amostra fixa, sem ler notas. Não substitui o chat.

### 24.7 Memória de longo prazo

1. Com provedor e modelo configurados, abra **Configurações → Inteligência artificial → Memória de longo prazo** e ligue o interruptor (desligado por padrão).
2. Escolha um modelo de processamento dedicado e o esforço de raciocínio.
3. **Gerenciar → Resumo da memória**: digite fatos ou preferências (com suas condições) e clique em **Organizar com modelo** (ou `Enter`).
4. Para esquecer algo, envie um pedido direto e separado (ex.: “Esqueça minha preferência por começar relatórios com conclusões”). Backups antigos podem reter o texto original.
5. Desligar o interruptor para o uso e a manutenção automática sem apagar registros.

### 24.8 Segredos e variáveis

**Configurações → Segredos e variáveis** guarda valores reutilizáveis para skills, serviços MCP, ferramentas do agente e plugins.

- **Segredo**: dado sensível (senha, token); criptografado em disco e não entra em conversas de IA; exige **Hosts permitidos** (nomes exatos, sem esquema/porta, separados por vírgula, espaço ou ponto e vírgula).
- **Variável**: dado não sensível (endereços, nomes), em texto simples, pode entrar em conversas.
- Nomes: letras ASCII, dígitos e `_`, sem começar por dígito. Referência: `$NOME`, `${NOME}`, `{{secrets.NOME}}`, `{{vars.NOME}}`.

```json
{
  "Authorization": "Bearer {{secrets.API_TOKEN}}",
  "X-Workspace": "{{vars.WORKSPACE}}"
}
```

---

## 25. Histórico de dados, snapshots e backup

Abra com o botão **Histórico de dados** na barra superior ou `Alt+H`.

### 25.1 Histórico de arquivos

- Gerado a cada 10 minutos para arquivos atualizados (intervalo em **Configurações → Documento → Gerenciamento de arquivos → Intervalo de geração de histórico**; sufixo `-update`).
- Também gerado em: sobrescrita por sincronização (`-sync`), exclusão de notebooks/documentos/assets (`-delete`), limpeza de assets (`-clean`), otimizar tipografia (`-format`), substituir na pesquisa (`-replace`), arrastar item no outline (`-outline`).
- **Reverter**: na aba **Histórico de arquivos**, use o botão de reverter ao lado do registro (veja a prévia antes) e confirme (sobrescreve o arquivo atual). Se não aparecer nada, use **Reconstruir índice do histórico**.
- Retenção padrão: 30 dias (**Dias de retenção do histórico**). Para limpar tudo: **Excluir todo o histórico → Limpar**.
- A pasta `workspace/history/` espelha os caminhos de `data`. A cópia manual exige SiYuan fechado e backup completo antes.

### 25.2 Snapshots de dados

1. **Inicialize a chave do repositório de dados** (**Configurações → Conta e sincronização**): *Importar chave* (de outro dispositivo), *Gerar chave automaticamente* (uma vez, num dispositivo) ou *Gerar chave por frase-senha* (mesma frase em todos). Todos os dispositivos precisam da mesma chave.
2. **Criar snapshot**: aba **Snapshot de dados** → **Criar snapshot** → preencha o memorando. Use **Verificação completa de conteúdo** se um programa externo alterou arquivos preservando tamanho e data.
3. **Navegar**: lista local e da nuvem lado a lado; busque por nome de arquivo ou ID (7 a 40 caracteres hexadecimais). Selecione dois snapshots locais para comparar.
4. **Reverter**: botão de reverter no registro, confirme. Substitui todos os dados atuais pelos do snapshot (a sincronização fica pausada; um backup anterior é mantido).
5. **Limpeza**: automática conforme **Limpeza do repositório local** (padrão 180 dias e 2 snapshots por dia); manual por **Limpeza do repositório de dados local** (apaga todos os snapshots não referenciados). Para S3/WebDAV/sistema de arquivos há **Limpar armazenamento na nuvem**.
6. **Ignorar arquivos** na sincronização/snapshots: `workspace/data/.siyuan/syncignore` (caminhos relativos a `data`, curingas aceitos).
7. **Snapshots de plugins**: **Snapshot de dados → Snapshots de plugins**.
8. Links simbólicos e arquivos ocultos não entram em snapshots.

### 25.3 Backup na nuvem

1. Com a chave inicializada, abra **Histórico de dados → Snapshot de dados**.
2. No painel local, **Marcar snapshot** e informe uma tag.
3. Em **Snapshots marcados**, clique em **Enviar**.
4. Veja o backup no painel da nuvem. Para restaurar, baixe o snapshot e **reverta**.
5. A nuvem guarda até 12 snapshots; snapshots marcados e enviados não são limpos. Remova tags em lote com **Gerenciar em lote**.
6. Diferença: **sincronização** mantém dispositivos consistentes; **backup** é um snapshot guardado manualmente para recuperação.

---

## 26. Sincronização e serviços em nuvem

### 26.1 Sincronização de dados

Sincroniza `workspace/data/` (documentos, assets, ícones, temas, plugins, snippets, modelos, widgets).

1. Inicialize a chave do repositório (seção 25.2).
2. **Configurações → Conta e sincronização**: escolha o provedor de armazenamento, configure o destino e ative **Ativar sincronização na nuvem** (o assistente é aberto pelo botão de sincronização).
3. **Modos**: *Automático* (sincroniza ao iniciar, ao sair e após os dados pararem de mudar, padrão 30 s), *Manual* (uma vez ao iniciar e ao sair; o resto é manual) e *Totalmente manual* (sem sincronização ao iniciar/sair; você controla momento e direção).
4. Clique no ícone de sincronização para ver arquivo atual, bytes, velocidade e tempo restante; **Cancelar** interrompe.
5. **Downloads de assets**: *Baixar tudo* (padrão) ou *Baixar sob demanda* (por dispositivo). Antes de trocar o destino, redefinir o repositório ou abrir o workspace em versão antiga, volte para *Baixar tudo*.
6. Ao mudar provedor/endpoint/diretório, o SiYuan salva e cria um snapshot completo. Se a nova origem não está vazia, o merge automático para: revise contagens e escolha **enviar dos dados locais** ou **restaurar da origem** (nenhuma direção vem pré-selecionada).
7. **Limpar configuração** no diálogo do provedor remove endereço e credenciais sem apagar dados locais ou da nuvem.
8. Pré-requisitos: relógio dos dispositivos coerente (erro menor que 1 minuto) e rede estável. Para muitos dados, exporte um ZIP de dados e importe no novo dispositivo antes de configurar a sincronização.
9. Sincronização por discos de terceiros (Dropbox, OneDrive etc.) **não é suportada** e pode corromper dados.
10. Documentos de formato mais novo não suportado sincronizam, mas aparecem esmaecidos e não são indexáveis até você atualizar o app.

### 26.2 Armazenamento de terceiros

Em **Configurações → Conta e sincronização → Sincronização → Provedor de armazenamento em nuvem**:

| Opção | Indicada para |
|---|---|
| Armazenamento de objetos compatível com S3 (Qiniu, Alibaba OSS, Cloudflare R2 etc.) | Grande volume e velocidade (**preferencial**) |
| WebDAV (ex.: InfiniCLOUD) | Pouco volume, serviço já existente (use `https://` e verificação TLS; Nutstore não é suportado) |
| Sistema de arquivos local | NAS local ou mídia removível (não disponível no celular) |

Preencha o formulário, clique em **Testar conexão** (não salva) e depois em **Salvar**. Digitar não salva. Não ative CDN. Os dados continuam com criptografia ponta a ponta.

### 26.3 Serviços oficiais de nuvem e privilégios de assinante

- **Armazenamento**: 8 GB para dados de sincronização, backup e assets (uso em **Configurações → Conta e sincronização**).
- **Criptografia ponta a ponta** (AES-GCM): a chave fica só no dispositivo. Se perder a chave, ninguém consegue recuperar os dados da nuvem.
- **Limites**: até 12 snapshots, até 7 diretórios de sincronização na nuvem, snapshots não referenciados com mais de 30 dias são limpos (os mais recentes de cada sincronização e os marcados não). Após expirar a assinatura, a nuvem é apagada (dados locais ficam).
- **Hospedagem de assets** (seção 14.2): não use os links externos em outras plataformas; não envie conteúdo ilegal.

---

## 27. Caixa de entrada (Inbox) e Atalho rápido (Shorthand)

**Inbox na nuvem** (assinatura): coleta dados externos na nuvem e os envia a um notebook pelo painel Inbox (`Alt+6`).
- API: `POST https://liuyun.io/apis/siyuan/inbox/addCloudShorthand`, corpo `{"title": "...", "content": "... Markdown ..."}`, cabeçalho `Authorization: token {Seu Token}` (token em LiuYun → Configurações → Conta). Limite: 128 inserções por 24 horas.

**Atalho rápido (celular, local, gratuito)**
1. Compartilhe texto/link para o SiYuan pelo menu do sistema, ou use o atalho na tela inicial.
2. O SiYuan verifica a pasta local a cada 7 segundos e importa para o destino.
3. **Configurações → Documento → Novo documento → Caminho de salvamento padrão do atalho rápido**: escolha o notebook e o caminho. Sem modelo de caminho, cada atalho vira um documento com a data-hora; com modelo (Go template, ex.: `/shorthand/{{now | date "20060102150405"}}`) os atalhos são anexados ao documento.

---

## 28. Notebook criptografado e segurança

### 28.1 Notebook criptografado

Protege documentos, assets, nomes de arquivos, definições de banco e índices dedicados **em disco**. A senha mestra **não pode ser recuperada**.

1. **Configurações → Autenticação → Notebook criptografado**: ative, defina e confirme a senha mestra (mínimo recomendado de 12 caracteres com maiúsculas, minúsculas, dígitos e símbolos) e aceite o aviso de risco.
2. **Exporte imediatamente o backup de chaves** e guarde uma cópia independente fora do workspace. A recuperação normalmente exige o backup de chaves **e** a senha mestra.
3. Crie: desktop **Documentos → Mais → Novo notebook criptografado**; celular **Barra lateral direita → Criar → Novo notebook criptografado**.
4. **Desbloquear**: clique no notebook fechado e informe a senha (cada notebook é desbloqueado separadamente). **Bloquear**: feche o notebook. Após reiniciar, todos voltam bloqueados.
5. **Bloqueio automático** por inatividade: **Autenticação → Notebook criptografado** (0 desativa).
6. Todos os notebooks criptografados compartilham uma senha mestra, mas cada um tem chave de dados própria. Feche todos antes de trocar a senha.
7. Limitações: não participam de OCR, busca semântica, publicação, CLI de um disparo e layouts de janelas. Enquanto desbloqueado, plugins, APIs, MCP e agentes autorizados leem o conteúdo. Metadados (nome do notebook, estrutura, tamanhos, datas) podem permanecer visíveis.

### 28.2 Segurança dos dados

- Notebooks comuns guardam documentos e assets em **texto simples** no disco local.
- A sincronização na nuvem usa criptografia ponta a ponta nos snapshots. A chave do repositório fica em `workspace/conf/conf.json` em Base64 (Base64 não é criptografia: proteja o dispositivo e o workspace).
- Recomenda-se a regra **3-2-1** de backup (3 cópias, 2 mídias, 1 externa).
- WebDAV de terceiros depende de servidor confiável e conexão segura; HTTP puro não autentica o servidor.
- O modelo de ameaça assume o sistema operacional local como totalmente confiável.

---

## 29. Uso em navegador, rede, Docker, publicação e kernel remoto

### 29.1 Usar no navegador e na rede local

1. No mesmo computador: **Configurações → Autenticação → Servidor → Usar no navegador → Abrir navegador** com o app em execução.
2. Outro dispositivo na LAN: configure a senha de bloqueio ou OIDC, ative **Serviço de rede**, reabra o SiYuan, use o IP do computador com a porta exibida e libere a porta no firewall.
3. Para acesso público: hospede seu próprio servidor SiYuan (recomendado) ou use túnel de rede (instável, não recomendado).

### 29.2 Docker

```bash
read -r -s -p "Senha de bloqueio: " SIYUAN_ACCESS_AUTH_CODE
export SIYUAN_ACCESS_AUTH_CODE
docker run -d \
  -v /siyuan/workspace:/siyuan/workspace \
  -p 6806:6806 \
  -e SIYUAN_ACCESS_AUTH_CODE -e PUID=1000 -e PGID=1000 \
  b3log/siyuan serve --workspace=/siyuan/workspace
```

- Inclua `serve` explicitamente ao passar parâmetros. Um workspace novo recusa iniciar sem senha ou OIDC válido.
- Publicação: acrescente `-p 6808:6808`. Variáveis: `PUID`, `PGID`, `SIYUAN_WORKSPACE_PATH`, `SIYUAN_ACCESS_AUTH_CODE`, `SIYUAN_ACCESS_AUTH_CODE_BYPASS=true`, `SIYUAN_LANG` (ex.: `pt-BR`), `TZ`.
- Atrás de proxy (NGINX): configure WebSocket em `/ws`, preserve `Host` com `$http_host` e defina `X-Forwarded-For $remote_addr` em ambos os locais. Não use reescrita de URL.
- Limitações: sem exportação para PDF e Word, apps móveis não se conectam (o desktop se conecta em modo remoto).
- Kubernetes (chart comunitário HelmForge), Unraid (Container Path `/siyuan/workspace`, `PUID=1000`, `--accessAuthCode=...`) e TrueNAS (YAML com `SIYUAN_ACCESS_AUTH_CODE`) seguem o README do projeto. Nunca escale réplicas sobre o mesmo workspace.

### 29.3 Serviço de publicação (somente leitura)

1. **Configurações → Publicar**: defina a **porta do serviço** (padrão 6808; use porta fixa, não 0) e ligue o interruptor.
2. (Opcional) Ative **Autenticação básica** e cadastre contas de autenticação.
3. **Controle de acesso** por notebook ou documento (painel de documentos → **Mais → Controle de acesso de publicação**): Público, Protegido (com senha), Oculto (acessível por link), Privado (oculto e com senha) e Proibido (não publicado). Documentos herdam regras do pai e do notebook. Notebooks criptografados não são publicados.
4. Aviso: com a publicação ligada, visitantes veem todo o workspace por padrão, a menos que haja restrições.

### 29.4 Conectar a um kernel remoto

1. Desktop: menu do workspace → **Workspaces → Conectar ao kernel remoto...**, informe o endereço **HTTPS** (sem caminho, consulta ou credenciais) e conecte. Informe a senha de bloqueio e, se quiser, lembre o login.
2. Linha de comando (app totalmente fechado): `--remote=https://host[:porta]`.
3. Requisitos: HTTPS com certificado confiável e **versão do cliente igual à do kernel**.
4. Extensões remotas (plugins e aparência) ficam desativadas; marque **Confiar e carregar plugins e aparência remotos** apenas para servidores confiáveis. Embeds HTML remotos não estão disponíveis; scripts em embeds ficam desativados.

### 29.5 Proxy de rede

**Configurações → App → Geral → Proxy de rede**: esquema (Conexão direta, Usar proxy do sistema, HTTP, HTTPS, SOCKS5), host (`IP` ou `usuario:senha@IP`) e porta. Vale sem reiniciar para sincronização/backup, verificação de atualizações e chamadas de IA.

---

## 30. Autenticação: senha de bloqueio, token de API e OIDC

- **Senha de bloqueio**: **Configurações → Autenticação → Login e tokens → Senha de bloqueio**. Vazia desativa o login por senha, mas acesso não local exige senha ou OIDC. Bloqueie a tela com `Alt+N`. No Windows e macOS há **Seguir bloqueio do sistema**.
- **Papel de parede de bloqueio**: envie uma imagem JPEG, PNG ou WebP (até 10 MiB e 16 megapixels) ou escolha em **Integrado**; **Redefinir** restaura. Vale só para o workspace atual e não sincroniza.
- **Token de API**: em **Login e tokens → Token de API**; usado por extensão de navegador, MCP e API.
- **OIDC**: **Configurações → Autenticação → Login OIDC**. Provedores: Custom, Google, Microsoft, GitHub. Registre o aplicativo no provedor, informe ID e segredo do cliente, e as URLs de retorno exatas: local `http(s)://127.0.0.1:<porta>/api/system/oidc/callback`; navegador remoto, URL HTTPS pública terminando em `/api/system/oidc/callback`; celular `siyuan:/oidc-callback` (Google não aceita essa forma). Escopos padrão `openid profile email`. **Qualquer identidade aceita recebe acesso de administrador**: restrinja por regras de claims (`SIYUAN_OIDC_CLAIM_RULES`). Mantenha uma senha de bloqueio ou acesso local para não se trancar.
- Variáveis OIDC no Docker: `SIYUAN_OIDC_ENABLED`, `SIYUAN_OIDC_PROVIDER`, `SIYUAN_OIDC_CLIENT_ID`, `SIYUAN_OIDC_CLIENT_SECRET`, `SIYUAN_OIDC_ISSUER_URL`, `SIYUAN_OIDC_SCOPES`, `SIYUAN_OIDC_REDIRECT_URL`, `SIYUAN_OIDC_ALLOW_ALL`, `SIYUAN_OIDC_CLAIM_RULES`.

---

## 31. Linha de comando (CLI), API e parâmetros do kernel

### 31.1 CLI integrada

A CLI acessa o workspace diretamente, sem iniciar servidor. Binário: `<instalação>\resources\kernel\SiYuan-Kernel`, chamado como `siyuan`. No Windows o instalador já inclui o diretório no `PATH` (abra um terminal novo e rode `siyuan --help`; confirme com `Get-Command siyuan -All` ou `where.exe siyuan`).

```text
siyuan [flags globais] <comando> [argumentos]
```

Flags globais: `--workspace`/`-w` (padrão `SIYUAN_WORKSPACE_PATH`, senão `~/SiYuan`), `--format`/`-f` (`table` ou `json`), `--dry-run`, `--log-level`/`-v` (`off`, `trace`, `debug`, `info`, `warn`, `error`, `fatal`). Em scripts, sempre informe `--workspace`.

Localizadores: `--id` (ID do bloco), `--hpath` (caminho legível `/pasta/doc`), `--parent` (ponto de inserção).

Comandos (use `siyuan <comando> --help`):

| Categoria | Comandos |
|---|---|
| Workspace | `workspace list`, `workspace info` |
| Notebook | `notebook list/create/remove/rename/open/close/set-icon/random-icon` |
| Documento | `document list/create/get/remove/rename/duplicate/info/search/move` |
| Bloco | `block get/children/breadcrumb/dom/kramdown/stat/insert/append/prepend/update/delete/move/batch-get/batch-kramdown` |
| Outline | `outline get` |
| Pesquisa | `search "termo"` (filtros `--notebook`, `--path`, `--type`, `--subtype`, `--method`, `--order-by`, `--page`, `--page-size`, `--group-by`, `--asset`, `--ext`, `--get-asset`) |
| SQL | `sql "SELECT ..." --limit 50` (somente leitura) |
| Sincronização | `sync push/pull/status` |
| Exportar | `export md/html/preview/docx/sy/md-zip/data` |
| Importar | `import md/sy/data` |
| Inbox | `inbox list/get/convert` |
| Histórico | `history list/search/get/rollback/clear` |
| Snapshots | `repo list/create/tag/untag/checkout/diff/search/purge`, `repo file get/rollback/open/export` |
| Referências | `ref backlinks/mentions/refresh` |
| Tags | `tag list/remove/rename` |
| Atributos | `attr get/set/batch-get` |
| Assets | `asset upload/unused/clean/stat` |
| Marcadores | `bookmark list/labels/remove/rename` |
| Banco de dados | `database search/get/render/keys/key add/key remove/unused/clean/item add/item remove/item update` |
| Nota diária | `dailynote create/append` |
| Servidor | `serve` (inicia o kernel HTTP) |
| Modelos | `template` |
| Arquivos | `file` |
| Sistema | `system` |

Exemplos:

```powershell
siyuan notebook list -w "$env:USERPROFILE\SiYuan"
siyuan search "palavra" -w "$env:USERPROFILE\SiYuan" -f json
siyuan export md --id <id-do-bloco> -w "$env:USERPROFILE\SiYuan"
siyuan repo create --memo "antes de atualizar" -w "$env:USERPROFILE\SiYuan"
```

Cuidados: antes de operações em lote, crie um snapshot (`repo create`) ou exporte um backup; use `--dry-run` quando houver; a CLI não opera notebooks criptografados e `export data` é recusado se houver algum (use **Configurações → App → Dados → Exportar dados**).

### 31.2 Parâmetros do kernel (`serve`)

| Parâmetro | Função |
|---|---|
| `--workspace` | Pasta do workspace (senão `SIYUAN_WORKSPACE_PATH`, último registrado, ou padrão: `%USERPROFILE%\SiYuan` no Windows) |
| `--wd` | Diretório de recursos do programa (automático) |
| `--readonly=true` | Modo somente leitura (bloqueia escritas) |
| `--accessAuthCode` | Senha de bloqueio do navegador |
| `--ssl=true` | Servir em `https`/`wss` |
| `--lang` | Idioma (`ar, de, en, es, fr, he, hi, id, it, ja, ko, nl, pl, pt-BR, ru, sk, sr, th, tr, uk, zh-CN, zh-TW`) |
| `--mode` | `dev` ou `prod` (padrão) |
| `--port` | Porta (aleatória no desktop; 6806 no Docker/celular) |
| `--fixed-port=false` | Desativa o proxy extra na 6806 |
| `--home-dir` | Diretório base para configuração e padrões |

Para iniciar um workspace específico no desktop, crie um atalho e acrescente `--workspace="C:\caminho\workspace"` (e opcionalmente `--port=12345`) ao destino.

### 31.3 API do kernel

A API HTTP do kernel está documentada em `docs/API.md` do repositório. Autentique com `Authorization: Token {Token de API}`. Exemplo mínimo: `POST /api/notebook/lsNotebooks`.

---

## 32. Aplicativo móvel

- Disponível para Android, iOS e HarmonyOS (lojas oficiais e APK em https://b3log.org/siyuan/en/download.html).
- **Navegação**: deslize para a direita no editor para abrir a barra lateral esquerda e para a esquerda para a direita. Reordene em **Configurações → Aparência → Layout esquerdo e direito**.
- Folhas inferiores abrem em meia tela; arraste a alça para cima para tela cheia e para baixo para fechar; `Voltar` e toque fora também fecham. Folhas editam memorandos inline, fórmulas inline e código-fonte de blocos renderizados.
- Mercado: algumas versões de loja não têm; alternativa: ative **Autenticação → Serviço de rede** e acesse por um navegador de desktop.
- Importante: desinstalar o app apaga os dados locais (sincronize e faça backup antes). Saia por **Mais → Sair do aplicativo** (deslizar o app fecha sem sincronizar). No iOS, trocar de app interrompe a conexão: reconecte pelo aviso. Mantenha a tela ligada durante a sincronização.
- **Notificações de manutenção em segundo plano (Android)**: política de bateria “Sem restrições”, notificações ligadas e arquivo `android-notification-texts.txt` em `workspace/data/assets/` (uma linha por texto) sincronizado ao celular; o app emite uma notificação a cada 45 s.
- **Atalho rápido (Shorthand)**: seção 27.

---

## 33. Editor Markdown independente

Abre arquivos `.md` / `.markdown` (UTF-8) em janela própria, sem abrir workspace nem iniciar kernel local.

1. **Abrir** (desktop): inicie o SiYuan com `--markdown` (documento em branco) ou `--markdown="caminho\arquivo.md"`. Após instalar o pacote com associação de arquivos, use *Abrir com → SiYuan* no sistema. No celular, escolha SiYuan em *Abrir com*.
2. **Menu Mais**: Abrir, Salvar, Salvar como, Pesquisar/Substituir, **Modo de edição** (renderização instantânea, WYSIWYG ou vista dividida), Aparência (modo, tamanho e fontes, com configuração independente ou herdada de um workspace), recuperação e autorização de recursos.
3. Painel de arquivos (árvore de pastas com `.md`/`.markdown`) e **outline** (`Alt+2`; indisponível na vista de código-fonte).
4. Atalhos: Nova janela `Ctrl+N`, Abrir `Ctrl+O`, Salvar `Ctrl+S`, Salvar como `Ctrl+Shift+S`, WYSIWYG `Ctrl+Alt+7`, Renderização instantânea `Ctrl+Alt+8`, Vista dividida `Ctrl+Alt+9`, Pesquisar `Ctrl+F`, Ferramentas do desenvolvedor `Ctrl+Shift+I`.
5. Não importa o arquivo para o notebook, não converte para `.sy` e não entra na busca, referências nem sincronização. Para editar um recurso Markdown local de um documento: **Abrir → Abrir no editor Markdown integrado**.

---

## 34. Estatísticas, workspace, desempenho, manutenção e FAQ

### 34.1 Estatísticas de conteúdo

- A barra de status mostra caracteres e palavras do documento; quando há outros elementos, também links, imagens, referências e blocos.
- Ao selecionar texto ou vários blocos, a barra passa a mostrar o recorte; ao limpar, volta ao total.
- Estatísticas completas: botão **⋮** ao lado do título do documento.
- Definições: caracteres (Unicode contados, sem espaços), palavras (cada caractere chinês = 1; cada sequência de letras = 1), links, imagens, refs, blocos.

### 34.2 Workspace

- Contém dados, histórico, configuração e arquivos de execução. Workspaces são isolados e **um workspace só pode ser servido por um processo de kernel**.
- **Trocar de workspace** (desktop): menu à esquerda da barra superior. No celular: **Mais → Configurações → App → Workspaces**.
- **Renomear**: o nome vem da pasta. Saia pelo menu **Sair do aplicativo**, espere o kernel terminar, renomeie a pasta inteira no gerenciador de arquivos e reabra selecionando a pasta renomeada (atualize o caminho em atalhos com `--workspace`).
- Estrutura: `conf/` (configuração), `data/` (dados), `corrupted/` (arquivos corrompidos), `history/` (histórico de arquivos), `repo/` (repositório de snapshots), `temp/` (temporários), `.lock` (trava do workspace). Em `data/`: `assets`, `emojis`, `snippets`, `storage`, `templates`, `widgets`, `plugins`, `public`, `themes`, `icons` e as pastas dos notebooks (arquivos `.sy` em JSON).
- Se fechar/sair demorar mais de 15 segundos, um diálogo oferece esperar ou sair (sair pode perder edições que não chegaram ao kernel).

### 34.3 Desempenho

- Mantenha o workspace em SSD e memória suficiente. Mova notebooks pouco usados (arquivo, recortes) para notebooks fechados para reduzir o índice.
- Reduza **Número de resultados exibidos** na pesquisa. O limite do monitor de desempenho vem de `SIYUAN_PERFORMANCE_TIMING` (ms, padrão 15000).
- No editor, evite blocos folha gigantes, excesso de fórmulas/códigos/gráficos/imagens carregados e código longo com números de linha ligados.

### 34.4 Manutenção e FAQ

- **Redefinir configurações**: **Configurações → App → Manutenção → Redefinir configurações** restaura preferências comuns, atalhos, menus e layout da janela. Notas, assets, histórico, snapshots, progresso de flashcards, contas, chaves, conexões de IA/MCP, segredos, idioma e rede são preservados.
- **Exportar log do sistema**: no diálogo de estado anormal (**Exportar log do sistema**) ou em **Configurações → App → Manutenção → Log do sistema**.
- **Atualizar interface**: **Configurações → App → Manutenção → Atualizar interface**.
- **Reconstruir índice**: use quando a busca ou referências virtuais não atualizam (após mudar opções de pesquisa, o índice é reconstruído).
- **Por que assets continuam após apagar a imagem do texto?** Apagar remove só a referência. Limpe em **Configurações → Assets → Assets não referenciados**; recupere por Histórico → Assets.
- **Não acho o ícone de um bloco** (ex.: parágrafo dentro de item de lista): ligue **Configurações → Editor → Comportamento → Mostrar indicadores de bloco completos**, ou use `Shift+↑` para selecionar o bloco e `Ctrl+/` para abrir o menu.
- **Perdi a chave do repositório de dados**: se existir em outro dispositivo, copie em **Conta e sincronização → Repositório de dados → Chave → Copiar cadeia da chave**. Se não, saia do app, faça backup completo, **Redefinir repositório de dados**, inicialize uma nova chave, importe-a nos demais dispositivos e use um diretório de nuvem novo. A senha mestra e os backups de chaves de notebooks criptografados são outra coisa e não são recuperados por isso.
- **Posso sincronizar com Dropbox/OneDrive/iCloud?** Não. Use sincronização oficial, S3/WebDAV/sistema de arquivos, ou **Exportar/Importar dados** manualmente.
- **Preciso pagar?** A maior parte é gratuita, inclusive para uso comercial. Privilégios de assinante (nuvem oficial, hospedagem de assets, Inbox na nuvem etc.) exigem pagamento.
- **Idioma da interface**: **Configurações → Aparência → Idioma** (o app inclui `pt-BR`).
- **Guia oficial**: **Menu principal → Guia do usuário** (reaparece como notebook a cada abertura).
- **Licença e código**: AGPLv3; código em https://github.com/siyuan-note/siyuan. Comunidade: https://liuyun.io (fórum em inglês).

---

## Apêndice A. Resumo dos locais de configuração citados

| Item | Onde |
|---|---|
| Aparência, tema, ícone, snippet, modo compacto | Configurações → Aparência |
| Editor (comportamento, links bidirecionais, imagens, banco de dados, embed) | Configurações → Editor |
| Pesquisa (maiúsculas, índice, menções, mapa mental, limite) | Configurações → Pesquisa |
| Exportar | Configurações → Exportar |
| Documento (histórico, restaurar leitura, atalho rápido) | Configurações → Documento |
| Assets (não referenciados, ausentes) | Configurações → Assets |
| OCR | Configurações → OCR |
| Flashcards | Configurações → Flashcard |
| Atalhos | Configurações → Atalhos |
| IA, MCP, embedding, decisão, memória | Configurações → Inteligência artificial |
| Segredos e variáveis | Configurações → Segredos e variáveis |
| Senha, token, OIDC, servidor, notebook criptografado | Configurações → Autenticação |
| Conta, sincronização, repositório de dados | Configurações → Conta e sincronização |
| Publicação | Configurações → Publicar |
| Mercado (temas, ícones, plugins, widgets, modelos) | Configurações → Mercado |
| Dados (importar/exportar), manutenção, proxy, janela de configurações | Configurações → App |
| Versão e atualização | Configurações → Sobre |

> Os nomes exatos dos menus podem variar levemente conforme o idioma e a versão. Em caso de dúvida, procure pelo campo de busca das Configurações ou pela paleta de comandos (`Alt+Shift+P`).
