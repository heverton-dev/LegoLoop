---
name: legoloop-browser-automation
description: Gerencia a automação do navegador Chrome/Edge na porta CDP 9222 em pasta isolada, listando contas do Local State, selecionando a conta ativa, abrindo o perfil escolhido e verificando a sessão autenticada sem senhas em arquivo.
---

# Skill `legoloop-browser-automation`

## Quando usar
Use esta Skill quando o usuário ou um Processo composto precisar listar contas Google cadastradas na pasta de automação, escolher ou trocar a conta ativa, abrir o Chrome na porta `9222` com o perfil correto ou verificar se a sessão web está autenticada antes de executar Etapas automatizadas.

## Pré-requisitos
1. Google Chrome ou Microsoft Edge instalado na máquina.
2. Pasta de automação isolada (`~/.chrome-automation-profile` quando existente, ou `~/.legoloop/chrome-profile`), nunca a pasta padrão do Chrome pessoal.
3. Primeiro login de cada conta feito pelo humano na janela aberta na porta `9222` (sem gravar senhas em `.env` ou variáveis de ambiente).

## Comandos oficiais

### Listar contas cadastradas na pasta de automação
```powershell
legoloop browser-automation listar --json
```

### Selecionar ou trocar a conta ativa (por nome visível, e-mail ou diretório interno)
```powershell
legoloop browser-automation selecionar --perfil "Claudia"
```

### Consultar a conta ativa persistida em `~/.legoloop/browser_state.json`
```powershell
legoloop browser-automation atual --json
```

### Abrir o Chrome persistente na porta CDP 9222 com a conta escolhida
```powershell
legoloop browser-automation abrir --perfil "Claudia" --porta 9222 --json
```

### Verificar se a sessão está autenticada e gravar `BROWSER_SESSION.json`
```powershell
legoloop browser-automation verificar --url "https://gemini.google.com/app" --saida "<dir>" --json
```

## Saídas e Gates
- Estado da conta ativa gravado atomicamente em `~/.legoloop/browser_state.json` (apenas metadados de perfil e porta, sem senhas ou cookies).
- Recibo auditável gravado atomicamente em `<dir>/BROWSER_SESSION.json` com `status: "pronto"` quando autenticado.
- Se a página exigir login Google, 2FA ou verificação humana, o Processo interrompe com `status: "login_necessario"` e `ErrSessaoBloqueada` (exit 1), orientando o humano a entrar na janela aberta sem contornar o bloqueio.
- Qualquer Processo consumidor (como `legoloop-studio-creator` e futuros Processos compostos) reutiliza `browser.SessaoCDP` e o perfil ativo salvo por esta Peça.

## Nós do processo

- n01_listar_contas (Descoberta determinística das contas cadastradas no Local State da pasta de automação), script. Gate: `exit_code == 0`.
- n02_abrir_navegador (Abertura persistente do Chrome na porta CDP 9222 com a conta selecionada), script. Gate: `exit_code == 0`.
- n03_verificar_sessao (Verificação de sessão autenticada via CDP e gravação atômica de BROWSER_SESSION.json), script. Gate: `exit_code == 0`.
