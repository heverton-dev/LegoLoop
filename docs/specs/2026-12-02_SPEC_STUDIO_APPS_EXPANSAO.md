---
id: SPEC-STUDIO-APPS-EXPANSAO
status: APPROVED
date: 2026-12-02
schema_version: 2
upstream: [INTENT-STUDIO-APPS-EXPANSAO]
covers: [R1, R2, R3, R4, R5, R6, R7, R8, R9, R10]
---

# SPEC: Expansão do Macroprocesso legoloop-studio-apps (modo, chat, conta, design v8 e auditorias)

> **Status:** APPROVED (Stop-Gate 02 aprovado pelo operador no chat de 2026-12-02)
> **Data:** 2026-12-02 · **Versão:** 1.0.0
> **Referência da Intenção:** [docs/intents/2026-12-02_INTENT_STUDIO_APPS_EXPANSAO.md](../intents/2026-12-02_INTENT_STUDIO_APPS_EXPANSAO.md)
> **Alvo Primário:** `internal/studioapps` (novo), `internal/chatperfil` (novo), `internal/studioaudit` (novo), `internal/browser`, `internal/geminicreator`, `internal/studioarchitect`, `internal/studiodeploy`, `internal/cli`, `processos/legoloop-studio-apps`, `processos/legoloop-studio-apps-harness` (novo), `docs/references/ref-legoloop-studio-apps`
> **Consome:** INTENT aprovada · **Produz:** PLAN e ROUTE
> **Template:** TEMPLATE_SPEC.md v2.0.0
> **Emenda 1 (2026-12-02):** o commit `4ea35dc` atualizou o `legoloop-studio-creator` (contrato `prompts_afunilamento.v2`). A emenda muda as premissas 6 e 12 a 15, o contrato `Perfil`, os critérios `AC-E04.6`, `AC-E04.10`, `AC-E06.9` e `AC-E06.13`, e cria `AC-E00.1`, `AC-E04.13` e `AC-E04.14` (58 para 61 critérios). O operador confirma a emenda no Stop-Gate 03.

---

## 1. Premissas Técnicas Assumidas

Cada premissa traz a prova no código. O Stop-Gate 02 confirma ou corrige cada uma.

1. **Runtime.** Go conforme `go.mod` (hoje `go 1.27.0`, `go.mod:3`), só stdlib e pacotes internos, zero dependência nova. A spec v8 exige Go 1.24+ para `os.Root`. A versão do repositório já atende. Os documentos e o gate do app gerado passam a exigir 1.24+ como mínimo.
2. **Motor de DAG sem desvio condicional.** O grep por `condition`, `when`, `run_if` e `skip_if` em `internal/*.go` voltou vazio. Os tipos de nó existentes são `script`, `stop_gate`, `skill`, `subprocesso` e `unit_no` (`internal/dag/tipos.go:20-29`). A SPEC não muda o motor. O modo escolhe entre dois Processos irmãos.
3. **Porta de entrada em Go.** O modo precisa ser conhecido antes de escolher o DAG. Por isso a pergunta roda no comando `legoloop studio-apps iniciar` (Go), que grava `MODO.json` e só então dispara o Processo escolhido. Cada DAG abre com um nó `n00_confirmar_modo` (`script`) que recusa rodar sem `MODO.json` válido e coerente com o próprio modo. Esta SPEC refina a frase do INTENT ("n00 pergunta"): o n00 do DAG confere a resposta, e a porta de entrada coleta a resposta.
4. **Discovery já tem alvo local.** `internal/studiodiscovery/runner.go:44` documenta a sessão do Chrome 9222 como opcional, e `resolverAlvo` aceita `AlvoChrome` ou `AlvoLocal`. O modo harness usa `--alvo local` e dispensa `BROWSER_SESSION.json`.
5. **O gate do architect roda sobre qualquer pasta de projeto.** `internal/studioarchitect/gate.go` não menciona `porte.json` nem `especificacao.json` (grep: só `classificar.go`, `especificacao.go` e a lista de exclusão do zip em `empacotar.go`). O gate pode validar um pacote que o Gemini gerou, depois de extraído.
6. **O creator usa uma interface de driver.** `Driver` tem um método, `Executar(ctx, Solicitacao) (ResultadoItem, error)` (`internal/geminicreator/types.go:120-122`). A `Solicitacao` carrega `GruposPrompts`, `PromptsPorRodada`, `PromptsFinais` e `RodadasAprimoramento`. O driver por perfil de chat implementa essa interface, e os dois drivers atuais continuam válidos.
7. **Estado do navegador.** `~/.legoloop/browser_state.json` guarda uma conta e a porta, no schema `browser_state.v1` (`internal/browser/perfis.go:19-33`). O schema não muda (regra Perguntar Antes). O cardápio vive em arquivo novo, `~/.legoloop/studio_cardapio.json`.
8. **Studio LegoLoop.** O Studio expõe sessões A2UI (`POST /api/sessao`, `POST /api/sessao/{id}/action`, `internal/studio/a2ui_api.go:41-43`). A porta de entrada renderiza a mesma `Pergunta` por essa interface.
9. **Os 3 botões de ícone do cabeçalho continuam.** As imagens 1 a 3 do operador mostram Tema, Roteador e Menu ao lado do botão de ação. A regra nova troca só o conteúdo restante do cabeçalho.
10. **Pontos de quebra (sugestão, o operador pode trocar).** Mobile até 480 px, tablet de 481 a 1023 px, desktop a partir de 1024 px. As imagens mostram 390 px e 768 px como alvos de teste.
11. **Segredos.** Nenhum arquivo, log ou recibo guarda senha, cookie ou token. O cardápio guarda nome da conta, identificador do chat e plano declarado.
12. **O motor de rodadas hoje está preso ao Gemini.** O commit `4ea35dc` criou o contrato `prompts_afunilamento.v2` (`rodadas_padrao`, grupos, `prompts_por_rodada`, `prompts_finais` e itens com `iteracoes`, `internal/geminicreator/prompts_afunilamento.go`). Os métodos `executarRodadasAprimoramento`, `executarGrupoPrompt`, `enviarItensPrompt` e `enviarFollowUp` pertencem ao `DriverChrome` e chamam `aguardarResposta` e `montarJSEnvioPrompt`, que usam seletores do Gemini (`chrome_driver.go`). Sem extração, o driver por perfil não executaria as rodadas em outros chats. O JSON oficial (`docs/references/ref-legoloop-studio-apps/prompts_afunilamento.json`) não cita chat nenhum e serve a qualquer um. A SPEC extrai o motor para uma interface `Dialogo` (`AC-E04.13`).
13. **Passos próprios do Gemini.** `enviarEAnexar` ativa o modo executor (`jsAtivarModoExec`) antes de anexar, e `jsCheckSessao` bloqueia por host (`accounts.google.com`) ou pelo texto de login. O perfil ganha os campos `preparo` e `hosts_login`. O texto do botão do modo executor continua montado por concatenação em Go, como hoje, para o `taxlinter` não acusar o termo.
14. **O alvo Gemini.exe não executa rodadas.** `gemini_app.go` roda um script UIA único e não cita rodadas nem grupos (grep por `GruposPrompts`, `executarRodadas` e `RodadasAprimoramento` em `gemini_app.go`: vazio). O creator avisa o operador em vez de ignorar em silêncio (`AC-E04.14`).
15. **A suíte global falha hoje.** `go test -count=1` em `internal/assets`, `internal/caminhos`, `internal/processo` e `tools/release` reprovou 3 pacotes na minha execução. O pacote `tools/release` passou em 23 s. As causas: `skills/legoloop-studio-architect/SKILL.md` com um termo proibido pela taxonomia nas linhas 31 e 34 (o teste `TestSkillsSemTermoProibido` lista o termo); 28 referências ao caminho legado, em `.venv`, em `.backups` e em `docs/routes/2026-11-30_ROUTE_GEMINI_CREATOR.json:708`; `processos/legoloop-studio-apps/anticorpos.json` e `processos/legoloop-studio-deploy/triagem.json` que não validam contra os schemas. A regra de lacuna zero manda corrigir na origem. O PLAN sanea esses pontos primeiro (Épico E00), porque este plano edita o `SKILL.md` do architect e os Processos `legoloop-studio-apps` e `legoloop-studio-deploy`.

