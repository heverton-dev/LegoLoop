---
id: SPEC-adequacao-dag-v5-plano-b-ciclo-1
status: APPROVED
date: 2026-12-10
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-plano-b-ciclo-1]
covers: [R1, R2, R3, R4, R5, R6, R7, AC-E00.1, AC-E01.1, AC-E01.2, AC-E02.1, AC-E03.1, AC-E03.2, AC-E04.1, AC-E05.1, AC-E05.b, AC-E06.1, AC-NF.1, AC-NF.2]
---

# SPEC: Plano B, ciclo 1 (inventário e migração em dry-run para o DAG v5.3)

> **Status:** APPROVED (Stop-Gate 02: o usuário respondeu "1" e aceitou D1 a D12)
> **Data:** 2026-12-10
> **Autor:** Claude Code
> **Iteração:** Adequação ao DAG IR-First v5.3, Plano B, ciclo 1
> **Referência da Intenção:** [docs/intents/2026-12-10_INTENT_adequacao-dag-v5-plano-b-ciclo-1.md](../intents/2026-12-10_INTENT_adequacao-dag-v5-plano-b-ciclo-1.md)
> **Alvo Primário:** `internal/migrar` (código novo), `cmd/legoloop/migrar_v5.go`
> **Consome:** INTENT APPROVED (Stop-Gate 01; P1 a P9 aceitas) · **Produz:** TICKETS, PLAN, ROUTE e DAG do ciclo 1

---

## 1. Premissas Técnicas Assumidas

> [!IMPORTANT]
> Alerte no Stop-Gate 02 se alguma premissa estiver incorreta:
1. Runtime: Go conforme o `go.mod`. Nenhuma dependência nova.
2. O legado é `dag.DAG` (`internal/dag/types.go:196`) com nós `dag.Node` (`:146`). Os tipos são `skill`, `script`, `unit_no`, `stop_gate`, `subprocesso` e `mcp`.
3. O destino é `v5.Document` e `v5.Node` (`internal/dag/v5/documento.go`). `v5.Decodificar` e `v5.Validar` são o validador Go.
4. O oráculo Python está em `internal/dag/v5/oraculo/validate_dag_ir_v5.3.py` e o `python` existe no host.
5. `internal/migrar/migrar.go` e `cmd/legoloop/migrar.go` (subcomando `migrar` atual) não mudam. O comando novo é `migrar-v5`, em arquivos novos.
6. `dag.Parse`, `internal/dag/v2.go`, `internal/dag/v5`, `internal/processo`, o runner e `internal/runtimev5` não mudam.
7. O ciclo não grava em `processos/` nem em `docs/dags/`. A única escrita é o inventário em `docs/reports/` e, com a flag `--saida`, o v5 proposto numa pasta indicada pelo operador.
8. Sem variável global mutável. Funções com até 35 linhas. Sem os termos proibidos em código e comentários. Nenhum arquivo novo cita a versão anterior do dialeto.

---

## 2. Fronteiras de Ação

### Sempre
* Todo teste novo nasce vermelho antes do código.
* Baseline por hash dos DAGs legados antes e depois (Épico 00).
* Cada falha de conversão sai com o motivo. Nenhum nó some em silêncio.

### Perguntar antes
* Mudar o formato do `triagem.json` ou de qualquer arquivo de estado.
* Decidir uma classe que a regra mecânica não decide (sai como `indefinido`).

### Nunca
* Escrever em `processos/` ou `docs/dags/`.
* Editar os pacotes da premissa 6 ou o `internal/migrar/migrar.go`.
* Commit ou push sem pedido do usuário.

---

## 3. Requisitos

| ID | Requisito | Origem |
| :-- | :-- | :-- |
| R1 | `legoloop migrar-v5 inventario` grava `docs/reports/2026-12-10_INVENTARIO_DAG_V5.json` com todos os DAGs de `processos/` e `docs/dags/`. | B0, P2 |
| R2 | Cada DAG recebe uma classe (`C1`, `C2`, `C3`, `C4` ou `indefinido`) pela regra mecânica. | P3 |
| R3 | Cada DAG registra nós, tipos, IDs incompatíveis com `^n[0-9]{2,3}_[a-z0-9_]+$` e bloqueios (1 nó, `subprocesso`, `mcp`). | B0 |
| R4 | `legoloop migrar-v5 <slug> --dry-run` imprime a tabela `legacy_id` para `id` e o v5 proposto, sem gravar nada. | B1, P6 |
| R5 | A conversão mapeia os 6 tipos legados para `execution_type` e deixa o `legacy_id` em cada nó. | P5 |
| R6 | O v5 proposto passa em `v5.Decodificar` e no oráculo Python. Se o Python não rodar, a etapa reprova. | B3 passo 3 |
| R7 | A prova de cobertura confere 100% dos `output.artifact` e `output.gate` do legado. Cobertura menor sai com código 1 e a lista do que falta. | P7 |

