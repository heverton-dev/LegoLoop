---
name: legoloop-motion-style
description: Use quando precisar executar o Processo legoloop-motion-style para recriar o estilo de qualquer motion graphic em Remotion com BRAND.md, áudio procedural WAV 48kHz e auditoria visual iterativa com teto de 2 rodadas. NÃO use para outros Processos.
consumes: Artifact:VideoAndBrand
produces: Artifact:MotionBundle
artifact: ${DATA}_MOTION_RECEIPT_${TEMA}.json
gate: exit_code == 0
suggested_model: none
---

# legoloop-motion-style — Recriação de Estilo de Motion Graphics em Remotion

> **Versão:** 1.0.0
> **Motor oficial:** `legoloop motion-style` (implementação em `internal/motion` e `internal/cli/motion_style.go`).
> **Regra de ouro:** Identidade estrita via `BRAND.md`, stems de áudio WAV PCM 16-bit 48000Hz separados (música e SFX) e auditoria visual com nota mínima `8.0/10` em no máximo 2 rodadas.

---

## 1. Contexto e Contratos de I/O

**Quando usar:** para recriar o estilo visual e rítmico de um motion graphic (vídeo local ou URL) em Remotion aplicando a identidade da marca em `BRAND.md`.
**Quando NÃO usar:** para múltiplos estilos simultâneos no mesmo comando, renderização acima de 4K ou qualquer outro Processo.

* **Consumes:** vídeo local ou URL (`--source`), arquivo `BRAND.md` (`--brand`), arquivo de estilo opcional (`--style`), roteiro opcional (`--script`) e diretório de saída (`--out`).
* **Produces:** bundle Remotion (`src/recreations` e plano de cenas), vídeo renderizado, stems de áudio WAV 48kHz separados (música e SFX) e recibo datado `${DATA}_MOTION_RECEIPT_${TEMA}.json` com `VisualScore >= 8.0`.

## 2. Procedimento (4 Nós Canônicos em Sequência)

1. **`n01_decodificar_estilo`** — Decodifica o vídeo ou URL de referência para extrair ritmo, transições, hierarquia de movimento e arquivo de estilo (`${DATA}_STYLE_${TEMA}.json`).
2. **`n02_planejar_marca_brand`** — Carrega `BRAND.md` (`ParseBrand` / `ParseAndApplyBrand`: canal, formato, fps, cores hex, fonte, energia, som e regras nunca-fazer) e gera o plano de cenas (`${DATA}_SCENE_PLAN_${TEMA}.json`) respeitando tempo de leitura (`>= 0.3s/palavra` e mínimo `0.8s` por cena).
3. **`n03_construir_remotion_audio`** — Constrói o projeto Remotion (`src/recreations` e configuração de cenas) e sintetiza os stems de áudio WAV PCM 16-bit 48000Hz separados (`${DATA}_AUDIO_MUSIC_${TEMA}.wav` e `${DATA}_AUDIO_SFX_${TEMA}.wav`), validando o cabeçalho RIFF/WAVE via `ValidateAudioSpec`.
4. **`n04_auditar_corrigir_visual`** — Executa a auditoria visual multimodal focada em motion e layout (sem penalizar a troca de identidade do `BRAND.md`), exigindo nota `>= 8.0/10`. Em caso de nota inferior, aplica correção cirúrgica (`CHANGE ONLY THIS`) com teto rígido de 2 rodadas; ao exceder 2 rodadas sem atingir `8.0`, interrompe com `ErrMaxRoundsExceeded`.

**Execução completa via CLI:**
```bash
legoloop motion-style --source <VIDEO_OU_URL> --brand <BRAND.md> --style <STYLE_OPCIONAL> --script <ROTEIRO_OPCIONAL> --out <DIR_SAIDA> --json
```

## 3. Invariantes e Regras Negativas

1. **NUNCA** execute mais de 2 rodadas de correção visual: ao falhar na segunda rodada, retorne `ErrMaxRoundsExceeded`.
2. **NUNCA** aceite áudio fora de WAV PCM 16-bit 48000Hz: música e SFX devem existir como stems separados validados por `ValidateAudioSpec`.
3. **NUNCA** ignore diretrizes ou regras nunca-fazer declaradas em `BRAND.md`.
4. **NUNCA** aceite entrada vazia (`SourcePath` ou `OutputDir` vazios retornam `ErrInvalidInput`) nem caminhos fora da raiz (`..`).
5. **NUNCA** crie artefatos de ciclo sem data no nome (Lei #19).

## 4. Comandos de Verificação

```bash
go test -count=1 ./internal/motion/ ./internal/cli/ -run "Test|TestMotionStyle"
legoloop validate <caminho_do_DAG_do_processo>
go run ./tools/taxlinter skills/legoloop-motion-style
```

## 5. Critério de Parada

- [ ] `n01_decodificar_estilo` concluído com estilo extraído.
- [ ] `n02_planejar_marca_brand` concluído com `BRAND.md` aplicado e tempo de leitura validado.
- [ ] `n03_construir_remotion_audio` concluído com bundle Remotion e stems WAV 48kHz validados.
- [ ] `n04_auditar_corrigir_visual` aprovado com `VisualScore >= 8.0` em até 2 rodadas.
- [ ] DAG validado por `legoloop validate` com exit code 0.

## 6. DAG e Nós Canônicos

| ID do Nó | Nome do Nó | Descrição |
| :--- | :--- | :--- |
| `n01_decodificar_estilo` | Decodificar estilo | Extrai ritmo, transições e estrutura de motion do vídeo ou URL de referência |
| `n02_planejar_marca_brand` | Planejar marca com BRAND.md | Aplica paleta hex, tipografia, energia, som e tempo de leitura às cenas |
| `n03_construir_remotion_audio` | Construir Remotion e áudio 48kHz | Gera bundle Remotion e stems WAV PCM 16-bit 48000Hz separados (música e SFX) |
| `n04_auditar_corrigir_visual` | Auditar e corrigir visual | Auditoria visual multimodal com nota >= 8/10 e teto rígido de 2 rodadas |

## 7. Biblioteca Global e Captura de Telas Reais (4 Caminhos)

- **Biblioteca compartilhada:** `docs/motion-style/library/` (`catalog.json`, `BrandTheme` e peças reutilizáveis incluindo `FlywheelScene` e `AppScreenShowcase`).
- **Perfis de marca:** `docs/motion-style/brands/<app>.json` (cores, fonte, badge e `logoPath` da aplicação).
- **Cascata de captura para `AppScreenShowcase` (sem armazenar senhas):**
  1. Pasta `screens/*.png` fornecida pelo operador.
  2. Pacote `.zip` ou código local da aplicação (extraído em diretório temporário para captura local 1920x1080 + extração de logo e tokens CSS).
  3. Sessão autenticada do Chrome na porta 9222.
  4. Rota pública ou modo demo online via Chromium Headless.
  - Se a aplicação exigir login e nenhum dos 4 caminhos existir, pare em Stop-Gate e solicite as capturas ao operador.
- **Isolamento Git (`scratch/`):** toda mídia gerada (`.mp4`, `.wav`, `.mp3`, `raw/`, `out/`, `previews/`) deve ser gravada obrigatoriamente em `docs/motion-style/<tema>/scratch/` (ignorado pelo `.gitignore`), mantendo versionados apenas `library/`, `brands/` e `pronuncia_ptbr.json`.