### Respostas às 7 perguntas do INTENT

| # | Pergunta | Decisão desta SPEC |
| :--- | :--- | :--- |
| 1 | Motor sem ramificação | Dois Processos irmãos, escolhidos pela porta de entrada (premissas 2 e 3). |
| 2 | Onde vive a spec v8 | Cópia em `docs/references/ref-legoloop-studio-apps/spec_suite_studio_apps_v8.md`, com SHA-256 em `REFERENCIAS.json`. A spec antiga (`spec_suite_studio_apps.md`, 68.494 bytes) fica intacta. |
| 3 | Versão do Go | `go.mod` já usa 1.27.0. O mínimo documentado vira 1.24+ (premissa 1). |
| 4 | Chats sem anexo ou sem zip | Os recursos do perfil escolhem o fallback (Épico E04). |
| 5 | Modo batalha | Recurso `modelo_visivel: false` e recibo com `modelo: "oculto"` (Épico E04). |
| 6 | Tamanho do escopo | O PLAN abre 6 tickets, um por Épico, na ordem E01 a E06. |
| 7 | PDF em cinza | Duas checagens: estática no gate e medida por pixels na auditoria de UI/UX (Épico E01 e E06). |

---

## 2. Fronteiras de Ação & Regras de Governança

### Sempre Fazer
* TDD estrito nos pacotes novos e nos pacotes tocados, cobertura >= 95% (em `internal/cli`, que mede 78,9% hoje, a regra vale para os arquivos novos `studio_apps*.go`, `chat_perfil*.go`, `studio_audit*.go` e `studio_catalogo*.go`, e a cobertura do pacote não pode cair), funções com no máximo 35 linhas, zero stubs e zero `TODO`.
* Escrever somente dentro de `--dest` ou da raiz do projeto, via `internal/jail`.
* Validar todo JSON com `DisallowUnknownFields`, UTF-8 sem BOM.
* Passar todo seletor e todo texto ao navegador como argumento JSON (`json.Marshal`), nunca por concatenação de texto em JavaScript.
* Todo `exec` usa `exec.CommandContext` com timeout e saída em arquivo. Todo comando de shell usa `timeout` e `< /dev/null`. Todo `ssh` usa `-o BatchMode=yes -o ConnectTimeout=8 -o ServerAliveInterval=5 -o ServerAliveCountMax=2`.
* Recompilar `bin/legoloop.exe` após mudança em Go.

### Perguntar Antes
* Dependência externa no `go.mod`.
* Mudar o schema `browser_state.v1` ou o contrato de qualquer comando existente além das flags novas listadas nesta SPEC.
* Tocar o catálogo de produção do Launcher (`https://laucher.vpsconexao.org`). Esta SPEC só escreve o catálogo local.
* Trocar a spec antiga pela spec v8 como padrão de `--mestre`.

### Nunca Fazer
* Clonar cookie, senha ou perfil do Chrome do sistema.
* Usar `--yes` para aprovar o Stop-Gate do modo ou o de seletores ambíguos.
* Subir servidor pelo shell da ferramenta (AC-PROC-002/003). Servidor de teste só por `httptest` ou `exec.CommandContext`.
* Colocar LLM em qualquer gate. O LLM só escreve parecer informativo, que nunca altera o status de um recibo.
* Fundir `legoloop-studio-architect` com `studio-creator`, `studio-deploy` ou `studio-discovery`.
* Usar `alert()`, `confirm()` ou `prompt()` em qualquer interface nova (AC-UI-001/002).
* Fazer commit ou push sem pedido do operador.

---

## 3. Visão Geral, Arquitetura & Costuras de Teste

```mermaid
flowchart TD
    V1["Via: linha de comando"] --> PE
    V2["Via: agente de IA (--json)"] --> PE
    V3["Via: Studio LegoLoop (A2UI)"] --> PE
    PE["studio-apps iniciar: pergunta modo, chat e conta"] --> M["MODO.json"]
    M -->|automacao| DA["Processo legoloop-studio-apps"]
    M -->|harness| DH["Processo legoloop-studio-apps-harness"]
    DA --> A1["n00 confirmar modo"] --> A2["n01 browser 9222"] --> A3["n02 discovery chrome"] --> A4["n03 creator por perfil de chat"]
    DH --> H1["n00 confirmar modo"] --> H2["n01 discovery local"] --> H3["n02 architect por app"]
    A4 --> G["gate do architect"]
    H3 --> AU
    G --> AU["auditoria UI/UX, ciberseguranca, estresse"]
    AU --> DP["deploy"] --> SM["smoke test + rollback"] --> CT["catalogo local"]
```

O Processo `legoloop-studio-apps` (modo automação) e o `legoloop-studio-apps-harness` (modo harness) partilham as mesmas etapas depois da fabricação: auditorias, deploy, smoke test e catálogo. A fabricação é a única diferença: o creator por perfil de chat contra o architect dentro do harness.

### Costuras de Teste
* **Primária:** `studioapps.Iniciar(ctx, cfg, deps) (Resultado, error)`. Coordena modo, chat, conta e `MODO.json`. Dependências injetáveis: `Perguntador`, `Armazem` do cardápio, `Contas` (listagem de perfis), relógio e jaula de arquivos.
* **Secundárias:**
  * `chatperfil.Validar(Perfil) error`, `chatperfil.Mapear(ctx, SessaoCDP, OpcoesMapa) (Perfil, error)`, `chatperfil.TestarFumaca(ctx, SessaoCDP, Perfil) (TesteFumaca, error)`.
  * `geminicreator.NovoDriverPerfil(Perfil, DepsDriver) Driver`.
  * `browser.Cardapio` com `Carregar`, `Salvar`, `Registrar`, `ParesComLogin(chatID)`.
  * `studioaudit.Rodar(ctx, Tipo, Config, Deps) (Recibo, error)` e `studioaudit.ExigirRecibos(dir, slug, sha256Pacote) error`.
  * `studiodeploy.Smoke(ctx, cfg, deps)` e `studiodeploy.Reverter(ctx, cfg, deps)`.
* **Dublês permitidos (somente nas bordas):** sessão CDP, relógio, sistema de arquivos, `exec`, cliente HTTP e hub A2UI. Nunca dublê de Peça interna.

---

## 4. Contratos de Dados & Schemas Formais

