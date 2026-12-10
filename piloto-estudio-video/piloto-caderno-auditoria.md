# Caderno de Auditoria e Arquitetura Elevada — Piloto Vídeo Contínuo (Agnóstico)

> **Data:** 2026-12-10
> **Escopo:** Comparação entre o processo original (`threatmind-skills-main` + vídeo `QjO4LVnWiVk`), auditoria da falha do piloto v1 (`piloto-teteco-golias`), e especificação da arquitetura elevada com **7 Clusters Especializados**, **Contratos IR em Nano-Etapas** e **Anticorpos**.

---

## 1. Referências Auditadas
- Repositório base: `C:\Users\trcnologia\Desktop\threatmind-skills-main`
  - `prompts/PROMPT_MESTRA_MUSE_FILMES_LONGOS.txt` (v3)
  - `prompts/SKILL_MUSE_FILMES_LONGOS.txt` (v3)
  - `mcp/muse-fullres/README.md`
  - `skills/estudio-video/SKILL.md`
- Transcrição do vídeo de referência (`https://www.youtube.com/watch?v=QjO4LVnWiVk`):
  - `piloto-estudio-video/material/referencia/piloto-ref-texto.txt`

---

## 2. Por que o Processo do Vídeo Funciona vs. Por que o Piloto v1 Falhou

### 2.1 O que funcionou no vídeo de referência (`QjO4LVnWiVk`)
1. **Corte de plano em todas as passagens:** na história da Tita e do Zeca, o agente gerou primeiro uma nova imagem de partida a partir do último frame + referência em cada cena, evitando acúmulo de deformação da cadeia contínua.
2. **Inspeção do frame do meio (`~5s`) além do último frame:** na cena 8, o SSIM inicial passou, mas ao olhar o frame do meio e o último frame o agente viu o caranguejo virando humano; **rejeitou a cena**, reforçou a descrição anatômica detalhada no prompt e repetiu a descrição dali em diante.
3. **Falas em português geradas pelo agente:** mesmo quando o usuário deu apenas 3 frases de história, o agente escreveu falas curtas nominais para cada cena e cada personagem.
4. **Estado persistido para retomada:** o progresso foi salvo em arquivo entre blocos de cenas.

### 2.2 Causa-raiz da falha no Piloto v1 (`piloto-teteco-golias`)
1. **Falas bloqueadas na origem:** incluímos `"Nesta cena ninguém fala"` em todos os 6 prompts enviados ao Muse, removendo todo diálogo.
2. **Referência em proporção incompatível (`3:2` para vídeo `9:16`):** `piloto-ref_mxhr64ou_01.webp` (`1920x1280`) recebeu barras cinzas superior/inferior ao ser convertido para `704x1248`, reduzindo o detalhe útil dos rostos e induzindo erro de cor no Pinscher.
3. **Cadeia direta longa sem inspeção do meio da cena:** 5 das 6 cenas usaram cadeia direta (`last_frame`) sem novo corte de plano, e a checagem olhou **apenas o último frame** e o SSIM de entrada. Na cena 2, a perspectiva distorceu o porte relativo (Pinscher ficou maior que o Pitbull) e alterou os traços do Pitbull para Buldogue enrugado.
4. **Execução monolítica sem contratos IR nem gates bloqueantes:** sem esquema formal de entrada/saída entre etapas, o pipeline avançou da cena `N` para `N+1` sem bloquear desvios intermediários.

---

## 3. Comparativo: Processo Original vs. Processo Elevado

