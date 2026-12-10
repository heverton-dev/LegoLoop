---
id: INTENT-adequacao-dag-v5-plano-b-ciclo-2
status: APPROVED
date: 2026-12-10
schema_version: 2
upstream: [REPORT-adequacao-dag-v5-plano-b-ciclo-1, REPORT-adequacao-dag-v5-2]
covers: [B2-onda-0, B2-onda-1, B3-passos-2-a-7]
---

# INTENT: Plano B, ciclo 2 (migração real dos Processos aceitos)

> Data: 2026-12-10
> Status: APPROVED (Stop-Gate 01: o usuário respondeu "1" e aceitou as sugestões P1 a P10)
> Origem: ciclo 1 aceito pelo usuário. Medida real: 52 aceitos e 23 reprovados (`docs/reports/2026-12-10_MEDIDA_REAL_DAG_V5.json`).
> Decisão já tomada pelo usuário: os 23 Processos pequenos ficam no formato legado, como exceção declarada.

## 1. Objetivo

O operador roda `legoloop migrar-v5 <slug>` sem a bandeira de dry-run e grava o DAG v5 ao lado do legado.
O operador roda o Processo nos dois dialetos e confere os mesmos artefatos.
Só depois do Stop-Gate humano o swap atômico troca o legado pelo v5, e reverter é um `mv`.
Os 23 Processos pequenos saem numa lista fixa de exceção, com o motivo.

## 2. Itens do plano mestre

- B1 restante: tabela `legacy_id` para `id` gravada em `processos/<slug>/ids.v5.json`.
- B2 onda 0: um Processo piloto com `script`, `skill` e um `stop_gate`, ponta a ponta.
- B2 onda 1: os Processos aceitos de 3 a 7 nós sem `subprocesso`.
- B3 passo 2 (gravar ao lado), passo 5 (fixture dourado nos dois dialetos), passos 6 e 7 (Stop-Gate e swap).
- Fica para o ciclo 3: ondas 2 e 3 (standard e subprocesso), espelhos C2, exemplos C4, B3 passo 8 em massa e a virada do `fabricar`.

## 3. Achados do ciclo 1 que a INTENT usa

- F1 O montador e a cobertura existem e passam em 52 dos 75 Processos vivos (`TestMedidaRealV5`).
- F2 O gerador v5 não guarda o caminho de `output.artifact`. O montador o ancora em `runtime_binding.artifact_path`.
- F3 O ciclo 1 não gravou nada em `processos/`. O ciclo 2 é o primeiro a gravar, por isso tem gate humano e backup.
- F4 O bloqueio trigger aparece em 155 de 163 DAGs. O v5 não o representa, e a migração precisa dizer o que acontece com ele.

## 4. Decisões abertas (cada uma com sugestão)

- P1 Escopo: sugestão onda 0 (1 piloto) mais onda 1. Motivo: prova o caminho inteiro e migra a maioria de menor risco, sem fan-out nem subprocesso.
- P2 Piloto: sugestão escolher por regra mecânica o menor Processo aceito que tenha `script`, `skill` e `stop_gate`. O ciclo lista o escolhido na SPEC.
- P3 Gravação ao lado: sugestão `<slug>/<nome>.v5.json` ao lado do legado, sem sobrescrever. A bandeira `--gravar` liga a escrita, e o padrão continua dry-run.
- P4 Tabela de IDs: sugestão gravar `ids.v5.json` por Processo na mesma operação, com `legacy_id` mantido.
- P5 Estado: sugestão NÃO reescrever `triagem.json`, `memoria_execucao.json`, `anticorpos.json` e `progresso.json` neste ciclo. O legado segue ativo e o estado só muda no swap. Teste novo falha se o estado cita ID inexistente.
- P6 Dialeto duplo: sugestão provar a paridade com o fixture dourado só no piloto. Os demais passam por validador Go, oráculo Python e cobertura.
- P7 Swap: sugestão fazer o swap só do piloto, depois do Stop-Gate [1]/[2]/[0]. O swap em massa das outras ondas só ocorre com ordem explícita do usuário, em ciclo próprio.
- P8 Prova de leitura: sugestão antes do swap provar que `dag.Parse` e o runner leem o v5 do piloto. Se não leem, o ciclo para e reporta, sem mexer em `internal/dag`.
- P9 Exceção dos 23: sugestão arquivo `docs/reports/2026-12-10_EXCECAO_DAG_V5.json` gerado do dry-run, com slug e motivo. Um teste falha se um Processo entrar ou sair da lista sem registro.
- P10 Ciclo: sugestão um ciclo único, backup e baseline primeiro, gate humano só no último ticket.

## 5. Fora do escopo

- Swap em massa, ondas 2 e 3, espelhos C2, exemplos C4.
- Reescrever estado de execução dos Processos.
- Mudar `internal/dag`, `internal/processo`, o runner ou o gerador v5.
- Virar o padrão do `fabricar`.
- Commit e push sem pedido do usuário.

## 6. Riscos

- Primeira escrita em `processos/`: mitigada por backup `.legoloop-bak`, gravação ao lado e baseline por hash.
- O runner pode não ler o v5 hoje: a prova P8 decide antes de qualquer swap.
- O trigger legado não tem destino no v5: o relatório de cada Processo lista a perda.
- A ancoragem em `runtime_binding` pode divergir de uma evolução futura do gerador: o REPORT registra o risco.

---

**STOP-GATE 01 DE AUDITORIA HUMANA:**
*A INTENT atende à sua expectativa? Responda P1 a P10 (ou aceite as sugestões).*
*Somente após a aprovação explícita do usuário, a SPEC do ciclo 2 pode ser escrita.*
