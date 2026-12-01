# Cobertura funcional — Studio Ponto (REA bit a bit)

Fontes lidas por inteiro em `Brutos/studio-ponto-src`: `main.go` (1258 linhas), `web/index.html` (2565), `web/vendor/ponto-engine.js` (1044), `kfsso.go`, `kfsso_config.go`, `kfsvc_ping.go`, `web/sw.js`, `web/manifest.webmanifest`, `Dockerfile`, `docker-stack.yml`, `COMO_INSTALAR.md`, `studio-app.json`, `tokens/tokens.json`.

| Funcionalidade original (fonte) | Destino no vídeo |
|---|---|
| Batida em 1 toque com 4 etapas + saída direta (`handleTapPunch`, `getNextTapStep`) | Migrado: cena 2 |
| Relógio ao vivo, trabalhado hoje, meta do dia (`computeLiveElapsed`) | Migrado: cena 2 |
| 4 KPIs: banco, trabalhado, noturno, valor estimado (`renderTapTab`) | Migrado: cena 2 |
| Observação do dia / obra / cliente (`todayNoteInput`) | Adiado: só citada na tela, sem fala |
| Lançar/editar/excluir batida com cálculo ao vivo e virada de meia-noite (`modalPunch`) | Migrado: cenas 3 e 4 |
| Tipos de dia: normal, domingo/feriado, folga/atestado, falta (`dayType`) | Adiado: aparece na tela, sem fala (cabe só em versão longa) |
| 6 regimes: 5x2, 6x1, 12x36, 24x72, LC 150, autônomo (`REGIMES`) | Migrado: cena 3 |
| Adicional noturno 22h–05h, hora reduzida 52m30s, 20% (`calcNightWindowMinutes`) | Migrado: cena 3 |
| Tolerância CLT art. 58 de 10 min (`applyRounding`) | Migrado: cena 3 |
| HE 50% e 100%, valor hora, banco inicial, arredondamento (`calculatePunch`) | Migrado: cena 3 (arredondamento e banco inicial só na tela) |
| Espelho mensal com busca, paginação por altura da tela (`renderMirrorTab`) | Migrado: cena 4 (busca e paginação só na tela) |
| PDF nativo cliente: espelho preenchido e folha em branco com assinaturas (`buildMonthlyPDF`) | Migrado: cena 4 |
| CSV decimal PT-BR (`buildMonthlyCSV`, `handleExportCSV`) | Migrado: cena 4 |
| Link público `/p/{token}` com SHA-256, WhatsApp, copiar, revogar (`handleCreateShare`, `renderPublicView`) | Migrado: cena 4 |
| Backup JSON exportar/importar (`handleBackupExport/Import`) | Migrado: cena 4 (só na tela) |
| Conta própria, cadastro, admin de usuários (bloquear, ativar, excluir) (`handleAdminUsers*`) | Adiado: público do vídeo é o usuário final; cabe em vídeo de administração |
| Login único Studio Apps via Launcher, cadastro fechado (`kfsso.go`) | Migrado: cena 5, citação curta |
| Ping de serviço assinado HMAC (`kfsvc_ping.go`) | Descartado: detalhe interno sem valor para o espectador |
| PWA: manifesto, service worker, ícones (`sw.js`, `manifest.webmanifest`) | Migrado: cena 5 |
| Binário único Go com web embarcada, Docker, Swarm + Traefik (`Dockerfile`, `docker-stack.yml`) | Migrado: cena 5 (Docker e Swarm só no diagrama) |
| Tema claro/escuro, menu da Suíte Studio com 6 apps, widget do Launcher (`index.html`) | Migrado: cena 5 (tema); menu da Suíte só na tela |
| Saúde `/health`, contrato `studio-app.json` (`/api/v1/ping`) | Descartado: detalhe técnico |

Pontos de atenção para as próximas etapas:
- Credencial padrão do admin e `ADMIN_PASS` de exemplo aparecem em `main.go` e `docker-stack.yml`: nunca mostrar na tela do vídeo.
- Gravar o app com dados de demonstração fictícios, sem nomes reais.
- Pronúncia a incluir em `pronuncia_ptbr.json` antes da síntese: SHA-256, CLT, PDF, Pix, LC 150, vps.
