# Reconcição de IDs: catálogo do zip e spec v8

- **Data:** 2026-12-02
- **Ticket:** TICK-SX-05 (critério AC-E01.6 da SPEC `2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md`)
- **Catálogo do zip:** `skills/legoloop-studio-architect/references/` e `templates/` (cópia fiel da skill externa `studio-apps-go-architect`).
- **Catálogo da spec v8:** `docs/references/ref-legoloop-studio-apps/spec_suite_studio_apps_v8.md`, com as Leis 10 a 14 do TICK-SX-01.
- **Método:** o teste `TestReconciliacaoCobreCadaIDDosDoisCatalogos` extrai todo ID `AC-*` dos dois catálogos e exige uma linha por ID neste arquivo, com destino `mantido`, `renomeado` ou `descartado`. Descarte exige motivo.
- **Resultado:** 62 IDs nos dois catálogos, 37 comuns, 9 só no zip, 16 só na v8. Nenhum ID foi descartado. Mais 1 linha extra (`AC-PROC-003`). Em 2026-12-09, 9 IDs que a v8 ganhou depois de 2026-12-02 receberam linha (as 9 últimas da tabela).

| ID | zip | v8 | destino | motivo |
| :--- | :--- | :--- | :--- | :--- |
| `AC-001` | sim | sim | mantido | UTF-8 sem BOM; vale nos dois. |
| `AC-002` | sim | não | renomeado | A regra "hex fora do SSOT" virou o item 2 de `AC-GATE-001` na v8. Gate: check `web-hex` e `TestGateHexEBordaEsquerda`. |
| `AC-003` | sim | não | mantido | Traço SVG fino: a v8 cobre na Lei 2 sem ID próprio. O ID segue no catálogo do zip. O gate checa emoji (`web-emoji`) e cor fixa em ícone (`TestGateIcones`), mas não a largura do traço. |
| `AC-A11Y-001` | sim | sim | mantido | Acessibilidade operacional; vale nos dois. |
| `AC-AIDD-001` | não | sim | mantido | Novo na v8 (seção 0.4): estado volátil fora da Constituição. A SKILL já manda guardar estado volátil fora dela (seção Armadilhas). |
| `AC-API-001` | sim | sim | mantido | Contratos de dados de alta escala; vale nos dois. |
| `AC-ARCH-001` | sim | sim | mantido | Isolamento de `internal/platform`; gate `arch-vsa`. |
| `AC-AUDIT-001` | sim | sim | mantido | Trilha de auditoria; vale nos dois. |
| `AC-AUTH-001` | sim | sim | mantido | Contrato SSO; vale nos dois. |
| `AC-BACKUP-001` | sim | sim | mantido | Backup quente; vale nos dois. |
| `AC-BOTNAV-001` | não | sim | mantido | Novo: Lei 12 (TICK-SX-01). Gate `web-botnav-svg-palavra` (TICK-SX-02). |
| `AC-CACHE-001` | sim | não | renomeado | A v8 cobre offline-first em `AC-OFFLINE-001`. A regra de versionar o cache de `sw.js` fica em `references/design-system-pwa.md`, seção 5.2. |
| `AC-CAT-001` | sim | sim | mantido | Categoria de uma palavra; vale nos dois. |
| `AC-CTX-001` | não | sim | mantido | Novo na v8 (seção 0.2): ativação condicional de contexto. Implementado em `modulosPorNo` e na flag `--edge` (TICK-SX-04). |
| `AC-DB-001` | sim | sim | mantido | Persistência por Tier; vale nos dois. |
| `AC-DNS-001` | sim | não | mantido | Escopo de deploy (CNAME síncrono). A v8 não repete. Implementado em `internal/studiodeploy`. |
| `AC-EDGE-001` | sim | sim | mantido | Hardware e mídia; vale nos dois. |
| `AC-ENV-001` | sim | não | mantido | Escopo de deploy (`.env` seguro). A v8 não repete. Implementado em `internal/studiodeploy`. |
| `AC-ERR-001` | sim | sim | mantido | Taxonomia de erros; vale nos dois. |
| `AC-FE-001` | sim | sim | mantido | Dois modos de frontend; vale nos dois. |
| `AC-FOOTER-001` | não | sim | mantido | Novo: Lei 11 (TICK-SX-01). Gate `web-rodape-sem-botao` (TICK-SX-02). |
| `AC-GATE-001` | sim | sim | mantido | A v8 define o `gate_test.go` em Go. O template entra na fundação (TICK-SX-04). |
| `AC-GH-001` | sim | não | renomeado | A regra de segredos no Git virou a Lei 4 e o item 5 de `AC-GATE-001`. Gate: check `arquivos-proibidos` e `TestGateArquivosProibidos`. |
| `AC-GO-001` | sim | não | renomeado | "Go limpo" virou o check `go-vet` do gate, sob `AC-GO-MODERN-001`. |
| `AC-GO-MODERN-001` | sim | sim | mantido | Go moderno; o mínimo passa a 1.24 (check `go-versao`). |
| `AC-HARNESS-001` | sim | sim | mantido | Adaptador `AGENTS.md`; vale nos dois. |
| `AC-HEADER-001` | não | sim | mantido | Novo: Lei 10 (TICK-SX-01). Gate `web-cabecalho-sem-badge` (TICK-SX-02). |
| `AC-HTTP-001` | sim | sim | mantido | GET / com 200 e sem redirecionamento; gate `http-raiz`. |
| `AC-ICON-001` | sim | não | renomeado | A regra do squircle em repouso virou a Lei 6 da v8 (`currentColor`). |
| `AC-LIFE-001` | sim | sim | mantido | Ciclo de vida; vale nos dois. |
| `AC-MANIFEST-001` | sim | sim | mantido | Manifesto estrito; gate `manifesto` e `rotas-manifesto`. |
| `AC-MIGRATE-001` | sim | sim | mantido | Migrações; vale nos dois. |
| `AC-MODAL-001` | sim | sim | mantido | Modais próprios; gate `web-modais`. |
| `AC-OBS-001` | sim | sim | mantido | Observabilidade LGPD; gate `saude-pronto`. |
| `AC-OFFLINE-001` | sim | sim | mantido | Offline-first; vale nos dois. |
| `AC-PDF-001` | não | sim | mantido | Novo: Lei 14 (TICK-SX-01). Gates `pdf-cinza-estatico` (TICK-SX-03) e `pdf-cinza-medido` (auditoria de UI/UX). |
| `AC-PERF-001` | sim | sim | mantido | Orçamento de desempenho; vale nos dois. |
| `AC-PHONE-001` | sim | não | mantido | Telefone BR: a v8 não traz regra de telefone. O ID segue em `references/design-system-pwa.md`. |
| `AC-PRINT-001` | sim | sim | mantido | Contrato `@media print`; reforçado pela Lei 14. |
| `AC-PROC-002` | sim | sim | mantido | Nenhum servidor sobe pelo shell; vale nos dois. |
| `AC-REA-001` | sim | sim | mantido | Refatoração de legado; vale nos dois. |
| `AC-REA-002` | sim | sim | mantido | Matriz de Rastreabilidade; vale nos dois. |
| `AC-RESIL-001` | sim | sim | mantido | Resiliência; vale nos dois. |
| `AC-SCROLL-001` | não | sim | mantido | Novo: Lei 13 (TICK-SX-01). Gate `web-scrollbar` (TICK-SX-02). |
| `AC-SEC-001` | sim | sim | mantido | Segurança por padrão; vale nos dois. |
| `AC-SHA256` | sim | sim | mantido | Integridade por SHA-256; vale nos dois. |
| `AC-SLOP-001` | sim | sim | mantido | Zero borda lateral espessa; gate `web-border-left`. |
| `AC-STACK-001` | sim | sim | mantido | Estrutura do `docker-stack.yml`; gate `stack`. |
| `AC-SUPPLY-001` | sim | sim | mantido | Cadeia de suprimento; gate `govulncheck`. |
| `AC-TAXONOMY-001` | sim | sim | mantido | Taxonomia de nomes; gate `manifesto`. |
| `AC-TENANT-001` | sim | sim | mantido | Prevenção de IDOR; vale nos dois. |
| `AC-UI-001` | sim | sim | mantido | Densidade e layout; vale nos dois. |
| `AC-VSA-001` | sim | sim | mantido | Isolamento entre domínios; gate `arch-vsa`. |
| `AC-PROC-003` | não | não | mantido | Linha extra: regra do operador que a SKILL cita (todo comando com `timeout`). Fica fora dos dois catálogos. |
| `AC-PALETTE-UNIQUE-001` | não | sim | mantido | Cor primária única livre por app em `--kf-app-brand`, proibida cópia de `#A3E635` por padrão. |
| `AC-REA-003` | não | sim | mantido | Leitura 100% real do legado com `FILE_INVENTORY.json` SHA-256 e zero contaminação visual. |
| `AC-REA-004` | não | sim | mantido | Zero casca/placeholder e execução local validada em refatorações. |
| `AC-REA-005` | não | sim | mantido | Caderno comparativo anotado em HTML (`docs/caderno-auditoria.html`) com prints 1280px/390px e plano. |
| `AC-SEP-001` | não | sim | mantido | Separador tipográfico exclusivo `•` em `<title>` e UI, proibido travessão `—`. |
| `AC-WHITELABEL-001` | não | sim | mantido | Identidade visual limpa por app sem vazamento de marca fixa entre apps. |
| `AC-BRAND-DELIVERABLES-001` | não | sim | mantido | Novo na v8, acrescentado depois de 2026-12-02 (reconciliado em 2026-12-09). Vale na spec v8. |
| `AC-DB-SCHEMA-001` | não | sim | mantido | Novo na v8, acrescentado depois de 2026-12-02 (reconciliado em 2026-12-09). Vale na spec v8. |
| `AC-DESKTOP-WIN-001` | não | sim | mantido | Novo na v8, acrescentado depois de 2026-12-02 (reconciliado em 2026-12-09). Vale na spec v8. |
| `AC-FLEX-SHRINK-001` | não | sim | mantido | Novo na v8, acrescentado depois de 2026-12-02 (reconciliado em 2026-12-09). Vale na spec v8. |
| `AC-GATE-V8` | não | sim | mantido | Novo na v8, acrescentado depois de 2026-12-02 (reconciliado em 2026-12-09). Vale na spec v8. |
| `AC-LICENSE-001` | não | sim | mantido | Novo na v8, acrescentado depois de 2026-12-02 (reconciliado em 2026-12-09). Vale na spec v8. |
| `AC-PKG-UNIVERSAL-001` | não | sim | mantido | Novo na v8, acrescentado depois de 2026-12-02 (reconciliado em 2026-12-09). Vale na spec v8. |
| `AC-SPEC-COPY-001` | não | sim | mantido | Novo na v8, acrescentado depois de 2026-12-02 (reconciliado em 2026-12-09). Vale na spec v8. |
| `AC-VERSION-SYNC-001` | não | sim | mantido | Novo na v8, acrescentado depois de 2026-12-02 (reconciliado em 2026-12-09). Vale na spec v8. |
