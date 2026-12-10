---
id: INTENT-adequacao-dag-v5-plano-b-ciclo-3
status: APPROVED
date: 2026-12-10
schema_version: 2
upstream: [REPORT-adequacao-dag-v5-plano-b-ciclo-2, REPORT-adequacao-dag-v5-plano-b-ciclo-1]
covers: [B3-leitura-v5, B2-onda-2, B2-onda-3, B3-swap]
---

# INTENT: Plano B, ciclo 3 (leitura do v5 e swap)

> Data: 2026-12-10
> Status: APPROVED (Stop-Gate 01: o usuário respondeu "1", aceitou P1 a P9 e autorizou a mudança em `internal/dag`)
> Origem: ciclo 2 aceito pelo usuário com "1". O v5 está gravado ao lado do legado em 32 Processos.
> Pedido de autorização: este ciclo muda `internal/dag`, que o ciclo 2 manteve intacto.

## 1. Objetivo

O código de produção lê o v5 e o legado pelo mesmo caminho.
O swap troca o legado pelo v5 em um Processo piloto, e reverter é um `mv`.
Depois do piloto, as ondas 2 e 3 recebem o v5 ao lado do legado.

## 2. Achados do ciclo 2 que a INTENT usa

- F1 `dag.Parse` recusa o major 5 (`internal/dag/parse.go:74`). Nenhum código de produção chama `dag.ParseV5`.
- F2 Quinze arquivos de `internal/` chamam `dag.Parse`: `cli` (3), `espinha`, `fabricar`, `mcp`, `orchestrix`, `processo`, `studio` (3), `studioapps` (2) e `studiodoc` (2). Três ferramentas em `tools/` também chamam.
- F3 O sentinela `TestSentinelaV5` falha de propósito quando o bloqueio muda. O ciclo 3 atualiza esse teste junto com o código.
- F4 Os IDs v5 repetem o prefixo do legado (`n06_n06_sg_aprovacao`). O ciclo 3 decide se corrige antes de o v5 virar a fonte.
- F5 Restam 8 Processos com mais de 7 nós (onda 2) e 12 com subprocesso (onda 3).

## 3. Decisões abertas (cada uma com sugestão)

- P1 Escopo: sugestão leitura do v5 mais swap do piloto. Motivo: é o que desbloqueia o resto e tem risco menor que mudar 15 consumidores de uma vez.
- P2 Leitura: sugestão um ponto único de leitura em `internal/dag` que detecta o major e devolve a mesma estrutura de domínio aos consumidores. Os 15 consumidores passam a chamar esse ponto, em lotes pequenos, com teste por lote.
- P3 Paridade: sugestão fixture dourado nos dois dialetos no piloto. Os mesmos artefatos saem do legado e do v5.
- P4 Swap: sugestão fazer o swap só do piloto `legoloop-fabricar`, depois do Stop-Gate [1]/[2]/[0], com backup `.legoloop-bak`.
- P5 Estado: sugestão provar por hash que `triagem.json`, `memoria_execucao.json`, `anticorpos.json` e `progresso.json` do piloto seguem válidos depois do swap. O baseline B2 já cobre isso.
- P6 IDs: sugestão corrigir o prefixo duplicado no montador antes do swap, porque o alias `ids.v5.json` do ciclo 2 já existe e a migração fica pequena.
- P7 Ondas 2 e 3: sugestão gravar ao lado, sem swap, só depois do swap do piloto passar. Subprocesso fica por último.
- P8 Ferramentas de `tools/`: sugestão fora do escopo. O ciclo registra a lista para o ciclo 4.
- P9 Ciclo: sugestão um ciclo, com baseline primeiro e gate humano só no último ticket.

## 4. Fora do escopo

- Swap em massa dos demais Processos.
- Espelhos C2, exemplos C4 e as ferramentas de `tools/`.
- Virar o padrão do `fabricar`.
- Commit e push sem pedido do usuário.

## 5. Riscos

- Mudar `internal/dag` afeta 15 consumidores: mitigado por lotes pequenos e por teste em cada lote.
- O swap do piloto altera um Processo vivo: mitigado por backup, baseline por hash e reversão com `mv`.
- Um consumidor pode depender de campo que o v5 não representa (o trigger aparece em 155 de 163 DAGs): o REPORT lista a perda por consumidor.

---

**STOP-GATE 01 DE AUDITORIA HUMANA:**
*A INTENT atende à sua expectativa? Responda P1 a P9 (ou aceite as sugestões).*
*Autorize de forma explícita a mudança em `internal/dag`.*
*Somente depois disso a SPEC do ciclo 3 pode ser escrita.*
