package studioapps

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/browser"
	"github.com/heverton-dev/LegoLoop/internal/reversa"
)

// Iniciar escolhe o modo e, na automação, o chat e a conta; depois grava MODO.json em cfg.Dest.
// Flag completa pula a pergunta. Via agente devolve a próxima pergunta em Resultado.Pendente e não grava.
// [0] cancelar devolve Resultado.Cancelado, sem erro e sem arquivo.
func Iniciar(ctx context.Context, cfg Config, d Deps) (Resultado, error) {
	if d.Perguntador == nil {
		d.Perguntador = PerguntadorPendente{}
	}
	if d.Agora == nil {
		d.Agora = time.Now
	}
	e := Escolha{SchemaVersion: SchemaModo, Via: cfg.Via}
	origem, fim, err := obterOrigem(ctx, cfg, d)
	if err != nil || fim != nil {
		return resultadoDe(fim), err
	}
	e.Origem = origem
	if fim, err = obterDadosDaOrigem(ctx, cfg, d, &e, origem); err != nil || fim != nil {
		return resultadoDe(fim), err
	}
	modo, fim, err := obterModo(ctx, cfg, d)
	if err != nil || fim != nil {
		return resultadoDe(fim), err
	}
	e.Modo = modo
	if modo == ModoAutomacao {
		if fim, err = obterChatEConta(ctx, cfg, d, &e); err != nil || fim != nil {
			return resultadoDe(fim), err
		}
	}
	if e.Mestre, err = refDoArquivo(cfg.Mestre); err != nil {
		return Resultado{}, err
	}
	e.CriadoEm = d.Agora().UTC().Format(time.RFC3339)
	if err := gravarModo(cfg.Dest, e); err != nil {
		return Resultado{}, err
	}
	return Resultado{Escolha: &e}, nil
}

// obterDadosDaOrigem completa a escolha com os dados da origem Processo ou Reversa.
func obterDadosDaOrigem(ctx context.Context, cfg Config, d Deps, e *Escolha, origem Origem) (*Resultado, error) {
	switch origem {
	case OrigemProcesso:
		return obterProcessoEHashes(ctx, cfg, d, e)
	case OrigemReversa:
		return obterDadosReversa(ctx, cfg, d, e)
	}
	return nil, nil
}

func resultadoDe(fim *Resultado) Resultado {
	if fim == nil {
		return Resultado{}
	}
	return *fim
}

// perguntar faz a pergunta e confere a resposta contra as opções. O Resultado devolvido encerra Iniciar.
func perguntar(ctx context.Context, d Deps, p Pergunta) (string, *Resultado, error) {
	valor, err := d.Perguntador.Perguntar(ctx, p)
	switch {
	case errors.Is(err, ErrPerguntaPendente):
		return "", &Resultado{Pendente: &p}, nil
	case errors.Is(err, ErrCancelado):
		return "", &Resultado{Cancelado: true}, nil
	case err != nil:
		return "", nil, fmt.Errorf("studioapps: pergunta %s: %w", p.ID, err)
	}
	if len(p.Opcoes) == 0 && strings.TrimSpace(valor) != "" {
		return strings.TrimSpace(valor), nil, nil
	}
	for _, o := range p.Opcoes {
		if o.Valor == valor {
			return valor, nil, nil
		}
	}
	return "", nil, fmt.Errorf("%w: %q em %s", ErrRespostaInvalida, valor, p.ID)
}

