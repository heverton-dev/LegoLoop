package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/browser"
	"github.com/heverton-dev/LegoLoop/internal/chatperfil"
	"github.com/heverton-dev/LegoLoop/internal/studioapps"
)

const usoStudioApps = `uso: legoloop studio-apps <subcomando> [opções]

Subcomandos:
  iniciar [--origem descoberta|processo] [--processo SLUG] [--spec ARQ] [--dag ARQ] [--modo automacao|harness] [--chat ID] [--conta NOME] [--url URL] [--dest DIR] [--onda NOME] [--mestre ARQ] [--json]
                                        escolhe origem, Processo, modo, chat e conta e grava MODO.json
  preparar-onda --onda NOME [--categoria PALAVRA] [--vertical TEXTO] [--ancora TEXTO] [--alvo local|chrome] [--catalogo ARQ] [--json]
                                        n01 do Processo: lê MODO.json e despacha adaptação de Processo ou discovery
  harness --bastao ARQ [--onda NOME] [--manifesto ARQ] [--mestre ARQ] [--specs DIR] [--porte P] [--aprovar-specs] [--refazer]
                                        modo harness: um app por vez no architect; grava HARNESS_RECEIPT.json
                                        no terminal, pergunta uma vez se aprova as especificações de todos os apps
                                        sem terminal (agente), sai com 3 e mostra o comando para o operador
  confirmar --modo automacao|harness [--dest DIR] [--raiz DIR]
                                        n00 de cada Processo: confere MODO.json; sai com 1 se não serve
  fechar [--dest DIR] [--raiz DIR]      fechamento: marca ultimo_uso_em no par da escolha
  estado --onda NOME [--json]           onde a onda parou: memória, etapas prontas e o próximo comando (só lê)
  encerrar --onda NOME --confirmar      apaga a memória da onda; só depois que o operador disser que a demanda terminou
  cardapio <listar|registrar|remover>   pares conta e chat  [--conta NOME --chat ID --plano TEXTO] [--json]
  adaptar-spec [--processo SLUG | --spec ARQ --dag ARQ] [--nome NOME] [--categoria PALAVRA] [--catalogo ARQ] [--dest DIR | --onda NOME] [--json]
                                        converte SPEC e DAG de um Processo em pacote Studio auditado

Saída 0 = ok, 1 = reprovado ou falha, 2 = uso incorreto, 3 = pergunta ou aprovação pendente do operador.
`

// mestrePadrao é a spec v8 registrada como referência da suíte.
const mestrePadrao = "docs/references/ref-legoloop-studio-apps/spec_suite_studio_apps_v8.md"

// cmdStudioApps é a porta de entrada do macroprocesso legoloop-studio-apps.
func cmdStudioApps(ctx context.Context, args []string, d Deps) int {
	if len(args) == 0 {
		fmt.Fprint(d.Stderr, usoStudioApps)
		return 2
	}
	switch args[0] {
	case "iniciar":
		return studioAppsIniciar(ctx, args[1:], d)
	case "harness":
		return studioAppsHarness(ctx, args[1:], d)
	case "confirmar":
		return studioAppsConfirmar(args[1:], d)
	case "fechar":
		return studioAppsFechar(args[1:], d)
	case "cardapio":
		return cmdStudioAppsCardapio(args[1:], d)
	case "estado":
		return studioAppsEstado(args[1:], d)
	case "encerrar":
		return studioAppsEncerrar(args[1:], d)
	case "adaptar-spec":
		return studioAppsAdaptarSpec(args[1:], d)
	case "preparar-onda":
		return studioAppsPrepararOnda(ctx, args[1:], d)
	}
	fmt.Fprintf(d.Stderr, "studio-apps: subcomando desconhecido %q\n\n%s", args[0], usoStudioApps)
	return 2
}

