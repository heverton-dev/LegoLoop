Você é o worker TICK-SB-08 do enxame Studio Brain. Faça só este ticket.
Título: Inspecionadores de transcrições e JSONL dos harnesses (Claude, Agy, OpenCode, Mimo, OMP, Hermes)
Critérios da SPEC: AC-08.1 a AC-08.5. Leia cada AC em docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md (raiz C:/Users/trcnologia/Desktop/LegoLoop) e a seção 8 da SPEC.
Arquivos permitidos: internal/inspectors/**/*.go e os _test.go do mesmo pacote. Não escreva em nenhum outro arquivo.
Dependências já prontas: TICK-SB-01, 02, 03. Leia o código delas antes de escrever; não o altere.
Leis: seção 2 de C:/Users/trcnologia/Desktop/LegoLoop/docs/plans/2026-12-03_PROMPT_SWARM_AGY_STUDIO_BRAIN.md. Leia antes de começar.
TDD: escreva primeiro o teste de cada AC e rode-o falhando; depois o código mínimo; depois refatore.
Todo comando com timeout Ns e < /dev/null. Sem servidor no shell. Sem go get, sem go mod tidy, sem commit.
Validação final obrigatória: go test -v ./internal/inspectors && go vet ./internal/inspectors
Ao terminar, publique o resultado:
legoloop swarm post -dir C:/Users/trcnologia\Desktop\LegoLoop\.legoloop-swarm\studio-brain -from TICK-SB-08 -to @coordenador -body "FIM TICK-SB-08 exit=0 ACs=AC-08.1,AC-08.2,AC-08.3,AC-08.4,AC-08.5 arquivos=internal/inspectors"
Se travar ou precisar de algo fora da fronteira, publique "BLOQUEIO TICK-SB-08 <motivo>" e pare.
