# Capítulo 3 — Operação Micro Passo a Passo

## Execução via CLI

```bash
legoloop motion-style \
  --source clipe_referencia.mp4 \
  --brand BRAND.md \
  --style estilo_decodificado.md \
  --script "Sua mensagem em cenas curtas." \
  --out ./saida_motion \
  --json
```

## Validação do DAG e Testes

```bash
legoloop validate processos/legoloop-motion-style/pipeline.dag.json
go test -count=1 ./internal/motion/ ./internal/cli/ -run TestMotionStyle
```