```go
package studioapps

import (
	"context"
	"errors"
)

var (
	ErrModoInvalido     = errors.New("studioapps: modo deve ser automacao ou harness")
	ErrChatDesconhecido = errors.New("studioapps: chat fora do cardapio; rode chat-perfil mapear")
	ErrContaSemLogin    = errors.New("studioapps: conta sem login confirmado no chat")
	ErrModoAusente      = errors.New("studioapps: MODO.json ausente ou incoerente com o Processo")
)

type Modo string

const (
	ModoAutomacao Modo = "automacao"
	ModoHarness   Modo = "harness"
)

type Via string // "cli" | "agente" | "studio"

// Escolha e o conteudo de MODO.json (schema studio_modo.v1).
type Escolha struct {
	SchemaVersion string `json:"schema_version"`
	Modo          Modo   `json:"modo"`
	Via           Via    `json:"via"`
	ChatID        string `json:"chat_id,omitempty"`        // so no modo automacao
	ContaDir      string `json:"conta_diretorio,omitempty"` // so no modo automacao
	ContaNome     string `json:"conta_nome,omitempty"`
	Mestre        Ref    `json:"spec_mestre"` // caminho e sha256 da spec v8
	CriadoEm      string `json:"criado_em"`   // UTC RFC 3339
}

type Ref struct {
	Caminho string `json:"caminho"`
	SHA256  string `json:"sha256"`
}

// Pergunta e a unica forma de interacao. Tres Perguntadores a renderizam.
type Pergunta struct {
	ID       string  `json:"id"` // modo | chat | conta
	Texto    string  `json:"texto"`
	Opcoes   []Opcao `json:"opcoes"`
	Sugestao string  `json:"sugestao,omitempty"`
}

type Opcao struct {
	Valor  string `json:"valor"`
	Rotulo string `json:"rotulo"`
}

type Perguntador interface {
	Perguntar(ctx context.Context, p Pergunta) (valor string, err error)
}

// Resultado traz a escolha completa ou a proxima pergunta pendente.
type Resultado struct {
	Escolha  *Escolha  `json:"escolha,omitempty"`
	Pendente *Pergunta `json:"pendente,omitempty"`
}
```

```go
package chatperfil

import "errors"

var (
	ErrPerfilInvalido = errors.New("chatperfil: perfil invalido")
	ErrURLInsegura    = errors.New("chatperfil: url deve usar https e host publico")
	ErrSeletorAmbiguo = errors.New("chatperfil: mais de um candidato; confirme com o operador")
	ErrFumacaFalhou   = errors.New("chatperfil: teste de fumaca falhou")
)

const SchemaPerfil = "chat_perfil.v1"

type Perfil struct {
	SchemaVersion string       `json:"schema_version"`
	ID            string       `json:"id"`   // a-z, 0-9 e hifen, 2 a 32 caracteres
	Nome          string       `json:"nome"`
	URL           string       `json:"url"`  // https
	Recursos      Recursos     `json:"recursos"`
	Seletores     Seletores    `json:"seletores"`
	Organizacao   *Organizacao `json:"organizacao,omitempty"` // renomear e fixar conversa
	Preparo       []Acao       `json:"preparo,omitempty"`     // passos antes de anexar (ex.: ativar o modo executor)
	HostsLogin    []string     `json:"hosts_login,omitempty"` // host de login indica sessao bloqueada
	LimiteChars   int          `json:"limite_caracteres,omitempty"`
	EsperaRespSeg int          `json:"espera_resposta_seg"` // 30 a 1800
	Fumaca        *TesteFumaca `json:"teste_fumaca,omitempty"`
	MapeadoEm     string       `json:"mapeado_em,omitempty"`
}

type Recursos struct {
	AnexarArquivo    bool `json:"anexar_arquivo"`
	BaixarZip        bool `json:"baixar_zip"`
	RenomearConversa bool `json:"renomear_conversa"`
	ModeloVisivel    bool `json:"modelo_visivel"`
}

type Seletores struct {
	CaixaTexto string `json:"caixa_texto"`
	Enviar     string `json:"enviar"`
	Parar      string `json:"parar,omitempty"`
	Resposta   string `json:"resposta"`
	Logado     string `json:"logado"`            // existe so com sessao ativa
	Anexo      string `json:"anexo,omitempty"`   // obrigatorio se AnexarArquivo
	Download   string `json:"download,omitempty"` // obrigatorio se BaixarZip
}

type Organizacao struct {
	Menu, Renomear, Confirmar, Fixar string
}

// Acao clica no primeiro botao cujo texto, em minusculas, esta na lista.
type Acao struct {
	ClicarTexto   []string `json:"clicar_texto"`
	TentativasMax int      `json:"tentativas_max"` // 1 a 40
}

type TesteFumaca struct {
	Status    string `json:"status"` // aprovado | reprovado
	Em        string `json:"em"`     // UTC RFC 3339
	DuracaoMs int64  `json:"duracao_ms"`
	Conta     string `json:"conta,omitempty"`
}
```

```go
package browser

const SchemaCardapio = "studio_cardapio.v1"

// Par une uma conta do navegador de automacao a um chat.
type Par struct {
	ID           string `json:"id"` // "<conta_diretorio>@<chat_id>"
	ContaDir     string `json:"conta_diretorio"`
	ContaNome    string `json:"conta_nome"`
	ChatID       string `json:"chat_id"`
	Plano        string `json:"plano,omitempty"` // declarado pelo operador
	LoginEm      string `json:"login_confirmado_em,omitempty"`
	UltimoUsoEm  string `json:"ultimo_uso_em,omitempty"`
}

type Cardapio struct {
	SchemaVersion string `json:"schema_version"`
	Pares         []Par  `json:"pares"`
}
```

```go
package studioaudit

import "errors"

var (
	ErrAuditoriaAusente       = errors.New("studioaudit: recibo de auditoria ausente ou reprovado")
	ErrAuditoriaDesatualizada = errors.New("studioaudit: recibo nao cobre o pacote atual")
)

const SchemaRecibo = "studio_auditoria.v1"

type Tipo string // "uiux" | "ciber" | "estresse"

type Check struct {
	ID      string `json:"id"`
	Status  string `json:"status"` // aprovado | reprovado | dispensado
	Detalhe string `json:"detalhe,omitempty"` // nunca traz valor de segredo
}

type Recibo struct {
	SchemaVersion string   `json:"schema_version"`
	Tipo          Tipo     `json:"tipo"`
	Slug          string   `json:"slug"`
	SHA256Pacote  string   `json:"sha256_pacote"`
	Checks        []Check  `json:"checks"`
	Status        string   `json:"status"` // aprovado | reprovado
	Parecer       string   `json:"parecer,omitempty"` // arquivo informativo, nao altera Status
	CriadoEm      string   `json:"criado_em"`
}
```

**Códigos de saída dos comandos novos:** `0` ok, `1` reprovado ou falha, `2` uso incorreto, `3` pergunta pendente (só com `--json`).

**Comandos novos e flags novas:**
* `legoloop studio-apps iniciar [--modo automacao|harness] [--chat ID] [--conta NOME] [--json] [--dest DIR]`
* `legoloop studio-apps cardapio <listar|registrar|remover> [--conta NOME --chat ID --plano TEXTO]`
* `legoloop chat-perfil <listar|mapear|testar|remover> [--url URL] [--id ID] [--conta NOME]`
* `legoloop studio-audit <uiux|ciber|estresse> --dest DIR --slug SLUG [--sem-<check> "<motivo>"]`
* `legoloop studio-deploy <smoke|reverter> ...`
* `legoloop studio-catalogo registrar --slug SLUG --dest DIR`
* `legoloop studio-creator --perfil ID --conta NOME --correcoes ARQ`
* `legoloop studio-architect classificar --spec-app ARQ --bastao ARQ`

---

## 5. Critérios Binários de Aceite por Épico

### Épico E00: Saneamento da suíte global

* [ ] `AC-E00.1`: **Suíte global verde**
  * **Dado que:** `go test -count=1 ./internal/assets/ ./internal/caminhos/ ./internal/processo/ ./tools/release/` reprova 3 pacotes (premissa 15).
  * **Quando:** o ticket corrige cada causa na origem: remove o termo proibido de `skills/legoloop-studio-architect/SKILL.md`; trata as 28 referências ao caminho legado (exceção documentada e justificada em `caminhos_test.go` para `.venv` e `.backups`, e correção de `docs/routes/2026-11-30_ROUTE_GEMINI_CREATOR.json:708`); ajusta `processos/legoloop-studio-apps/anticorpos.json` e `processos/legoloop-studio-deploy/triagem.json` para validarem contra os schemas.
  * **Então:** os 4 pacotes saem com 0 e `go test -count=1 ./...` sai com 0. Nenhum teste é pulado, e nenhuma asserção é removida nos `_test.go` desses pacotes (`git diff` sem linha `-` de asserção).

