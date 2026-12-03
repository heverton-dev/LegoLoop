Você é o worker TICK-SB-01 do enxame Studio Brain. Faça só este ticket.
Título: Inicialização da estrutura de diretórios, go.mod, Go 1.24, migration SQLite e testes de arquitetura
Critérios da SPEC: AC-01.1 a AC-01.5. Leia cada AC em docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md (raiz C:/Users/trcnologia/Desktop/LegoLoop) e as seções 1 a 4 da SPEC.
Arquivos permitidos: go.mod, go.sum, migrations/0001_init.sql, internal/platform/**/*.go e os _test.go do mesmo pacote. Não escreva em nenhum outro arquivo.
Dependências já prontas: nenhuma (é a camada 1).
Leis: seção 2 de C:/Users/trcnologia/Desktop/LegoLoop/docs/plans/2026-12-03_PROMPT_SWARM_AGY_STUDIO_BRAIN.md. Leia antes de começar.
TDD: escreva primeiro o teste de cada AC e rode-o falhando; depois o código mínimo; depois refatore.
Todo comando com timeout Ns e < /dev/null. Sem servidor no shell. Sem go get, sem go mod tidy, sem commit.
Validação final obrigatória: go test -v ./... && go vet ./...
Ao terminar, publique o resultado:
legoloop swarm post -dir C:/Users/trcnologia/Desktop/LegoLoop/.legoloop-swarm/studio-brain -from TICK-SB-01 -to @coordenador -body "FIM TICK-SB-01 exit=0 ACs=AC-01.1,AC-01.2,AC-01.3,AC-01.4,AC-01.5 arquivos=go.mod,migrations/0001_init.sql,internal/platform"
Se travar ou precisar de algo fora da fronteira, publique "BLOQUEIO TICK-SB-01 <motivo>" e pare.
