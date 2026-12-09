---
name: legoloop-reversa-app
description: Engenharia Reversa Profunda com Craft Anything CLI determinístico, Ghidra e gates binários anti-casca e quebra de vendor-lock integrada ao legoloop-studio-apps.
tier: Ouro
natureza: Processo Canônico
categoria: engenharia-reversa
---

# legoloop-reversa-app

Use este Processo quando o aplicativo nascer por origem `reversa` a partir de aplicativo legado, repositório GitHub, binário nativo, Electron, Tauri, APK, IPA, imagem ou SaaS com vendor-lock.

## Etapas
1. `n01_classificar_e_inventariar`: executa Gate 1 (base legal), classifica o alvo deterministicamente em Go, coleta `FILE_INVENTORY.json` integral com SHA-256 e chama `craft-anything-cli.exe --deep --json triage` sem gastar tokens de LLM.
2. `n02_aprofundar_evidencias`: aprofunda evidências rastreáveis (`EVIDENCE_ENVELOPE.json`) e preenche `PARITY_MATRIX.json` usando Craft CLI, Ghidra e MCP REA.
3. `n03_validar_gates_paridade`: executa Gate 2 e Gate 3 estritos (leitura cem por cento, zero casca, prova de teste obrigatória e remoção de vendor-lock).

## Comando
`legoloop studio-apps iniciar --origem reversa --alvo-reversa <alvo> --base-legal software_proprio --quebrar-vendor-lock`
