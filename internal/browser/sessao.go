package browser

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

const (
	SchemaReciboSessao   = "browser_session.v1"
	URLVerificacaoPadrao = "https://gemini.google.com/app"
	jsVerificarLogin     = `(() => {
		const h = (location.hostname || "").toLowerCase();
		const href = (location.href || "").toLowerCase();
		if (h.includes("accounts.google.com") || href.includes("servicelogin")) return "BLOQUEADO";
		const txt = (document.body && document.body.innerText) || "";
		const temLogin = txt.includes("Fazer login") || txt.includes("Sign in");
		if (temLogin && !document.querySelector('[contenteditable="true"]')) return "BLOQUEADO";
		return "OK";
	})()`
)

var ErrSessaoBloqueada = errors.New("browser: sessao bloqueada aguardando login humano")

// ReciboSessao documenta o estado verificado da sessao do navegador (BROWSER_SESSION.json).
type ReciboSessao struct {
	SchemaVersion   string `json:"schema_version"`
	PastaAutomacao  string `json:"pasta_automacao"`
	PerfilDiretorio string `json:"perfil_diretorio"`
	PerfilNome      string `json:"perfil_nome"`
	Porta           int    `json:"porta"`
	CDPURL          string `json:"cdp_url"`
	URLVerificada   string `json:"url_verificada"`
	Autenticado     bool   `json:"autenticado"`
	Status          string `json:"status"`
	VerificadoEm    string `json:"verificado_em"`
}

// OpcoesVerificacao configura a verificacao de sessao CDP e gravacao do recibo.
type OpcoesVerificacao struct {
	Home            string
	Porta           int
	PerfilDiretorio string
	PerfilNome      string
	URLAlvo         string
	DirSaida        string
	EsperaAbertura  time.Duration
	Candidatas      []string
	ResolverCDP     func(ctx context.Context, candidatas []string) (string, error)
	AbrirNavegador  func(ctx context.Context, opts OpcoesAbertura) error
	ConectarAlvo    func(ctx context.Context, baseCDP, destino string) (SessaoCDP, error)
	Agora           func() time.Time
}

// VerificarSessao garante a porta CDP aberta, checa login Google sem burlar e grava BROWSER_SESSION.json.
func VerificarSessao(ctx context.Context, opts OpcoesVerificacao) (ReciboSessao, error) {
	opts = preencherPadroesVerificacao(opts)
	baseCDP, err := garantirPortaCDP(ctx, opts)
	if err != nil {
		return ReciboSessao{}, err
	}
	conectar := opts.ConectarAlvo
	if conectar == nil {
		conectar = ConectarAlvoCDP
	}
	sess, err := conectar(ctx, baseCDP, opts.URLAlvo)
	if err != nil {
		return ReciboSessao{}, err
	}
	defer sess.Fechar()
	if err := sess.Navegar(ctx, opts.URLAlvo); err != nil {
		return ReciboSessao{}, fmt.Errorf("browser: navegar para verificacao: %w", err)
	}
	estado, err := sess.Avaliar(ctx, jsVerificarLogin)
	if err != nil {
		return ReciboSessao{}, fmt.Errorf("browser: avaliar estado de login: %w", err)
	}
	return finalizarReciboSessao(opts, baseCDP, estado)
}

func preencherPadroesVerificacao(opts OpcoesVerificacao) OpcoesVerificacao {
	if estado, err := CarregarEstado(opts.Home); err == nil {
		if opts.Porta <= 0 && estado.Porta > 0 {
			opts.Porta = estado.Porta
		}
		if strings.TrimSpace(opts.PerfilDiretorio) == "" {
			opts.PerfilDiretorio = estado.PerfilDiretorio
		}
		if strings.TrimSpace(opts.PerfilNome) == "" {
			opts.PerfilNome = estado.PerfilNome
		}
	}
	if opts.Porta <= 0 {
		opts.Porta = PortaPadrao
	}
	if strings.TrimSpace(opts.URLAlvo) == "" {
		opts.URLAlvo = URLVerificacaoPadrao
	}
	if opts.EsperaAbertura <= 0 {
		opts.EsperaAbertura = 10 * time.Second
	}
	if len(opts.Candidatas) == 0 {
		opts.Candidatas = []string{
			fmt.Sprintf("http://127.0.0.1:%d", opts.Porta),
			fmt.Sprintf("http://[::1]:%d", opts.Porta),
		}
	}
	return opts
}

func garantirPortaCDP(ctx context.Context, opts OpcoesVerificacao) (string, error) {
	resolver := opts.ResolverCDP
	if resolver == nil {
		resolver = func(c context.Context, cand []string) (string, error) {
			return ResolverCDPURL(c, nil, cand)
		}
	}
	if base, err := resolver(ctx, opts.Candidatas); err == nil {
		return base, nil
	}
	abrir := opts.AbrirNavegador
	if abrir == nil {
		abrir = AbrirPersistente
	}
	openOpts := OpcoesAbertura{
		Home:            opts.Home,
		Porta:           opts.Porta,
		URLInicial:      opts.URLAlvo,
		PerfilDiretorio: opts.PerfilDiretorio,
	}
	if err := abrir(ctx, openOpts); err != nil {
		return "", err
	}
	if opts.ResolverCDP == nil {
		if base := AguardarPortaCDP(ctx, opts.Candidatas, opts.EsperaAbertura); base != "" {
			return base, nil
		}
	}
	return opts.Candidatas[0], nil
}

func finalizarReciboSessao(opts OpcoesVerificacao, baseCDP, estado string) (ReciboSessao, error) {
	agora := opts.Agora
	if agora == nil {
		agora = time.Now
	}
	autenticado := strings.TrimSpace(estado) == "OK"
	status := "login_necessario"
	if autenticado {
		status = "pronto"
	}
	recibo := ReciboSessao{
		SchemaVersion:   SchemaReciboSessao,
		PastaAutomacao:  filepath.ToSlash(PerfilPadrao(opts.Home)),
		PerfilDiretorio: opts.PerfilDiretorio,
		PerfilNome:      opts.PerfilNome,
		Porta:           opts.Porta,
		CDPURL:          baseCDP,
		URLVerificada:   opts.URLAlvo,
		Autenticado:     autenticado,
		Status:          status,
		VerificadoEm:    agora().UTC().Format(time.RFC3339),
	}
	if strings.TrimSpace(opts.DirSaida) != "" {
		destino := filepath.Join(opts.DirSaida, "BROWSER_SESSION.json")
		if err := gravarJSONAtomico(destino, recibo); err != nil {
			return recibo, err
		}
	}
	if !autenticado {
		return recibo, ErrSessaoBloqueada
	}
	return recibo, nil
}
