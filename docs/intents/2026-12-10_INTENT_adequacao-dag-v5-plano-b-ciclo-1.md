---
id: INTENT-adequacao-dag-v5-plano-b-ciclo-1
status: APPROVED
date: 2026-12-10
schema_version: 2
upstream: [REPORT-adequacao-dag-v5-2, REPORT-adequacao-dag-v5-fase-6]
covers: [B0, B1, B3-passos-1-a-4]
---

# INTENT: Plano B, ciclo 1 (inventário e migração em modo dry-run)

> Data: 2026-12-10
> Status: APPROVED (Stop-Gate 01: o usuário respondeu "1" e aceitou as sugestões P1 a P9)
> Origem: REPORT mestre `docs/reports/2026-12-10_REPORT_adequacao-dag-v5-2.md` (Seção 9: B0, B1, B2 e B3).
> Base: Plano A concluído até a Fase 6 (Fases 5 e 6 commitadas). A Fase 7 (virada) depende da meta do Plano B.

## 1. Objetivo

O operador roda um comando e recebe o inventário de todos os DAGs do repositório, cada um com a sua classe (C1 a C4).
O operador roda `legoloop migrar-v5 <slug> --dry-run` e vê o DAG v5 proposto, a tabela `legacy_id` para `id` e a prova de cobertura dos artefatos e gates do legado.
Nenhum arquivo legado muda neste ciclo. O swap e a migração real ficam para o ciclo 2.

## 2. Itens do plano mestre

- B0 Inventário e triagem: JSON datado com caminho, nós, tipos, IDs incompatíveis, bloqueios e classe de cada DAG.
- B1 Pré-requisitos por DAG: decisão dos DAGs de 1 nó e tabela `legacy_id` para `id` por processo.
- B3 passos 1 a 4: dry-run com o v5 proposto, validação nos dois validadores (Go e oráculo Python) e prova de cobertura de `output.artifact` e `output.gate`.
- Fica para o ciclo 2: B2 (ondas), B3 passos 5 a 8 (fixture dourado, stop-gate, swap atômico, atualização de skill e livro).

## 3. Achados verificados no código

- F1 `legoloop migrar-v5` não existe. `grep -rln 'migrar-v5' internal cmd` não achou nada.
- F2 `internal/migrar/migrar.go` só sanea `processos/` e gera `triagem.json`. Ele lê o DAG por um tipo mínimo (`dagMinimo`) e não converte dialeto.
- F3 O acervo mudou desde a medição do REPORT mestre: `processos/` tem 75 arquivos `pipeline.dag.json` (igual) e `docs/dags/` tem 89 entradas (o REPORT contou 77 DAGs). O inventário refaz a contagem.
- F4 O REPORT mestre mede 1209 nós e só 21% dos IDs casam com o padrão v5 (`^n[0-9]{2,3}_[a-z0-9_]+$`). A conversão precisa de tabela de IDs.
- F5 O gerador v5 parte de um `Processo` (`processo.GerarDAGV5`). O DAG legado tem nós de tipos `skill`, `script`, `unit_no`, `stop_gate`, `subprocesso` e `mcp`, que não são etapas de `Processo`. O caminho legado para v5 ainda não existe.

## 4. Decisões abertas (cada uma com sugestão)

- P1 Escopo do ciclo: sugestão B0, B1 e o dry-run (B3 passos 1 a 4). Motivo: prova o caminho sem tocar o legado e dá a medida real antes das ondas.
- P2 Inventário: sugestão subcomando `legoloop migrar-v5 inventario` que grava `docs/reports/2026-12-10_INVENTARIO_DAG_V5.json` (sem a versão anterior no nome). Código novo em `internal/migrar`, sem mudar o arquivo atual.
- P3 Classes: sugestão regra mecânica. C1 é todo `processos/*/pipeline.dag.json`. C2 é DAG de `docs/dags/` com ROUTE ou processo de origem. C3 é o resto de `docs/dags/` (marcado `arquivado_v2`). C4 são exemplos e canais. Casos que a regra não decide saem como `indefinido` e o REPORT os lista.
- P4 DAGs de 1 nó: sugestão opção B do plano (peça única fora do v5), como `peca_unica.go` já trata. O inventário marca o bloqueio.
- P5 Conversão: sugestão mapear nó legado para nó v5 por tipo (skill para `agentic_cluster`, script para `deterministic`, stop_gate para `human_in_the_loop`, unit_no para `agentic_cluster`, subprocesso para `subprocess_call`) com um montador novo sobre os tipos de `internal/dag/v5`. O gerador `GerarDAGV5` não muda. Motivo: o legado não é um `Processo`.
- P6 Tabela de IDs: sugestão gerar `legacy_id` para `id` (`n01_<slug>`) no dry-run e imprimir. `ids.v5.json` só nasce no ciclo 2.
- P7 Prova de equivalência: sugestão o dry-run sai com código 1 se algum `output.artifact` ou `output.gate` do legado não tiver nó v5 que o cubra. Cobertura 100% é o aceite.
- P8 Legado intacto: sugestão baseline por hash dos 75 `pipeline.dag.json` e dos arquivos de `docs/dags/` antes e depois, como nas fases anteriores.
- P9 Ciclo: sugestão um ciclo único, baseline primeiro, gate humano só no último ticket.

## 5. Fora do escopo

- Qualquer swap, `pipeline.dag.legacy.json` e escrita em `processos/`.
- Fixture dourado e rodar processo nos dois dialetos.
- Virar o padrão do `fabricar` (Fase 7).
- Alterar `dag.Parse`, `internal/dag/v2.go`, `internal/dag/v5`, o runner e o gerador v5.

## 6. Riscos

- O mapeamento do nó `unit_no` e do `mcp` para o v5 pode perder semântica. O dry-run mostra o diff semântico e o REPORT lista o que não mapeia.
- `subprocesso` exige ordem topológica entre processos. O dry-run só avisa; a ordem fica no ciclo 2.
- O validador v5 exige no mínimo 2 nós. DAG de 1 nó sai como bloqueio, não como erro.
- O oráculo Python precisa de `python` no ambiente. Se faltar, o dry-run diz que o validador Python não rodou e reprova a etapa.

---

**STOP-GATE 01 DE AUDITORIA HUMANA:**
*A INTENT atende à sua expectativa? Responda P1 a P9 (ou aceite as sugestões).*
*Somente após a aprovação explícita do usuário, a SPEC do ciclo 1 pode ser escrita.*
