---
id: INTENT-VIDEO-FEATURE
status: APPROVED
date: 2026-11-30
schema_version: 2
upstream: [CONCEPCAO-PILOTO-STUDIO-RACHA]
covers: [Q1]
---

# 🎯 INTENT: Processo Canonizado legoloop-video-feature

> **Status:** APPROVED  
> **Data:** 2026-11-30  
> **Autor:** Antigravity (Google DeepMind)  
> **Iniciativa:** Expansão Audiovisual LegoLoop — Vídeos Verticais de Funcionalidade  
> **Alvo:** `internal/videofeature`, `cmd/legoloop`, `skills/legoloop-video-feature`, `processos/legoloop-video-feature`  
> **Sessão:** a5e7def5-cafe-4089-9bb9-ac7eb1edecea  
> **Confiança da Entrevista:** 98% (validada pelo piloto dos 4 formatos com o usuário)  
> **Template:** TEMPLATE_INTENT.md v2.0.0  

---

## 1. Contexto e Motivação
* **O Problema Real:** O processo `legoloop-video-explicativo` foi projetado para vídeos horizontais 16:9 de 45 a 60 segundos com visão geral de sistemas desktop. A tentativa de forçar essa estrutura panorâmica para formatos verticais (9:16) ou quadrados (1:1, 4:5) resulta em telas espremidas, espaços vazios excessivos e baixa retenção em redes sociais (Reels, TikTok, Shorts).
* **Quem Sofre:** Criadores e operadores de produto da suíte Studio Apps que precisam de vídeos curtos, dinâmicos e nativos de celular para divulgar funcionalidades específicas (ex.: Pix no Studio Racha, cadastro de metas no Studio BI, compartilhamento via WhatsApp).
* **O Porquê:** Redes sociais verticais exigem pílulas rápidas de 15 a 25 segundos, em 3 atos (dor -> demonstração na tela -> chamada de ação), gravadas em resolução mobile nativa (390x844), onde o aplicativo preenche 100% da tela do smartphone sem barras pretas ou distorções.
* **Estado Atual vs. Estado Desejado:**
  * **Hoje:** O LegoLoop só possui o processo de vídeo explicativo longo 16:9, sem capacidade nativa de gerar pílulas verticais curtas por funcionalidade.
  * **Amanhã:** Um comando dedicado `legoloop video-feature <slug> --feature <nome>` gera automaticamente o vídeo vertical 1080x1920 em 3 atos, com gravação mobile nativa via Playwright, narração neural PT-BR sem alucinação, animações Atelier Verticais e mux FFmpeg com ducking.

---

## 2. Escopo Inegociável

### O que ESTÁ no Escopo (Objetivos Primários):
* [ ] Objetivo 1: Criar o motor `internal/videofeature` com suporte à estrutura de 3 atos (Gancho 3-5s, Tela Mobile 10-15s, CTA 3-5s).
* [ ] Objetivo 2: Implementar captura automatizada de tela em viewport mobile (390x844 / iPhone) para interfaces responsivas reais.
* [ ] Objetivo 3: Criar a biblioteca de componentes Remotion vertical 9:16 nativa (`FeatureHookIntro`, `FeatureMobileShowcase`, `FeatureOutroCta`).
* [ ] Objetivo 4: Canonizar o Processo 5 de 5 em `processos/legoloop-video-feature/` com manifesto, DAG, testes e Skill.
* [ ] Objetivo 5: Validar o primeiro vídeo de funcionalidade piloto: "Configuração do Pix e Compartilhamento" no Studio Racha em 9:16.

### O que NÃO ESTÁ no Escopo (Não-Objetivos / Out-of-Scope):
* ⛔ Não modificaremos o processo `legoloop-video-explicativo` (ele permanece soberano e dedicado ao padrão 16:9).
* ⛔ Não criaremos dependências externas pesadas além de Remotion, FFmpeg, Playwright e Edge-TTS.
* ⛔ Não faremos geração de formatos híbridos (o foco exclusivo deste processo é 9:16 vertical 1080x1920).
* ⛔ Não utilizaremos atores virtuais de IA ou avatares 3D gerados por LLM.

---

## 3. Mapeamento Preliminar de Peças

| Identificador | Tipo da Peça | Especialidade / Skill | Papel no Processo |
| :--- | :--- | :--- | :--- |
| `PECA-01` | `skill` | `skills/legoloop-video-feature` | Interface CLI e orquestração do fluxo de funcionalidade. |
| `PECA-02` | `unit_no` | `internal/videofeature` | Motor Go de roteiro, áudio neural, captura mobile e timeline. |
| `PECA-03` | `script` | `go test -count=1 ./internal/videofeature/...` | Validação hermética com cobertura mínima de 90%. |
| `PECA-04` | `stop_gate` | `go build -o bin/legoloop.exe ./cmd/legoloop` | Recompilação fresca obrigatória (AGENTS.md, regra 5). |

---

## 4. Governança Operacional e Restrições Inegociáveis
* **Gatilho Operacional de Disparo (Trigger):** `manual` (via CLI `legoloop video-feature <slug> --feature <nome>`).
* **Nível de Risco & Blast Radius:** Baixo (opera em workspace local sob path jail, gravando em `docs/video-feature/<slug>/`).
* **Política de Privacidade & Orçamento Cognitivo:** Execução local e determinística; narração Edge-TTS gratuita sem API keys; teto de modelo zero-LLM na orquestração central.
* **Contrato de Evidência Factual (Definition of Done Visual/Real):** Arquivo MP4 vertical 1080x1920 validado por ffprobe com exatamente 30 fps, áudio AAC 48 kHz normalizado e duração entre 15 e 30 segundos.
* **Premissas Assumidas (a confirmar no Stop-Gate 01):** As aplicações do Studio Apps possuem layout responsivo que renderiza limpo na viewport 390x844.
* **Riscos e Perguntas em Aberto:** Nenhuma pendência técnica impeditiva identificada.

---

## 5. Critérios de Sucesso de Alto Nível

| # | Critério | Como se prova | Comando / Evidência |
| :--- | :--- | :--- | :--- |
| 1 | Todas as invariantes do Processo passam com zero stubs e zero mocks. | Suíte verde e funclen ≤ 35 linhas | `go test ./...` e `go run ./tools/funclen internal/videofeature` |
| 2 | Cobertura de testes unitários ≥ 90% no novo pacote. | Ferramenta de cobertura da espinha | `go run ./tools/cobertura --limites espinha/cobertura.json` |
| 3 | O vídeo gerado possui dimensões exatas de 1080x1920 em 30 fps. | ffprobe no MP4 de saída | `ffprobe -v error -select_streams v:0 -show_entries stream=width,height,r_frame_rate -of csv=p=0 <saida.mp4>` |
| 4 | O vídeo respeita as safe zones de Reels (área útil central sem cortes). | Frame de verificação PNG extraído | `ffmpeg -ss 00:00:10 -i <saida.mp4> -vframes 1 check.png` |

---

## 6. Handoff de Governança
* **Próximo Documento Mandatório:** [`docs/specs/2026-11-30_SPEC_VIDEO_FEATURE.md`](../specs/2026-11-30_SPEC_VIDEO_FEATURE.md)
* **Gate de Transição:** Este Intent só é considerado aprovado após a validação humana explícita (Stop-Gate 01) no chat.

---

🛑 **STOP-GATE 01 DE AUDITORIA HUMANA:**  
*A intenção consolidada para o novo processo `legoloop-video-feature` com 98% de certeza atende à sua expectativa?*  
*Opções: [1] seguir para SPEC | [2] personalizar escopo | [0] cancelar*
