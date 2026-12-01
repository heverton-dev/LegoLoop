---
id: INTERVIEW-BROWSER-AUTOMATION
status: COMPLETED
date: 2026-12-01
schema_version: 2
---

# Entrevista de Concepção — `legoloop-browser-automation`

- **Data:** 2026-12-01
- **Processo alvo:** `legoloop-browser-automation`
- **Confiança da Entrevista:** 96%

## Decisões Alinhadas com o Usuário
1. **Nome canônico:** `legoloop-browser-automation` (subcomando CLI `legoloop browser-automation`).
2. **Escopo funcional (4 etapas reutilizáveis por qualquer Macro Processo):**
   - **Etapa 1 — Listar contas:** lê o arquivo `Local State` da pasta de automação do Chrome (`~/.chrome-automation-profile` ou `~/.legoloop/chrome-profile`) e exibe as contas pelo nome visível na gaveta (e e-mail quando disponível), sem jargão técnico. Se a pasta estiver vazia, prepara o primeiro perfil padrão.
   - **Etapa 2 — Selecionar, consultar e trocar conta:** permite definir/consultar a conta ativa padrão e trocar de conta a qualquer momento antes de executar outro Processo.
   - **Etapa 3 — Abrir navegador na porta 9222:** abre o Chrome/Edge na porta CDP 9222 direto no perfil escolhido (`--profile-directory`), sem precisar clicar na gaveta.
   - **Etapa 4 — Validar login e entregar sessão:** promove o cliente `SessaoCDP` para `internal/browser`, verifica se o login Google está ativo na URL alvo (ex.: `gemini.google.com`) e, se não estiver, pausa em Stop-Gate humano para o usuário fazer login uma única vez; entrega o recibo `BROWSER_SESSION.json` pronto para `legoloop-studio-discovery`, `legoloop-studio-creator` e outros Processos.
3. **Política de segurança inegociável:**
   - Zero senhas em `.env` ou variáveis de ambiente; reaproveitamento exclusivo de cookies persistidos no perfil do navegador.
   - Nunca burlar login, 2FA ou CAPTCHA; o primeiro login (e eventual expiração de sessão) é sempre humano.
4. **Documentação acessível:**
   - Manual didático em linguagem simples (para usuários leigos) gerado no fechamento (`docs/manuals/`) explicando a pasta de automação, a porta 9222, a escolha de conta e o primeiro login.
