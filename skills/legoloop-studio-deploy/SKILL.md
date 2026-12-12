---
name: legoloop-studio-deploy
description: Executa deploy universal de aplicações containerizadas (Dockerfile + docker-stack.yml) via Studio Launcher (cookie) ou Docker Swarm direto por SSH, com leitura segura de .env sem segredos no chat, guias passo a passo por provedor, sincronização de repositório satélite GitHub e movimentação de pacotes para em-producao.
---

# Skill `legoloop-studio-deploy`

## Regra Inviolável de Credenciais
**NUNCA** peça nem cole tokens, senhas ou chaves SSH no chat.
Sempre use `--conferir` para validar o `.env` sem expor segredos ou `--guia <cloudflare|github|vps|launcher|tudo>` para instruir o usuário a editar o `.env` localmente.

## Comandos Oficiais

### 1. Conferir `.env` com mascaramento seguro
```powershell
legoloop studio-deploy --conferir --env "<caminho\.env>" --perfil PESSOAL --nicho analistas --json
```

### 2. Exibir guia passo a passo para editar credenciais no `.env`
```powershell
legoloop studio-deploy --guia cloudflare --env "<caminho\.env>"
legoloop studio-deploy --guia tudo --env "<caminho\.env>"
```

### 3. Deploy via Launcher existente + GitHub satélite + movimentação para `em-producao`
```powershell
legoloop studio-deploy --env "<caminho\.env>" --perfil PESSOAL --nicho analistas --zip "<pacotes\para-deploy\app.zip>" --em-producao "<pacotes\em-producao>" --repo-satelite studio-apps-analistas --saida "<dir>" --json
```

### 4. Provisionar Launcher ausente e publicar pacote
```powershell
legoloop studio-deploy --env "<caminho\.env>" --perfil PESSOAL --nicho marketing --criar-launcher --zip "<app.zip>" --em-producao "<pacotes\em-producao>" --repo-satelite studio-apps-marketing
```

### 5. Deploy agnóstico direto no Docker Swarm (qualquer linguagem fora do Launcher)
```powershell
legoloop studio-deploy --env "<caminho\.env>" --perfil PESSOAL --modo swarm --zip "<servico.zip>" --em-producao "<pacotes\em-producao>"
```

## Nós do processo

- n01_conferir_env (Conferência segura do .env sem expor segredos no chat), script. Gate: `exit_code == 0`.
- n02_publicar_e_mover (Deploy agnóstico (Launcher ou Swarm), GitHub satélite, gates e mudança para em-producao), script. Gate: `exit_code == 0`.