func obterOrigem(ctx context.Context, cfg Config, d Deps) (Origem, *Resultado, error) {
	if strings.TrimSpace(cfg.Origem) == "" && strings.TrimSpace(cfg.AlvoReversa) != "" {
		return OrigemReversa, nil, nil
	}
	if strings.TrimSpace(cfg.Origem) == "" && (strings.TrimSpace(cfg.Processo) != "" || (strings.TrimSpace(cfg.SpecProcesso) != "" && strings.TrimSpace(cfg.DAGProcesso) != "")) {
		return OrigemProcesso, nil, nil
	}
	if o := strings.TrimSpace(cfg.Origem); o != "" {
		if orig := Origem(o); orig == OrigemDescoberta || orig == OrigemProcesso || orig == OrigemReversa {
			return orig, nil, nil
		}
		return "", nil, fmt.Errorf("%w: %q", ErrOrigemInvalida, cfg.Origem)
	}
	valor, fim, err := perguntar(ctx, d, Pergunta{
		ID:    "origem",
		Texto: "Qual a origem do aplicativo no legoloop-studio-apps?",
		Opcoes: []Opcao{
			{Valor: string(OrigemDescoberta), Rotulo: "criar aplicativo do zero (studio-discovery)"},
			{Valor: string(OrigemProcesso), Rotulo: "transformar um Processo canonizado do LegoLoop"},
			{Valor: string(OrigemReversa), Rotulo: "engenharia reversa profunda (legado, repo, binario, Electron, Tauri, APK, IPA ou SaaS)"},
		},
		Sugestao: string(OrigemDescoberta),
	})
	return Origem(valor), fim, err
}

// alvoDaReversa devolve o alvo da configuração ou pergunta quando ele vem vazio.
func alvoDaReversa(ctx context.Context, cfg Config, d Deps) (string, *Resultado, error) {
	if alvo := strings.TrimSpace(cfg.AlvoReversa); alvo != "" {
		return alvo, nil, nil
	}
	return perguntar(ctx, d, Pergunta{
		ID:    "alvo_reversa",
		Texto: "Informe o caminho local, repositório GitHub ou URL do alvo para engenharia reversa:",
	})
}

// baseLegalDaReversa devolve a base legal da configuração ou pergunta quando ela vem vazia.
func baseLegalDaReversa(ctx context.Context, cfg Config, d Deps) (string, *Resultado, error) {
	if base := strings.TrimSpace(cfg.BaseLegalReversa); base != "" {
		return base, nil, nil
	}
	return perguntar(ctx, d, Pergunta{
		ID:    "base_legal_reversa",
		Texto: "Qual a base legal autorizada para analisar este alvo (Gate 1)?",
		Opcoes: []Opcao{
			{Valor: reversa.BaseSoftwareProprio, Rotulo: "software próprio / legado da empresa"},
			{Valor: reversa.BaseInteroperabilidade, Rotulo: "interoperabilidade / licença autorizada"},
			{Valor: reversa.BasePesquisaAutorizada, Rotulo: "pesquisa defensiva autorizada"},
		},
		Sugestao: reversa.BaseSoftwareProprio,
	})
}

func obterDadosReversa(ctx context.Context, cfg Config, d Deps, e *Escolha) (*Resultado, error) {
	alvo, fim, err := alvoDaReversa(ctx, cfg, d)
	if err != nil || fim != nil {
		return fim, err
	}
	base, fim, err := baseLegalDaReversa(ctx, cfg, d)
	if err != nil || fim != nil {
		return fim, err
	}
	tipo := strings.TrimSpace(cfg.TipoAlvoReversa)
	if tipo == "" {
		tipo = inferirTipoAlvoReversa(alvo)
	}
	e.AlvoReversa = alvo
	e.TipoAlvoReversa = tipo
	e.BaseLegalReversa = base
	e.QuebrarVendorLock = cfg.QuebrarVendorLock
	return nil, nil
}

func inferirTipoAlvoReversa(ref string) string {
	low := strings.ToLower(strings.TrimSpace(ref))
	ext := strings.ToLower(filepath.Ext(low))
	switch {
	case strings.Contains(low, "github.com/"):
		return reversa.OrigemGitHub
	case strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://"):
		return reversa.OrigemURL
	case ext == ".apk" || ext == ".aab":
		return reversa.OrigemAndroid
	case ext == ".ipa":
		return reversa.OrigemIOS
	case ext == ".asar":
		return reversa.OrigemElectron
	case ext == ".zip":
		return reversa.OrigemZip
	case ext == ".exe" || ext == ".elf" || ext == ".dll" || ext == ".so":
		return reversa.OrigemBinario
	default:
		return reversa.OrigemPasta
	}
}

