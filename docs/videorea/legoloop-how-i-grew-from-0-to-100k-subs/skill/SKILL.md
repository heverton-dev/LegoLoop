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
* **Resumo:** Método: Sistema 3 passos (direção, roteiro de retenção, thumbnail baseada em IA).
Crescimento: 0 a 100K inscritos, 5M visualizações em 90 dias.
Etapas replicáveis:
1. Definir "bolha" de canal (um único nicho/mundo principal).
2. Perfil do espectador (frustração, resultado desejado, dúvida secreta).
3. Roteiro focado em retenção (gancho nos primeiros 15 segundos, eliminar introduções longas).
4. Thumbnails personalizadas com IA e recurso do YouTube Studio.
Público-alvo: Criadores iniciantes presos em baixa visualização.
Substituição custo zero:
- Claude/Gemini por Modelos Abertos Gratuitos (ex: Ollama, Hugging Face).
- Higgsfield por Google AI Studio + Texturas Procedurais Locais.
- Photoshop por GIMP/Inkscape + SVG/CSS Procedural.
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
* 1. Executar etapa extraída: 1. Definir direção do canal | Escolher um nicho principal (bolha) para focar..
* 2. Executar etapa extraída: 2. Perfil do espectador | Responder três perguntas sobre a frustração, sonho e dúvida secreta do público-alvo..
* 3. Executar etapa extraída: 3. Roteirizar para retenção | Evitar introduções longas, nomear erros comuns, usar analogias e eliminar enrolação..
* 4. Executar etapa extraída: 4. Criar empacotamento e miniaturas | Projetar títulos pesquisáveis e miniaturas com zero poluição visual e lacuna de curiosidade..
* 5. Executar etapa extraída: 5. Testar miniaturas | Usar o recurso de teste A/B do YouTube Studio para comparar variações..
* 6. Validar o grafo em `processos/legoloop-how-i-grew-from-0-to-100k-subs/pipeline.dag.json`.

## Invariantes e Regras Negativas
1. **NUNCA** reintroduzir SaaS pago listado na Matriz Original sem substituição Tier Ouro.
2. **NUNCA** avançar após Stop-Gate sem aprovação explícita do operador.
3. **NUNCA** gravar arquivos temporários fora de `docs/videorea/legoloop-how-i-grew-from-0-to-100k-subs/scratch/`.

## Verificação
```bash
legoloop validate processos/legoloop-how-i-grew-from-0-to-100k-subs/pipeline.dag.json
```