---

## 4. Decisões de Projeto (para o Stop-Gate 02)

| ID | Decisão | Regra | Motivo |
| :-- | :-- | :-- | :-- |
| D1 | O código novo mora em `internal/migrar` com arquivos `inventario*.go`, `ids.go`, `v5_monta*.go`, `v5_cobertura.go`. | Premissa 5 | Reusa o pacote sem tocar o arquivo atual. |
| D2 | Classe C1 é todo `processos/*/pipeline.dag.json`. | P3 | Regra mecânica e testável. |
| D3 | Classe C2 é DAG de `docs/dags/` cujo `id` casa com um `processos/<slug>`. C4 é DAG em `docs/examples` ou nos canais. C3 é o resto de `docs/dags/`. Caso fora disso é `indefinido`. | P3 | Evita decidir à mão. |
| D4 | O inventorário ordena por caminho e não grava hora. Duas execuções dão o mesmo byte. | Determinismo | Permite teste de deriva. |
| D5 | Mapa de tipos: `skill` e `unit_no` viram `agentic_cluster`; `script` vira `deterministic`; `stop_gate` vira `human_in_the_loop`; `subprocesso` vira `subprocess_call`; `mcp` vira `mcp_call`. | P5 | Inverte o mapa D48 do Studio. |
| D6 | `id` novo é `nNN_<slug do legacy_id>` com NN pela ordem topológica. Colisão ganha sufixo `_2`. Nunca reusa texto de outro `id`. | P6 | O v5 exige o padrão. |
| D7 | `depends_on` usa os `id` novos. O `legacy_id` guarda o antigo. | D6 | Mantém o alias. |
| D8 | DAG de 1 nó sai com `bloqueio: peca_unica` e sem v5 proposto. Sem erro. | P4 | O v5 exige 2 nós. |
| D9 | `wave` vem das camadas de `dag.DAG.Layers()`. Ninguém digita `wave`. | Melhoria 3 do REPORT mestre | Consistência. |
| D10 | O cabeçalho do documento (política, observabilidade, roteamento, registro) usa os mesmos valores padrão do `GerarDAGV5`. O montador os copia em `internal/migrar` sem alterar `internal/processo`. | Premissa 6 | Evita acoplar o pacote. |
| D11 | O oráculo roda por `exec.CommandContext` com timeout de 30 s e saída lida em memória. | AC-PROC-003 | Nunca trava o canal. |
| D12 | Cobertura compara o conjunto de `output.artifact` e `output.gate` do legado com os de `output_contracts` e `quality_gate` do v5. | P7 | Prova de equivalência mínima. |

---

## 5. Contratos

### 5.1 Linha do inventário

```json
{"caminho": "processos/x/pipeline.dag.json", "classe": "C1", "nos": 5,
 "tipos": {"script": 2, "skill": 2, "stop_gate": 1},
 "ids_incompativeis": 3, "bloqueios": ["peca_unica"], "schema_version": 2}
```

O arquivo traz também `totais` por classe e por bloqueio.

### 5.B Comando

```
legoloop migrar-v5 inventario [--raiz .] [--saida arquivo]
legoloop migrar-v5 <slug> --dry-run [--dir processos] [--saida pasta]
```

Códigos de saída: 0 aceito, 1 cobertura ou validação reprovou, 2 uso errado.

### 5.3 Relatório do dry-run

Campos: `slug`, `ids` (lista `legacy_id`, `id`), `valido_go`, `valido_python`, `cobertura` (`artefatos`, `gates`, `faltando`), `bloqueios`.

---

## 6. Arquivos

