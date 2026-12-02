# Micro — Passo a passo

## Subcomandos

```bash
legoloop studio-architect classificar   --slug agenda --porte medio [--legado] --dest .
legoloop studio-architect especificacao [--legado] --dest .
legoloop studio-architect fundacao      --slug agenda [--dominio-base DOMINIO] [--force] --dest .
legoloop studio-architect fatia         --fatia pedidos --dest .
legoloop studio-architect gate          --slug agenda [--sem-vuln MOTIVO] [--sem-visual MOTIVO] [--empacotar] --dest .
legoloop studio-architect empacotar     --slug agenda --dest .
```

Todos aceitam `--json`. A saída é `0` para ok, `1` para reprovado ou falha e `2` para uso incorreto.

## Porte e motor

- `micro`: Tier 1, JSON atômico.
- `medio`: Tier 2, SQLite WAL.
- `macro`: Tier 3, PostgreSQL com `pgx/v5`.

## A especificação e a pausa humana

1. O agente grava `especificacao.md` com 4 seções de texto.
2. O agente mostra a especificação e pede `[1] seguir | [2] personalizar | [0] cancelar`.
3. Com `[1]`, o agente grava `especificacao.json` com `aprovado: true` e a data.
4. O n03 só roda com os dois arquivos válidos.

Em refatoração legada, a Matriz de Rastreabilidade lista cada item original com origem, destino, status e justificativa.

## O Quality Gate

O n05 roda 13 checks e não pára no primeiro que reprova:

1. `go-vet`
2. `go-test-race`
3. `arch-vsa`
4. `web-modais`
5. `web-emoji`
6. `web-hex`
7. `manifesto`
8. `stack`
9. `dockerfile`
10. `arquivos-proibidos`
11. `http-raiz`
12. `govulncheck`
13. `visual-1280-390`

## Dispensas

- `govulncheck` ausente reprova. `--sem-vuln "<motivo>"` dispensa.
- O check visual exige `visual.json` depois do `legoloop web-qa`. `--sem-visual "<motivo>"` dispensa.
- Todo check dispensado guarda o motivo no `gate.json`.

## Armadilha do `//go:embed`

O `//go:embed web` só enxerga pastas abaixo do pacote que o declara. Em `cmd/server/` ele não alcança o `web/` da raiz. O check `http-raiz` compila e sobe o app de verdade, por isso reprova esse defeito.

## Provas

- Cobertura do motor acima de 95% e `legoloop validate` do DAG com exit 0.
- Testes de integração com `go` real: fatia aprovada, fatia reprovada por `go vet`, import cruzado barrado pelo `arch_test`, `GET /` com 200 e `GET /` com 301 reprovado.
