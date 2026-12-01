# Manual do Usuário — `legoloop-browser-automation`

**Data:** 2026-12-01  
**Processo:** `legoloop-browser-automation`  
**Comando CLI:** `legoloop browser-automation <listar|selecionar|atual|abrir|verificar>`

Este manual explica, em linguagem simples, como o LegoLoop abre e controla o Google Chrome para automatizar tarefas na web com segurança, sem misturar suas contas pessoais e sem nunca pedir ou guardar sua senha.

---

## 1. Pasta de automação vs. seu Chrome comum

Quando você abre o Chrome clicando no ícone da área de trabalho, ele usa a sua **pasta comum** do Windows (onde ficam seus favoritos, histórico e senhas pessoais). Por segurança, o próprio Google Chrome **bloqueia** automações nessa pasta comum.

Por isso, o `legoloop-browser-automation` usa uma **pasta de automação separada**:
- Se já existir `~/.chrome-automation-profile` na sua máquina, o LegoLoop usa essa pasta automaticamente.
- Caso contrário, ele cria e usa `~/.legoloop/chrome-profile`.

**Na prática:** seu Chrome pessoal continua intacto e separado. A janela de automação do LegoLoop tem seus próprios perfis e cookies salvos nessa pasta dedicada.

---

## 2. O que é a porta `9222`?

A porta `9222` é um **canal local de controle** (chamado CDP — *Chrome DevTools Protocol*) que funciona somente dentro do seu próprio computador (`127.0.0.1:9222`).

Pense nela como um controle remoto interno:
- O LegoLoop abre o Chrome de automação com essa porta ligada.
- Quando você roda um Processo automatizado (como criar um app no Gemini), o LegoLoop conversa com a janela aberta através dessa porta `9222`, sem precisar abrir novos navegadores do zero nem fazer login novamente.

---

## 3. Como listar, escolher e trocar de conta

Você pode ter várias contas Google cadastradas na pasta de automação (por exemplo, sua conta pessoal e uma conta de trabalho). O LegoLoop lê os nomes humanos dessas contas diretamente do arquivo `Local State` do Chrome.

### Ver todas as contas disponíveis
```powershell
legoloop browser-automation listar
```
O comando mostra uma lista com o **nome visível**, o **e-mail**, o **diretório interno** (`Default`, `Profile 1`, etc.) e qual conta está marcada como **ativa**. Se for a primeira vez que você usa a pasta de automação, a lista vem vazia com uma orientação simples de primeiro uso.

### Escolher ou trocar a conta ativa
Você pode escolher pelo nome visível, pelo e-mail ou pelo diretório interno (sem se preocupar com maiúsculas ou minúsculas):
```powershell
legoloop browser-automation selecionar --perfil "Claudia"
```
A escolha fica salva em `~/.legoloop/browser_state.json`. Esse arquivo guarda **apenas** o nome/diretório da conta e o número da porta (`9222`) — nenhuma senha ou cookie é gravado ali.

### Consultar qual conta está ativa agora
```powershell
legoloop browser-automation atual
```

### Abrir o Chrome já na conta escolhida
```powershell
legoloop browser-automation abrir
```
Se quiser abrir outra conta pontualmente sem trocar o padrão salvo, informe `--perfil`:
```powershell
legoloop browser-automation abrir --perfil "Trabalho"
```

---

## 4. Por que o primeiro login é humano (sem senha em `.env`)?

O LegoLoop **nunca** pede, lê ou salva sua senha do Google em arquivos `.env` ou variáveis de ambiente.

1. Na primeira vez que você usar uma conta na pasta de automação, rode `legoloop browser-automation abrir`.
2. A janela do Chrome vai abrir. Faça login normalmente com seu e-mail, senha e verificação em duas etapas (2FA), exatamente como faz no dia a dia.
3. Depois de entrar, a sessão fica salva na pasta de automação. Nas próximas execuções, o Chrome já abre logado.

### Verificação automática de sessão
Antes de começar uma automação, você (ou um Processo) pode checar se o login está válido:
```powershell
legoloop browser-automation verificar --url "https://gemini.google.com/app" --saida "."
```
- **Se estiver logado:** grava `BROWSER_SESSION.json` com `"status": "pronto"` e retorna sucesso (exit 0).
- **Se o Google pedir login ou 2FA:** o LegoLoop **para imediatamente** (`"status": "login_necessario"`, erro `ErrSessaoBloqueada`, exit 1) e avisa você para concluir o login na janela aberta. O LegoLoop nunca tenta burlar telas de login, 2FA ou CAPTCHA.

---

## 5. Como qualquer Macro Processo reutiliza esta Peça

O `legoloop-browser-automation` é a **Peça compartilhada de navegador** do LegoLoop. Em vez de cada ferramenta recriar seu próprio controle de Chrome, todos os Processos reutilizam a mesma conta ativa e a mesma sessão CDP:

- **`legoloop-studio-creator`:** usa automaticamente a conta ativa salva pelo `legoloop-browser-automation` e a conexão CDP da porta `9222` para abrir novas conversas no Gemini e gerar aplicações.
- **Macro Processos (como `legoloop-studio-apps`):** podem encadear `legoloop-browser-automation` como Etapa inicial de pré-voo (`verificar` → gera `BROWSER_SESSION.json`) antes de disparar criação de apps, captura de telas ou publicação web.
- **Troca centralizada:** quando você troca de conta com `legoloop browser-automation selecionar --perfil "<nova conta>"`, todos os Processos que usam Chrome passam a operar nessa nova conta automaticamente.
