---
name: legoloop-how-i-grew-from-0-to-100k-subs
description: Use quando precisar executar o Processo "How I Grew From 0 to 100K Subscribers in 90 Days (Secret Workflow)" extraído de https://www.youtube.com/watch?v=omTkOkjWYyQ com stack soberana (R$ 0,00/mes).
consumes: Artifact:VideoURL
produces: Artifact:Processo
artifact: processos/legoloop-how-i-grew-from-0-to-100k-subs/pipeline.dag.json
gate: exit_code == 0
---
# Skill Canônica: How I Grew From 0 to 100K Subscribers in 90 Days (Secret Workflow)

## 1. Contexto & Contratos de I/O
* **Origem:** How I Grew From 0 to 100K Subscribers in 90 Days (Secret Workflow) (https://www.youtube.com/watch?v=omTkOkjWYyQ)
* **Resumo:** **Foco consistente:** Escolha um nicho específico (ex: *cinematografia com IA*) e mantenha formato recorrente (ex: *tutorials, testes de ferramentas, criações artísticas*). **Público-alvo:** Audiências frustradas com resultados ruins de IA (ex: "criar vídeos profissionais sem investir em hardware caro"). **Título:** Resuma o problema (ex: *"Como fazer vídeos de IA que *de fato* parecem cinema, sem gastar nada"*).

**Script para engajamento:** Primeiros 15 segundos devem resolver um *pain* imediato (ex: "Você já perdeu horas ajustando prompts e sai com um *slop*? Eu te mostro como fazer *uma vez por tudo*").

**Tronco de thumbnail:** Use *texturas procedurais* (ex: *GIMP/Inkscape* para SVG) + *CSS* para criar um *hook* visual (ex: um ícone de "filtro mágico" que "acende" ao clicar).

**Next step:** Poste 1 vídeo por semana, com *hook* claro e *persona* definida. Ajuste *thumbnails* e *titulos* com base em métricas de cliques (YouTube Studio > "Recomendações").
* **Economia:** R$ 360,00/mes -> R$ 0,00/mes

## Ferramentas e Substituições Soberanas
* **Higgsfield** (R$ 49,00/mes, proprietary_paid) -> **Google AI Studio + Texturas Procedurais Locais** (`FIT_OURO`)
* **Claude** (R$ 110,00/mes (Pro), proprietary_paid) -> **9Router Local / Modelos Abertos Gratuitos** (`FIT_FROUXO_DEFASADO`)
* **Gemini** (R$ 97,00/mes, proprietary_paid) -> **9Router Local / Modelos Abertos Gratuitos** (`FIT_FROUXO_DEFASADO`)
* **Photoshop** (R$ 104,00/mes, proprietary_paid) -> **GIMP / Inkscape + SVG/CSS Procedural** (`MISSING_AQUISICAO`)
* **YouTube Studio** (R$ 0,00 (Gratuito/Aberto)) mantida (`FIT_OURO`)

## Pré-requisitos no Host
* `Google AI Studio + Texturas Procedurais Locais`: `FIT_OURO` — Encaixe perfeito: script autoral extraido e funcional no scratch local para consumo do Processo.
* `9Router Local / Modelos Abertos Gratuitos`: `FIT_FROUXO_DEFASADO` — Configurar o endpoint seguro do 9Router na VPS para roteamento resiliente de modelos abertos, eliminando a dependência do plano Pro comercial e evitando rate-limits. (`setx NINEROUTER_URL https://9router.vpsconexao.org`)
* `9Router Local / Modelos Abertos Gratuitos`: `FIT_FROUXO_DEFASADO` — Configurar o endpoint seguro do 9Router na VPS para roteamento resiliente de modelos abertos, eliminando a dependência do plano Pro comercial e evitando rate-limits. (`setx NINEROUTER_URL https://9router.vpsconexao.org`)
* `GIMP / Inkscape + SVG/CSS Procedural`: `MISSING_AQUISICAO` — Instalar GIMP ou Inkscape (ou usar SVG procedural em HTML/Typst) no lugar de suítes pagas. (`winget install GIMP.GIMP || winget install Inkscape.Inkscape`)
* `YouTube Studio`: `FIT_OURO` — Ferramenta gratuita nativa do YouTube; publicar e configurar Test & Compare via Stop-Gate ou legoloop video-distribuicao.

## Procedimento de Execução
* 1. Executar etapa extraída: Step 1 is setting your direction and knowing exactly who you're talking to.
* 2. Executar etapa extraída: Step 2 is all about.
* 3. Executar etapa extraída: Step 2 is scripting your video for retention because on YouTube, watch time is the number one metric that decides whether your video dies at 200 v.
* 4. Executar etapa extraída: Rule number one, before you teach any step, name the mistake 90% of people make and why skipping that step ruins their result.
* 5. Executar etapa extraída: Rule number two, kill every piece of advanced terminology the second it appears and swap it in for a real-life analogy, like calling reference images, ingr.
* 6. Executar etapa extraída: rule number three, cut all the filler.
* 7. Validar o grafo em `processos/legoloop-how-i-grew-from-0-to-100k-subs/pipeline.dag.json`.

## Invariantes e Regras Negativas
1. **NUNCA** reintroduzir SaaS pago listado na Matriz Original sem substituição Tier Ouro.
2. **NUNCA** avançar após Stop-Gate sem aprovação explícita do operador.
3. **NUNCA** gravar arquivos temporários fora de `docs/videorea/legoloop-how-i-grew-from-0-to-100k-subs/scratch/`.

## Verificação
```bash
legoloop validate processos/legoloop-how-i-grew-from-0-to-100k-subs/pipeline.dag.json
```
