---
schema: anticorpos.v1
processo: legoloop-studio-apps
total_anticorpos: 10
globais: 3
dominio: 7
regras_inviolaveis:
  - pacote: "processos/legoloop-studio-apps"
    antidoto: "sempre validar BROWSER_SESSION.json antes de acionar studio-discovery ou studio-creator no modo chrome"
  - pacote: "processos/legoloop-studio-apps"
    antidoto: "exigir DISCOVERY_RECEIPT.json aprovado (exit_code == 0) como pre-condicao antes de iniciar studio-creator"
  - pacote: "internal/ingestao"
    antidoto: "descobrir colunas dinamicamente via PRAGMA table_info mantendo ?mode=ro e evitar fmt.Sprint cru em payloads"
  - pacote: "cmd/server"
    antidoto: "compilar App.exe com -H=windowsgui, icon.ico, CREATE_NO_WINDOW e abrir em janela --app=<url>"
  - pacote: "internal/studioapps"
    antidoto: "exigir ValidarContratoV8 e gate_v8_test.go desde o scaffold inicial"
  - pacote: "web"
    antidoto: "aplicar flex-shrink: 0 nos filhos diretos de .drawer-body e .modal-box (AC-FLEX-SHRINK-001)"
  - pacote: "internal/lancador"
    antidoto: "ler Path do Registro HKCU/HKLM + pastas padrao no Windows e manter o construtor de comando sempre ativo (AC-LANCADOR-..."
  - pacote: "studio-apps"
    antidoto: "Logo do cabecalho sempre nasce na cor foco (--kf-app-brand); Lei 6 vale apenas para cards de catalogos"
  - pacote: "studio-apps"
    antidoto: "Removido #A3E635 fixo da Spec V8 e aplicada regra AC-PALETTE-UNIQUE-001 exigindo HEX unico por app"
  - pacote: "studio-apps"
    antidoto: "Lei 5 da Spec V8 exige favicon.svg, icon.svg, icon-192.png, icon-512.png, apple-touch-icon.png, manifest.webmanifest ..."
---

# 🛡️ Banco de Anticorpos — legoloop-studio-apps

> Espelho executivo para leitura de agentes. O banco estruturado vive em `anticorpos.json`.

## Regras de Domínio (7)

### `processos/legoloop-studio-apps`
- **Antídoto:** sempre validar BROWSER_SESSION.json antes de acionar studio-discovery ou studio-creator no modo chrome
- **Erro Evitado:** sessao do navegador nao verificada antes do disparo da onda
- **Causa Raiz:** execucao web iniciada sem conta selecionada ou com sessao expirada na porta 9222
- **Assinatura:** `sha256:19f19ffdb00ebd706a939d73d66c2e70e8cdad8ec049115d35028ffa268f854c`

### `processos/legoloop-studio-apps`
- **Antídoto:** exigir DISCOVERY_RECEIPT.json aprovado (exit_code == 0) como pre-condicao antes de iniciar studio-creator
- **Erro Evitado:** especificacoes nao auditadas enviadas ao legoloop-studio-creator
- **Causa Raiz:** passagem de especificacoes sem auditoria de paleta, taxonomia ou contagem N+1 para a etapa de criacao
- **Assinatura:** `sha256:f2b3fa80ce79f9a57731fefe03ff7643dbf5e72621898916a788a5a20405e8b0`

### `internal/ingestao`
- **Antídoto:** descobrir colunas dinamicamente via PRAGMA table_info mantendo ?mode=ro e evitar fmt.Sprint cru em payloads
- **Erro Evitado:** falha de schema em bancos externos SQLite (no such column ou unable to open)
- **Causa Raiz:** queries fixas sem inspecionar PRAGMA table_info nem fallback de caminho em mode=ro
- **Assinatura:** `sha256:f10b709349e884b0caadf2ef2b5c691d47ece5c6377e62cac48dee023459583a`

