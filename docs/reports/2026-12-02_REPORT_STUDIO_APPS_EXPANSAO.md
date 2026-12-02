# Relatório de Conclusão: expansão do legoloop-studio-apps

> **Data:** 2026-12-02  
> **Processo / Slug:** legoloop-studio-apps (expansão, tickets TICK-SX-00 a TICK-SX-27)  
> **Spec:** `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md` (61 critérios, Emendas 1 a 3)  
> **Manual:** `docs/manuals/2026-12-02_MANUAL_STUDIO_APPS_EXPANSAO.md`

---

## 1. Resumo
O macroprocesso agora tem dois modos (automação e harness), chats por perfil, três auditorias com recibo, deploy com smoke test e rollback, e catálogo local. Todos os comandos novos são determinísticos, hermeticamente testados e registrados na espinha.

## 2. Comandos novos
`studio-apps` (iniciar, harness, confirmar, fechar, cardapio), `chat-perfil` (listar, mapear, testar, remover), `studio-audit` (uiux, ciber, estresse), `studio-deploy smoke`, `studio-deploy reverter`, `studio-catalogo registrar`, `studio-creator --perfil --conta --correcoes`, `studio-architect classificar --spec-app --bastao`.

## 3. Processos
- `processos/legoloop-studio-apps`: 11 nós (n00 a n10). `legoloop validate` sai com 0.
- `processos/legoloop-studio-apps-harness`: 9 nós (n00, n01, n02 e n05 a n10). `legoloop validate` sai com 0.
- `n08_studio_deploy` depende de n05, n06 e n07 nos dois. O `n03_studio_creator` passa `--prompts-afunilamento` com o caminho explícito.

## 4. Cobertura final (go test -cover)
| Pacote | Cobertura |
|---|---|
| internal/studioarchitect | 97,5% |
| internal/studioapps | 97,1% |
| internal/geminicreator | 96,6% |
| internal/studiocatalogo | 96,3% |
| internal/chatperfil | 96,1% |
| internal/browser | 95,4% |
| internal/studioaudit | 95,2% |
| internal/studiodeploy | 95,1% (subiu de 91,6%) |
| internal/cli | 80,4% (baseline 78,9%; arquivos novos acima de 95%) |
| internal/studio | 73,8% (baseline mantido) |

## 5. Achados corrigidos na execução (cada um com teste vermelho antes)
1. `RodarEstresse` com `Servir` nulo derrubava o processo por ponteiro nulo. Agora usa o servidor real.
2. `RodarEstresse` gravava `<slug>_data.json` fora da pasta temporária com slug `../x` (AC-NF.2). As três auditorias validam o slug antes de qualquer arquivo.
3. O recibo do smoke guardava a URL inteira, com token na query (AC-NF.1). Agora grava só esquema, host e caminho. URL com usuário e senha é recusada.
4. O perfil de chat aceitava `?token=...` na URL (AC-NF.1). A validação recusa chave de credencial na query e qualquer fragmento.
5. Chamadas `ssh` e `scp` não tinham `ConnectTimeout`, `ServerAliveInterval`, `ServerAliveCountMax` nem prazo de execução (AC-E06.10). Agora têm os três parâmetros, `BatchMode=yes` e `context` com prazo.
6. A skill `legoloop-studio-apps` citava o termo proibido "pipeline" (`TestSkillsSemTermoProibido`). Reescrita.

## 6. Jaula de caminho (AC-NF.2)
Os comandos novos aceitam `--dest`, `--recibos`, `--saida`, `--catalogo`, `--em-producao` e `--para-deploy` só dentro do diretório atual ou da pasta temporária. Valores com `..`, UNC ou absolutos fora dessas raízes saem com 2 e a mensagem "fora da raiz". Slug e id passam por validação de a a z (slug) e `IDValido` (id).

## 7. Evidências de homologação
- `go test -count=1 ./...` em lotes: todos os pacotes com `ok`.
- `go vet ./...`: sem saída. `gofmt -l .`: vazio. `go run ./tools/funclen internal`: exit 0.
- `go run ./tools/taxlinter` nas pastas tocadas: zero violações. `legoloop espinha verificar`: exit 0.
- `go build -o bin/legoloop.exe ./cmd/legoloop`: sem erro. `go.mod` e `go.sum`: sem diff.
- AC-NF.1: `internal/studioapps/varredura_test.go` (sentinelas de senha, token, cookie e chave nas bordas: URL de chat, URL do smoke, resposta HTTP, `.env`).
- AC-NF.2: `internal/studioaudit/jaula_test.go` e `internal/cli/jaula_test.go`.
- AC-NF.4: `internal/studioapps/interface_propria_test.go` (zero `alert(`, `confirm(` e `prompt(` nas telas e nos Go de tela).
- AC-NF.3 (estresse não trava): `TestEstresseAppQueNuncaRespondeNaoTravaEPara` e `TestEstresseProcessoRealQueNuncaRespondeEMorto` em `internal/studioaudit/estresse_test.go`.
- AC-NF.5 (cardápio com 500 pares abaixo de 100 ms): benchmark em `internal/browser`.

## 8. AC-E04.11 (ChatGPT Web, manual com recibo): CUMPRIDO em 2026-12-02
Recibo: `~/.legoloop/chats/chatgpt.json` com `teste_fumaca.status: aprovado` (6426 ms, conta `heverton.developer`, Chrome 9222 aberto pelo atalho do operador). Seletores gravados: caixa `div[aria-label="Pergunte ao ChatGPT"]`, enviar `button[aria-label="Enviar"]`, resposta `[data-chatgpt-assistant-response]`, logado `button[aria-label="Abrir menu do perfil"]`, anexo `input[aria-label="Anexar arquivos"]`.

Achados do teste real, corrigidos com teste vermelho antes:
7. Chamada CDP sem prazo travava o comando. Prazo padrão de 45 s por chamada.
8. `browser_state.json` com BOM UTF-8 não carregava (`browser-automation listar`).
9. Ids dinamicos (`#_r_10_`, `radix-...`) viravam seletor. O coletor só usa id estável.
10. A segunda navegação para a mesma URL expirava em `mapear` e `testar`. Expirar o prazo ali não impede a leitura da página aberta.
11. O coletor não achava a resposta (`data-chatgpt-assistant-response`) nem o botão Enviar (só existe com texto). Agora reconhece o primeiro e digita uma sonda, coleta e limpa.
12. O envio devolvia `SEM_CAIXA` antes de a caixa nascer. Agora espera até 15 s.

Comandos usados (a conta fica logada no Chrome 9222):
```powershell
legoloop chat-perfil mapear --url https://chatgpt.com/ --id chatgpt --conta NOME
legoloop chat-perfil testar --id chatgpt --conta NOME
```
A evidência é `~/.legoloop/chats/chatgpt.json` com `teste_fumaca.status: aprovado`. O agente não abre aba nem navegador por conta própria.

## 9. Decisões registradas
- Conflito AC-E02.7 x AC-E05.5: terminal real ou `--json` leva o chat pelo mapa. Sem terminal, `ErrChatDesconhecido` e exit 2 (Emenda 3, aprovada).
- Gemini fica no `DriverChrome`, com teste de deriva contra o perfil embutido.
- Jaula: raízes permitidas são o diretório atual e a pasta temporária (pasta de trabalho dos pacotes extraídos). Quem precisa de outra pasta roda o comando dela.
