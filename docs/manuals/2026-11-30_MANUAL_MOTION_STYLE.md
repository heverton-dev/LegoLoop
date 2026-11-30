# Manual Operacional — `legoloop-motion-style`

Data: 2026-11-30. Versão: 1.0.0.

## 1. Finalidade

Operar o Processo `legoloop-motion-style` para recriar o estilo de qualquer motion graphic em Remotion com identidade de marca definida em `BRAND.md`, stems de áudio procedural em WAV 48kHz e auditoria visual iterativa limitada a 2 rodadas.

Referências da cadeia amarrada:
- INTENT: `docs/intents/2026-11-30_INTENT_RECRIAR_O_ESTILO_DE_QUALQUER_M.md`
- SPEC: `docs/specs/2026-11-30_SPEC_RECRIAR_O_ESTILO_DE_QUALQUER_M.md`
- PLAN: `docs/plans/2026-11-30_PLAN_RECRIAR_O_ESTILO_DE_QUALQUER_M.md`
- ROUTE: `docs/routes/2026-11-30_ROUTE_RECRIAR_O_ESTILO_DE_QUALQUER_M.json`

## 2. Metodologia em 4 Etapas (Nós Canônicos)

1. **`n01_decodificar_estilo` (Decodificar estilo):** analisa o vídeo local ou URL de referência para extrair ritmo, cadência de cortes, transições e estrutura de movimento.
2. **`n02_planejar_marca_brand` (Planejar marca com `BRAND.md`):** lê `BRAND.md` (canal, formato, fps, cores hex, fonte, energia, som e regras nunca-fazer) e organiza o roteiro em cenas com tempo de leitura mínimo de `0.3s/palavra` e `0.8s` por cena.
3. **`n03_construir_remotion_audio` (Construir Remotion e áudio WAV 48kHz):** gera o bundle Remotion (`src/recreations` e configuração de cenas) e sintetiza stems separados de música e SFX em WAV PCM 16-bit 48000Hz com cabeçalho RIFF/WAVE validado por `ValidateAudioSpec`.
4. **`n04_auditar_corrigir_visual` (Auditar e corrigir visual):** avalia o resultado em motion e layout (ignorando a substituição de identidade do `BRAND.md`) com nota mínima `8.0/10`. Caso a nota fique abaixo de `8.0`, executa correções cirúrgicas (`CHANGE ONLY THIS`) com teto rígido de 2 rodadas; ao falhar na segunda rodada, o motor interrompe imediatamente com `ErrMaxRoundsExceeded`.

## 3. Comando CLI

```bash
legoloop motion-style --source <VIDEO_OU_URL> --brand <CAMINHO_BRAND.md> --style <STYLE_OPCIONAL> --script <ROTEIRO_OPCIONAL> --out <DIR_SAIDA> --json
```

Flags suportadas:
- `--source`: caminho do vídeo local ou URL de referência (obrigatório).
- `--brand`: caminho do arquivo `BRAND.md` com a identidade da marca.
- `--style`: caminho de arquivo de estilo pré-decodificado (opcional).
- `--script`: texto ou caminho do roteiro a aplicar nas cenas (opcional).
- `--out`: diretório de saída do bundle Remotion, vídeo e stems WAV 48kHz (obrigatório).
- `--json`: emite o contrato `MotionOutput` em JSON estruturado no stdout.

## 4. Contrato `BRAND.md`

O arquivo `BRAND.md` fornece as diretrizes consumidas por `ParseBrand` e `ParseAndApplyBrand`:
- Canal, formato e taxa de quadros (`fps`).
- Paleta de cores em hexadecimal (`#RRGGBB`).
- Tipografia principal e secundária.
- Nível de energia visual e perfil de som.
- Lista explícita de regras nunca-fazer.

## 5. Contrato de Áudio WAV 48kHz e Auditoria Visual

- **Áudio:** arquivos WAV separados para música (`MusicWAVPath`) e efeitos sonoros (`SFXWAVPath`), codificados em PCM 16-bit a exatamente `48000 Hz`.
- **Auditoria visual:** teto inegociável de `2` rodadas de correção. A aprovação exige `VisualScore >= 8.0`. Sem atingir o piso até a segunda rodada, o Processo aborta com `ErrMaxRoundsExceeded`.

## 6. Gates Mecânicos

```bash
go test -count=1 ./internal/motion/ ./internal/cli/ -run "Test|TestMotionStyle"
go vet ./...
go run ./tools/funclen internal
gofmt -l .
legoloop validate processos/legoloop-motion-style/pipeline.dag.json
go run ./tools/taxlinter skills/legoloop-motion-style
```

## 7. Stop-Gate Humano

Nenhuma renderização com `VisualScore < 8.0` é considerada aprovada. O limite de 2 rodadas só pode ser estendido por decisão explícita do usuário fora da execução automática.