### Épico E01: Spec v8, regras de design e alinhamento do architect

* [ ] `AC-E01.1`: **Spec v8 registrada**
  * **Dado que:** `C:\Users\trcnologia\Downloads\spec-v8-go-architect.md` (37.752 bytes).
  * **Quando:** o ticket copia o arquivo para `docs/references/ref-legoloop-studio-apps/spec_suite_studio_apps_v8.md` e grava `REFERENCIAS.json` com `origem`, `origem_sha256`, `sha256` e `data`.
  * **Então:** na cópia inicial, `sha256` é igual a `origem_sha256`. Depois do `AC-E01.2`, `sha256` passa a ser o hash do arquivo com as Leis de design, e `origem_sha256` guarda o hash do original (Emenda 2 de 2026-12-02: a versão anterior pedia igualdade com a origem, o que o `AC-E01.2` desfaz). O arquivo `spec_suite_studio_apps.md` fica byte a byte intacto: `REFERENCIAS.json` registra o hash dele, e o teste `TestSpecAntigaIntacta` confere.
* [ ] `AC-E01.2`: **Regras de design na spec v8**
  * **Dado que:** a spec v8 copiada.
  * **Quando:** o ticket acrescenta as Leis 10 a 14 e ajusta as seções 2.3, 7.1 (Lei 8) e 7.2.
  * **Então:** o texto traz, com IDs novos:
    * `AC-HEADER-001` (Lei 10): o cabeçalho traz logo, nome do app e, em desktop, as abas. Traz um botão de ação opcional e os 3 botões de ícone (Tema, Roteador, Menu). Nunca traz badge, chip, pill nem tag. O botão de ação usa ícone e rótulo em desktop, ícone e rótulo compacto em tablet, e só ícone em mobile.
    * `AC-FOOTER-001` (Lei 11): o rodapé de créditos traz `Licença MIT` à esquerda e `© 2026 Desenvolvido por Heverton Eduardo Peres` à direita. Nunca traz botão, link com papel de botão nem badge. Fica fixo na base.
    * `AC-BOTNAV-001` (Lei 12): a barra de navegação inferior, só em mobile, é separada do rodapé. Cada botão traz um SVG e uma palavra que indica a função.
    * `AC-SCROLL-001` (Lei 13): em mobile a scrollbar é invisível. Fora do mobile, a scrollbar visível tem no máximo 3 px e opacidade de 30% (token `--kf-scroll-thumb` com alfa 0,3).
    * `AC-PDF-001` (Lei 14): todo PDF gerado leva no cabeçalho o logo e o nome do app em preto e branco. Todo PDF sai em preto e branco ou em escala de cinza. Nunca colorido.
    * A seção 2.3 deixa de mostrar o rodapé em uma linha só. A Lei 8 troca "scrollbar <= 3px" pela regra da Lei 13.
* [ ] `AC-E01.3`: **Go 1.24+ como mínimo**
  * **Dado que:** `go.mod` do app gerado com `go 1.23` ou menor.
  * **Quando:** o check `go-versao` do gate roda.
  * **Então:** o check reprova. Com `go 1.24` ou maior, aprova. Os textos `SKILL.md`, `AGENTS.md.tmpl`, `references/go-vsa-architecture.md` e o manual deixam de citar "1.22+" como mínimo (grep por `1\.22` nesses arquivos: vazio).
* [ ] `AC-E01.4`: **Gate cobre os itens que faltavam**
  * **Dado que:** um app de teste com cada violação, uma por vez.
  * **Quando:** `RodarGate` roda.
  * **Então:** cada violação reprova o check que a nomeia: `web-border-left` (`border-left` colorida de 2 px ou mais), `rotas-manifesto` (rota do ServeMux ausente do `studio-app.json` ou o inverso), `saude-pronto` (`/health` e `/ready` ausentes ou fora de 200 e 200/503), `web-aria-live` (toast sem `aria-live`), `web-cabecalho-sem-badge`, `web-rodape-sem-botao`, `web-botnav-svg-palavra`, `web-scrollbar` (regra da Lei 13 em `tokens.css` e CSS) e `pdf-cinza-estatico` (cor fora da escala de cinza em CSS de impressão ou em código de PDF). Com o `go-versao` do `AC-E01.3`, o gate passa de 13 para 23 checks.
* [ ] `AC-E01.5`: **Template `gate_test.go` e `MAPA_MODULOS.md`**
  * **Dado que:** `fundacao` roda em `--dest` vazio.
  * **Quando:** o n03 copia os templates.
  * **Então:** cria também `gate_test.go` (com `-tags=gate`, AC-GATE-001) e, nos Tiers 2 e 3, `MAPA_MODULOS.md`. O hash de cada um entra em `fundacao.json`. A SKILL passa a carregar as referências `[TIER-DB]` e `[EDGE-OFFLINE]` conforme o porte.
* [ ] `AC-E01.6`: **IDs reconciliados**
  * **Dado que:** os IDs só do zip (AC-CACHE, DNS, ENV, GH, GO, ICON, PHONE) e só da spec v8 (AC-AIDD, AC-CTX).
  * **Quando:** o ticket compara os dois catálogos.
  * **Então:** o relatório `docs/analises/2026-12-02_RECONCILIACAO_SPEC_V8.md` lista cada ID com destino (mantido, renomeado ou descartado com motivo). Nenhum ID some sem linha no relatório.
* [ ] `AC-E01.7`: **Emenda da SPEC do architect**
  * **Dado que:** `docs/specs/2026-12-02_SPEC_STUDIO_ARCHITECT.md`.
  * **Quando:** o ticket aplica a emenda datada.
  * **Então:** o cabeçalho e o corpo mostram o mesmo status, a SPEC cita a spec v8 como fonte, e `classificar` aceita `--spec-app` e `--bastao`, gravando o caminho e o SHA-256 em `porte.json`.
* [ ] `AC-E01.8` (falha): **Regra de design violada reprova**
  * **Dado que:** `<header>` com `<span class="badge">`.
  * **Quando:** `RodarGate` roda.
  * **Então:** `web-cabecalho-sem-badge` reprova, o gate retorna exit 1 e `gate.json` nomeia o arquivo e a linha.

### Épico E02: Porta de entrada, modo e MODO.json

* [ ] `AC-E02.1`: **Modo por flag**
  * **Dado que:** `--modo harness`.
  * **Quando:** `Iniciar` roda.
  * **Então:** grava `MODO.json` com `modo: harness`, sem `chat_id` e sem `conta_*`, e não consulta o cardápio.
* [ ] `AC-E02.2`: **Modo por pergunta (linha de comando)**
  * **Dado que:** terminal interativo e nenhuma flag.
  * **Quando:** `Iniciar` roda.
  * **Então:** o `Perguntador` de terminal mostra `[1] automação externa (Chrome 9222) | [2] dentro do harness | [0] cancelar`. `[0]` retorna sem gravar arquivo.
* [ ] `AC-E02.3`: **Via agente de IA**
  * **Dado que:** `--json` e flags incompletas.
  * **Quando:** `Iniciar` roda.
  * **Então:** imprime `Resultado` com `pendente` (ID, texto, opções e sugestão), não grava `MODO.json` e sai com 3. Uma nova chamada com a flag correspondente avança para a próxima pergunta.
