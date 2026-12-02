---
schema: anticorpos.v1
processo: legoloop-studio-apps-harness
total_anticorpos: 3
globais: 0
dominio: 3
regras_inviolaveis:
  - pacote: "processos/legoloop-studio-apps-harness"
    antidoto: "rodar studio-apps confirmar --modo harness no n00 antes de qualquer outro no; MODO.json de automacao nunca segue nest..."
  - pacote: "processos/legoloop-studio-apps-harness"
    antidoto: "manter o discovery em --alvo local e nunca exigir BROWSER_SESSION.json neste Processo"
  - pacote: "processos/legoloop-studio-apps-harness"
    antidoto: "garantirRepoGit inicializa git init e commit vazio HEAD na pasta de cada app em prepararApp antes de chamar o architect"
---

# 🛡️ Banco de Anticorpos — legoloop-studio-apps-harness

> Espelho executivo para leitura de agentes. O banco estruturado vive em `anticorpos.json`.

## Regras de Domínio (3)

### `processos/legoloop-studio-apps-harness`
- **Antídoto:** rodar studio-apps confirmar --modo harness no n00 antes de qualquer outro no; MODO.json de automacao nunca segue neste Processo
- **Erro Evitado:** modo incoerente com o Processo escolhido
- **Causa Raiz:** Processo do modo harness iniciado com a resposta do modo automacao
- **Assinatura:** `sha256:e3aba8d9956da981b7b991285f1558cf8e6e46a9f84352d720a19cba467be7fc`

### `processos/legoloop-studio-apps-harness`
- **Antídoto:** manter o discovery em --alvo local e nunca exigir BROWSER_SESSION.json neste Processo
- **Erro Evitado:** discovery tentou abrir sessao de navegador no modo harness
- **Causa Raiz:** discovery em alvo de navegador dentro do harness, sem sessao aberta
- **Assinatura:** `sha256:b8233a01fde094baf7e652939f1d83557da83ec77a4a1a2e33d223e7623ff025`

### `processos/legoloop-studio-apps-harness`
- **Antídoto:** garantirRepoGit inicializa git init e commit vazio HEAD na pasta de cada app em prepararApp antes de chamar o architect
- **Erro Evitado:** workdir nao e repositorio git no n02_studio_architect
- **Causa Raiz:** studio-apps harness criava a pasta do app sem inicializar repositorio git nem commit HEAD
- **Assinatura:** `sha256:1b2684b0935ac5c5309d5e9d846632512a361060d93527062dd1e6140dd8e9f8`

## Regras Globais (0)

_Nenhuma regra cadastrada nesta seção._