| Dimensão | Processo Original (`PROMPT_MESTRA` v3) | Processo Elevado (7 Clusters + Contratos IR) |
|---|---|---|
| **Está de acordo?** | Prompt único monolítico; o agente decide estrutura ad-hoc em memória. | **100% compatível** com regras do Muse (10s/cena, 2 anexos `704x1248`/`1248x704`, SSIM >= 0,85, `muse_media_full`, FFmpeg YAVG + EBU R128). |
| **O que entra** | — | Cluster 0 (Intake agnóstico), Bíblia Visual com DNA numérico/proporcional, Contratos IR JSON por nano-etapa, QC 3-pontos (`0s`, `5s`, `9.9s`), registro de anticorpos (`piloto-antibodies.ir.json`), integração opcional com `estudio-video` (HyperFrames) para legendas/marca. |
| **O que modifica** | Referência genérica; corte de plano opcional; checagem visual informal; corte YAVG (`< 1.0` no `montar.py` v3 vs mediana relativa na prompt v3). | Referência obrigatória **no mesmo aspect ratio** do vídeo final; corte de plano como padrão quando houver risco de escala/movimento; checagem formal em 3 timestamps; corte YAVG por **mediana relativa** (`70%` arranque / `50%` fim). |
| **O que sai** | Texto solto "O MEU FILME", prompts sem contrato e avanço cego após checar só entrada/saída. | Eliminado prompt ad-hoc sem Bíblia, eliminada referência com barras cinzas e eliminado avanço sem aprovação explícita no `piloto-qc-NN.ir.json`. |
| **Motores** | Muse Web (`muse-chat-mcp` + `muse_media_full`) + FFmpeg. | 1) **Motor de Orquestração IR** (valida contratos e gates entre clusters); 2) **Motor Muse Generativo** (`muse_chat` + `muse_media_full`); 3) **Motor FFmpeg de Auditoria e Montagem** (SSIM, frames, YAVG, `xfade`, EBU R128, `amix`); 4) **Motor HyperFrames** (opcional, para marca/títulos/legendas). |

---

## 4. Arquitetura Agnóstica: Clusters, Líderes, Especialistas e Contratos IR

> **Princípio Agnóstico:** Nenhum cluster contém texto, espécie, formato, duração ou idioma fixo. Tudo deriva exclusivamente do `piloto-intake.ir.json`.

### Orquestrador Geral (Líder Supremo do Pipeline)
- **Papel:** Recebe linguagem natural do usuário, instancia os 7 clusters na ordem, valida o JSON Schema de saída de cada contrato IR antes de passar à próxima nano-etapa, mantém checkpoint de retomada (`piloto-state.ir.json`) e aplica o **Gate Zero-Desvio** (se reprovar 3x, pausa com diagnóstico em vez de propagar erro).

### Cluster 0 — Intake & Parametrização
- **Líder:** Analista de Briefing.
- **Especialistas:** Extrator de Requisitos Naturais; Calculador de Grade e Dimensões.
- **Recebe:** Pedido livre do usuário em linguagem natural.
- **Processa:** Extrai tema, estilo visual, formato (`9:16`, `16:9`, `1:1`), resolução Muse (`704x1248` ou `1248x704`), duração total -> `num_cenas = ceil(duracao_seg / 10)`, idioma/sotaque das falas, lista bruta de personagens/objetos e necessidade de pós-produção HyperFrames.
- **Entrega (Artefato IR):** `piloto-intake.ir.json`.

### Cluster 1 — Roteirista & Dialoguista
- **Líder:** Showrunner.
- **Especialistas:** Arquiteto de Cenas (10s); Dialoguista Nominal.
- **Recebe:** `piloto-intake.ir.json`.
- **Processa:** Quebra a história em `N` cenas de 10s (1 ação clara por cena); define modo de transição (`corte` ou `cadeia`, preferindo `corte` quando muda distância/ângulo ou há ação rápida); escreve falas curtas nominais no idioma pedido (ou marca explicitamente cena muda apenas se o briefing pedir); define sons ambientes constantes por local.
- **Entrega (Artefato IR):** `piloto-story.ir.json`.

### Cluster 2 — Bíblia Visual & Sonora (DNA Imutável)
- **Líder:** Supervisor de Continuidade.
- **Especialistas:** Designer de DNA Anatômico; Diretor de Voz & Cenário.
- **Recebe:** `piloto-intake.ir.json` + `piloto-story.ir.json`.
- **Processa:** Trava a descrição canônica imutável de cada entidade: espécie/raça/idade, paleta/manchas exatas, vestuário/acessórios, **escala proporcional relativa** (ex.: `Entidade A = 1.0`, `Entidade B = 0.25`), assinatura de voz/timbre e marcos espaciais fixos de cada cenário.
- **Entrega (Artefato IR):** `piloto-bible.ir.json`.