* [ ] `AC-E02.4`: **Via Studio LegoLoop**
  * **Dado que:** sessão A2UI de teste com hub dublê.
  * **Quando:** `Iniciar` usa o `PerguntadorA2UI`.
  * **Então:** a `Pergunta` chega ao hub no formato do contrato, e a ação de resposta devolve o valor. A mesma `Escolha` sai nas três vias para as mesmas respostas (teste de tabela com 3 vias).
* [ ] `AC-E02.5`: **Modo automação mostra o cardápio**
  * **Dado que:** modo automação e cardápio com 3 pares (2 chats, 2 contas).
  * **Quando:** `Iniciar` roda sem `--chat` e sem `--conta`.
  * **Então:** pergunta `chat` com os chats do cardápio, depois `conta` só com as contas que têm par com `login_confirmado_em` naquele chat. Cada opção traz o plano declarado.
* [ ] `AC-E02.6`: **Flags pulam o cardápio**
  * **Dado que:** `--modo automacao --chat chatgpt --conta Claudia` e o par existe.
  * **Quando:** `Iniciar` roda.
  * **Então:** nenhuma `Pergunta` é emitida, e `MODO.json` traz `chat_id: chatgpt` e `conta_nome: Claudia`.
* [ ] `AC-E02.7` (falha): **Entradas inválidas**
  * **Dado que:** `--modo xyz`; ou `--chat inexistente`; ou `--conta` sem login no chat.
  * **Quando:** `Iniciar` roda.
  * **Então:** retorna `ErrModoInvalido`, `ErrChatDesconhecido` ou `ErrContaSemLogin`, na ordem. A mensagem do segundo indica `chat-perfil mapear`. Nenhum `MODO.json` é gravado. Exit 2 nos três casos.
* [ ] `AC-E02.8`: **n00 de cada DAG confere a resposta**
  * **Dado que:** `MODO.json` com `modo: harness`.
  * **Quando:** o `n00_confirmar_modo` do Processo de automação roda.
  * **Então:** falha com `ErrModoAusente`. O mesmo vale para `MODO.json` ausente, com schema errado ou com SHA-256 da spec que não confere. O n00 do Processo harness aceita só `modo: harness`.

### Épico E03: Modo harness

* [ ] `AC-E03.1`: **Processo harness válido**
  * **Dado que:** o DAG em `processos/legoloop-studio-apps-harness/*.dag.json`.
  * **Quando:** `legoloop validate` roda.
  * **Então:** exit 0. O Processo não tem nó `legoloop-browser-automation` nem `legoloop-studio-creator`. Tem `n00_confirmar_modo`, `n01_studio_discovery` (com `--alvo local`), `n02_studio_architect` (`subprocesso`) e as etapas comuns do Épico E06.
* [ ] `AC-E03.2`: **Sem Chrome**
  * **Dado que:** modo harness com o ambiente de teste sem Chrome e sem porta 9222.
  * **Quando:** o Processo roda até o fim da fabricação com `studio-architect` dublê.
  * **Então:** nenhum recibo cita `BROWSER_SESSION.json`, e nenhuma conexão à porta 9222 é tentada (o dublê de `browser.VerificarSessao` registra 0 chamadas).
* [ ] `AC-E03.3`: **Entradas do agente**
  * **Dado que:** app `X` do `wave_manifest.json`.
  * **Quando:** o `n02_studio_architect` começa.
  * **Então:** `porte.json` registra `spec_app` (a `spec_NN_*.md` do app), `bastao` e `spec_mestre` (a spec v8), cada um com SHA-256. O n02 do architect (LLM, Stop-Gate humano) só aprova com os três presentes.
* [ ] `AC-E03.4`: **Uma execução por app**
  * **Dado que:** `wave_manifest.json` com N apps.
  * **Quando:** a porta de entrada dispara o Processo harness.
  * **Então:** roda em sequência, um app por vez, e agrega o resultado em `HARNESS_RECEIPT.json` com um item por app (slug, status, caminho do zip). Um app reprovado para a onda e registra o motivo (`rollback_on_failure: abort_and_pause`).
* [ ] `AC-E03.5` (falha): **Falta de insumo**
  * **Dado que:** `spec_app` ausente.
  * **Quando:** `classificar --spec-app` roda.
  * **Então:** retorna erro com exit 2 e não grava `porte.json`.

### Épico E04: Perfis de chat e driver genérico

* [ ] `AC-E04.1`: **Validação do perfil**
  * **Dado que:** tabela de perfis.
  * **Quando:** `Validar` roda.
  * **Então:** reprova `url` com `http:`, `file:`, `javascript:`, `data:` ou host privado (`ErrURLInsegura`); `id` fora de `a-z0-9-`; `espera_resposta_seg` fora de 30 a 1800; `recursos.anexar_arquivo` sem `seletores.anexo`; `recursos.baixar_zip` sem `seletores.download`; `preparo` com `clicar_texto` vazio ou `tentativas_max` fora de 1 a 40. Campo desconhecido no JSON reprova. Perfil válido aprova.
* [ ] `AC-E04.2`: **Armazenamento**
  * **Dado que:** `chat-perfil mapear` conclui.
  * **Quando:** o perfil é salvo.
  * **Então:** o arquivo `~/.legoloop/chats/<id>.json` é gravado de forma atômica (temporário, `Sync`, `Rename`), com permissão 0600 em POSIX. O `id` não pode escapar do diretório (`..` retorna erro).
* [ ] `AC-E04.3`: **Mapear por heurística determinística**
  * **Dado que:** sessão CDP dublê com um DOM de teste (caixa `contenteditable`, botão com `aria-label="Send"`, `input[type=file]`).
  * **Quando:** `Mapear` roda.
  * **Então:** grava `caixa_texto`, `enviar` e `anexo` com os seletores corretos e `recursos.anexar_arquivo: true`. Zero chamada a LLM.
* [ ] `AC-E04.4`: **Ambiguidade vira pergunta**
  * **Dado que:** DOM de teste com 2 candidatos igualmente pontuados para `enviar`.
  * **Quando:** `Mapear` roda.
  * **Então:** retorna `ErrSeletorAmbiguo` com os 2 candidatos, e o `Perguntador` pede a escolha ao operador. Sem escolha, nenhum perfil é gravado.
* [ ] `AC-E04.5`: **Teste de fumaça**
  * **Dado que:** perfil válido e sessão dublê que responde "ok".
  * **Quando:** `TestarFumaca` envia `Responda apenas: ok`.
  * **Então:** `teste_fumaca.status` é `aprovado`, com `duracao_ms` > 0. Resposta vazia ou sem estabilizar no prazo dá `reprovado` e `ErrFumacaFalhou`. Perfil reprovado não entra no cardápio.
* [ ] `AC-E04.6`: **Driver por perfil**
  * **Dado que:** `DriverPerfil` com perfil de teste e sessão dublê.
  * **Quando:** `Executar` roda com 3 arquivos.
  * **Então:** confere `hosts_login`, executa o `preparo`, anexa os 3 arquivos (se `anexar_arquivo`), envia o prompt, espera a resposta estável, executa os grupos de prompts da `Solicitacao` pelo motor do `AC-E04.13` (rodadas, prompts por rodada e prompts finais, com a herança de `rodadas_padrao`), salva `resposta.md` e devolve `ResultadoItem` com `RodadasExecutadas`. Todo seletor e todo texto chega ao navegador como argumento JSON (teste com aspas, quebras de linha e `</script>` no prompt: zero erro de sintaxe).