func obterProcessoEHashes(ctx context.Context, cfg Config, d Deps, e *Escolha) (*Resultado, error) {
	if strings.TrimSpace(cfg.SpecProcesso) != "" && strings.TrimSpace(cfg.DAGProcesso) != "" {
		slug := strings.TrimSpace(cfg.Processo)
		if slug == "" {
			slug = strings.TrimSuffix(filepath.Base(cfg.DAGProcesso), filepath.Ext(cfg.DAGProcesso))
		}
		return preencherRefsProcesso(e, slug, cfg.SpecProcesso, cfg.DAGProcesso)
	}
	if d.Processos == nil {
		return nil, fmt.Errorf("%w: fonte de Processos não configurada", ErrProcessoDesconhecido)
	}
	lista, err := d.Processos()
	if err != nil {
		return nil, err
	}
	if len(lista) == 0 {
		return nil, fmt.Errorf("%w: nenhum Processo com DAG e SPEC válidos encontrado", ErrProcessoDesconhecido)
	}
	proc, fim, err := escolherProcesso(ctx, cfg.Processo, d, lista)
	if err != nil || fim != nil {
		return fim, err
	}
	return preencherRefsProcesso(e, proc.Slug, proc.Spec, proc.DAG)
}

func escolherProcesso(ctx context.Context, informado string, d Deps, lista []ProcessoCanonico) (ProcessoCanonico, *Resultado, error) {
	if slug := strings.TrimSpace(informado); slug != "" {
		for _, p := range lista {
			if strings.EqualFold(p.Slug, slug) {
				return p, nil, nil
			}
		}
		return ProcessoCanonico{}, nil, fmt.Errorf("%w: %q", ErrProcessoDesconhecido, informado)
	}
	opcoes := make([]Opcao, len(lista))
	for i, p := range lista {
		rotulo := p.Slug
		if p.Descricao != "" {
			rotulo += " — " + truncarTexto(p.Descricao, 60)
		}
		opcoes[i] = Opcao{Valor: p.Slug, Rotulo: rotulo}
	}
	valor, fim, err := perguntar(ctx, d, Pergunta{
		ID:       "processo",
		Texto:    "Qual Processo canonizado transformar em aplicativo Studio?",
		Opcoes:   opcoes,
		Sugestao: opcoes[0].Valor,
	})
	if err != nil || fim != nil {
		return ProcessoCanonico{}, fim, err
	}
	for _, p := range lista {
		if p.Slug == valor {
			return p, nil, nil
		}
	}
	return ProcessoCanonico{}, nil, fmt.Errorf("%w: %q", ErrProcessoDesconhecido, valor)
}

func preencherRefsProcesso(e *Escolha, slug, specPath, dagPath string) (*Resultado, error) {
	refSpec, err := refDoArquivo(specPath)
	if err != nil {
		return nil, fmt.Errorf("%w: spec de origem: %w", ErrProcessoDesconhecido, err)
	}
	refDAG, err := refDoArquivo(dagPath)
	if err != nil {
		return nil, fmt.Errorf("%w: dag de origem: %w", ErrProcessoDesconhecido, err)
	}
	e.Processo = slug
	e.SpecOrigem = &refSpec
	e.DAGOrigem = &refDAG
	return nil, nil
}

func truncarTexto(s string, max int) string {
	runas := []rune(strings.TrimSpace(s))
	if len(runas) <= max {
		return string(runas)
	}
	return string(runas[:max-1]) + "…"
}

