---
id: APROVACAO-INTENT-STUDIO-DEPLOY
status: APPROVED
date: 2026-12-01
schema_version: 2
upstream: [INTENT-STUDIO-DEPLOY]
---

# Aprovação do Stop-Gate 01 — `legoloop-studio-deploy`

- **INTENT Aprovada:** `docs/intents/2026-12-01_INTENT_STUDIO_DEPLOY.md`
- **Decisão Humana:** `[1] seguir` em 2026-12-01
- **Escopo Confirmado:** Processo `legoloop-studio-deploy` com leitura segura do `.env` (zero segredos no chat), guias passo a passo por provedor (`cloudflare`, `github`, `vps`, `launcher`, `tudo`), deploy via Launcher (cookie + `package`) ou Swarm direto via SSH, provisionamento de Launcher ausente, repositório satélite GitHub por projeto, gates binários e movimentação `para-deploy` -> `em-producao`.
