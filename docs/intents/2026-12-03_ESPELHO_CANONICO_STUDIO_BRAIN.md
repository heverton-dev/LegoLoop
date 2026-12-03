# 2026-12-03 Espelho Canônico Studio Brain

Sessão do motor: `intv_1796320026344882800`. Decisões D1 a D12 em `2026-12-03_INTERVIEW_STUDIO_BRAIN.md`.
Este registro substitui o Espelho do motor (code-fast). O motor confundiu Modo A com o banco, pôs a UI fora de escopo e deixou o critério de sucesso vago.
Status: reconhecido pelo usuário em 2026-12-03 ("Aceito"), incluindo a meta p95 de 300 ms e as fontes .gemini/tmp, Cline e Cursor fora da fase 1.

## resultado_esperado

Studio Brain (slug `studio-brain`, Tier 2, Go 1.24+, SQLite WAL `modernc.org/sqlite`, frontend Modo A, cor Orchid `#F0ABFC`).
É a memória de longuíssimo prazo das sessões dos 6 harnesses deste computador: claude, agy, mimo, opencode, omp e hermes.
A fase 1 entrega:

1. Ingestão de todas as sessões, com subagentes e sessões aninhadas ligados à sessão-mãe; sessões sem turno como metadado (D2).
2. Índice FTS5 (`unicode61 remove_diacritics 2`, BM25) com pedidos, respostas, erros de ferramenta e marcações `#` em estado `candidato` (D3, D7).
3. Abas Painel, Projetos, Harness, Calendário e Sessão, mais o campo de busca no cabeçalho (D3, D8).
4. Features 10 (sentinela de retenção), 11 (redação de segredos) e 15 (lançador de retomada, que absorve a 13) (D3, D10).
5. Atualização por gatilho nativo de cada harness com prova de disparo, varredura com cursor a cada 1 minuto e tarefa agendada do Windows (D5).
6. Cofre bruto completo, só de acréscimo, em membros gzip (D6).
7. Consulta do agente por `studio-brain recall`, com teto de 4 KB, pelas portas skill `legoloop-brain`, `/brain` nativo, linguagem natural e busca no app, nos 6 harnesses (D8).

## quem_se_beneficia

1. O operador deste computador, que hoje perde decisões antigas e não acha em qual sessão algo foi decidido.
2. Os agentes dos 6 harnesses, que recebem só os trechos relevantes sem estourar o contexto.

## por_que_agora

1. As fontes já somam cerca de 2,7 GB em 4,5 meses e não têm busca.
2. As transcrições podem sumir: o Claude caiu de 526 para 524 arquivos entre duas medições de hoje, e `cleanupPeriodDays` não está definido.
3. O faz-session descarta erros de ferramenta e ignora 76 subagentes do Claude e 229 arquivos do omp. Sem eles, os anticorpos não nascem.

## criterio_de_sucesso

Todos binários e verificados por teste ou comando:

1. Cobertura: por harness, sessões no índice = sessões na fonte na hora da carga inicial.
2. Fontes intactas: SHA-256 e mtime das fontes iguais antes e depois do ingest.
3. Redação: um corpus de teste com segredos plantados nas duas camadas dá zero vazamento no índice.
4. `recall` devolve no máximo 4 KB por padrão e cita harness, sessão, turno e data.
5. Latência: `recall` p95 abaixo de 300 ms sobre o índice completo (benchmark Go).
6. Frescor: sessão nova aparece no índice em até 1 minuto pela varredura e em até 5 s pelo gatilho provado.
7. Cofre: uma sessão de teste apagada da fonte continua legível e aparece marcada "fonte apagada, cópia no cofre".
8. Lançador: o comando copiado retoma a sessão no harness de origem, testado nos 6.
9. Spec v8: `go vet`, `go test -race`, `go test -tags=gate`, `arch_test.go` e `govulncheck` com saída 0; tela validada em 1280 px e 390 px; caderno de auditoria gerado.

## restricoes_inegociaveis

1. As 6 fontes são só leitura (SQLite `mode=ro`); nunca alterar nem apagar transcrições originais (D1).
2. Redação de segredos antes de gravar texto no índice (D10).
3. Bind só em 127.0.0.1; recusa endereço fora do loopback (D4).
4. Exceções declaradas à spec v8: sem deploy na VPS, sem SSO do Launcher (token local), sem widget.js externo (D4).
5. Tudo vale para os 6 harnesses; nada fica restrito a um harness (D8).
6. Spec v8: VSA, `arch_test.go`, `gate_test.go`, 14 Leis, zero `alert/confirm/prompt`, `100dvh`, AAA.
7. Comandos com `timeout Ns` e `< /dev/null`; nunca subir servidor pelo shell (AC-PROC-002/003).
8. Sem subagentes; sem commit ou push sem pedido; artefatos com nome datado.

## fora_de_escopo

1. Fase 2: features 2 (mapa de arquivos), 6 (curadoria), 12 (servidor MCP próprio) e gatilhos automáticos de anticorpo.
2. Fase 3: features 1, 3, 4, 5, 7, 8, 9 e 14; vetores e busca híbrida; injeção automática a cada pedido.
3. Aba Identidade White-Label (D11).
4. Ingestão e recall dentro do bigbrain.exe (D9).
5. Fontes fora dos 6 harnesses: `.gemini/tmp`, Cline e Cursor.
6. Qualquer escrita nas fontes dos harnesses.
