# Manual do Usuário — `legoloop-studio-discovery`

**Data:** 2026-12-01  
**Processo:** `legoloop-studio-discovery`  
**Comando CLI:** `legoloop studio-discovery <planejar|ranquear|manifesto|auditar|executar>`

Este manual explica, em linguagem simples, como usar o `legoloop-studio-discovery` para planejar novas ondas de aplicativos da Suíte Studio (como Finanças, Jurídico, Saúde, Logística ou Marketing) com matemática exata, cores legíveis e auditoria automática antes de criar qualquer aplicativo.

---

## 1. O que este Processo faz na prática?

Antes de construir novos aplicativos no `legoloop-studio-creator`, você precisa decidir **quais** 10 aplicativos valem mais a pena, dar a cada um um nome e uma cor exclusivos e gerar as 10 especificações + 1 guia de passagem de bastão (*handoff*).

O `legoloop-studio-discovery` automatiza toda a parte matemática e de conferência dessa descoberta:
1. **Planeja a onda:** define o público-alvo (vertical), a categoria (sempre em uma única palavra) e o aplicativo âncora.
2. **Ranqueia de 50 para 10:** calcula uma nota objetiva para cada ideia (`30%` Adoção + `30%` Paywall + `20%` Dor + `20%` Gratuidade) e remove duplicatas de aplicativos que já existem na sua Suíte.
3. **Fecha o `wave_manifest.json`:** padroniza nomes, slugs, cookies e nomes de pacotes `.zip`, garante cores exclusivas com alta legibilidade (WCAG AAA) e divide a produção em **sub-lotes seguros**.
4. **Audita todos os arquivos (`DISCOVERY_RECEIPT.json`):** confere automaticamente se os `11` arquivos (`10` especificações + `1` handoff) estão completos e sem nenhum erro de contrato.

> **Importante:** este Processo **nunca** gera código-fonte de aplicativos. Ele entrega especificações limpas e auditadas para o próximo elo (`legoloop-studio-creator`).

---

## 2. Como rodar novas ondas (Finanças, Jurídico, Saúde)

Cada nova onda fica em uma pasta própria no seu computador. Você informa apenas o vertical, a categoria (palavra única) e o app âncora:

### Exemplo 1 — Onda de Finanças
```powershell
legoloop studio-discovery planejar --vertical "Analistas Financeiros" --categoria "Financas" --ancora "Studio BI"
```

### Exemplo 2 — Onda Jurídica
```powershell
legoloop studio-discovery planejar --vertical "Advogados Corporativos" --categoria "Juridico" --ancora "Studio Docs"
```

### Exemplo 3 — Onda de Saúde
```powershell
legoloop studio-discovery planejar --vertical "Gestores de Clinicas" --categoria "Saude" --ancora "Studio Agenda"
```

Depois de reunir os candidatos em um arquivo JSON, rode as etapas em sequência:

```powershell
# 1. Ranquear os 50 candidatos e selecionar o Top 10 sem duplicatas
legoloop studio-discovery ranquear --entrada candidatos.json --limite 10 --json

# 2. Gerar o wave_manifest.json com cores AAA e sub-lotes
legoloop studio-discovery manifesto --entrada ranking_top10.json --saida "C:\ondas\juridico" --json

# 3. Auditar os 11 arquivos gerados (10 specs + 1 handoff)
legoloop studio-discovery auditar --dir "C:\ondas\juridico" --manifesto "C:\ondas\juridico\wave_manifest.json" --json
```

Se quiser rodar o modo consolidado de ponta a ponta:
```powershell
legoloop studio-discovery executar --dir "C:\ondas\juridico" --alvo local --json
```

---

## 3. O papel do Chrome na porta `9222` (`legoloop-browser-automation`)

O `legoloop-studio-discovery` oferece dois modos de operação através da opção `--alvo`:

