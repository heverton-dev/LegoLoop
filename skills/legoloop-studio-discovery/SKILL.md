---
name: legoloop-studio-discovery
description: Executa descoberta determinística de oportunidades para novas ondas da Suíte Studio (Top 50 para Top 10 com pontuação 30/30/20/20), normaliza taxonomia AC-TAXONOMY-001, valida contraste sRGB WCAG AAA com bloqueio de paleta, gera wave_manifest.json em sub-lotes seguros e audita os N+1 arquivos com DISCOVERY_RECEIPT.json.
---

# Skill `legoloop-studio-discovery`

## Quando usar
Use esta Skill quando o usuário ou o Processo composto `legoloop-studio-apps` precisar abrir uma nova onda de aplicativos da Suíte Studio (como Finanças, Jurídico, Saúde, Logística ou Marketing): planejar o vertical, ranquear 50 candidatos para Top 10, gerar `wave_manifest.json` com cores WCAG AAA exclusivas e sub-lotes seguros ou auditar os `N+1` arquivos Markdown antes de enviá-los ao `legoloop-studio-creator`.

## Pré-requisitos
1. Arquivos locais em Markdown para contratos normativos (`AC-INGEST-001`, pasta oficial `C:\Users\trcnologia\Desktop\LegoLoop\docs\references\ref-legoloop-studio-apps`); nunca depender de URLs privadas de conversas compartilhadas.
2. Para o modo `--alvo chrome` (padrão opcional em `executar`), sessão autenticada preparada via `legoloop-browser-automation` na porta CDP `9222`.
3. Para operação offline ou determinística pura, usar `--alvo local` (não exige navegador aberto).

## Comandos oficiais

### Planejar uma nova onda
```powershell
legoloop studio-discovery planejar --vertical "Analistas Financeiros" --categoria "Financas" --ancora "Studio BI" --json
```

### Ranquear candidatos (Top 50 para Top 10 com fórmula 30/30/20/20)
```powershell
legoloop studio-discovery ranquear --entrada candidatos.json --existentes catalogo.json --limite 10 --json
```

### Gerar `wave_manifest.json` com cores WCAG AAA e sub-lotes seguros
```powershell
legoloop studio-discovery manifesto --entrada ranking_top10.json --saida "<dir_onda>" --json
```

### Auditar lote completo (`N` especificações + `1` bastão de handoff) e gravar `DISCOVERY_RECEIPT.json`
```powershell
legoloop studio-discovery auditar --dir "<dir_onda>" --manifesto "<dir_onda>/wave_manifest.json" --json
```

### Executar o Processo completo (`--alvo chrome` ou `--alvo local`)
```powershell
legoloop studio-discovery executar --dir "<dir_onda>" --alvo local --json
```

## Saídas e Gates
- `wave_manifest.json` (`wave_manifest.v1`): gravado atomicamente com identidade normalizada (`Studio <Palavra>`, `studio-<palavra>`, `studio_<palavra>_session`, `studio-<palavra>.zip`), categoria de palavra única (`AC-CAT-001`), cores sem colisão com contraste sRGB WCAG AAA `>= 7.0` (`AC-PALETTE-LOCK-001`) e sub-lotes de no máximo 5 especificações mais 1 sub-lote isolado para o bastão de handoff (`AC-BATCH-001`).
- `DISCOVERY_RECEIPT.json` (`discovery_receipt.v1`): recibo da auditoria binária (`codigo_saida: 0` se aprovado; `1` com `ErrAuditoriaReprovada` se houver violações em contagem `N+1`, nomes, taxonomia, contraste, colisão de paleta ou chaves extras fora das 12 chaves permitidas de `studio-app.json` em `AC-MANIFEST-001`).
- Nunca gera código-fonte de aplicações (responsabilidade exclusiva de `legoloop-studio-creator`) nem burla login, 2FA ou CAPTCHA do Google.

## Nós do processo

- n01_planejar_onda (Preparação da onda e verificação opcional de sessão Chrome 9222 via legoloop-browser-automation), script. Gate: `exit_code == 0`.
- n02_ranquear_candidatos (Ranqueamento determinístico 30/30/20/20 e deduplicação do universo de 50 candidatos para Top 10), script. Gate: `exit_code == 0`.
- n03_gerar_manifesto_onda (Geração atômica de wave_manifest.json com taxonomia AC-TAXONOMY-001, cores sRGB AAA e sub-lotes seguros), script. Gate: `exit_code == 0`.
- n04_auditar_lote (Auditoria binária determinística dos N+1 arquivos, 12 chaves AC-MANIFEST-001 e gravação de DISCOVERY_RECEIPT.json), script. Gate: `exit_code == 0`.
