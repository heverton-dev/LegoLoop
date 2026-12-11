---
name: legoloop-video-tutorial
description: Produz o showroom e os tutoriais em vídeo de uma aplicação real. A imagem vem da gravação do próprio app dentro de um mockup, a voz vem de narração neural com timestamps, e a saída é uma vitrine publicada no Studio Launcher. Quatro paradas humanas protegem catálogo, vídeos, deploy e escopo. Use quando o usuário pedir tutorial, showroom ou vitrine de vídeos de um app.
consumes: Artifact:TutorialBrief
produces: Artifact:LiveVitrineReceipt
artifact: out/16_publicar.json
gate: file_exists('out/16_publicar.json') && has_pattern('out/16_publicar.json', '"exit_code":\s*0')
suggested_model: sonnet
load: lazy
execution_modes: [cli, agente, estudio]
os_support: [windows, linux, macos]
harness_support: [any]
---

# legoloop-video-tutorial — Tutorial em vídeo de um app real

> **Autor:** LegoLoop  
> **Versão:** 1.0.0  
> **Origem:** sessão bffa61c0 (Studio Mapas) e a proposta de DAG de 17 nós de 2026-12-11.  

---

## 1. Contexto & Contratos de I/O

**Quando usar:** quando o usuário quiser vídeos de showroom e de uso das funções de uma aplicação real, com vitrine publicada.  
**Quando NÃO usar:** para vídeo gerado por IA (animação, cinema), use `legoloop-video-generativo`. Aqui não há pixel gerado: a imagem é a gravação real do app.

* **Consumes (Entradas Obrigatórias):**
  - `--ir-dir`: pasta de trabalho com os contratos IR da aplicação
  - `brief.ir.json`: `app_slug`, origem, escopo (`showroom`, `funcoes` ou `ambos`) e VPS (`empresarial` ou `pessoal`)
* **Produces (Saídas Mecânicas):**
  - `out/01_workspace.json` a `out/03_funcoes.json`: código isolado, marca real e funções com evidência do DOM
  - `out/05_roteiro_showroom.json` e `out/06_roteiro_funcoes.json`: roteiros de 30 a 45 s por função
  - `out/07_voz.json`: narração de 48 kHz medida por ffprobe
  - `out/08_render_showroom.json` e `out/09_captura.json`: Showroom e gravação real sem trecho parado
  - `out/10_mockup.json` e `out/11_qa.json`: tutoriais compostos e QA medido de novo
  - `out/13_vitrine.json` e `out/14_zip.json`: vitrine e pacote do Launcher
  - `out/16_publicar.json`: recibo com HTTP 200 público
* **Target Files (escopo de escrita permitido):**
  - A pasta `--ir-dir` (marca, roteiros, áudio, gravações, renders, vitrine e pacote) e a pasta `out/`.

### Posição no Macro Processo

Esta peça gera a vitrine de vídeos de um app. Os processos `legoloop-video-roteiro-*`, `legoloop-video-render-*` e `legoloop-video-distribuicao-*` oferecem peças de roteiro, render e distribuição. O nó do Showroom usa `legoloop-video-explicativo`.

### O que o gate faz e o que o agente faz

O script `tutorial_ir_gate.py` valida os 17 contratos IR e mede a mídia com ffprobe e ffmpeg. Ele não grava, não narra e não publica. Cada cluster tem um agente que produz o artefato e escreve o `*.ir.json`. O gate recusa o que não cumpre o contrato.

### Os 7 clusters

- **C01 Intake e governança:** o Orquestrador de Intake recebe o briefing e isola o código em leitura. Ele recusa credencial gravada.
- **C02 Design real:** o Extrator de Marca lê CSS, logo e favicon do app. O contraste do texto da marca passa de 7:1.
- **C03 Descoberta e roteiro:** o Arquiteto de Descoberta lista as funções com evidência do DOM. O Diretor de Tutorial escreve os roteiros de 30 a 45 s.
- **C04 Áudio e sincronia:** o Narrador gera WAV de 48 kHz com Edge-TTS PT-BR e mede cada passo com ffprobe.
- **C05 Captura real:** o Gravador usa Playwright e executa cada ação no timestamp da voz, com margem de 250 ms.
- **C06 Render e QA:** o Engenheiro de Render compõe o vídeo no `DeviceMockups.tsx`, mixa o áudio e mede duração, áudio e contraste da legenda.
- **C07 Vitrine e deploy:** o Engenheiro de Deploy gera a vitrine com `tutorial.py vitrine`, empacota o zip e publica no Launcher.

### Procedimento (passos determinísticos)

1. **Intake:** o humano confirma app, origem, escopo e VPS. O agente escreve `brief.ir.json`.
2. **Workspace:** o agente escreve `workspace.ir.json`. O script exige leitura somente, prévia com HTTP 200 e zero credencial.
3. **Marca:** o agente escreve `brand.ir.json`. O script calcula o contraste AAA do texto da marca.
4. **Funções:** o agente escreve `features.ir.json`. O script barra função sem evidência do DOM ou abaixo de 30 s.
5. **Aprovação do catálogo:** o humano aprova as funções, a marca e o escopo.
6. **Roteiros:** o agente escreve `showroom_script.ir.json` e `function_scripts.ir.json`. O script confere cena do catálogo motion, voz separada da tela, 30 a 45 s e zero dado pessoal.
7. **Voz:** o agente escreve `audio.ir.json`. O script mede cada WAV e exige 48 kHz.
8. **Render e captura:** o agente escreve `showroom_video.ir.json` e `raw.ir.json`. O script exige 16:9, CRF 14, marca só do BrandTheme e zero trecho parado.
9. **Mockup:** o agente escreve `tutorial_videos.ir.json`. O script confere o mockup, as prévias e as legendas em ordem.
10. **QA:** o agente escreve `qa_report.ir.json`. O script mede de novo cada tutorial.
11. **Aprovação dos vídeos:** o humano assiste às prévias e aprova.
12. **Vitrine e pacote:** o agente escreve `vitrine.ir.json` e `zip.ir.json`. O script recusa vídeo não aprovado e `.env` no zip.
13. **Confirmação do deploy:** o humano confirma VPS e subdomínio.
14. **Publicação:** o agente escreve `receipt.ir.json`. O script exige HTTP 200 no subdomínio confirmado.

