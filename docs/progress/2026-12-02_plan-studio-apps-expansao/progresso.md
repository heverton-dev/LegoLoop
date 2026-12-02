---
schema: progresso.v1
iniciativa: "SX"
plano: "docs/plans/2026-12-02_PLAN_STUDIO_APPS_EXPANSAO.md"
atualizado_em: "2026-12-02T00:00:00Z"
---

# Progresso Vivo: SX

> Gerado automaticamente a partir do estado validado por Gate. Não edite à mão.

## Resumo

| Total | Aprovados (PASSED) | Em andamento (IN_PROGRESS) | Reprovados (FAILED) | Bloqueados (BLOCKED) | Pendentes (PENDING) |
|---:|---:|---:|---:|---:|---:|
| 25 | 0 | 0 | 0 | 0 | 25 |

## Ponto de Retomada (Em Andamento)

| Ticket | Épico | Responsável | Último registro |
|---|---|---|---|
| nenhum | - | - | - |

## Reprovados ou Bloqueados

| Ticket | Épico | Estado | Exit | Prova |
|---|---|---|---:|---|
| nenhum | - | - | - | - |

## Pendentes

| Ticket | Épico | Título | Critérios |
|---|---|---|---|
| `TICK-SX-01` | E01 | Registrar a spec v8 como referencia (copia com SHA-256 em REFERENCIAS.json, spec antiga intacta) e acrescentar as Leis 10 a 14 de design | AC-E01.1, AC-E01.2 |
| `TICK-SX-02` | E01 | Gate do architect: check go-versao (1.24+) e checks web de cabecalho sem badge, rodape sem botao, barra inferior com SVG e palavra, scrollbar, border-left e aria-live | AC-E01.3, AC-E01.8 |
| `TICK-SX-03` | E01 | Gate do architect: checks rotas-manifesto, saude-pronto e pdf-cinza-estatico, fechando 23 checks | AC-E01.4 |
| `TICK-SX-04` | E01 | Templates gate_test.go e MAPA_MODULOS.md na fundacao, com hash em fundacao.json, e carga lazy TIER-DB e EDGE-OFFLINE na SKILL | AC-E01.5 |
| `TICK-SX-05` | E01 | Relatorio de reconciliacao de IDs, emenda datada da SPEC do architect e flags --spec-app e --bastao em classificar | AC-E01.6, AC-E01.7 |
| `TICK-SX-06` | E04 | Pacote chatperfil: contrato Perfil, Validar (url https, seletores obrigatorios por recurso, campo desconhecido) e armazem atomico em ~/.legoloop/chats | AC-E04.1, AC-E04.2 |
| `TICK-SX-07` | E04 | Mapear chat por heuristica deterministica com ambiguidade virando pergunta e teste de fumaca | AC-E04.3, AC-E04.4, AC-E04.5 |
| `TICK-SX-08` | E04 | DriverPerfil: anexar, enviar, esperar e salvar com argumentos JSON, fallback sem anexo, fallback sem zip, modelo oculto e seletor ausente | AC-E04.6, AC-E04.7, AC-E04.8, AC-E04.9, AC-E04.12 |
| `TICK-SX-09` | E04 | Gemini vira perfil embutido (go:embed) sem regressao: testes atuais verdes e studio-creator sem --perfil usa o perfil gemini | AC-E04.10 |
| `TICK-SX-10` | E05 | Cardapio de pares conta e chat em studio_cardapio.json: gravacao atomica, conta da pasta de automacao, arquivo corrompido e desempenho com 500 pares | AC-E05.1, AC-E05.2, AC-E05.6, AC-NF.5 |
| `TICK-SX-11` | E05 | Subcomando chat-perfil (listar, mapear, testar, remover), login confirmado por teste aprovado e verificacao ao vivo antes de usar | AC-E05.3, AC-E05.4 |
| `TICK-SX-12` | E02 | Pacote studioapps: Iniciar com modo por flag, pergunta de terminal, saida JSON com pergunta pendente, cardapio filtrado por login e entradas invalidas | AC-E02.1, AC-E02.2, AC-E02.3, AC-E02.5, AC-E02.6, AC-E02.7 |
| `TICK-SX-13` | E02 | Perguntador A2UI para o Studio LegoLoop, igualdade das tres vias e chat novo entrando pelo mapa | AC-E02.4, AC-E05.5 |
| `TICK-SX-14` | E02 | No n00_confirmar_modo que confere MODO.json e registro de ultimo_uso_em no fechamento | AC-E02.8, AC-E05.7 |
| `TICK-SX-15` | E03 | Processo legoloop-studio-apps-harness: DAG valido sem Chrome, com n00, discovery em alvo local e architect por app | AC-E03.1, AC-E03.2 |
| `TICK-SX-16` | E03 | Entradas do agente em porte.json (spec do app, bastao e spec v8 com SHA-256), uma execucao por app com HARNESS_RECEIPT.json e falta de insumo | AC-E03.3, AC-E03.4, AC-E03.5 |
| `TICK-SX-17` | E06 | Pacote studioaudit: contrato Recibo, ExigirRecibos com SHA-256 do pacote e trava no deploy | AC-E06.8 |
| `TICK-SX-18` | E06 | Auditoria de UI/UX: visual 1280 e 390, contraste AAA, regras de design, a11y, sem rolagem, PDF cinza medido por pixels e parecer informativo | AC-E06.1, AC-E06.2, AC-E06.3 |
| `TICK-SX-19` | E06 | Auditoria de ciberseguranca: govulncheck, segredos sem vazar valor, cabecalhos, CSRF, cookie, SSRF, rate limit, container, SBOM e licencas | AC-E06.4, AC-E06.5 |
| `TICK-SX-20` | E06 | Auditoria de estresse: sobe o app por exec com timeout, carga com p95, reinicio, backup e restauracao Tier 1 e 2, sem processo preso | AC-E06.6, AC-E06.7, AC-NF.3 |
| `TICK-SX-21` | E06 | CORRECOES por slug quando uma auditoria reprova e flag --correcoes no studio-creator como quarto anexo | AC-E06.9 |
| `TICK-SX-22` | E06 | studio-deploy smoke (HTTPS 200, TLS, rota Traefik) e reverter com docker service rollback, ssh com BatchMode e timeout | AC-E06.10, AC-E06.11 |
| `TICK-SX-23` | E06 | Catalogo local CATALOGO_SUITE.json sem duplicar slug, com os 5 recibos e comando studio-catalogo registrar | AC-E06.12 |
| `TICK-SX-24` | E06 | Comando studio-audit, DAG de automacao com 11 nos e DAG harness completos, skill legoloop-studio-apps e manual atualizados | AC-E06.13 |
| `TICK-SX-25` | E06 | Homologacao: varredura sem credencial em disco, jaula de caminho, zero alert confirm prompt e recibo do teste real com ChatGPT Web | AC-NF.1, AC-NF.2, AC-NF.4, AC-E04.11 |

## Aprovados com Prova

| Ticket | Épico | Exit | Prova | Atualizado em |
|---|---|---:|---|---|
| nenhum | - | - | - | - |
