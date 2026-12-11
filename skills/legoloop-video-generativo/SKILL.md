---
name: legoloop-video-generativo
description: Produz vídeo animado por IA com personagem consistente em várias cenas. Usa 8 clusters ligados por contratos IR e escolhe o backend (muse, flow, vids ou local). Barra a cena ruim com QC de 5 pontos, pede aprovação humana antes de gastar cota e monta a cadeia final com áudio normalizado. Use quando o usuário pedir vídeo gerado por IA, animação com personagens ou filme curto em várias cenas.
consumes: Artifact:IntakeIR
produces: Artifact:MasterVideoIR
artifact: out/09_master.json
gate: file_exists('out/09_master.json') && has_pattern('out/09_master.json', '"exit_code":\s*0')
suggested_model: sonnet
load: lazy
execution_modes: [cli, agente, estudio]
os_support: [windows, linux, macos]
harness_support: [any]
---

# legoloop-video-generativo — Vídeo por IA com Contratos IR

> **Autor:** LegoLoop  
> **Versão:** 1.0.0  
> **Origem:** sessão 1fb3d4ff (arquitetura de clusters) e piloto `piloto-estudio-video` (anticorpos `AC-VID-001` a `AC-VID-013`).  

---

## 1. Contexto & Contratos de I/O

**Quando usar:** quando o usuário quiser um vídeo gerado por IA, com personagens que mantêm a aparência do primeiro ao último quadro, em qualquer formato, duração, idioma e elenco.  
**Quando NÃO usar:** para motion graphics, explicador 3D ou whiteboard sem difusão (use `legoloop-video-master`). Para animação 2D com sprites e `motor-local`, use `legoloop-video-animado`.

* **Consumes (Entradas Obrigatórias):**
  - `--ir-dir`: pasta de trabalho com os contratos IR da produção
  - `intake.ir.json`: tema, estilo, formato, `duracao_seg`, idioma, personagens, `backend` e `cota_verificada`
* **Produces (Saídas Mecânicas):**
  - `out/01_intake.json`: número de cenas, resolução alvo e backend com fallback
  - `out/02_roteiro.json` a `out/04_keyframes.json`: veredito de cada contrato (`story`, `bible`, `art`)
  - `out/06_audio.json` e `out/07_cenas.json`: veredito do áudio e das cenas
  - `out/08_qc.json`: cenas aprovadas e reprovadas no QC de 5 pontos
  - `out/09_master.json`: master montado, `sync_delta_sec` e `status`
* **Target Files (escopo de escrita permitido):**
  - A pasta `--ir-dir` (IR, mídias, `qc-NN.ir.json`, `master.mp4`) e a pasta `out/`.

### Posição no Macro Processo

Esta peça gera o vídeo. O `legoloop-video-tutorial` e o `legoloop-video-distribuicao` consomem o `master.mp4`.

### Os 8 clusters

- **0. Intake e roteamento:** o Analista de Briefing extrai os requisitos, escolhe o backend e confere a cota.
- **1. Redação e roteiro:** o Showrunner quebra a história em cenas de 6 a 10 s, com 1 falante por cena.
- **2. Bíblia visual:** o Supervisor de Continuidade trava o DNA de cada personagem e gera a `folha_modelo.png`.
- **3. Direção de arte:** o Diretor de Arte gera os keyframes na proporção exata do vídeo.
- **4. Vozes, SFX e trilha:** o Diretor de Áudio escolhe voz, SFX e música por backend.
- **5. Produção de cenas:** o Produtor de Cena compila o prompt blindado e chama o MCP.
- **6. Auditoria (QC):** o Auditor de Continuidade mede SSIM e inspeciona 5 pontos por cena.
- **7. Montagem e entrega:** o Editor-Chefe monta a cadeia sem `xfade` e normaliza em EBU R128.

### Matriz de backends (resumo)

- **muse:** imagem e vídeo por `muse_chat` e `muse_media_full`. Voz só dentro do vídeo.
- **flow:** `flow_character`, `flow_generate`, `flow_extend`. Imagens custam 0 crédito. Valide em `360p` antes de `720p`.
- **vids:** `vids_generate_clip` e `vids_extend_clip`. Não gera imagem isolada: receba o PNG do `image-generator`, do flow ou do muse.
- **local:** Remotion, Three.js e `motor-local`. Sem difusão. Os clusters 6 e 7 sempre rodam local.

### Procedimento (passos determinísticos)

1. **Intake:** o agente escreve `intake.ir.json`. O script calcula `num_cenas = ceil(duracao_seg / 10)`, a resolução e o fallback.
2. **Roteiro:** o agente escreve `story.ir.json`. O script barra cena fora de 6 a 10 s, 2 falantes, fala ausente e ação que quebra o modelo.
3. **Bíblia:** o agente escreve `bible.ir.json` e a `folha_modelo.png`. O script exige DNA, escala e voz por personagem.
4. **Keyframes:** o agente gera as imagens. O script confere que cada PNG tem a resolução alvo (`AC-VID-001`).
5. **Aprovação do rascunho:** o humano aprova roteiro, bíblia e keyframes antes de gastar cota (Draft-First Gate).
6. **Áudio:** o agente escreve `audio.ir.json`. O script exige uma fala por cena e o modo de trilha e SFX.
7. **Cenas:** o agente gera cada clipe e escreve `scene-NN.ir.json`. No muse, o prompt começa com `Anime EXATAMENTE a imagem anexa`.
8. **QC:** o script roda `qc_5pontos.py` em cada cena e grava `qc-NN.ir.json`. Cena reprovada volta ao passo 7, no máximo 3 vezes.
9. **Montagem:** o script roda `montar_cadeia.py` só com cenas aprovadas e exige `sync_delta_sec < 0.1`.
10. **Aprovação da entrega:** o humano assiste ao `master.mp4` e aprova.