* [ ] `AC-E04.7`: **Fallback sem anexo**
  * **Dado que:** perfil com `anexar_arquivo: false` e `limite_caracteres: 8000`, e 3 arquivos que somam 20.000 caracteres.
  * **Quando:** `Executar` roda.
  * **Então:** cola o texto em 3 mensagens sequenciais, cada uma com no máximo 8.000 caracteres e o nome do arquivo no início, e espera a resposta só após a última.
* [ ] `AC-E04.8`: **Fallback sem zip**
  * **Dado que:** perfil com `baixar_zip: false` e resposta com 2 trechos de código cercados por três crases.
  * **Quando:** `Executar` roda.
  * **Então:** grava `resposta.md` e cada trecho em arquivo próprio dentro de `DirSaida`, e `ResultadoItem.Saidas` lista os 3 caminhos.
* [ ] `AC-E04.9`: **Modelo oculto**
  * **Dado que:** perfil com `modelo_visivel: false`.
  * **Quando:** `Executar` conclui.
  * **Então:** o recibo traz `modelo: "oculto"`.
* [ ] `AC-E04.10`: **Gemini vira perfil sem regressão**
  * **Dado que:** perfil embutido `gemini` (go:embed) com os seletores hoje fixos em `chrome_driver.go`, mais `organizacao` para renomear e fixar a conversa, `preparo` (ativar o modo executor) e `hosts_login` (`accounts.google.com`).
  * **Quando:** `go test -count=1 -cover ./internal/geminicreator/...` roda.
  * **Então:** todos os testes atuais continuam verdes, inclusive `prompts_afunilamento_test.go`, sem alteração de expectativa, e a cobertura fica >= 95% (hoje 96,3% em `internal/geminicreator`; `internal/cli` mede 78,9%, ver `§ 6`). O comando `studio-creator` sem `--perfil` usa o perfil `gemini` e produz os mesmos arquivos enviados e os mesmos nomes de saída.
* [ ] `AC-E04.11`: **ChatGPT Web como prova da camada**
  * **Dado que:** o operador logado no ChatGPT Web na conta escolhida.
  * **Quando:** roda `chat-perfil mapear --url <url> --id chatgpt` e depois `chat-perfil testar --id chatgpt --conta <nome>`.
  * **Então:** o perfil grava com `teste_fumaca.status: aprovado`. A evidência é o JSON do perfil e o recibo do teste. Este critério é manual com recibo, porque o login real não roda em teste hermético.
* [ ] `AC-E04.12` (falha): **Interface mudou**
  * **Dado que:** perfil gravado cujo seletor `enviar` não existe mais no DOM.
  * **Quando:** `Executar` ou `testar` roda.
  * **Então:** o erro nomeia o seletor ausente, o driver não envia nada e o perfil sai do cardápio até novo `mapear`.

* [ ] `AC-E04.13`: **Motor de rodadas independente de chat**
  * **Dado que:** a interface `Dialogo` com os métodos `Enviar(ctx, texto string) error` e `Aguardar(ctx, anterior string) (string, error)`, e um `Dialogo` dublê que registra a ordem das chamadas.
  * **Quando:** `ExecutarGrupos(ctx, dialogo, sol, &resposta, &res)` roda com o arquivo oficial `prompts_afunilamento.json` (v2, `rodadas_padrao: 2` e um grupo sem `rodadas`).
  * **Então:** o dublê recebe os 2 prompts da rodada, duas vezes, na ordem; o grupo herda `rodadas_padrao`; `RodadasExecutadas` vale 2. Um item com `iteracoes: 3` envia 3 vezes. `prompts_finais` roda uma vez, depois das rodadas. Um grupo com `prompt` direto e `rodadas: 0` não envia nada. O `DriverChrome` passa a chamar o motor, e os testes de `prompts_afunilamento_test.go` continuam verdes sem mudar nenhuma expectativa.
* [ ] `AC-E04.14` (falha): **Rodadas no alvo Gemini.exe não somem em silêncio**
  * **Dado que:** `--alvo gemini-app` com rodadas efetivas maiores que 0 (flag `--rodadas 2` ou `rodadas_padrao` do arquivo).
  * **Quando:** `studio-creator` roda, inclusive com `--dry-run`.
  * **Então:** o `Recibo` traz em `avisos` o texto `rodadas ignoradas no alvo gemini-app`, e o CLI o imprime em stderr. A execução segue com exit 0. Com rodadas efetivas 0, não há aviso.

### Épico E05: Cardápio de conta e chat

* [ ] `AC-E05.1`: **Cardápio persistido**
  * **Dado que:** `studio-apps cardapio registrar --conta Claudia --chat chatgpt --plano Plus`.
  * **Quando:** o comando roda.
  * **Então:** grava `~/.legoloop/studio_cardapio.json` (schema `studio_cardapio.v1`) de forma atômica, com o par `Claudia@chatgpt` e `plano: Plus`. `browser_state.json` fica byte a byte igual ao de antes.
* [ ] `AC-E05.2`: **Conta vem da pasta de automação**
  * **Dado que:** `Local State` de teste com 3 perfis.
  * **Quando:** `registrar` recebe uma conta que não está na lista.
  * **Então:** retorna `ErrPerfilNaoEncontrado` (`internal/browser/perfis.go:16`). Nenhum par é gravado.
* [ ] `AC-E05.3`: **Login confirmado só por prova**
  * **Dado que:** `chat-perfil testar --id chatgpt --conta Claudia` aprovado.
  * **Quando:** o teste conclui.
  * **Então:** o par recebe `login_confirmado_em` (UTC RFC 3339). Teste reprovado não altera o campo.
* [ ] `AC-E05.4`: **Verificação ao vivo antes de usar**
  * **Dado que:** par escolhido com `login_confirmado_em` de 30 dias atrás.
  * **Quando:** o `n01` (ou o primeiro nó do modo) abre o chat com a conta.
  * **Então:** confere o seletor `logado` do perfil. Sem sessão, retorna `ErrContaSemLogin` com a instrução `browser-automation abrir --perfil <conta>` e não envia nada.
* [ ] `AC-E05.5`: **Chat novo entra pelo mapa**
  * **Dado que:** `--chat` com ID que não tem perfil.
  * **Quando:** `Iniciar` roda em terminal interativo.
  * **Então:** pergunta a URL do chat, executa `mapear` e `testar` e só então registra o par. Em `--json`, devolve `pendente` com a pergunta da URL.
* [ ] `AC-E05.6` (falha): **Arquivo corrompido**
  * **Dado que:** `studio_cardapio.json` com JSON inválido ou campo desconhecido.
  * **Quando:** `Carregar` roda.
  * **Então:** retorna erro e não apaga nem sobrescreve o arquivo. `Iniciar` sai com exit 1 e a mensagem indica o caminho.
* [ ] `AC-E05.7`: **Uso registrado**
  * **Dado que:** uma execução concluiu com o par.
  * **Quando:** o macroprocesso fecha.
  * **Então:** o par recebe `ultimo_uso_em`. O cardápio ordena os pares por esse campo, do mais recente para o mais antigo.

### Épico E06: Auditorias, estresse, deploy, smoke test, rollback e catálogo

**Ordem do Processo de automação:** `n00_confirmar_modo` → `n01_browser_automation` → `n02_studio_discovery` → `n03_studio_creator` → `n04_gate_architect` (extrai o zip em pasta de trabalho e roda `studio-architect gate`) → `n05_auditoria_uiux` → `n06_auditoria_ciber` → `n07_auditoria_estresse` → `n08_studio_deploy` → `n09_smoke_producao` → `n10_catalogo`. O Processo harness usa a mesma ordem a partir de `n05`, e o gate do próprio architect (n05 dele) faz o papel do `n04_gate_architect`.