### Cluster 3 — Direção de Arte & Keyframes
- **Líder:** Diretor de Arte.
- **Especialistas:** Gerador de Referência Nativa; Gerador de Partida & Cortes; Inspetor Visual Base.
- **Recebe:** `piloto-bible.ir.json` + `piloto-story.ir.json`.
- **Processa:** Gera a **imagem de referência no mesmo aspect ratio do vídeo** (sem barras/padding que reduzam os rostos), gera a imagem de partida (cena 1) e pré-gera/planeja as imagens de corte de plano. Valida visualmente cada imagem contra a Bíblia antes de liberar produção de vídeo.
- **Entrega (Artefato IR):** `piloto-art.ir.json` + imagens `piloto-ref-native.png` e `piloto-partida-native.png`.

### Cluster 4 — Produção de Cenas
- **Líder:** Produtor de Cena.
- **Especialistas:** Compilador de Prompt Blindado; Executor Muse MCP; Extrator Full-Res (`muse_media_full`).
- **Recebe:** `piloto-bible.ir.json` + `piloto-story.ir.json` (cena `i`) + `piloto-art.ir.json` + frame de entrada (partida, corte novo ou `_last.png` aprovado da cena `i-1`) + `piloto-antibodies.ir.json`.
- **Processa:** Se a cena `i` for `corte`, gera primeiro a imagem de novo ângulo usando último frame + referência e valida visualmente. Monta o prompt injetando DNA completo + fala nominal da cena + anticorpos ativos + exatamente 2 anexos na resolução nativa do Muse. Gera o clipe e baixa com `last_frame: true`.
- **Entrega (Artefato IR):** `piloto-scene-NN.ir.json` + `piloto-cena-NN_*.mp4` + `piloto-cena-NN_*_last.png`.

### Cluster 5 — Auditoria de Continuidade & Anticorpos (QC 3-Pontos)
- **Líder:** Auditor de Continuidade.
- **Especialistas:** Medidor Técnico (`ffprobe` + SSIM); Inspetor Multi-Frame (`0s`, `5s`, `9.9s`); Auditor de Áudio & Fala.
- **Recebe:** `piloto-scene-NN.ir.json` + `piloto-bible.ir.json` + imagem Anexo 1.
- **Processa:**
  1. `ffprobe`: resolução >= 600px, duração ~10s, presença de stream de áudio.
  2. `ffmpeg ssim`: primeiro frame vs Anexo 1 >= `0.85` (ou `0.50` em ação rápida).
  3. **Inspeção visual em 3 pontos (`0.2s`, `5.0s`, `9.8s`):** verifica proporção relativa, cores/manchas, traços faciais, acessórios e ausência de texto intruso.
  4. **Áudio:** confirma se há fala/som coerente quando a cena prevê fala.
  - Se **REPROVADO**: registra o defeito e o reforço de prompt em `piloto-antibodies.ir.json` e devolve ao Cluster 4 (máx. 3 tentativas).
- **Entrega (Artefato IR):** `piloto-qc-NN.ir.json` (`status: "APPROVED" | "REJECTED"`).

### Cluster 6 — Montagem, Pós-Produção & Entrega
- **Líder:** Editor-Chefe.
- **Especialistas:** Cortador Dinâmico YAVG; Normalizador de Áudio EBU R128; Validador Final (e opcional *Compositor HyperFrames* para marca/legendas).
- **Recebe:** Lista ordenada `piloto-qc-01..NN.ir.json` (todos `APPROVED`) + `piloto-intake.ir.json`.
- **Processa:** Mede YAVG por frame e corta arranque/fim lentos pela mediana relativa (`70%` da mediana 1s–3s no início; `50%` da mediana dos últimos 3s no fim, respeitando limites de corte); une com `xfade 0.1s`; normaliza volume para a mediana em LUFS (`±6 dB` max) + `afade 0.6s` + `adelay` + `amix`; valida `|dur_video - dur_audio| < 0.1s` e compara frames médios para garantir zero cena repetida.
- **Entrega (Artefato IR):** `piloto-master.ir.json` + vídeo final `.mp4` + relatório de métricas.

---

## 5. Anticorpos Registrados (AC-PILOTO)

