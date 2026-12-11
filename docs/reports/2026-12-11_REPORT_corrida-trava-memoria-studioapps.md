---
id: REPORT-corrida-trava-memoria-studioapps
status: DONE
date: 2026-12-11
schema_version: 2
upstream: [REPORT-adequacao-dag-v5-plano-b-ciclo-13]
---

# REPORT: corrida da trava em `internal/studioapps/memoria.go` (item avulso)

> Data: 2026-12-11
> Origem: item avulso listado no plano do Plano B, depois do ciclo 13.

## 1. Defeitos medidos

- D1 Roubo de trava velha com corrida. Dois agentes viam a mesma trava de mais de 30 s. O primeiro a trocava pela sua. O segundo apagava a trava nova, e os dois entravam juntos na região crítica. O teste de estresse perdeu 1 passo de 24 na rodada 3 (`memoria_trava_test.go`).
- D2 Acesso negado no Windows. Arquivo de trava em remoção pendente falha no `open` e no `remove` com `Access is denied`, e o código antigo tratava isso como erro fatal. O mesmo teste viu 6 erros desse tipo numa execução.
- D3 O `defer` do dono removia a trava sem conferir o dono. Quem teve a trava roubada apagava a trava do novo dono.

## 2. Correção (`internal/studioapps/memoria.go`)

- A trava guarda um código de dono (`tomarTrava`). Só o dono a solta (`soltarTrava`).
- O roubo passa por uma segunda trava, `.roubo`, e confere a idade de novo depois de pegar essa trava (`roubarTravaVelha`). Quem não a pega espera e tenta de novo.
- `ErrPermission` em `open` e em `remove` vira "ocupada, tente de novo". Outros erros continuam fatais.
- A API pública (`IniciarMemoria`, `MarcarPasso`, `LerMemoria`, `EncerrarMemoria`) não mudou.

## 3. Provas

- `TestTravaVelhaComVariosGravadoresNaoPerdePasso` falhava antes da correção e passou 5 vezes seguidas depois (`go test -count=5`).
- `TestSoltarTravaSoRemoveATravaDoDono` e `TestRoubarTravaVelhaIgnoraTravaNova` passam.
- `go test -race` passa em `TestTravaVelha*` e `TestMarcarPassoEmParalelo*`.
- `go test -count=1 ./internal/studioapps/` passa inteiro. `funclen`, `go vet`, `gofmt -l` e `espinha verificar` saem limpos.

## 4. Desvios e limites

- Não houve INTENT, SPEC nem TICKETS. Era uma correção avulsa de um arquivo, feita sob a autorização geral de execução sem interrupção.
- A exclusão mútua continua dependendo de a operação terminar em menos de 30 s. Se uma operação passar disso, outro agente pode roubar a trava dela. A operação da memória leva milissegundos.
- Se um agente morrer com a trava `.roubo` na pasta, o próximo agente a remove depois de 30 s. Essa remoção não tem segunda trava.

## 5. Sugestões de melhoria

- Trocar a trava por arquivo por uma trava do sistema (`LockFileEx` no Windows, `flock` no Linux) numa próxima rodada. Ela some sozinha quando o processo morre e não precisa de idade máxima.
