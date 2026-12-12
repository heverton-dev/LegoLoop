---
name: legoloop-studio-creator
description: Automatiza a criação de aplicações da Suíte Studio no Gemini enviando bastão de handoff, especificação individual e especificação mestre via Chrome CDP 9222 ou aplicativo desktop Gemini.exe (Windows UI Automation).
---

# Skill `legoloop-studio-creator`

## Quando usar
Use esta Skill quando o usuário quiser automatizar a geração de aplicações no Gemini a partir dos três arquivos de referência (bastão de handoff, especificação individual e especificação mestre), seja em execução unitária ou em modo lote (`--lote`).

## Pré-requisitos
1. Sessão Google já autenticada no perfil do Chrome CDP (`--alvo chrome`, porta `9222`) ou no aplicativo desktop `Gemini.exe` (`--alvo gemini-app`).
2. Na 1ª aplicação da onda: dois arquivos (`--spec` e `--mestre`), com `--prompt` opcional.
3. Da 2ª aplicação em diante (ou em `--lote`): três arquivos (`--bastao` gerado pela anterior, `--spec` e `--mestre`).

## Comandos oficiais

### Validação pré-voo (dry-run)
```powershell
legoloop studio-creator --alvo chrome --bastao "<bastao.md>" --spec "<spec.md>" --mestre "<mestre.md>" --saida "<dir>" --dry-run --json
```

### Execução unitária no Chrome 9222 com projeto padronizado e 2 rodadas de melhoria
```powershell
legoloop studio-creator --alvo chrome --projeto "C:\Users\trcnologia\Desktop\APPS\Apps Analistas" --origem-referencias "C:\Users\trcnologia\Desktop\LegoLoop\docs\references\ref-legoloop-studio-apps" --nicho "Analistas" --rodadas 2 --spec "<spec.md>" --mestre "C:\Users\trcnologia\Desktop\LegoLoop\docs\references\ref-legoloop-studio-apps\spec_suite_studio_apps.md" --bastao "<bastao.md>"
```

### Execução unitária no Gemini.exe (Windows UI Automation)
```powershell
legoloop studio-creator --alvo gemini-app --bastao "<bastao.md>" --spec "<spec.md>" --mestre "<mestre.md>" --saida "<dir>"
```

### Execução em lote (encadeando próximos bastões da onda)
```powershell
legoloop studio-creator --alvo chrome --bastao "<bastao.md>" --spec "<spec.md>" --mestre "<mestre.md>" --dir-specs "<pasta_specs>" --saida "<dir>" --lote --limite 6
```

## Saídas e Gates
- Recibo auditável gravado atomicamente em `<dir>/CREATOR_RECEIPT.json`.
- Resposta capturada salva em `<dir>/<slug>-resposta.md`.
- Se houver tela de login ou verificação humana, o Processo interrompe com `ErrSessaoBloqueada` sem tentar contornar.
- Para personalizar as rodadas e os prompts de afunilamento de melhorias sem alterar código, edite `docs/references/ref-legoloop-studio-apps/prompts_afunilamento.json` (ou passe `--prompts-afunilamento <arquivo.json>`).
- No contrato `prompts_afunilamento.v2`, defina `rodadas_padrao` na raiz e uma lista `prompts` com múltiplos grupos (`nome`, `prompt` opcional, `rodadas` própria ou `null`/`""` para herdar `rodadas_padrao`, `prompts_por_rodada` e `prompts_finais`), aceitando também objetos `{"prompt": "...", "iteracoes": N}` para repetições variáveis por item.

## Nós do processo

- n01_prevoo_bastao (Pré-voo dos três arquivos e extração do prompt da seção 0.2 do bastão), script. Gate: `exit_code == 0`.
- n02_executar_gemini (Envio dos três arquivos e prompt ao Gemini via Chrome CDP 9222 ou Gemini.exe UIA), script. Gate: `exit_code == 0`.
