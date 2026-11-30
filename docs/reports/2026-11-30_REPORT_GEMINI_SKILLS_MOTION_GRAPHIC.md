---
title: "Relatório Video-REA — Gemini Skills: I Rebuilt Any Motion Graphic in My Own Style (FREE)"
slug: gemini-skills-motion-graphic
date: 2026-11-30
source_url: https://www.youtube.com/watch?v=Phhp1fosMuY
channel: Tool Drop (@Tool_Drop_1)
status: AGUARDANDO_SG_CURADORIA
---

# Relatório de Engenharia Reversa Audiovisual — `gemini-skills-motion-graphic`

## 1. Metodologia Extraída do Vídeo (4 Fases)

O vídeo ensina um fluxo 100% gratuito para recriar o **estilo de movimento, layout e design sonoro** de qualquer clipe de motion graphics (10–20s) usando a marca, cores, fontes e roteiro do usuário, sem After Effects e sem copiar conteúdo original.

1. **Fase 1 — Decodificar o Clipe em Arquivo de Estilo (Gemini App)**
   - Recortar 10–20s do clipe de referência e enviar em um novo chat do Gemini (modelo mais forte disponível no plano gratuito).
   - Colar o **Decoding Prompt** (`01_decoding_prompt.pdf`), que faz 2 passadas visuais (cenas/textos + mudanças de escala/posição/blur/glow em início, meio e fim).
   - Solicitar `"Turn this into a markdown file"` e exportar como `<style_name>.md` com 10 seções padronizadas (Front matter, Look and feel, What makes it look good, Background, Persistent layers, Scene table, Scene-by-scene spec, Motion vocabulary, Sound design, Rebuild notes, Confidence).

2. **Fase 2 — Injetar Identidade da Marca e Planejar (Gemini Skill `motion-style-recreator`)**
   - Preencher o template `BRAND_template.md` (formato, fps, paleta hex, Google Fonts, energia de motion, áudio e regras negativas) uma única vez.
   - Criar a Skill no Gemini (`Customize → Skills → Create`), subindo `SKILL.md` (`03_motion_style_recreator_skill.md`) e anexando `BRAND.md` via botão `Add Files` (evitar drag-and-drop).
   - Em novo chat com `@motion-style-recreator`, anexar `<style_name>.md` e colar o **Recreate Request Prompt** (`04_recreate_request_prompt.pdf`) com o roteiro (20–25 palavras ≈ 10s).
   - **Trava de 2 fases (Plan → Build):** a skill primeiro devolve a tabela de cenas, valida tempo de leitura (≥ 0,3s/palavra e ≥ 0,8s mínimo), marca efeitos difíceis (`hard`), remove cenas com logos de terceiros e **para** aguardando `APPROVED`. Só após aprovação gera o prompt único de build.

3. **Fase 3 — Construir, Sintetizar Áudio e Renderizar (Antigravity + Node.js + Remotion)**
   - Instalar Google Antigravity e Node.js; abrir pasta do projeto e instalar as Remotion skills.
   - Rodar um **smoke test de 10s** antes do prompt principal para provar que o Remotion renderiza.
   - Colar o prompt de build gerado pela Skill: o agente cria componentes reutilizáveis em `src/library/`, cenas declarativas em `src/recreations/<StyleName>.tsx`, sintetiza efeitos sonoros (SFX) e música instrumental do zero via script (`scripts/make-audio` em Python+numpy ou Node, WAV 48 kHz), renderiza stills (`npx remotion still`) para 1 passada de polimento visual e renderiza `out/<style_name>.mp4`, `out/<style_name>_music.wav` e `out/<style_name>_sfx.wav`.

4. **Fase 4 — Comparar, Pontuar e Corrigir Cirurgicamente (Google AI Studio)**
   - Enviar `1_original.mp4` e `2_recreation.mp4` no Google AI Studio com o **Compare Prompt** (`05_compare_prompt.pdf`).
   - O prompt ignora texto, cores, fontes e áudio (diferentes por design) e avalia apenas **motion e layout**, retornando nota `x/10`, até 8 diferenças e um bloco `FIX REQUEST:`.
   - Colar o `FIX REQUEST:` no chat da Skill (Modo Fix), que traduz ajustes qualitativos em números concretos e gera um micro-prompt `CHANGE ONLY THIS` para o Antigravity. Parar ao atingir nota ≥ 8/10 (em geral 1–2 rodadas).

---

## 2. Materiais Gratuitos Extraídos e Baixados Localmente

