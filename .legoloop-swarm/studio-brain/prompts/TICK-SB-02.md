Você é o worker TICK-SB-02 do enxame Studio Brain. Faça só este ticket.
Título: Servidor HTTP stdlib, rotas principais, porta 47321, segurança de loopback e cookies HttpOnly
Critérios da SPEC: AC-02.1 a AC-02.5. Leia cada AC em docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md (raiz C:/Users/trcnologia/Desktop/LegoLoop) e a seção 2 da SPEC.
Arquivos permitidos: internal/server/**/*.go e os _test.go do mesmo pacote. Não escreva em nenhum outro arquivo.
Dependências já prontas: TICK-SB-01 (platform e migrations). Leia o código delas antes de escrever; não o altere.
Leis: seção 2 de C:/Users/trcnologia/Desktop/LegoLoop/docs/plans/2026-12-03_PROMPT_SWARM_AGY_STUDIO_BRAIN.md. Leia antes de começar.
TDD: escreva primeiro o teste de cada AC e rode-o falhando; depois o código mínimo; depois refatore.
Todo comando com timeout Ns e < /dev/null. Sem servidor no shell. Teste HTTP só com net/http/httptest. Sem go get, sem go mod tidy, sem commit.
Validação final obrigatória: go test -v ./internal/server && go vet ./internal/server
Ao terminar, publique o resultado:
legoloop swarm post -dir C:/Users/trcnologia\Desktop\LegoLoop\.legoloop-swarm\studio-brain -from TICK-SB-02 -to @coordenador -body "FIM TICK-SB-02 exit=0 ACs=AC-02.1,AC-02.2,AC-02.3,AC-02.4,AC-02.5 arquivos=internal/server"
Se travar ou precisar de algo fora da fronteira, publique "BLOQUEIO TICK-SB-02 <motivo>" e pare.