---

## 2. Invariantes & Regras Negativas (Negative Guardrails)

> [!CAUTION]
> **REGRAS NEGATIVAS INVIOLÁVEIS (Zero Stubs):**
> 1. **NEVER** gaste cota de Flow, Vids ou Muse sem `cota_verificada: true` e sem a aprovação do rascunho.
> 2. **NEVER** ponha 2 falantes na mesma cena (`AC-VID-006`). Dê ordem de boca fechada ao personagem mudo.
> 3. **NEVER** use imagem de referência fora da proporção do vídeo (`AC-VID-001`).
> 4. **NEVER** avance para a cena N+1 sem `qc-NN.ir.json` com `status: APPROVED`.
> 5. **NEVER** rode mais de 3 tentativas por cena. Na quarta, pare e entregue o diagnóstico.
> 6. **NEVER** escreva no roteiro câmera 360°, texto dentro da cena, objeto trocando de mão ou fragmentos pequenos em movimento.
> 7. **NEVER** prometa difusão no backend `local`. Ele só renderiza cena determinística.

---

## 3. Comandos de Verificação & Testes de Terminal

- `uv run python -I skills/legoloop-video-generativo/scripts/video_ir_gate.py --help` (esperado `exit code 0`)
- `... video_ir_gate.py --saida out/01_intake.json intake --ir-dir <pasta>` (esperado `exit code 0`)
- `... video_ir_gate.py --saida out/02_roteiro.json validar story --ir-dir <pasta>` (esperado `exit code 0`)
- `... video_ir_gate.py --saida out/03_biblia.json validar bible --ir-dir <pasta>` (esperado `exit code 0`)
- `... video_ir_gate.py --saida out/04_keyframes.json validar art --ir-dir <pasta>` (esperado `exit code 0`)
- `... video_ir_gate.py --saida out/06_audio.json validar audio --ir-dir <pasta>` (esperado `exit code 0`)
- `... video_ir_gate.py --saida out/07_cenas.json validar scene --ir-dir <pasta>` (esperado `exit code 0`)
- `... video_ir_gate.py --saida out/08_qc.json qc-lote --ir-dir <pasta>` (esperado `exit code 0`)
- `... video_ir_gate.py --saida out/09_master.json montar --ir-dir <pasta>` (esperado `exit code 0`)
- `legoloop validate "$DAG_DO_PROCESSO"` (esperado `exit code 0`)

Os anticorpos ficam em `references/anticorpos-video.md`. Os scripts `qc_5pontos.py` e `montar_cadeia.py` foram copiados da skill de vídeo do Muse em `.agents/skills`.

---

## 4. Stop-Gates

- **Aprovação do rascunho** antes de gastar cota (nó `e05_aprovar_rascunho`).
- **Aprovação da entrega** depois de assistir ao master (nó `e10_aprovar_entrega`).
- **Critério de parada:** qualquer gate com `exit_code` diferente de 0 interrompe o Processo. Corrija o contrato IR e rode o nó de novo.

---

## 5. Contrato de I/O do Processo

```json
{
  "consumes": "Artifact:IntakeIR",
  "produces": "Artifact:MasterVideoIR",
  "variaveis": ["IR_DIR"],
  "artefatos": ["out/01_intake.json", "out/02_roteiro.json", "out/03_biblia.json", "out/04_keyframes.json", "out/06_audio.json", "out/07_cenas.json", "out/08_qc.json", "out/09_master.json"],
  "gate_final": "out/09_master.json com exit_code 0"
}
```

---

## 6. Mapa de Nós do DAG Canônico

- `n01_e01_intake` (script): roda `intake`. Produz `out/01_intake.json`.
- `n02_e02_roteiro` (script): roda `validar story`. Produz `out/02_roteiro.json`.
- `n03_e03_biblia` (script): roda `validar bible`. Produz `out/03_biblia.json`.
- `n04_e04_keyframes` (script): roda `validar art`. Produz `out/04_keyframes.json`.
- `n05_e05_aprovar_rascunho` (stop_gate): o humano aprova o rascunho antes de gastar cota.
- `n06_e06_audio` (script): roda `validar audio`. Produz `out/06_audio.json`.
- `n07_e07_cenas` (script): roda `validar scene`. Produz `out/07_cenas.json`.
- `n08_e08_qc` (script): roda `qc-lote`. Produz `out/08_qc.json`.
- `n09_e09_montar` (script): roda `montar`. Produz `out/09_master.json`.
- `n10_e10_aprovar_entrega` (stop_gate): o humano aprova o master.