- **`--alvo chrome` (padrão opcional no `executar`):** reutiliza a janela do Google Chrome gerenciada pelo `legoloop-browser-automation` na porta local `9222`, usando a conta Google que você já escolheu e autenticou. Antes de começar, o LegoLoop verifica se a sessão está logada. Se o Google pedir login, 2FA ou CAPTCHA, o LegoLoop **para na hora** e avisa você — ele nunca tenta burlar login nem guardar senhas.
- **`--alvo local`:** roda todo o cálculo de ranking, validação de cores, geração do `wave_manifest.json` e auditoria binária 100% offline no seu computador, sem precisar abrir o navegador.

Para preparar ou trocar a conta do Chrome antes de usar `--alvo chrome`:
```powershell
legoloop browser-automation listar
legoloop browser-automation selecionar --perfil "SuaConta"
legoloop browser-automation abrir
```

---

## 4. O que é o `wave_manifest.json`?

O `wave_manifest.json` é a **certidão de nascimento oficial da onda**. Ele congela todos os dados antes que qualquer especificação seja escrita, evitando improviso e colisões:

- **Identidade padronizada (`AC-TAXONOMY-001`):** para cada app, define automaticamente:
  - Nome: `Studio <Palavra>` (ex.: `Studio FPA`)
  - Slug: `studio-<palavra>` (ex.: `studio-fpa`)
  - Cookie: `studio_<palavra>_session` (ex.: `studio_fpa_session`)
  - Pacote: `studio-<palavra>.zip` (ex.: `studio-fpa.zip`)
- **Cores com contraste real (`AC-PALETTE-LOCK-001`):** cada app recebe uma cor principal e uma cor de texto de marca que **nunca se repetem** em relação aos apps já existentes e passam no cálculo matemático de contraste **WCAG AAA (`>= 7.0`)** contra fundos escuros (`#111827`, `#18181B`) e claros (`#FFFFFF`, `#F8F9FA`).
- **Lista exata de arquivos esperados:** registra o nome dos 10 arquivos `spec_01_...md` a `spec_10_...md` e do arquivo único de handoff.

---

## 5. Por que a geração usa sub-lotes (`AC-BATCH-001`)?

Na prática, tentar gerar `11` documentos técnicos grandes de uma só vez provoca cortes de texto, repetição de cores e nomes errados.

Para eliminar esse problema, o `wave_manifest.json` divide automaticamente a onda em **sub-lotes seguros**:
- **Sub-lote 1:** `spec_01` até `spec_05` (no máximo 5 especificações por rodada).
- **Sub-lote 2:** `spec_06` até `spec_10` (mais 5 especificações).
- **Sub-lote 3 (isolado):** o arquivo único de bastão de handoff (`roadmap_suite_studio_<categoria>_handoff_...md`).

Assim, cada rodada fica curta, limpa e fiel ao manifesto.

---

## 6. Como funciona a auditoria binária (`DISCOVERY_RECEIPT.json`)

Ao terminar de gerar os arquivos da onda, rode o comando `auditar`:
```powershell
legoloop studio-discovery auditar --dir "C:\ondas\financas" --manifesto "C:\ondas\financas\wave_manifest.json"
```

A auditoria é **binária** (não existe "quase aprovado"):
- **Aprovado (`codigo_saida: 0`):** todos os `N+1` arquivos existem com nomes exatos, sem arquivos soltos ou faltantes, todas as identidades seguem `AC-TAXONOMY-001`, nenhuma cor colide ou fica abaixo de contraste `7.0` e todo trecho `studio-app.json` dentro das especificações contém **exatamente** as 12 chaves permitidas (`schema`, `slug`, `name`, `version`, `category`, `tags`, `api`, `scopes`, `operations`, `schemas`, `mcp`, `codemode`), sem chaves proibidas como `description`, `color`, `icon` ou `url`.
- **Reprovado (`codigo_saida: 1`):** grava `DISCOVERY_RECEIPT.json` listando cada violação encontrada e interrompe o avanço até que você corrija o arquivo indicado.

Com o recibo `"aprovado": true`, a pasta da onda está pronta para alimentar o `legoloop-studio-creator` e, em seguida, o `legoloop-studio-deploy`.
