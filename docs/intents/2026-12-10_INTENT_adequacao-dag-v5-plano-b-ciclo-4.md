---
id: INTENT-adequacao-dag-v5-plano-b-ciclo-4
status: APPROVED
date: 2026-12-10
schema_version: 2
upstream: [REPORT-adequacao-dag-v5-plano-b-ciclo-3, REPORT-adequacao-dag-v5-plano-b-ciclo-2]
covers: [B3-swap-real-piloto, R5, AC-E03.1, B3-ferramentas, B2-pequenos]
---

# INTENT: Plano B, ciclo 4 (swap real do piloto e fechamento)

> Data: 2026-12-10
> Status: APPROVED (Stop-Gate 01: o usuário respondeu "1", aceitou P1 a P8 e autorizou a mudança em `internal/processo` e o swap real do piloto, sujeito ao gate imediatamente antes do comando)
> Origem: ciclo 3 aceito pelo usuário com "1". O REPORT propõe este ciclo.
> Pedido de autorização: este ciclo muda `internal/processo` (montador de IDs) e move um arquivo de Processo vivo (swap real).

## 1. Objetivo

O piloto `legoloop-fabricar` passa a usar o v5 no nome do DAG legado, e reverter continua sendo um comando provado.
Os IDs v5 deixam de repetir o prefixo do legado.
As três ferramentas de `tools/` leem pelo mesmo ponto, `dag.Ler`.
Os 23 Processos pequenos ganham uma decisão registrada.

## 2. Achados do ciclo 3 que o INTENT usa

- F1 O swap e o reverter existem e passaram em cópia temporária (`internal/migrar/v5_swap.go`, `TestSwapV5*`). Nenhum swap real foi feito.
- F2 O montador exige o formato `nNN_slug`: `internal/processo/v5_montar.go:119` compara o ID declarado com o calculado, e `v5_ondas.go:42` monta o ID. Por isso R5 e AC-E03.1 ficaram adiados.
- F3 Três ferramentas chamam `dag.Parse`: `tools/adequar5por5/main.go:58`, `tools/ajuste5por5/main.go:48` e `tools/route2dag/main.go:41`.
- F4 A `espinha` já lê o v5 no nome do legado (`TestVerificarUmDAGLeOV5ComoOLegado`). Outros pontos podem ler o DAG bruto sem `dag.Ler`.
- F5 Restam 23 Processos C1 fora das ondas. Todos reprovam por "pequeno demais para o DAG v5 (mínimo 3 etapas)".
- F6 O acervo tem 52 v5 e 32 backups `*.legoloop-bak` do ciclo 2. O piloto tem `triagem.json`, `memoria_execucao.json`, `anticorpos.json` e `ANTICORPOS.md`.

## 3. Decisões abertas (cada uma com sugestão)

- P1 Escopo: sugestão os quatro itens do REPORT em um ciclo, na ordem: ferramentas, IDs, swap real, pequenos. Motivo: o swap real vai por último e usa tudo que veio antes.
- P2 IDs: sugestão remover o prefixo duplicado no montador e regravar os 52 v5 com `--regravar`, que guarda o v5 antigo em `.legoloop-bak`. O `ids.v5.json` guarda o par antigo e novo. Motivo: o alias já existe e a regravação já é idempotente.
- P3 Estado do piloto: sugestão provar por hash que `triagem.json`, `memoria_execucao.json` e `anticorpos.json` seguem válidos depois do swap, e que nenhum guarda ID de nó do legado. Se algum guardar, o alias traduz.
- P4 Swap real: sugestão só o piloto `legoloop-fabricar`, com Stop-Gate [1]/[2]/[0] imediatamente antes do comando e backup em `.legoloop-bak/`. Depois do swap, rodar a `espinha`, os testes dos pacotes e a leitura do piloto por `dag.Ler`. O `--dry-run` do fabricar cria Processo novo e não serve de prova.
- P5 Reverter: sugestão provar o reverter no piloto real, uma vez, logo depois do swap, e só então decidir se mantém o v5 no lugar.
- P6 Ferramentas: sugestão trocar `dag.Parse` por `dag.Ler` nas três, e estender `TestConsumidoresUsamLer` para `tools/`. Motivo: hoje o teste varre só `internal` e `cmd`.
- P7 Pequenos (23 Processos): sugestão não migrar. O contrato do v5 pede 3 etapas no mínimo, e juntar Processos muda o domínio. Registrar a lista e o motivo no REPORT. Alternativa: peça única com justificativa, que exige mudar o contrato.
- P8 Ciclo: sugestão um ciclo, com baseline primeiro (B3 e B4 do estado do piloto) e gate humano só no swap real e no ticket final.

## 4. Fora do escopo

- Swap em massa dos outros 51 Processos gravados.
- Espelhos C2 e exemplos C4.
- Virar o padrão do `fabricar`.
- Leitura por `json.Unmarshal` direto em testes (`lerDagLegado`): não é código de produção.
- Commit e push sem pedido do usuário.

## 5. Riscos

- Mudar o montador de IDs afeta a regravação dos 52 v5: mitigado por `--regravar`, backup por arquivo e `TestParidadeV5` nos 52.
- O swap real altera um Processo vivo: mitigado por backup, baseline por hash, Stop-Gate antes do comando e reverter provado.
- Algum arquivo de estado pode guardar o ID de nó antigo: mitigado pela prova por hash e pelo alias.
- Pontos que leem o DAG bruto sem `dag.Ler` podem quebrar com o v5 no nome do legado: mitigado por uma busca por `json.Unmarshal` de DAG antes do swap, com o resultado no REPORT.

---

**STOP-GATE 01 DE AUDITORIA HUMANA:**
*A INTENT atende à sua expectativa? Responda P1 a P8 (ou aceite as sugestões).*
*Autorize de forma explícita a mudança em `internal/processo` e o swap real do piloto `legoloop-fabricar`.*
*Somente depois disso a SPEC do ciclo 4 pode ser escrita.*
