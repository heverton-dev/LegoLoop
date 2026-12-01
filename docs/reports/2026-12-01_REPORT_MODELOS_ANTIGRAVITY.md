# Diagnóstico — Só o Hydrogen aparece (conta PRO)

Data: 2026-12-01
Pergunta: todas as contas são PRO. Por que só o modelo Hydrogen aparece.

## Veredito

Não foi alteração minha. A causa está no sistema `gw` de rotação de contas.
O próprio `gw` avisa que rodízio de conta viola o ToS do Antigravity e que contas já foram banidas.

## Prova de que não alterei nada

| Arquivo | mtime |
|---|---|
| `~/.gemini/antigravity-cli/settings.json` | 2026-11-30T23:00:16 |
| `~/.gemini/settings.json` | 2026-11-21T08:35:03 |
| `~/.gemini/antigravity-cli/cache/acp-auth-state.json` | 2026-11-28T13:01:41 |
| `~/.gw/harness_state/agy.json` | 2026-11-28T12:52 |
| `~/.local/bin/gw.exe` | 2026-11-28T12:43 |

Todos anteriores ao meu trabalho. Nenhum comando meu gravou config, credencial ou setting.

## O bloqueio do próprio gw (achado principal)

```
$ gw agy probe --all
[BLOQUEADO] 'gw agy probe' bloqueado: rodizio/troca de conta Google viola
o ToS do Antigravity (contas ja banidas). Use 'gw agy 9router' ou 'gw agy off'.
```

O mesmo bloqueio vale para `gw agy probe dev10`.
Ou seja: o próprio gerenciador parou o rodízio porque contas já foram punidas.

## Camadas dessincronizadas

| Camada | Diz que a conta é | Estado |
|---|---|---|
| `~/.gw/harness_state/agy.json` | `khenperes003@gmail.com` (DEV_03) | `route: official_pro`, `target: official_google` |
| `~/.gw/current_agy_env.json` | `khenperes003@gmail.com` (DEV_03) | `route: official_pro` |
| `gw agy` | `Rota: official_pro \| Conta: DEV_03 (khenperes003)` | é a "autoridade única" |
| WinCred `gemini:antigravity` | `khenperes2015@gmail.com` | gravado 2026-12-01T05:54 |
| Orca (cofre) | `selectedAccountId = khenperes2015` | em sincronia com o WinCred |

O WinCred tem `khenperes2015`, mas o `gw` manda usar `khenperes003`.
Quem manda no `agy.exe` é o WinCred. Então o agy entra como `khenperes2015`.

## Quota real (gw agy probe, conta DEV_03)

```
TAG     EMAIL                    STATUS       USO 5H   USO SEMANAL
DEV_03  khenperes003@gmail.com   Disponível   0.0%     0.0%
        claude_weekly_reset_in = em 168h4m0s
```

DEV_03 tem quota Gemini zerada e quota Claude. É conta com plano completo.
Os outros 12 tokens do cofre `gw` estão "Expirado" (335h20m).

## O credencial perde o tier

Chaves do credencial em uso (`khenperes2015` e `khenperes003`):

```
aicode_scope_sign_out_attempted_at, auth_method, id_token_email, token, writer_id
```

Ausentes: `project_id`, `user_tier`, `tier_display_name`, `region`, `wif_provider`.
O parser do Orca e o agy reconhecem esses campos. Sem eles o servidor cai no tier base.

`applyAuthResult: email=khenperes2015@gmail.com, authMethod=consumer, quotaProject=` (vazio).

O `~/.gw/antigravity_oauth_vault.json` tem `projectId: "aicode-consumers"` por conta.
Esse projectId não está chegando ao credencial.

Correção relevante no changelog do agy (1.1.15):

> "Fixed your billing project, and the license tier it selects, being lost when the CLI
> restarted and restored saved credentials from the system keyring."

