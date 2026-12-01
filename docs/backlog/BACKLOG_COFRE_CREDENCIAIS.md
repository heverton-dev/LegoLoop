# Backlog: Processo de Cofre Nativo de Credenciais (migração de `.env`)

Data: 2026-12-01. Origem: demanda do usuário durante o alinhamento de `legoloop-browser-automation` e `legoloop-studio-apps`. Status: FUTURO, para lapidar com `legoloop-ciclo`.

## Ideia (palavras do usuário, resumidas)
- Hoje os projetos utilizam arquivos `.env` em texto puro no disco, o que gera risco de vazamento de credenciais.
- Criar um Processo canônico no LegoLoop (ex.: `legoloop-cofre-segredos` ou `legoloop-env-cofre`) que converte um arquivo `.env` em um cofre nativo criptografado do sistema operacional.
- No Windows, usar o Cofre de Credenciais nativo (DPAPI / Credential Manager); no macOS, Keychain; no Linux, Secret Service.
- Os segredos ficam criptografados pelo usuário do sistema operacional e são injetados apenas na memória durante a execução dos Processos, sem exposição no chat, logs ou Git.
- Manter compatibilidade com `.env` fora do repositório como reserva opcional quando o ambiente não oferecer cofre nativo.

## Perguntas para o ciclo
- Nome canônico do Processo e subcomando CLI (ex.: `legoloop cofre importar|ler|listar|rotacionar|migrar-env`).
- Política de descarte seguro do `.env` original após a migração (mover para quarentena com confirmação humana ou limpar com backup cifrado).
- Escopo das chaves por projeto/ambiente (namespace `legoloop/<projeto>/<chave>`) para evitar colisão entre diferentes Processos.
- Suporte opcional futuro a cofres externos de equipe (1Password CLI, Bitwarden Secrets Manager, Infisical, Doppler).
- Integração direta com `legoloop-studio-deploy` e demais Processos que hoje leem `.env`.

## Dependências
- Motor de leitura atual em `internal/studiodeploy/env_guia.go` serve como referência de contrato seguro sem segredos em stdout/chat.