Todos os 6 arquivos do comentário fixado de `@Tool_Drop_1` foram baixados para `docs/videorea/gemini-skills-motion-graphic/scratch/materiais_gratuitos/`:

| # | Material | Arquivo Local | Link Original (Google Drive) |
| :--- | :--- | :--- | :--- |
| 1 | Decoding Prompt | `01_decoding_prompt.pdf` | https://drive.google.com/file/d/1-wE0hcXSm-C1RPWbMYm2m6VY5dT3i9zX/view?usp=sharing |
| 2 | Brand Template | `02_brand_template.md` | https://drive.google.com/uc?export=download&id=1LxJ4ifjkDXIC_FKoioiEafvtyUP81-Hw |
| 3 | Motion Style Recreator Skill | `03_motion_style_recreator_skill.md` | https://drive.google.com/uc?export=download&id=1Itl7mbGgqMuFmb-0wPOuTtJ96RqXcXnk |
| 4 | Recreate Request Prompt | `04_recreate_request_prompt.pdf` | https://drive.google.com/file/d/1ypGkkKr7-_tj3v5XJ4yS1YWWiniWniE9/view?usp=sharing |
| 5 | Compare Prompt | `05_compare_prompt.pdf` | https://drive.google.com/file/d/12A_r7r1atUnrR_SqByG8V5bdBkF-EIQk/view?usp=sharing |
| 6 | Workflow Guide | `06_workflow_guide.pdf` | https://drive.google.com/file/d/1SpALRxqGuuh9BygzjvPWa5EIcxSpIAeI/view?usp=sharing |

---

## 3. Classificação Soberana (DEVE / PODE / NÃO PODE)

### DEVE (Adotar imediatamente como padrão no LegoLoop)
- **Separação Style File × Brand Template (`BRAND.md`) com mapeamento de cores por papel** — *Por quê:* impede vazamento da identidade do vídeo original e garante reutilização determinística em múltiplos clipes. *Como:* incorporar o contrato de dois arquivos no Processo de motion graphics do LegoLoop.
- **Trava Plan → Build com checagem de tempo de leitura (≥ 0,3s/palavra, mínimo 0,8s) e revisão de stills antes do render** — *Por quê:* economiza orçamento de tokens e evita renderizar cenas ilegíveis. *Como:* modelar nós separados de planejamento, aprovação, polimento de stills e render no DAG.
- **Síntese procedural de SFX e trilha em WAV 48 kHz via código + exportação separada (`_music.wav`, `_sfx.wav`)** — *Por quê:* custo R$ 0,00, zero risco de copyright e integração limpa na edição. *Como:* gerar via script Python/Node determinístico.
- **Loop de auditoria visual por nota (`x/10`) com `FIX REQUEST` cirúrgico (`CHANGE ONLY THIS`)** — *Por quê:* substitui avaliação subjetiva por correção pontual barata. *Como:* criar nó de comparação multimodal opcional com parada em ≥ 8/10.

### PODE (Avaliar sob demanda)
- **Remotion + `@remotion/google-fonts`** — *Por quê:* gratuito para indivíduos e empresas de até 3 pessoas, mas exige licença comercial acima disso. *Como:* validar enquadramento de licença antes de empacotar em produto comercial.
- **Gemini App (Skills) e Google AI Studio** — *Por quê:* gratuitos em conta pessoal, porém sujeitos a limites semanais/diários de cota. *Como:* usar como provedor opcional intercambiável com roteamento local/9Router.

### NÃO PODE (Bloqueado por soberania)
- **Adobe After Effects** — *Por quê:* software proprietário pago (custo fixo mensal) citado apenas como contraste pelo autor. *Como:* substituído integralmente por Remotion / composição procedural em código.
- **Reuso de texto, logos, artes, músicas ou SFX do clipe de referência** — *Por quê:* violação de marca e direitos autorais (regra explícita no `BRAND.md` e na `SKILL.md`). *Como:* bloqueado por gate negativo no processo.

---

## 4. Artefatos Forenses Gerados

- `docs/videorea/gemini-skills-motion-graphic/scratch/raw.json`
- `docs/videorea/gemini-skills-motion-graphic/scratch/transcricao.txt` e `transcricao.srt` (Whisper local)
- `docs/videorea/gemini-skills-motion-graphic/scratch/dossier.json` (motor `legoloop video-rea forensics`)
- `docs/videorea/gemini-skills-motion-graphic/scratch/curation.json` (motor `legoloop video-rea curate`)
- `docs/videorea/gemini-skills-motion-graphic/scratch/materiais_gratuitos/` (6 arquivos originais)