* [ ] `AC-E06.1`: **Auditoria de UI/UX**
  * **Dado que:** projeto extraído e `visual.json` do `legoloop web-qa` em 1280 e 390 px.
  * **Quando:** `studio-audit uiux` roda.
  * **Então:** grava `AUDITORIA_UIUX.json` com os checks `visual-1280-390`, `contraste-aaa` (cada par texto e fundo de `tokens.css`, claro e escuro, >= 7:1, razão calculada e gravada), `regras-design` (Leis 10 a 14 e AC-UI-001/002/003), `a11y` (resultado do axe-core do web-qa), `sem-rolagem-pagina` (a página não rola em 1280 e 390 px) e `pdf-cinza-medido`. O `status` é `aprovado` só com todos aprovados ou dispensados com motivo.
* [ ] `AC-E06.2`: **PDF medido por pixels**
  * **Dado que:** app com tela de impressão e uma amostra renderizada em mídia `print`.
  * **Quando:** `pdf-cinza-medido` roda.
  * **Então:** em todos os pixels da amostra, `|R-G| <= 2` e `|G-B| <= 2`, e a faixa do topo (primeiros 12% da altura) tem pixels não brancos (logo e nome). Uma amostra com um pixel de cor reprova. App sem rota de PDF ou impressão marca o check como `dispensado` com o motivo "sem geração de PDF".
* [ ] `AC-E06.3`: **Parecer de UX informativo**
  * **Dado que:** modo com LLM disponível.
  * **Quando:** `studio-audit uiux --parecer` roda.
  * **Então:** grava `UIUX_PARECER.md` e referencia o arquivo em `recibo.parecer`. O `status` do recibo não muda com o parecer (teste: parecer negativo, recibo aprovado, e o inverso).
* [ ] `AC-E06.4`: **Auditoria de ciberseguranca**
  * **Dado que:** projeto extraído.
  * **Quando:** `studio-audit ciber` roda.
  * **Então:** grava `AUDITORIA_CIBER.json` com os checks `govulncheck` (ferramenta ausente reprova; `--sem-vuln "<motivo>"` dispensa), `arquivos-proibidos`, `segredos` (padrões de chave privada, token e senha literal no código e no zip; o `detalhe` traz arquivo e linha, nunca o valor), `cabecalhos` (CSP, `nosniff`, `Referrer-Policy`, `X-Frame-Options`, `Permissions-Policy` em `GET /`), `csrf` (mutação por cookie sem `Origin` retorna 403), `cookie` (`HttpOnly`, `SameSite=Lax`, `Secure` sob `X-Forwarded-Proto: https`), `ssrf` (zero `http.DefaultClient` no código), `rate-limit`, `container-nao-root` (`USER 65532:65532`), `sbom` (grava `SBOM.json` a partir de `go list -m -json all`) e `licencas` (toda dependência de terceiros tem licença MIT, BSD ou Apache-2.0; licença desconhecida reprova).
* [ ] `AC-E06.5`: **Segredo nunca vaza**
  * **Dado que:** fixture com uma chave privada falsa no código.
  * **Quando:** `studio-audit ciber` roda.
  * **Então:** o check `segredos` reprova, e o valor não aparece em `AUDITORIA_CIBER.json`, na saída padrão, no erro nem em log (teste de varredura da saída por substring).
* [ ] `AC-E06.6`: **Teste de estresse de funcionamento**
  * **Dado que:** projeto extraído com `Dockerfile` e `go.mod`.
  * **Quando:** `studio-audit estresse` roda.
  * **Então:** compila, sobe o app por `exec.CommandContext` em porta livre e grava `AUDITORIA_ESTRESSE.json` com os checks `sobe-200` (`GET /`, `/health` e `/ready`), `rotas-manifesto` (toda rota GET do manifesto responde 2xx, 401 ou 403), `carga` (200 requisições com 20 conexões simultâneas a `/` e `/health`: zero resposta 5xx e p95 <= 250 ms), `reinicio` (3 reinícios com os dados intactos nos Tiers 1 e 2) e `backup-restauracao`. Mata o processo no fim.
* [ ] `AC-E06.7`: **Backup e restauração**
  * **Dado que:** app Tier 1 ou Tier 2 com dados de exemplo.
  * **Quando:** `backup-restauracao` roda.
  * **Então:** Tier 1 grava `<slug>_data.vN.bak.json` antes da migração e restaura com os mesmos dados. Tier 2 gera o snapshot com `VACUUM INTO`, restaura em pasta nova e iguala a contagem de linhas por tabela. Tier 3 sem DSN de teste fica `dispensado` com motivo registrado.
* [ ] `AC-E06.8`: **Deploy só com 3 recibos aprovados**
  * **Dado que:** `AUDITORIA_UIUX.json`, `AUDITORIA_CIBER.json` e `AUDITORIA_ESTRESSE.json`.
  * **Quando:** `studio-deploy` roda e chama `ExigirRecibos(dir, slug, sha256Pacote)`.
  * **Então:** com os 3 aprovados e o mesmo `sha256_pacote` do zip, o deploy segue. Com um recibo ausente ou reprovado, retorna `ErrAuditoriaAusente` (exit 1). Com `sha256_pacote` diferente do zip atual, retorna `ErrAuditoriaDesatualizada`. O deploy não toca a VPS em nenhum dos dois casos de erro.
* [ ] `AC-E06.9`: **Defeito volta ao creator**
  * **Dado que:** uma auditoria reprovada.
  * **Quando:** o nó falha.
  * **Então:** grava `CORRECOES_<slug>.md` com um item por check reprovado (ID, arquivo, linha e correção esperada), para e imprime a sugestão `legoloop anticorpos registrar`. `studio-creator --correcoes ARQ` inclui esse arquivo como quarto anexo (teste: `Arquivos` com 4 itens e o arquivo de correções por último). Sem `--rodadas` explícito, a execução de correção usa 0 rodadas, para não repetir o afunilamento de `prompts_afunilamento.json`. O prompt inicial dessa execução manda aplicar o arquivo anexo e entregar o zip completo.
* [ ] `AC-E06.10`: **Smoke test pós-deploy**
  * **Dado que:** deploy concluído com `Host(...)` literal.
  * **Quando:** `studio-deploy smoke` roda.
  * **Então:** confere `GET /` em HTTPS com 200 e sem redirecionamento, certificado com pelo menos 7 dias de validade e a rota Traefik ativa. Grava `SMOKE_RECEIPT.json`. Toda chamada `ssh` usa os 4 parâmetros de AC-PROC-003 e `timeout`.
* [ ] `AC-E06.11`: **Rollback automático**
  * **Dado que:** smoke test reprovado (falha simulada).
  * **Quando:** `studio-deploy reverter` roda.
  * **Então:** executa `docker service rollback` do serviço, move o zip de `pacotes/em-producao/` de volta para `pacotes/para-deploy/` e grava `SMOKE_RECEIPT.json` com `status: revertido`. Os dois comandos aceitam `--dry-run` que lista as ações sem executar.
* [ ] `AC-E06.12`: **Catálogo local**
  * **Dado que:** smoke test aprovado.
  * **Quando:** `studio-catalogo registrar` roda.
  * **Então:** acrescenta a `pacotes/CATALOGO_SUITE.json` o item com slug, nome, categoria, versão, cor, subdomínio, SHA-256 do zip, caminhos do manual e do `COMO_INSTALAR.md`, e os 5 recibos. Rodar duas vezes com o mesmo slug atualiza o item e não duplica. O catálogo de produção do Launcher não é tocado.