---

## 2. Invariantes & Regras Negativas (Negative Guardrails)

> [!CAUTION]
> **REGRAS NEGATIVAS INVIOLÁVEIS (Zero Stubs):**
> 1. **NEVER** grave credencial em disco ou em IR (`AC-TUT-001`).
> 2. **NEVER** aceite contraste do texto da marca menor que 7:1 (`AC-TUT-002`).
> 3. **NEVER** roteirize função sem evidência real do DOM (`AC-TUT-003`).
> 4. **NEVER** use tela fictícia: a imagem é a gravação do app real (`AC-TUT-004`).
> 5. **NEVER** aceite áudio fora de 48 kHz nem tutorial abaixo de 30 s (`AC-TUT-005`).
> 6. **NEVER** publique vídeo sem aprovação humana (`AC-TUT-006`).
> 7. **NEVER** ponha `.env` ou segredo dentro do zip (`AC-ZIP-001`, `AC-TUT-007`).
> 8. **NEVER** publique em VPS ou subdomínio que o humano não confirmou (`AC-TUT-008`).

---

## 3. Comandos de Verificação & Testes de Terminal

- `uv run python -I skills/legoloop-video-tutorial/scripts/tutorial_ir_gate.py --help` (esperado `exit code 0`)
- `... tutorial_ir_gate.py --saida out/01_workspace.json validar workspace --ir-dir <pasta>` (esperado `exit code 0`)
- `... tutorial_ir_gate.py --saida out/02_marca.json validar brand --ir-dir <pasta>` (esperado `exit code 0`)
- `... tutorial_ir_gate.py --saida out/03_funcoes.json validar features --ir-dir <pasta>` (esperado `exit code 0`)
- `... tutorial_ir_gate.py --saida out/07_voz.json validar audio --ir-dir <pasta>` (esperado `exit code 0`)
- `... tutorial_ir_gate.py --saida out/11_qa.json validar qa --ir-dir <pasta>` (esperado `exit code 0`)
- `... tutorial_ir_gate.py --saida out/14_zip.json validar zip --ir-dir <pasta>` (esperado `exit code 0`)
- `... tutorial_ir_gate.py --saida out/16_publicar.json validar receipt --ir-dir <pasta>` (esperado `exit code 0`)
- `legoloop validate "$DAG_DO_PROCESSO"` (esperado `exit code 0`)

Os anticorpos ficam em `processos/legoloop-video-tutorial/ANTICORPOS.md`.

---

## 4. Stop-Gates

- **Intake** da aplicação, do escopo e da VPS (nó `e00_intake`).
- **Aprovação do catálogo** de funções e da marca (nó `e04_aprovar_catalogo`).
- **Aprovação dos vídeos** depois do QA (nó `e10_aprovar_videos`).
- **Confirmação do deploy** de VPS e subdomínio (nó `e13_aprovar_deploy`).
- **Critério de parada:** qualquer gate com `exit_code` diferente de 0 interrompe o Processo. Corrija o contrato IR e rode o nó de novo.

---

## 5. Contrato de I/O do Processo

```json
{
  "consumes": "Artifact:TutorialBrief",
  "produces": "Artifact:LiveVitrineReceipt",
  "variaveis": ["IR_DIR"],
  "artefatos": ["out/01_workspace.json", "out/02_marca.json", "out/03_funcoes.json", "out/05_roteiro_showroom.json", "out/06_roteiro_funcoes.json", "out/07_voz.json", "out/08_render_showroom.json", "out/09_captura.json", "out/10_mockup.json", "out/11_qa.json", "out/13_vitrine.json", "out/14_zip.json", "out/16_publicar.json"],
  "gate_final": "out/16_publicar.json com exit_code 0"
}
```

---

## 6. Mapa de Nós do DAG Canônico

- `n01_e00_intake` (stop_gate): o humano confirma app, escopo e VPS.
- `n02_e01_workspace` (script): roda `validar workspace`. Produz `out/01_workspace.json`.
- `n03_e02_marca` (script): roda `validar brand`. Produz `out/02_marca.json`.
- `n04_e03_funcoes` (script): roda `validar features`. Produz `out/03_funcoes.json`.
- `n05_e04_aprovar_catalogo` (stop_gate): o humano aprova catálogo e marca.
- `n06_e05a_roteiro_showroom` (script): roda `validar showroom_script`.
- `n07_e05b_roteiro_funcoes` (script): roda `validar function_scripts`.
- `n08_e06_voz` (script): roda `validar audio`.
- `n09_e07a_render_showroom` (script): roda `validar showroom_video`.
- `n10_e07b_captura` (script): roda `validar raw`.
- `n11_e08_mockup` (script): roda `validar tutorial_videos`.
- `n12_e09_qa` (script): roda `validar qa`.
- `n13_e10_aprovar_videos` (stop_gate): o humano aprova os vídeos.
- `n14_e11_vitrine` (script): roda `validar vitrine`.
- `n15_e12_zip` (script): roda `validar zip`.
- `n16_e13_aprovar_deploy` (stop_gate): o humano confirma VPS e subdomínio.
- `n17_e14_publicar` (script): roda `validar receipt`. Produz `out/16_publicar.json`.