func studioAppsIniciar(ctx context.Context, args []string, d Deps) int {
	fs := newFlags("studio-apps iniciar", d)
	origem := fs.String("origem", "", "descoberta, processo ou reversa (vazio pergunta)")
	processo := fs.String("processo", "", "slug do Processo canonizado quando --origem processo")
	specProc := fs.String("spec", "", "caminho da SPEC do Processo (opcional com --processo)")
	dagProc := fs.String("dag", "", "caminho do DAG do Processo (opcional com --processo)")
	alvoRev := fs.String("alvo-reversa", "", "caminho, repo GitHub ou URL do alvo quando --origem reversa")
	tipoRev := fs.String("tipo-alvo-reversa", "", "binario|url|github|zip|pasta|electron|tauri|android|ios|imagem")
	baseLegal := fs.String("base-legal", "", "base legal Gate 1: software_proprio|interoperabilidade_licenca|pesquisa_autorizada")
	quebrarVL := fs.Bool("quebrar-vendor-lock", false, "ativa exigência de quebra integral de vendor-lock na matriz de paridade")
	raizProc := fs.String("raiz", ".", "raiz do repositório para listar Processos canonizados")
	modo := fs.String("modo", "", "automacao ou harness (vazio pergunta)")
	chat := fs.String("chat", "", "id do chat do cardápio (vazio pergunta)")
	conta := fs.String("conta", "", "conta com login no chat (vazio pergunta)")
	dest := fs.String("dest", "", "pasta que recebe MODO.json (padrão: --onda)")
	onda := fs.String("onda", "", "nome da onda: os artefatos ficam em projetos/studio-apps/<onda>/<nó>")
	mestre := fs.String("mestre", mestrePadrao, "spec mestre (v8)")
	url := fs.String("url", "", "url https de um chat sem perfil (vazio pergunta)")
	comoJSON := fs.Bool("json", false, "via agente: saída em JSON e pergunta pendente com exit 3")
	if fs.Parse(args) != nil {
		return 2
	}
	destino, ok := destinoSeguro(d, "studio-apps iniciar", *dest, *onda, "n00_confirmar_modo")
	if !ok {
		return 2
	}
	cfg := studioapps.Config{
		Origem: *origem, Processo: *processo, SpecProcesso: *specProc, DAGProcesso: *dagProc,
		AlvoReversa: *alvoRev, TipoAlvoReversa: *tipoRev, BaseLegalReversa: *baseLegal, QuebrarVendorLock: *quebrarVL,
		Modo: *modo, Chat: *chat, Conta: *conta, Via: studioapps.ViaCLI, Dest: destino, Mestre: *mestre, URL: *url,
	}
	return executarIniciar(ctx, d, cfg, *comoJSON, *raizProc, destino)
}

// executarIniciar roda o iniciar do Studio Apps e traduz o erro em código de saída (2 = entrada inválida).
func executarIniciar(ctx context.Context, d Deps, cfg studioapps.Config, comoJSON bool, raizProc, destino string) int {
	deps := depsDoIniciar(d, &cfg, comoJSON, raizProc)
	res, err := studioapps.Iniciar(ctx, cfg, deps)
	if err != nil {
		fmt.Fprintf(d.Stderr, "studio-apps iniciar: %v\n", err)
		if erroEntradaIniciar(err) {
			return 2
		}
		return 1
	}
	return emitirResultadoIniciar(d, res, comoJSON, destino)
}

func erroEntradaIniciar(err error) bool {
	return errors.Is(err, studioapps.ErrOrigemInvalida) ||
		errors.Is(err, studioapps.ErrAlvoReversaInvalido) ||
		errors.Is(err, studioapps.ErrProcessoDesconhecido) ||
		errors.Is(err, studioapps.ErrModoInvalido) ||
		errors.Is(err, studioapps.ErrChatDesconhecido) ||
		errors.Is(err, studioapps.ErrContaSemLogin)
}

// depsDoIniciar monta as bordas do iniciar: terminal, ou agente (pergunta pendente com --json).
func depsDoIniciar(d Deps, cfg *studioapps.Config, comoJSON bool, raizProc string) studioapps.Deps {
	deps := studioapps.Deps{
		Perguntador: studioapps.NovoPerguntadorTTY(d.Stdin, d.Stdout),
		Cardapio:    func() (browser.Cardapio, error) { return browser.CarregarCardapio(d.Home) },
		Processos:   func() ([]studioapps.ProcessoCanonico, error) { return listarProcessosStudioCLI(raizProc) },
	}
	if comoJSON {
		cfg.Via, deps.Perguntador = studioapps.ViaAgente, studioapps.PerguntadorPendente{}
	}
	if comoJSON || stdinInterativo(d.Stdin) {
		deps.Contas = func() ([]browser.PerfilConta, error) { return browser.ListarPerfis(browser.PerfilPadrao(d.Home)) }
		deps.NovoChat = novoChatPeloMapa(d)
	}
	return deps
}

func listarProcessosStudioCLI(raiz string) ([]studioapps.ProcessoCanonico, error) {
	vault, err := resolveVault("")
	if err != nil {
		vault = ""
	}
	return studioapps.ListarProcessosCanonicos(raiz, vault)
}

func emitirResultadoIniciar(d Deps, res studioapps.Resultado, comoJSON bool, dest string) int {
	codigo := 0
	if res.Pendente != nil {
		codigo = 3
		fmt.Fprintf(d.Stderr, "studio-apps iniciar: pergunta pendente (%s). Mostre a pergunta do JSON e pergunte ao operador; não escolha por ele. Depois rode de novo com --%s VALOR.\n", res.Pendente.ID, res.Pendente.ID)
	}
	if comoJSON {
		if escreverJSONBrowser(d, res) != 0 {
			return 1
		}
		return codigo
	}
	switch {
	case res.Cancelado:
		fmt.Fprintln(d.Stdout, "cancelado: nada foi gravado")
	case res.Escolha != nil:
		e := res.Escolha
		fmt.Fprintf(d.Stdout, "%s gravado em %s: origem=%s processo=%s modo=%s chat=%s conta=%s\n", studioapps.ArquivoModo, dest, e.Origem, ouTraco(e.Processo), e.Modo, e.ChatID, e.ContaNome)
	}
	return codigo
}

