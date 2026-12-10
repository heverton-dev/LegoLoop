# REPORT: Fase 5 da adequação à DAG IR-First v5.3 (runtime, honestidade primeiro)

Data: 2026-12-10
SPEC: docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-5.md (APPROVED)
PLAN: docs/plans/2026-12-10_PLAN_adequacao-dag-v5-fase-5.md
Tickets: 15 (TICK-00.1 a TICK-09.2). Os 15 ficaram PASSED por `legoloop progresso validar` (`progresso status`: 15/15 PASSED). O gate humano final (TICK-09.2) foi liberado pelo usuário com a resposta "1". Build, `espinha verificar` e `go vet ./...` passaram no TICK-09.2.

## 1. Entregas

| Item | Entrega | Arquivo | Teste |
| :-- | :-- | :-- | :-- |
| A5.1 | `ConferirOndas` recalcula a camada por Kahn e compara com `wave` | internal/runtimev5/ondas.go | TestConferirOndas, TestConferirOndasCiclo, TestConferirOndasReal |
| A5.2 | `ConferirOrcamento`, `EstimarTokens`, `ErrSemOrcamento`, `ErrAndon` | internal/runtimev5/orcamento.go | TestOrcamentoZero, TestOrcamentoAndon, TestEstimarTokens |
| A5.2b | `orchestrix.PromptHermetico` e `runtimev5.MontarPrompt` | internal/orchestrix/prompt_hermetico.go, internal/runtimev5/prompt.go | TestPromptHermetico (2 pacotes), TestPromptRecusa |
| A5.3 | `Chave` e `Armazem` em SQLite WAL | internal/runtimev5/idempotencia.go, armazem.go | TestChave, TestArmazem |
| A5.4 | `Aprovar` e `ConferirAprovacao` com sha256 do nó | internal/runtimev5/aprovacao.go | TestAprovacaoExige, TestAprovacaoHash |
| A5.5 | `Disjuntor` e `Espera` com jitter determinístico | internal/runtimev5/disjuntor.go | TestDisjuntor, TestDisjuntorSondaFalha, TestEspera |
| A5.6 | `Auditoria` JSONL com `trace_id` e `span_id` | internal/runtimev5/auditoria.go | TestAuditoria |
| P2 | `Vinculos()` com status por contrato | internal/runtimev5/vinculos.go | TestVinculos, TestVinculosGeradorHonesto |
| Baseline | Hash do gerador v5 em 8 casos | internal/processo/baseline_f5_test.go | TestBaselineF5 |

## 2. Desvios da SPEC

1. `MontarPrompt` tem assinatura maior que a da SPEC: `MontarPrompt(o *orchestrix.Orchestrix, n, d, e Entrada, work)`. O `v5.Node` não carrega skill, artefato, gate, ContextIn nem Inputs. O tipo `Entrada` leva esses campos.
2. `PromptHermetico` é método de `*Orchestrix`, não função solta. O construtor depende de `SkillsDir` e `Vars`.
3. Nos tickets 02.2, 04.1, 05.2, 06.1, 07.1 e 08.1 escrevi teste e código no mesmo passo. O vermelho veio da falta do símbolo, não de uma execução separada. Os tickets 00.1, 01.1, 02.1, 03.1 e 03.2 tiveram vermelho executado e registrado.
4. `TestVinculos` prova que o `Test*` citado existe. A prova de que ele passa vem da execução do pacote inteiro (`go test ./internal/runtimev5/`).
5. A espera tem teto de 30 s mais jitter de até 50%, então o máximo real é 45 s.
6. Acrescentei `ModoJournal()` e `Fechar()` ao `Armazem`, fora da lista da SPEC, para provar o WAL e fechar o banco.

## 3. Achados e correções

1. A espinha tem a regra `erro-ignorado-acima-do-limite` com limite 0 em `internal/runtimev5`. O `_ = db.Close()` de `armazem.go` violava a regra. Corrigido com `errors.Join`. `go test ./internal/espinha` voltou a passar.
2. O `taxlinter` recusou o literal `human_in_the_loop` num teste. Removi o literal, que não era necessário.
3. O runtime v5 não tem chamador. Nenhum código do runner usa `runtimev5` ainda. A Fase 7 faz a ligação. O gerador segue emitindo `requires_runtime_adapter`.
4. OTel ficou adiado (P7). `otel_exporter` aparece em `Vinculos()` com status `deferred`.

## 4. Provas

- `go test -count=1 ./internal/runtimev5/`: ok.
- `go test -count=1 -run TestBaselineF5 ./internal/processo/`: ok.
- Suite global em lotes (cmd, docs, internal/*, scratch, skills, tools/*): todos os lotes com exit 0.
- `taxlinter` e `funclen` sem violação; `gofmt -l` vazio.
- `git diff --exit-code go.mod go.sum internal/dag/v2.go internal/dag/parse.go internal/dag/v5 internal/runner` saiu 0 no TICK-09.1.

## 5. Sugestões de melhoria

- TICK-04.1: `Chave` usa `:` como separador, como a fórmula pede. Campos com `:` podem colidir (`a:b`,`c` e `a`,`b:c`). Validar que `run_id` e `node_id` não têm `:` no Documento.
- TICK-06.1: o estado meio-aberto deixa passar toda chamada que chega nele. Limitar a uma sonda por vez.
- TICK-06.1: `Espera` usa base de 100 ms fixa. Ler a base e o teto de `retry_and_recovery` do documento.
- TICK-07.1: `Auditoria` usa `time.Now()`. Injetar o relógio, como no `Disjuntor`, para teste de `ts` exato.
- TICK-05.1: `Aprovar` não grava quem aprovou nem quando. Acrescentar autor e data ao `aprovacoes.json`.
- TICK-03.1: `MontarPrompt` não lê `Entrada` do documento. A Fase 7 deve montar `Entrada` a partir de `input_contracts` e `script_ref`.
- Fase 7: ligar `ConferirOndas`, `ConferirOrcamento`, `ConferirAprovacao`, `Registrar` e `Auditoria` no despacho do runner, e só então trocar `requires_runtime_adapter` por `implemented` no gerador.
