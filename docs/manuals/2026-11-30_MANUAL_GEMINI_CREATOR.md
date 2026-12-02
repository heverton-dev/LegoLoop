# Manual Operacional — `legoloop-studio-creator`

**Data:** 2026-11-30  
**Processo:** `legoloop-studio-creator` (antigo `legoloop-gemini-creator`)  
**Alvos suportados:** `chrome` (CDP porta 9222) e `gemini-app` (`Gemini.exe` via Windows UI Automation)

## 1. Propósito
Automatizar o envio dos documentos de referência para o Gemini: na 1ª aplicação da onda envia dois arquivos (`--spec` e `--mestre`), e da 2ª em diante envia três arquivos (`--bastao` gerado pela aplicação anterior, `--spec` e `--mestre`), capturando a resposta, gravando `CREATOR_RECEIPT.json` e encadeando a onda em modo `--lote`.

## 2. Modos de Operação
- `--alvo chrome` (padrão): conecta ou abre o Chrome com perfil persistente na porta CDP `9222`, navega para `https://gemini.google.com/app`, anexa os três arquivos via `DOM.setFileInputFiles`, insere o prompt e aguarda o fim da geração.
- `--alvo gemini-app`: localiza `%LOCALAPPDATA%\Google\Gemini\Gemini.exe` (ou caminho passado em `--gemini-exe`), garante a janela ativa via Windows UI Automation (`UIAutomationClient`), abre nova conversa, anexa os três arquivos, envia o prompt e aguarda o fim da geração sem alterar o binário.

## 3. Flags da CLI
- `--alvo chrome|gemini-app`: escolhe o cliente Gemini.
- `--bastao ARQ`: caminho do bastão de handoff (`.md`) contendo a seção `## 0.2`.
- `--spec ARQ`: caminho da especificação individual do app (`.md`).
- `--mestre ARQ`: caminho da especificação mestre da suíte (`.md`).
- `--saida DIR`: diretório de saída das respostas e do recibo `CREATOR_RECEIPT.json`.
- `--dir-specs DIR`: pasta onde ficam as especificações individuais para o modo `--lote`.
- `--porta N`: porta CDP do Chrome (padrão `9222`).
- `--gemini-exe ARQ`: caminho opcional do executável `Gemini.exe`.
- `--timeout DUR`: tempo máximo por aplicação (padrão `15m`).
- `--rodadas N`: sobrescreve o padrão global de rodadas de melhoria (grupos sem `rodadas` explícita herdam este valor).
- `--prompts-afunilamento ARQ`: JSON (`prompts_afunilamento.v2` ou `v1`) com `rodadas_padrao` e múltiplos grupos em `prompts` (cada grupo com sua própria `rodadas` ou `null`/`""` para herdar `rodadas_padrao`, `prompts_por_rodada` e `prompts_finais`, além de `iteracoes` variáveis por item).
- `--lote` e `--limite N`: encadeia automaticamente os próximos bastões gerados na pasta de saída.
- `--dry-run`: valida os três arquivos, faz o parse do bastão e grava o recibo sem abrir o Gemini.
- `--json`: imprime o recibo JSON no stdout.

## 4. Segurança e Limites
O Processo nunca modifica o binário `Gemini.exe` e nunca contorna telas de login, MFA ou CAPTCHA. Caso a sessão exija autenticação, o comando encerra com erro `ErrSessaoBloqueada`.