| Código | Falha Observada | Anticorpo Obrigatório |
|---|---|---|
| **AC-VID-001** | Referência `3:2` com padding cinza encolheu personagens no `9:16`. | Gerar imagem de referência **no mesmo aspect ratio do vídeo** (`9:16` ou `16:9`), ocupando o quadro útil sem barras. |
| **AC-VID-002** | Cadeia direta repetida acumulou mutação de raça, cor e escala na cena 2. | Preferir **Corte de Plano** sempre que houver mudança de distância/escala ou ação rápida, ancorando na referência nativa. |
| **AC-VID-003** | Olhar apenas `_last.png` deixou passar deformações no meio da cena. | Inspecionar **3 frames por cena (`0.2s`, `5.0s`, `9.8s`)** antes de emitir `APPROVED` no `piloto-qc-NN.ir.json`. |
| **AC-VID-004** | Prompts marcaram `"ninguém fala"` e geraram vídeo mudo de diálogos. | Cluster 1 deve gerar falas curtas nominais no idioma do Intake em todas as cenas (salvo se o usuário pedir vídeo mudo). |
| **AC-VID-005** | Corte de transição por limiar fixo (`LIM = 1.0`) pode errar em cenas escuras/calmas. | Calcular corte de início/fim usando **mediana relativa do YAVG** de cada cena (`70%` início / `50%` fim). |

---

## 6. Resultado Final Esperado com o Processo Elevado
1. **Entrada mínima do usuário:** apenas um pedido em linguagem natural (qualquer estilo, formato, duração, idioma e elenco).
2. **Consistência travada:** personagens mantêm traços, cores, acessórios e proporção relativa do segundo 0 ao fim, com desvios barrados e regenerados na própria cena.
3. **Narrativa viva:** falas curtas nominais no idioma pedido, som ambiente constante por cenário e cortes cinematográficos fluidos sem soluços nem saltos de áudio.
4. **Rastreabilidade total:** cada execução deixa contratos IR preenchidos, relatório de QC por cena e registro de anticorpos pronto para canonização no LegoLoop.


## 7. Registro da Execucao Piloto e Anticorpos Aplicados (`AC-VID-006` a `AC-VID-011`)

- **Escopo validado:** 6 cenas verticais `9:16` (`704x1248`, `24 fps`) de `Teteco` e `Golias` produzidas sob `piloto-qc.py` v2 (5 pontos: `0.0s`, `0.2s`, `0.5s`, `5.0s`, `9.8s` e `SSIM >= 0.85`).
- **Anticorpos incorporados:**
  - `AC-VID-006`: maximo de 1 falante por cena de `10s` com ordem explicita de boca fechada em silencio ao outro personagem.
  - `AC-VID-007` e `AC-VID-008`: postura quadrúpede continua e preservacao de coleira e pelagem curta lisa no Pinscher.
  - `AC-VID-010`: ancoragem no frame `0` (`piloto-cX-start-704.png` como anexo 1 e prompt `Anime EXATAMENTE a imagem anexa`) para evitar fallback `720x1280` e salto de cor.
  - `AC-VID-011`: auditoria obrigatoria nos pontos `5.0s` e `9.8s` contra escurecimento de focinho, rugas de buldogue e inversao lateral de mancha ocular.
- **Resultado final montado (`piloto-teteco-golias-v2.mp4`):** `57.5s` de video e audio sincronizados (`sync_delta_sec: 0.0`), normalizacao relativa em `-23.1 LUFS` e `status: APPROVED`.


## 8. Cadeia Contínua e Ritmo (`piloto-montar-v3.py`, `AC-VID-012`)

- **Causa da quebra anterior:** cenas `2`, `3`, `5` e `6` partiam de imagens `corte` diferentes do último frame da cena anterior e acumulavam pausas sem fala, além de `piloto-montar-v2.py` aplicar `xfade` e `trim_start` automático sobre emendas.
- **Anticorpo `AC-VID-012` (Cadeia Frame-a-Frame):** toda transição usa o frame exato de saída da cena anterior (`piloto-c1-exit-704.png` a `piloto-c5-exit-704.png`) como `anexo 1` da próxima cena, cortando silêncios finais no ponto exato do frame de saída e concatenando em `piloto-montar-v3.py` (`concat` sem `xfade` visual).
- **Resultado final montado (`piloto-teteco-golias-v3.mp4`):** `48.083s` (`704x1248`, `24 fps`), `sync_delta_sec: 0.0083`, `target_lufs: -19.2`, todas as 5 emendas validadas em `piloto-diag-emendas-v3.png`.
