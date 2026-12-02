# Manual Operacional — Expansão do `legoloop-studio-apps`

**Data:** 2026-12-02  
**Escopo:** modos automação e harness, chats por perfil, auditorias, deploy com smoke e rollback, catálogo local.  
**Base normativa:** `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md` e a spec mestre v8 em `docs/references/ref-legoloop-studio-apps/spec_suite_studio_apps_v8.md`.

---

## 1. O que mudou, em linguagem simples
Antes, o Processo parava no deploy. Agora ele escolhe o modo, fabrica o app, audita três vezes, publica, confere em produção e registra no catálogo local. Cada passo grava um recibo com o SHA-256 do zip. Se o zip mudar, os recibos antigos deixam de valer.

## 2. Escolher o modo e o chat
```powershell
legoloop studio-apps iniciar --modo automacao --chat gemini --conta NOME
legoloop studio-apps iniciar --modo harness --mestre docs/references/ref-legoloop-studio-apps/spec_suite_studio_apps_v8.md
```
- `automacao`: o app nasce no chat do navegador (Chrome 9222).
- `harness`: o agente do harness usa o `legoloop-studio-architect`, sem navegador. Rode `legoloop studio-apps harness --bastao ARQ [--manifesto ARQ] [--specs DIR]`. O comando grava `HARNESS_RECEIPT.json`.
- Sem `--modo`, o comando pergunta. Com `--json`, a pergunta sai como superfície A2UI e o código de saída é 3.
- O nó `n00_confirmar_modo` (`studio-apps confirmar --modo MODO`) reprova se `MODO.json` indicar o outro modo.

## 3. Chats por perfil e cardápio de contas
```powershell
legoloop chat-perfil mapear --url URL --id ID --conta NOME
legoloop chat-perfil testar --id ID --conta NOME
legoloop chat-perfil listar
legoloop studio-apps cardapio registrar --conta NOME --chat ID --plano TEXTO
```
Só o `testar` confirma o login da conta no chat. Nenhum perfil guarda senha, cookie ou token.

## 4. Fabricar o app
```powershell
legoloop studio-creator --perfil ID --conta NOME --spec ARQ --mestre ARQ --bastao ARQ --prompts-afunilamento docs/references/ref-legoloop-studio-apps/prompts_afunilamento.json
legoloop studio-architect classificar --slug PALAVRA --porte 2 --spec-app ARQ --bastao ARQ --spec-mestre ARQ
legoloop studio-architect especificacao --slug PALAVRA --dest DIR --harness
legoloop studio-architect gate --slug PALAVRA --dest DIR
```
- Passe o caminho de `--prompts-afunilamento` por inteiro. O padrão só resolve a partir da raiz do repositório.
- `--harness` na `especificacao` exige `spec_app`, `bastao` e `spec_mestre` em `porte.json`, com SHA-256 que confere.

## 5. As três auditorias
```powershell
legoloop studio-audit uiux --dest DIR --slug PALAVRA --zip ZIP
legoloop studio-audit ciber --dest DIR --slug PALAVRA --zip ZIP [--sem-vuln MOTIVO]
legoloop studio-audit estresse --dest DIR --slug PALAVRA --zip ZIP [--tier N] [--sem-sqlite MOTIVO]
```
- Cada comando grava `AUDITORIA_UIUX.json`, `AUDITORIA_CIBER.json` ou `AUDITORIA_ESTRESSE.json` em `<dest>/auditoria` (ou em `--recibos`).
- Uma dispensa exige motivo. O motivo fica no recibo.
- Auditoria reprovada sai com 1, grava `CORRECOES_<slug>.md` e sugere `legoloop anticorpos registrar`.
- Para corrigir: `legoloop studio-creator --perfil ID --conta NOME --spec ARQ --mestre ARQ --correcoes CORRECOES_<slug>.md`. O arquivo entra como último anexo e a execução usa 0 rodadas, salvo `--rodadas` explícito.

## 6. Deploy, smoke test e rollback
```powershell
legoloop studio-deploy --env ARQ --zip ZIP --saida DIR [--auditoria DIR] [--sem-auditoria MOTIVO]
legoloop studio-deploy smoke --slug PALAVRA --url https://HOST/ --saida DIR [--servico SVC] [--dry-run]
legoloop studio-deploy reverter --slug PALAVRA --zip NOME.zip --em-producao DIR --para-deploy DIR --saida DIR [--dry-run]
```
- O deploy exige os três recibos aprovados e com o mesmo SHA-256 do zip. Sem eles, para antes de tocar a VPS.
- O smoke confere HTTPS 200 sem redirecionamento, certificado com 7 dias ou mais e a rota Traefik com `Host(...)` literal. Grava `SMOKE_RECEIPT.json`.
- Smoke reprovado: o comando sugere o `reverter`. O `reverter` roda `docker service rollback`, devolve o zip a `pacotes/para-deploy/` e grava `status: revertido`.
- Toda chamada `ssh` usa `BatchMode=yes`, `ConnectTimeout=8`, `ServerAliveInterval=5`, `ServerAliveCountMax=2` e tem prazo de execução.

## 7. Catálogo local
```powershell
legoloop studio-catalogo registrar --slug PALAVRA --dest DIR [--recibos DIR] [--catalogo pacotes/CATALOGO_SUITE.json] [--manual ARQ]
```
- Só registra com o smoke aprovado, o deploy concluído e as três auditorias válidas.
- O item traz slug, nome, categoria, versão, cor, subdomínio, SHA-256 do zip, caminhos do manual e do `COMO_INSTALAR.md`, e os 5 recibos.
- Rodar de novo com o mesmo slug atualiza o item. O catálogo de produção do Launcher não é tocado.

## 8. Conferir os Processos
```powershell
legoloop validate processos/legoloop-studio-apps/pipeline.dag.json
legoloop validate processos/legoloop-studio-apps-harness/pipeline.dag.json
```
O primeiro tem 11 nós (`n00` a `n10`). O segundo segue a mesma ordem a partir de `n05`.

## 9. Códigos de saída
`0` ok, `1` reprovado ou falha, `2` uso incorreto, `3` pergunta pendente (só com `--json`).