### `cmd/server`
- **Antídoto:** compilar App.exe com -H=windowsgui, icon.ico, CREATE_NO_WINDOW e abrir em janela --app=<url>
- **Erro Evitado:** janela preta de terminal aberta e app abrindo em aba comum do navegador
- **Causa Raiz:** binario Windows compilado sem -H=windowsgui e abertura via URL simples sem --app=
- **Assinatura:** `sha256:ea969703ae2c0d820325d731e937f75a8c918bce571ccde361c1038d2a886527`

### `internal/studioapps`
- **Antídoto:** exigir ValidarContratoV8 e gate_v8_test.go desde o scaffold inicial
- **Erro Evitado:** agente ou harness ignora regras da spec v8 (100dvh, scrollbar 3px, header sem input, HMAC)
- **Causa Raiz:** regras mantidas apenas em markdown sem gate mecanico no scaffold
- **Assinatura:** `sha256:a0d61c57b6d77ee6350cf76d85ff404dff119e44fe33dbc8f132a345343a35a5`

### `web`
- **Antídoto:** aplicar flex-shrink: 0 nos filhos diretos de .drawer-body e .modal-box (AC-FLEX-SHRINK-001)
- **Erro Evitado:** badges e cards cortados ou esmagados dentro da gaveta lateral
- **Causa Raiz:** container flex-direction column com overflow-y auto sem flex-shrink: 0 nos filhos diretos
- **Assinatura:** `sha256:daeb0063bd0e9365187b65708f9b03b36a88f72097c3c81eef6946113ea8f948`

### `internal/lancador`
- **Antídoto:** ler Path do Registro HKCU/HKLM + pastas padrao no Windows e manter o construtor de comando sempre ativo (AC-LANCADOR-PATH-001)
- **Erro Evitado:** binario instalado reportado como ausente no PATH em processo Windows GUI e botao Retomar desabilitado
- **Causa Raiz:** exec.LookPath nao le HKCU\\Environment\\Path em processos GUI e UI bloqueava o construtor de comando
- **Assinatura:** `sha256:0a0c69703a3115bb66b841334bcb90538d34b4975072146917c42c38e0538282`

## Regras Globais (3)

### `studio-apps`
- **Antídoto:** Logo do cabecalho sempre nasce na cor foco (--kf-app-brand); Lei 6 vale apenas para cards de catalogos
- **Erro Evitado:** Logo do cabecalho nasce acromatico em repouso
- **Causa Raiz:** Lei 6 de catalogo aplicada indevidamente ao .brand-squircle do cabecalho
- **Assinatura:** `sha256:50beb6f628f47fc3dd4e6e63f96b56f42256cee465daf6f7a5ad0c894dfa26c7`

### `studio-apps`
- **Antídoto:** Removido #A3E635 fixo da Spec V8 e aplicada regra AC-PALETTE-UNIQUE-001 exigindo HEX unico por app
- **Erro Evitado:** Todos os apps nascem com a mesma cor Lime #A3E635
- **Causa Raiz:** Secao 7.2 da spec_suite_studio_apps_v8.md trazia #A3E635 literal no bloco CSS
- **Assinatura:** `sha256:35ffeed6f26f07a7ee19904d161edfc1518857a88056d7faffa85b3fd1e98049`

### `studio-apps`
- **Antídoto:** Lei 5 da Spec V8 exige favicon.svg, icon.svg, icon-192.png, icon-512.png, apple-touch-icon.png, manifest.webmanifest e .ico desktop validados no gate_test.go
- **Erro Evitado:** App entregue sem favicon, manifest.webmanifest e icones PWA/desktop
- **Causa Raiz:** Arvore 4.1 listava icones sem obrigatoriedade explicita na Lei 5 e gate_test.go
- **Assinatura:** `sha256:71df9f58eb1510abe776331a71428cf205031be842ea724cfbbe8aa969987401`

