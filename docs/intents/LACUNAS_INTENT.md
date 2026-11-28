# Registro de lacunas da INTENT: Elevar Etapas a Processos

Data: 2026-11-28. Sessão: intv_1795871015465663000. Cada lacuna fecha por decisão do usuário no chat.

| # | Lacuna | Estado | Decisão |
| :--- | :--- | :--- | :--- |
| 1 | Etapas 6 e 8 sem Stop-Gate próprio | FECHADA | Todo Processo tem entrada, saída e Stop-Gate. Criar Stop-Gate de voz (aprovação de áudio) na Etapa 6 e Stop-Gate de vídeo (aprovação do render) na Etapa 8. Ambas viram Processos. |
| 2 | Nomes dos 14 Processos (Lei #15) | FECHADA | Padrão `legoloop-video-<área>-<etapa>`: roteiro-entrevista, -descoberta, -redacao; ativos-elenco, -cenarios, -storyboard; render-voz, -timeline, -mix, -cortes; distribuicao-revisao, -vitrine, -agenda, -aprendizado. |
| 3 | Destino dos comandos atuais | FECHADA | Os 4 compostos mantêm o nome atual; os comandos atuais seguem funcionando. |
| 4 | Pré-voo fora dos objetivos e critérios de sucesso | FECHADA | A INTENT reescrita traz o pré-voo nos objetivos (O3 e O4) e nos critérios (3 a 5). |
| 5 | Limite numérico de "milissegundos" | FECHADA | Orçamento de 300 ms por pré-voo, medido em teste mecânico. Só checagem local; sem rede dentro dele. |
| 6 | Inventário de dependências por Processo e SO alvo | FECHADA | Cada Processo declara `requisitos` em dados no seu `pipeline.dag.json` (nome, detecção, instalação, obrigatório ou opcional, por SO). SO alvo: Windows, Linux e macOS, mesmo sem poder testar nos três. |
| 7 | Stop-Gate de instalação nas 3 vias | FECHADA | Stop-Gate único: [1] eu instalo, [2] autorizo o pré-voo a instalar, [0] cancelar. CLI pergunta no terminal e, sem terminal interativo, para com erro claro. Agentes perguntam no chat. Studio mostra cartão com 3 botões. Nunca instala sem resposta humana. |
| 8 | Pré-voo agregador do macro; pré-voos atuais só verificam | FECHADA | Agregador no macro e em cada composto, sobre os filhos. Lê os `requisitos`, remove repetidos, emite relatório único, orçamento de 300 ms e mesmo Stop-Gate. Os pré-voos atuais evoluem: leem `requisitos`, abrem o Stop-Gate e ficam sem rede. |
| 9 | Tabela Etapa -> Processo com entrada, saída e Stop-Gate | FECHADA | Aprovada em `docs/intents/TABELA_ETAPA_PROCESSO.md` (14 linhas). |
| 10 | Destino da sonda HTTP de fontes | FECHADA | Vira o primeiro nó (Gate de entrada) de `legoloop-video-roteiro-descoberta`. Se falhar, Stop-Gate: tentar de novo ou seguir com o acervo local. |
| 11 | Chrome do Flow: 9222 em modo anexar; eliminar 9333 | FECHADA (ticket desta iniciativa) | Prova: resquícios de 9333 em internal/browser/browser.go:18,32; video/ativos/prevoo.go:181,319; video/roteiro/prevoo.go:55; drivers.go:25; scripts/flow_driver.py:2. O driver abre aba nova com `ctx.new_page()` (flow_driver.py:31,74) e `abrir-flow` lança Chrome, contra a regra do usuário (2026-11-25). |
| 12 | Prova de suporte a Windows, Linux e macOS | FECHADA | (1) `GOOS=linux go vet` e `GOOS=darwin go vet` além do Windows; (2) SO injetado nos testes do pré-voo; (3) matriz de CI com os três SO como recomendação. |
| 13 | Processo exigido por outro Processo | FECHADA | O pré-voo checa os artefatos de entrada (existência e schema). Se faltar, avisa qual Processo o produz e qual comando o roda. Nunca executa o Processo anterior sozinho. |
| 14 | Autonomia por graduação de Stop-Gates | REGISTRADA (fora desta INTENT) | `docs/backlog/BACKLOG_AUTONOMIA_STOPGATES.md`. |
| 15 | Macroprocesso de criação de canal | FECHADA (fora desta INTENT) | Macroprocesso separado, registrado em `docs/backlog/BACKLOG_MACRO_CANAL.md`. O kit de canal sai do escopo da vitrine. |