Ou seja: é bug conhecido do agy. O billing project e o tier que ele seleciona se perdem
quando o CLI restaura o credencial do keyring. Por isso `quotaProject` está vazio.

## Efeito no fetchAvailableModels

`https://daily-cloudcode-pa.googleapis.com/v1internal:fetchAvailableModels`
devolve apenas `gemini-4-hydrogen` (low/medium/high/xhigh) para a conta em uso.

`model alias "Claude Sonnet 4.6 (Thinking)" resolved to "Gemini 4 Hydrogen (High)"` —
o modelo configurado cai para Hydrogen porque não há outra opção no catálogo.

## O gateway 9Router está desligado

`AGY_LLM_GATEWAY_URL`, `AGY_LLM_GATEWAY_WIRE_PROTOCOL`, `AGY_LLM_GATEWAY_API_KEY`,
`AGY_LLM_GATEWAY_MODELS` — todas vazias no Registro do Windows.

Rota atual: `official_pro` / `official_google`.
Com o 9Router ligado entram os modelos de terceiros (Claude Opus, Claude Sonnet, GPT-OSS,
xiaomi-fast, xiaomi-pro) e os customModels do `settings.json` (gemini-4-argon, gemini-4-hydrogen).

## Resposta à pergunta

A conta é PRO sim. O plano não é o problema.
O problema é o credencial sem `project_id`/`user_tier` mais a conta errada no WinCred.
Sem o tier o servidor do Google devolve só o modelo base Hydrogen.
E os modelos de terceiros (Opus, Sonnet, GPT-OS) dependem do 9Router, que está desligado.

## Caminhos

1. `gw agy sync` — ressincroniza o WinCred para a conta que o gw manda (khenperes003).
2. `gw agy 9router` — liga o gateway e libera Claude, GPT-OSS e customModels.
3. Parar o rodízio de contas. O ToS do Antigravity proíbe e contas já foram punidas.
4. Atualizar o agy para uma versão sem a perda do billing project no keyring.

---

## Execução autorizada de 2026-12-01 (gravar project_id)

O que foi feito, com backup antes e reversão depois.

### Teste 1 — project_id = aicode-consumers

Gravado no WinCred (`gemini:antigravity`). O campo foi lido pelo agy (a checagem de
elegibilidade disparou, provando que o projeto entra no fluxo).

Resultado:

```
Error: Eligibility check failed: PERMISSION_DENIED (code 403):
Caller does not have required permission to use project aicode-consumers.
Grant the caller the roles/serviceusage.serviceUsageConsumer role ...
Please log out (/logout) and log back in (/login).
```

### Teste 2 — project_id = default-cli-project

Mesmo 403, mesmo papel pedido (`serviceusage.serviceUsageConsumer`).

### Estado restaurado

O credencial foi restaurado do backup. `project_id` removido.
`agy models` voltou a listar `gemini-4-hydrogen` (low/medium/high/xhigh).

Backup: `docs/reports/2026-12-01_BACKUP_CREDENCIAL_GEMINI_ANTIGRAVITY.json`

### O que isso prova

1. `project_id` no credencial é lido pelo agy. O mecanismo existe.
2. Sem `project_id` o servidor devolve o tier base (só Hydrogen).
3. Com `project_id` o servidor exige permissão IAM `serviceusage.serviceUsageConsumer`
   naquele projeto. As contas não têm essa permissão em `aicode-consumers`
   nem em `default-cli-project`.
4. A mensagem do próprio Google pede logout e login de novo.

### O que falta para resolver

O projeto de billing precisa ter a conta como `serviceusage.serviceUsageConsumer`.
Ou o login novo resolve a elegibilidade (é o que a mensagem pede).

Ações que dependem do usuário:
- sair e entrar da conta no painel do Orca (login do Google no navegador).
- ou conceder o papel IAM em um projeto GCP que a conta possa usar.

Ações que eu fiz e reverto à vontade:
- gravar/remover `project_id` no WinCred, com backup.
