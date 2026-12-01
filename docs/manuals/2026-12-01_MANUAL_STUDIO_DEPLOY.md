# Manual Operacional — `legoloop-studio-deploy`

**Data:** 2026-12-01  
**Processo:** `legoloop-studio-deploy` (substitui o legado `legoloop-kraften-deploy`, mantido como alias depreciado)

## 1. Segurança do `.env` (Zero Segredos no Chat)
- Use `legoloop studio-deploy --conferir --env <.env> --perfil PESSOAL --nicho <nicho>` para confirmar domínios, VPS, GitHub e presença booleana das chaves sem exibir segredos.
- Caso precise alterar Cloudflare, GitHub, VPS, Launcher ou tudo, use `--guia <cloudflare|github|vps|launcher|tudo>` para receber o passo a passo oficial, edite o `.env` no disco local e reexecute `--conferir`.

## 2. Modos de Deploy
- `--modo launcher` (padrão): autentica em `POST /api/auth/login` via cookie, envia o `.zip` no campo `"package"` para `/api/admin/apps/install-zip` com `url` explícita e acompanha o job até `done`.
- `--criar-launcher`: quando o nicho ainda não tiver Launcher publicado, cria o CNAME na Cloudflare e sobe o serviço `launcher-<nicho>` na VPS usando `studio-launcher:latest`.
- `--modo swarm`: para qualquer aplicação ou serviço fora do Launcher (Node, Python, Go, etc.) com `Dockerfile` e `docker-stack.yml`, publica diretamente na VPS via SSH/SCP.

## 3. GitHub Satélite e Organização das Pastas
- `--repo-satelite <nome>`: garante o repositório privado no GitHub do perfil ativo e grava o código em `apps/<slug>/`, atualizando `apps/index.json` e `README.md`.
- `--em-producao <dir>`: após os gates HTTP verdes, move o `.zip` de `para-deploy` para `em-producao` e grava `DEPLOY_RECEIPT.json`.