func obterModo(ctx context.Context, cfg Config, d Deps) (Modo, *Resultado, error) {
	if cfg.Modo != "" {
		if m := Modo(cfg.Modo); m == ModoAutomacao || m == ModoHarness {
			return m, nil, nil
		}
		return "", nil, fmt.Errorf("%w: %q", ErrModoInvalido, cfg.Modo)
	}
	valor, fim, err := perguntar(ctx, d, Pergunta{
		ID:    "modo",
		Texto: "Como executar o macroprocesso legoloop-studio-apps?",
		Opcoes: []Opcao{
			{Valor: string(ModoAutomacao), Rotulo: "automação externa (Chrome 9222)"},
			{Valor: string(ModoHarness), Rotulo: "dentro do harness"},
		},
		Sugestao: string(ModoAutomacao),
	})
	return Modo(valor), fim, err
}

func carregarCardapio(d Deps) (browser.Cardapio, error) {
	if d.Cardapio == nil {
		return browser.Cardapio{}, nil
	}
	return d.Cardapio()
}

func obterChatEConta(ctx context.Context, cfg Config, d Deps, e *Escolha) (*Resultado, error) {
	c, err := carregarCardapio(d)
	if err != nil {
		return nil, err
	}
	if cfg.Chat != "" && !slices.Contains(c.Chats(), cfg.Chat) && d.NovoChat != nil {
		if fim, err := registrarChatNovo(ctx, &cfg, d); err != nil || fim != nil {
			return fim, err
		}
		if c, err = carregarCardapio(d); err != nil {
			return nil, err
		}
	}
	chat, fim, err := obterChat(ctx, cfg, d, c)
	if err != nil || fim != nil {
		return fim, err
	}
	e.ChatID = chat
	par, fim, err := obterConta(ctx, cfg, d, c.ParesComLogin(chat), chat)
	if err != nil || fim != nil {
		return fim, err
	}
	e.ContaDir, e.ContaNome = par.ContaDir, par.ContaNome
	return nil, nil
}

// registrarChatNovo leva um chat sem perfil pelo mapa: pergunta a URL e a conta, depois mapeia, testa
// e registra o par (NovoChat). Via agente devolve a pergunta pendente.
func registrarChatNovo(ctx context.Context, cfg *Config, d Deps) (*Resultado, error) {
	url := strings.TrimSpace(cfg.URL)
	if url == "" {
		v, fim, err := perguntar(ctx, d, Pergunta{ID: "url", Texto: "Qual a URL https do chat " + cfg.Chat + "? Ele ainda não tem perfil."})
		if err != nil || fim != nil {
			return fim, err
		}
		url = v
	}
	if d.Contas == nil {
		return nil, errors.New("studioapps: sem fonte de contas para mapear o chat novo")
	}
	contas, err := d.Contas()
	if err != nil {
		return nil, err
	}
	conta, fim, err := escolherContaDaPasta(ctx, *cfg, d, contas)
	if err != nil || fim != nil {
		return fim, err
	}
	if err := d.NovoChat(ctx, cfg.Chat, url, conta); err != nil {
		return nil, fmt.Errorf("studioapps: novo chat %s: %w", cfg.Chat, err)
	}
	cfg.Conta = conta.Diretorio
	return nil, nil
}