| Arquivo | Ação |
| :-- | :-- |
| `internal/migrar/inventario.go` | novo: varredura, classe, bloqueios |
| `internal/migrar/ids.go` | novo: tabela `legacy_id` para `id` |
| `internal/migrar/v5_monta.go` | novo: nós e dependências |
| `internal/migrar/v5_monta_doc.go` | novo: cabeçalho do documento |
| `internal/migrar/v5_cobertura.go` | novo: prova de cobertura |
| `internal/migrar/v5_oraculo.go` | novo: chamada do oráculo Python |
| `cmd/legoloop/migrar_v5.go` | novo: comando `migrar-v5` e registro no despacho |
| `internal/migrar/baseline_b1_test.go` e `testdata/baseline_b1.json` | novos: hashes dos legados |
| `docs/reports/2026-12-10_INVENTARIO_DAG_V5.json` | gerado |

---

## 7. Critérios de Aceite e Testes

### Épico 00: baseline
* **AC-E00.1** Um teste grava o hash de cada `pipeline.dag.json` de `processos/` e de cada DAG de `docs/dags/`. O mesmo teste roda no fim e confere 0 diferença.

### Épico 01: inventário
* **AC-E01.1** Dado um diretório de fixtures com 5 DAGs, o inventário devolve classe, nós, tipos e bloqueios esperados.
* **AC-E01.2** O inventário real cobre 100% dos DAGs achados por `find`, e a soma dos totais por classe iguala a contagem.

### Épico 02: IDs
* **AC-E02.1** Todo `id` gerado casa com `^n[0-9]{2,3}_[a-z0-9_]+$`, é único no processo e a lista preserva o `legacy_id`. Entradas `TICK-1.2` e `SG-E1` geram `id` válidos.

### Épico 03: montagem
* **AC-E03.1** Cada tipo legado vira o `execution_type` do D5, e `depends_on` usa os `id` novos.
* **AC-E03.2** O documento montado passa em `v5.Decodificar` para um processo de 5 nós com os 3 tipos mais comuns.

### Épico 04: cobertura
* **AC-E04.1** Um legado com `output.artifact` sem nó v5 correspondente reprova e lista o item. Com tudo coberto, aceita.

### Épico 05: comando
* **AC-E05.1** `migrar-v5 <slug> --dry-run` não grava nada em `processos/` (hash igual antes e depois) e imprime o relatório 5.3.
* **AC-E05.b** O oráculo Python valida o v5 proposto de um processo piloto real. Python ausente reprova com mensagem.

### Épico 06: medida real
* **AC-E06.1** O dry-run roda nos 75 processos de `processos/`. O REPORT registra quantos aceitam, quantos reprovam e o motivo de cada reprovação.

### Não funcionais
* **AC-NF.1** `taxlinter internal/migrar`, `funclen`, `gofmt -l`, `go vet ./...` e `espinha verificar` sem violação. No máximo 24 `_ =` em `internal/cli`.
* **AC-NF.2** `git diff --exit-code` nos pacotes da premissa 6 e em `internal/migrar/migrar.go` dá 0.

---

## 8. Riscos

| Risco | Impacto | Mitigação |
| :-- | :-- | :-- |
| `unit_no` e `mcp` perdem semântica no v5 | Médio | O dry-run lista cada nó sem mapa direto. O REPORT conta e propõe a regra do ciclo 2. |
| Cabeçalho copiado diverge do `GerarDAGV5` | Médio | Teste compara o cabeçalho montado com o de `GerarDAGV5` num processo mínimo. |
| `subprocesso` exige ordem entre processos | Médio | O dry-run só marca o bloqueio. A ordem topológica fica no ciclo 2. |
| Cobertura de 100% reprova quase tudo | Baixo | Reprovação é dado do ciclo, não falha. O REPORT mede e orienta o ciclo 2. |
| Oráculo Python lento ou ausente | Baixo | Timeout de 30 s e mensagem clara (D11). |

---

## 9. Handoff de Governança

* Próximo: `legoloop fabricar plano` gera TICKETS, PLAN, ROUTE e DAG. Cada épico vira 1 ou 2 tickets. Só o último ticket tem `human_gate_after: true`.
* Fica para o ciclo 2: ondas, fixture dourado, swap atômico, `ids.v5.json` em disco e `unit_no` com regra própria.

---

**STOP-GATE 02 DE AUDITORIA HUMANA:**  
*A SPEC atende à sua expectativa? Responda D1 a D12 (ou aceite as sugestões).*  
*Somente após a aprovação explícita do usuário, os tickets do ciclo 1 podem ser gerados.*