// stdinInterativo diz se a entrada é um terminal (dispositivo de caractere que não é o dispositivo nulo).
func stdinInterativo(r io.Reader) bool {
	f, ok := r.(*os.File)
	if !ok || f == nil {
		return false
	}
	fi, err := f.Stat()
	if err != nil || fi.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	nulo, err := os.Stat(os.DevNull)
	return err != nil || !os.SameFile(fi, nulo)
}

// novoChatPeloMapa leva um chat sem perfil pelo mapa: mapear, testar (que confirma o login e registra o par).
func novoChatPeloMapa(d Deps) func(context.Context, string, string, browser.PerfilConta) error {
	return func(ctx context.Context, chat, url string, conta browser.PerfilConta) error {
		if !chatperfil.IDValido(chat) {
			return fmt.Errorf("id de chat %q fora de a-z, 0-9 e hífen", chat)
		}
		if code := mapearEGravar(ctx, d, chatperfil.OpcoesMapa{ID: chat, Nome: chat, URL: url}, conta.Diretorio); code != 0 {
			return fmt.Errorf("mapear falhou (exit %d)", code)
		}
		p, err := armazemDoHome(d).Carregar(chat)
		if err != nil {
			return err
		}
		if code := testarComSessao(ctx, d, p, conta); code != 0 {
			return fmt.Errorf("teste de fumaça falhou (exit %d)", code)
		}
		return nil
	}
}

// studioAppsConfirmar é o n00_confirmar_modo de cada DAG: sai com 0 só se MODO.json é íntegro e do modo esperado.
func studioAppsConfirmar(args []string, d Deps) int {
	fs := newFlags("studio-apps confirmar", d)
	modo := fs.String("modo", "", "modo que o Processo aceita: automacao ou harness")
	dest := fs.String("dest", "", "pasta com MODO.json (padrão: --onda)")
	onda := fs.String("onda", "", "nome da onda: os artefatos ficam em projetos/studio-apps/<onda>/<nó>")
	raiz := fs.String("raiz", "", "raiz dos caminhos relativos da spec (padrão: diretório atual)")
	if fs.Parse(args) != nil {
		return 2
	}
	destino, ok := destinoSeguro(d, "studio-apps confirmar", *dest, *onda, "n00_confirmar_modo")
	if !ok {
		return 2
	}
	if m := studioapps.Modo(*modo); m != studioapps.ModoAutomacao && m != studioapps.ModoHarness {
		fmt.Fprintln(d.Stderr, "studio-apps confirmar: informe --modo automacao ou harness")
		return 2
	}
	e, err := studioapps.ConfirmarModo(destino, studioapps.Modo(*modo), *raiz)
	if err != nil {
		fmt.Fprintf(d.Stderr, "studio-apps confirmar: %v\n", err)
		return 1
	}
	fmt.Fprintf(d.Stdout, "%s confere: modo=%s via=%s\n", studioapps.ArquivoModo, e.Modo, e.Via)
	return 0
}

// studioAppsFechar marca o uso do par no cardápio depois que o macroprocesso conclui.
func studioAppsFechar(args []string, d Deps) int {
	fs := newFlags("studio-apps fechar", d)
	dest := fs.String("dest", "", "pasta com MODO.json (padrão: --onda)")
	onda := fs.String("onda", "", "nome da onda: os artefatos ficam em projetos/studio-apps/<onda>/<nó>")
	raiz := fs.String("raiz", "", "raiz dos caminhos relativos da spec (padrão: diretório atual)")
	if fs.Parse(args) != nil {
		return 2
	}
	destino, ok := destinoSeguro(d, "studio-apps fechar", *dest, *onda, "n00_confirmar_modo")
	if !ok {
		return 2
	}
	e, err := studioapps.ConfirmarModo(destino, "", *raiz)
	if err != nil {
		fmt.Fprintf(d.Stderr, "studio-apps fechar: %v\n", err)
		return 1
	}
	if e.Modo == studioapps.ModoHarness {
		fmt.Fprintln(d.Stdout, "fechado no modo harness: nenhum par usado")
		return 0
	}
	c, err := browser.CarregarCardapio(d.Home)
	if err == nil {
		if err = studioapps.RegistrarUso(&c, e, time.Now()); err == nil {
			err = c.Salvar(d.Home)
		}
	}
	if err != nil {
		fmt.Fprintf(d.Stderr, "studio-apps fechar: %v\n", err)
		return 1
	}
	fmt.Fprintf(d.Stdout, "uso registrado: %s@%s\n", e.ContaDir, e.ChatID)
	return 0
}