* [ ] `AC-E06.13`: **DAGs válidos**
  * **Dado que:** o DAG em `processos/legoloop-studio-apps/*.dag.json` (automação, 11 nós) e o DAG em `processos/legoloop-studio-apps-harness/*.dag.json`.
  * **Quando:** `legoloop validate` roda em cada um.
  * **Então:** exit 0 nos dois. Nos dois, `n08_studio_deploy` depende de `n05`, `n06` e `n07`. Os nós de auditoria, `n00`, `n04`, `n09` e `n10` são `script` com `routing.model: none`. O comando do `n03_studio_creator` passa `--prompts-afunilamento` com o caminho explícito de `docs/references/ref-legoloop-studio-apps/prompts_afunilamento.json`, porque o padrão só resolve a partir do diretório atual (`ResolverCaminhoPromptsPadrao(".")`) e falha em silêncio fora da raiz do repositório.

### Critérios não funcionais

* [ ] `AC-NF.1`: **Sem credencial em disco**
  * **Dado que:** uma execução completa dos testes herméticos.
  * **Quando:** a varredura lê `MODO.json`, perfis, cardápio, recibos e logs.
  * **Então:** zero ocorrência de senha, cookie ou token (teste com valores sentinela injetados nas bordas).
* [ ] `AC-NF.2`: **Caminho fora da raiz**
  * **Dado que:** `--dest`, `--id` ou `--slug` com `..` ou caminho absoluto fora da raiz.
  * **Quando:** qualquer comando novo roda.
  * **Então:** a jaula recusa, e nenhum arquivo é escrito fora da raiz.
* [ ] `AC-NF.3`: **Nada trava**
  * **Dado que:** o `exec` do estresse com um app que nunca responde.
  * **Quando:** o timeout vence.
  * **Então:** o processo é morto, o nó retorna exit 1 em até o timeout mais 5 s, e a lista de processos não mostra o app depois do teste.
* [ ] `AC-NF.4`: **Interface própria**
  * **Dado que:** as páginas e telas novas do Studio e do app.
  * **Quando:** `grep -nE "alert\(|confirm\(|prompt\("` roda.
  * **Então:** zero ocorrência.
* [ ] `AC-NF.5`: **Desempenho do cardápio**
  * **Dado que:** cardápio com 500 pares.
  * **Quando:** `Carregar` e `ParesComLogin` rodam.
  * **Então:** terminam em menos de 100 ms (`Benchmark` com `b.ReportAllocs()`).

### Rastreabilidade Requisito para Critério

| R | Requisito | AC |
| :--- | :--- | :--- |
| `R1` | Regras de design da spec v8 (cabeçalho, rodapé, barra inferior, scrollbar, PDF) | `AC-E01.2`, `AC-E01.4`, `AC-E01.8`, `AC-E06.1`, `AC-E06.2` |
| `R2` | Alinhar spec v8, zip, SPEC e DAG do architect | `AC-E01.1`, `AC-E01.3`, `AC-E01.5`, `AC-E01.6`, `AC-E01.7` |
| `R3` | Pergunta de modo nas três vias, com MODO.json | `AC-E02.1` a `AC-E02.8` |
| `R4` | Execução dentro do harness, sem Chrome | `AC-E03.1` a `AC-E03.5` |
| `R5` | Perfis de chat, driver genérico e motor de rodadas | `AC-E04.1` a `AC-E04.14` |
| `R6` | Cardápio de conta e chat | `AC-E05.1` a `AC-E05.7`, `AC-E02.5`, `AC-E02.6` |
| `R7` | Três auditorias antes do deploy | `AC-E06.1` a `AC-E06.9`, `AC-E06.13` |
| `R8` | Smoke test, rollback, backup e catálogo | `AC-E06.7`, `AC-E06.10` a `AC-E06.12` |
| `R9` | Segurança e robustez | `AC-NF.1` a `AC-NF.5`, `AC-E06.5` |
| `R10` | Suíte global verde | `AC-E00.1` |

> Cada `R` tem ao menos um `AC`. O `covers` do front matter lista todos os `R`.

---

## 6. Comandos Operacionais & Critério de Conclusão Global

### Comandos de Verificação Mecânica
* **Build:** `go build -o bin/legoloop.exe ./cmd/legoloop` e `go install ./cmd/legoloop`
* **Test:** `go test -count=1 ./...` e, por pacote, `go test -count=1 -cover ./internal/studioapps/... ./internal/chatperfil/... ./internal/studioaudit/... ./internal/browser/... ./internal/geminicreator/... ./internal/studioarchitect/... ./internal/studiodeploy/...` (>= 95% em cada pacote novo ou tocado)
* **Estática:** `go vet ./...`, `gofmt -l .` (saída vazia), `go run ./tools/funclen internal`, `go run ./tools/taxlinter docs/specs docs/intents internal/studioapps internal/chatperfil internal/studioaudit processos/legoloop-studio-apps processos/legoloop-studio-apps-harness skills/legoloop-studio-architect`
* **Dependências intactas:** `git diff --exit-code -- go.mod go.sum`
* **DAG (Git Bash):** `legoloop validate processos/legoloop-studio-apps/*.dag.json` e `legoloop validate processos/legoloop-studio-apps-harness/*.dag.json`
* **Interface:** `grep -nE "alert\(|confirm\(|prompt\("` no front novo (zero)
* **Fechamento:** `legoloop fechar legoloop-studio-apps` e `legoloop fechar legoloop-studio-apps-harness`

### Critério de Done Global
A especificação é considerada **100% CONCLUÍDA** quando:
- [ ] 100% dos critérios `AC-E00.*` a `AC-E06.*` e `AC-NF.*` estiverem atendidos (`[x]`). O `AC-E04.11` exige o recibo do teste real com o ChatGPT Web.
- [ ] O comando de **Test** passar com exit code 0 e a cobertura >= 95% nos pacotes novos e tocados. Em `internal/cli`, vale a regra de arquivos novos da seção 2, e a cobertura do pacote não cai abaixo de 78,9%.
- [ ] `go vet ./...`, `gofmt -l .`, `funclen` e `taxlinter` não reportarem nada.
- [ ] `bin/legoloop.exe` recompilado e os dois DAGs validados.
- [ ] `legoloop anticorpos status legoloop-studio-apps` e `legoloop anticorpos status legoloop-studio-architect` com exit 0.
- [ ] Zero arquivo temporário, processo preso ou servidor órfão ao final.

---

🛑 **STOP-GATE 02 DE AUDITORIA HUMANA:**
*As premissas, as fronteiras, os contratos e os critérios binários acima atendem à sua expectativa?*
*Decisões embutidas para você confirmar: a porta de entrada em Go coleta o modo e o n00 de cada DAG só confere a resposta (premissa 3); a spec antiga fica intacta e a v8 entra como cópia nova (Q2); pontos de quebra de 480 e 1024 px (premissa 10); o gate do architect passa de 13 para 23 checks (AC-E01.3 e AC-E01.4); o deploy exige os 3 recibos com o mesmo SHA-256 do zip (AC-E06.8).*
*Somente após a aprovação explícita, o PLAN e a ROUTE serão gerados.*

---

## Emenda 3 (2026-12-02): desempate entre AC-E02.7 e AC-E05.5

Os dois critérios tratam o mesmo caso: `--chat` com id fora do cardápio. A regra é esta:
* Com terminal real ou com `--json`, `Iniciar` leva o chat pelo mapa (AC-E05.5): pergunta a URL (ou usa `--url`), mapeia, testa e registra o par. Com `--json` sem URL, devolve a pergunta `url` e sai com 3.
* Sem terminal e sem `--json`, e na chamada direta de `studioapps.Iniciar` sem `NovoChat`, vale o AC-E02.7: `ErrChatDesconhecido`, exit 2 e a instrução `chat-perfil mapear`.
* O terminal real é um dispositivo de caractere que não é o dispositivo nulo (`stdinInterativo`).
