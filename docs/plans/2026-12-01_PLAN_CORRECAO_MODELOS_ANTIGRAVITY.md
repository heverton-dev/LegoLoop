# Plano de correção — modelos do Antigravity na conta oficial

Data: 2026-12-01
Decisão: usar a rota oficial (chave/conta oficial). Sem comutar para o 9Router.
Rotação de conta é do Orca. `gw` não entra para conta.

## Confirmação do diagnóstico

**A rota já é a oficial.** `gw status` mostra AGY em `Oficial` com `official_pro` / `official_google`.
O gateway 9Router não é o problema aqui.

**O problema são as variáveis vazias do credencial da conta oficial.** Confirmado.

O credencial no Windows Credential Manager (`gemini:antigravity`) tem só estas chaves:

```
aicode_scope_sign_out_attempted_at
auth_method
id_token_email
token          (access_token, refresh_token, expiry, expires_in, token_type)
writer_id
```

**Faltam:**

| Campo | Situação | Efeito |
|---|---|---|
| `project_id` | ausente | `quotaProject` volta vazio |
| `user_tier` | ausente | servidor não vê o plano PRO |
| `tier_display_name` | ausente | idem |
| `region` | ausente | — |
| `wif_provider` | ausente | — |

Prova no log do agy (`cli.log`, 2026-12-01 06:47):

```
applyAuthResult: email=khenperes2015@gmail.com, authMethod=consumer, quotaProject=
```

`quotaProject` vazio. Sem billing project o servidor não seleciona o license tier.

Por isso `fetchAvailableModels` devolve só `gemini-4-hydrogen` (low/medium/high/xhigh).

## Onde o valor certo está

O cofre `~/.gw/antigravity_oauth_vault.json` tem, por conta:

```
projectId = aicode-consumers
testStatus = active
```

Esse `project_id` existe e é igual para as contas. Ele só não está chegando ao credencial.

Esse é o nó do problema. O credencial perde o billing project.

O changelog do agy 1.1.15 já descreve essa perda:

> "Fixed your billing project, and the license tier it selects, being lost when the CLI
> restarted and restored saved credentials from the system keyring."

Mesmo em 1.5.21 o `quotaProject` continua vazio. A perda está acontecendo.

## Sobre as variáveis AGY_LLM_GATEWAY

`AGY_LLM_GATEWAY_URL`, `_WIRE_PROTOCOL`, `_API_KEY`, `_MODELS` estão vazias no Registro.

Isso é verdade, mas **não é a causa**. Essas variáveis só servem para o 9Router.
Na rota oficial elas não fazem falta. Pode deixá-las vazias.

---

## Plano de correção (rota oficial)

### Passo 1 — Gravar o billing project e o tier no credencial

Entrada: Windows Credential Manager, `gemini:antigravity` (Genérico, usuário `antigravity`).

Antes de mexer: salvar cópia do blob atual em arquivo local (backup).

Alterar só estes três campos no JSON do token:

```
project_id         = aicode-consumers
user_tier          = pro
tier_display_name  = Pro
```

**Não tocar em** `token`, `refresh_token`, `access_token`, `expiry`, `writer_id`,
`auth_method`, `id_token_email`, `aicode_scope_sign_out_attempted_at`.

Reescrever a entrada com o mesmo tipo e persistência.

Verificação:
```
agy models
```
Esperado: passar a listar `gemini-4-carbon`, `gemini-4-neon` além do `gemini-4-hydrogen`.

Se aparecerem, resolveram. Se não, ir para o Passo 2.

### Passo 2 — Forçar token novo pelo Orca

No painel do Orca: Contas → Antigravity → sair da conta e entrar de novo.

Isso faz o agy gravar um credencial novo. Se o agy novo já gravar `project_id` e `user_tier`,
o Passo 1 fica dispensável para as próximas contas.

Esse passo depende de você (login do Google no navegador).

Verificação:
```
agy models
```

### Passo 3 — Conferir a conta ativa

O WinCred está com `khenperes2015`. O `gw` aponta `khenperes003` (DEV_03).

Como a rotação é do Orca, deixe no WinCred a conta que você quer ativa.
Não usar `gw agy sync` nem `gw agy devNN` para isso.

### Passo 4 — Guardas

- Rota oficial sempre. Sem comutar para o 9Router.
- Rodízio de conta só pelo painel do Orca.
- Não rodar `gw agy probe --all` nem `gw agy probe devNN` (bloqueados por ToS).

---

## O que eu executo e o que depende de você

| Passo | Quem faz |
|---|---|
| Backup do credencial | eu |
| Gravar `project_id` / `user_tier` / `tier_display_name` | eu |
| Rodar `agy models` e conferir | eu |
| Sair e entrar da conta no painel do Orca | você (login Google no navegador) |
| Escolher qual conta fica ativa | você |

## Ordem sugerida

1. Eu gravo os três campos no credencial, com backup antes.
2. Eu rodo `agy models` e confiro se Carbon e Neon apareceram.
3. Se não aparecerem, você faz o login da conta no painel do Orca.
4. Eu confiro `agy models` de novo.

## Risco

A gravação mexe no credencial de login. Com backup antes, é reversível.
Só os três campos novos entram. Nada do token é alterado.
