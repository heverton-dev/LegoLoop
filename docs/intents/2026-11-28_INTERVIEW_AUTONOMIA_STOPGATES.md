# INTERVIEW: Autonomia por graduação de Stop-Gates

Data: 2026-11-28. Superfície escolhida pelo usuário: chat textual.

Sessão final: intv_1795885040202209700 (cofre de sessões). A sessão anterior, intv_1795883363149212800, foi descartada: o motor a finalizou com 10% de confiança e recusou novas respostas.

Origem: `docs/backlog/BACKLOG_AUTONOMIA_STOPGATES.md`.

Turnos relevantes:
1. Critério de graduação: N=7 execuções seguidas aprovadas sem correção humana, com taxa de concordância do teste mecânico em sombra, ou pedido explícito do humano por qualquer via (CLI, agentes, Studio).
2. Verificação do código a pedido do usuário: a memória de execução (`internal/triagem/memoria.go:51`) guarda só etapa e próximo passo; os anticorpos (`internal/brain/antibodies.go:65`) guardam erros; a pontuação recebe histórico 0,0 (`internal/matriz/generate.go:214`), então o histórico está desligado.
3. Persistência: `graduacao.json` na pasta do Processo, criado só na primeira execução de um Stop-Gate, só de acréscimo, alimentando `successRuns` e `totalRuns` (palpite aceito).
4. Reversão: falha do teste mecânico, mudança de contrato ou pedido explícito; o contador recomeça do zero (palpite aceito).
5. Limite: Stop-Gates de instalação de dependências e de publicação externa ficam sempre humanos (palpite aceito).
6. Espelho reconhecido com 3 correções: "sem correção humana", contador zerado na reversão e concordância de 100% nas 7 execuções (palpite aceito).

Espelho Canônico: `docs/intents/ESPELHO_CANONICO.md`.
