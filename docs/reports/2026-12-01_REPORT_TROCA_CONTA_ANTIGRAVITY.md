# Diagnóstico — Troca de conta do Antigravity no Orca

Data: 2026-12-01
Solicitação: trocar conta Google do Antigravity e o chat reconhecer automaticamente.

## Veredito

A troca de conta funciona. O aviso de limite na tela é de conta antiga e não some sozinho.

## Prova da troca (estado em 2026-12-01 06:14)

| Artefato | Valor |
|---|---|
| Cofre do Orca (`%APPDATA%/orca/antigravity-accounts/vault`) | `selectedAccountId = 09d14252-...` = `khenperes2015@gmail.com` |
| Windows Credential Manager (`gemini:antigravity`) | `id_token_email = khenperes2015@gmail.com` |
| Gravação da credencial | 2026-12-01T05:54:05 |
| Processos `agy acp` | 2 PIDs iniciados 05:54:29 e 05:54:36 |
| Teste de cota (`agy -p`) | respondeu `ok` — conta tem cota livre |

Cofre e credencial estão em sincronia. A conta ativa tem cota.

## Contas do cofre (16)

khenperes2018, hevertoneduardoperes, authenticparfum, peresg.claudia,
conexaosistemasdeprotese, dudanick741, heverton.developer, kr741963,
khenperes001, khenperes002, khenperes003, khenperes005, khenperes2015,
khenperes2020, nickoleperes08012009, liriosagro (todas `@gmail.com`, `authMethod=consumer`).

## Por que o chat "não reconhece"

1. O limite é por sign-in (por conta). A janela pode ser `session`, `weekly`, `weeklyModel` ou `credits`.
2. O aviso `{{agent}} atingiu o limite de uso · reseta {{time}}` fica no histórico da conversa.
3. O estado `usageLimitContinue` (com `resetsAt`) fica preso à sessão do chat.
4. Na troca de conta o Orca faz: gravar credencial, invalidar caches e mover terminais do agy.
5. O Orca NÃO reinicia o chat nativo nem limpa o aviso de limite da conversa.
6. Só o fluxo de login novo (`signedIn`) libera chats ociosos via `releaseIdleSession`.

Código observado:
- `accounts.antigravitySelect` → `selectAccount` → `switchNative` (grava `gemini:antigravity`).
- `onAntigravityAccountSwitched` → `moveAgyTerminals` (política `ask`/`restart`/`keep`).
- `E()` → `forgetSeenRows` + bump de revisão (caches, não processo).
- `xe()` → `releaseIdleSession` (só no `signedIn`).

## Onde a política de troca está

Setting `antigravityAccountSwitchRunningSessions` = `ask` | `restart` | `keep`.
Leitura: `this.store.getSettings().antigravityAccountSwitchRunningSessions`.
Painel: "Ao trocar de conta com o agy em execução em terminais" (valor atual: "Perguntar").
Cobre terminais do agy. Não cobre o chat nativo.

## Receita prática

1. Troque a conta no painel (Configurações → Contas → Antigravity).
2. Abra um chat novo. Não continue a conversa com o aviso de limite.
3. A conversa nova usa a conta nova e a cota nova.
4. Troque "Ao trocar de conta com o agy em execução em terminais" para "Reiniciar".

## Limitação

O Orca não oferece migração automática do chat nativo na troca de conta.
Isso exigiria reiniciar o processo ACP da conversa ao trocar a credencial.
Não é configurável hoje; é comportamento do aplicativo.