func escolherContaDaPasta(ctx context.Context, cfg Config, d Deps, contas []browser.PerfilConta) (browser.PerfilConta, *Resultado, error) {
	if q := strings.ToLower(strings.TrimSpace(cfg.Conta)); q != "" {
		for _, c := range contas {
			if strings.ToLower(c.Nome) == q || strings.ToLower(c.Diretorio) == q || strings.ToLower(c.Email) == q {
				return c, nil, nil
			}
		}
		return browser.PerfilConta{}, nil, fmt.Errorf("%w: %q", browser.ErrPerfilNaoEncontrado, cfg.Conta)
	}
	opcoes := make([]Opcao, len(contas))
	for i, c := range contas {
		opcoes[i] = Opcao{Valor: c.Diretorio, Rotulo: c.Nome}
	}
	valor, fim, err := perguntar(ctx, d, Pergunta{ID: "conta", Texto: "Com qual conta mapear e testar o chat?", Opcoes: opcoes})
	if err != nil || fim != nil {
		return browser.PerfilConta{}, fim, err
	}
	for _, c := range contas {
		if c.Diretorio == valor {
			return c, nil, nil
		}
	}
	return browser.PerfilConta{}, nil, fmt.Errorf("%w: %q em conta", ErrRespostaInvalida, valor)
}

func obterChat(ctx context.Context, cfg Config, d Deps, c browser.Cardapio) (string, *Resultado, error) {
	chats := c.Chats()
	if len(chats) == 0 {
		return "", nil, fmt.Errorf("%w (cardapio sem chat)", ErrChatDesconhecido)
	}
	if cfg.Chat != "" {
		for _, ch := range chats {
			if ch == cfg.Chat {
				return ch, nil, nil
			}
		}
		return "", nil, fmt.Errorf("%w: %q", ErrChatDesconhecido, cfg.Chat)
	}
	opcoes := make([]Opcao, len(chats))
	for i, ch := range chats {
		opcoes[i] = Opcao{Valor: ch, Rotulo: ch}
	}
	return perguntar(ctx, d, Pergunta{ID: "chat", Texto: "Em qual chat executar?", Opcoes: opcoes, Sugestao: chats[0]})
}

func obterConta(ctx context.Context, cfg Config, d Deps, pares []browser.Par, chat string) (browser.Par, *Resultado, error) {
	if len(pares) == 0 {
		return browser.Par{}, nil, fmt.Errorf("%w: nenhuma conta no chat %s; rode chat-perfil testar", ErrContaSemLogin, chat)
	}
	if cfg.Conta != "" {
		for _, p := range pares {
			if q := strings.ToLower(strings.TrimSpace(cfg.Conta)); strings.ToLower(p.ContaNome) == q || strings.ToLower(p.ContaDir) == q {
				return p, nil, nil
			}
		}
		return browser.Par{}, nil, fmt.Errorf("%w: %q no chat %s", ErrContaSemLogin, cfg.Conta, chat)
	}
	opcoes := make([]Opcao, len(pares))
	for i, p := range pares {
		opcoes[i] = Opcao{Valor: p.ContaDir, Rotulo: rotuloDaConta(p)}
	}
	valor, fim, err := perguntar(ctx, d, Pergunta{ID: "conta", Texto: "Com qual conta executar?", Opcoes: opcoes, Sugestao: pares[0].ContaDir})
	if err != nil || fim != nil {
		return browser.Par{}, fim, err
	}
	for _, p := range pares {
		if p.ContaDir == valor {
			return p, nil, nil
		}
	}
	return browser.Par{}, nil, fmt.Errorf("%w: %q em conta", ErrRespostaInvalida, valor)
}

func rotuloDaConta(p browser.Par) string {
	if p.Plano == "" {
		return p.ContaNome
	}
	return p.ContaNome + " (" + p.Plano + ")"
}

// refDoArquivo lê o arquivo e devolve o caminho e o SHA-256.
func refDoArquivo(caminho string) (Ref, error) {
	raw, err := os.ReadFile(caminho)
	if err != nil {
		return Ref{}, fmt.Errorf("studioapps: spec mestre ilegivel (%s): %w", caminho, err)
	}
	soma := sha256.Sum256(raw)
	return Ref{Caminho: filepath.ToSlash(caminho), SHA256: hex.EncodeToString(soma[:])}, nil
}

// gravarModo grava MODO.json de forma atômica em dest.
func gravarModo(dest string, e Escolha) error { return gravarJSON(dest, ArquivoModo, e) }
