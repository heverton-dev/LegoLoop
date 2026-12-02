# Manual Operacional — `legoloop-studio-apps` (Macroprocesso da Suíte Studio)

**Data:** 2026-12-01  
**Macroprocesso:** `legoloop-studio-apps`  
**Cadeia:** `legoloop-browser-automation` → `legoloop-studio-discovery` → `legoloop-studio-creator` → `legoloop-studio-deploy`

---

## 1. O que este Macroprocesso faz (em linguagem simples)
Ele junta em uma única linha de produção os quatro Processos responsáveis por criar e colocar no ar uma nova onda de aplicativos da Suíte Studio (por exemplo: Finanças, Jurídico, Saúde ou Marketing).

## 2. As 4 etapas e o que passa de uma para outra

1. **Etapa 1 — Preparar o navegador (`legoloop-browser-automation`)**
   - Lista as contas do Chrome na pasta de automação, seleciona a conta desejada e abre a porta 9222 já verificando se o login Google está ativo.
   - **Entrega:** `BROWSER_SESSION.json`.

2. **Etapa 2 — Descobrir e auditar as especificações (`legoloop-studio-discovery`)**
   - Ranqueia as 50 ideias até as Top 10, escolhe cores exclusivas com contraste legível (WCAG AAA), fecha o `wave_manifest.json`, divide a geração em sub-lotes seguros e confere os `N+1` arquivos (10 specs + 1 bastão de handoff).
   - **Entrega:** pasta da onda com `wave_manifest.json`, `DISCOVERY_RECEIPT.json`, `spec_01_*.md` até `spec_10_*.md` e o bastão inicial `roadmap_*_handoff_01_*.md`.

3. **Etapa 3 — Fabricar os aplicativos (`legoloop-studio-creator`)**
   - Pega cada especificação auditada, a especificação mestre e as referências oficiais (`docs/references/ref-legoloop-studio-apps`) junto ao bastão de handoff da etapa anterior, envia para o Gemini (Chrome 9222 ou `Gemini.exe`), faz as rodadas de melhoria e salva os `.zip` prontos.
   - **Entrega:** pacotes em `pacotes/para-deploy/` e `CREATOR_RECEIPT.json`.

4. **Etapa 4 — Publicar em produção (`legoloop-studio-deploy`)**
   - Lê as configurações de servidor do `.env` sem mostrar segredos no chat, sobe o aplicativo no servidor, sincroniza o repositório no GitHub e move o pacote pronto para `pacotes/em-producao/`.
   - **Entrega:** `DEPLOY_RECEIPT.json`.

## 3. Como conferir se o Macroprocesso está íntegro
```powershell
legoloop validate processos/legoloop-studio-apps/pipeline.dag.json
```
