package geminicreator

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/browser"
)

// semPasta esconde DefinirPastaDownload da sessão falsa.
type semPasta struct{ s *sessaoPerfil }

func (x semPasta) Navegar(ctx context.Context, d string) error { return x.s.Navegar(ctx, d) }
func (x semPasta) AnexarArquivos(ctx context.Context, sel string, a []string) error {
	return x.s.AnexarArquivos(ctx, sel, a)
}
func (x semPasta) Avaliar(ctx context.Context, e string) (string, error) { return x.s.Avaliar(ctx, e) }
func (x semPasta) Fechar() error                                         { return nil }

func TestExtDaLinguagem(t *testing.T) {
	casos := map[string]string{"go": "go", "Golang": "go", "js": "js", "javascript": "js", "ts": "ts", "typescript": "ts", "python": "py", "py": "py",
		"html": "html", "CSS": "css", "json": "json", "yaml": "yaml", "yml": "yml", "sql": "sql", "md": "md", "bash": "sh", "sh": "sh", "shell": "sh", "": "txt", "rust": "txt"}
	for lang, ext := range casos {
		if got := extDaLinguagem(lang); got != ext {
			t.Fatalf("%q: esperava %s, obteve %s", lang, ext, got)
		}
	}
}

func TestDriverPerfilErrosDeSessaoEmCadaEtapa(t *testing.T) {
	boom := errors.New("boom")
	casos := map[string]*sessaoPerfil{
		"preparo":  {erroMarca: map[string]error{"/*preparo*/": boom}},
		"enviar":   {erroMarca: map[string]error{"/*enviar*/": boom}},
		"resposta": {erroMarca: map[string]error{"/*estado-resposta*/": boom}},
		"json":     {jsonRuim: true},
	}
	for nome, s := range casos {
		_, err := driverDeTeste(perfilDeTeste(), s).Executar(context.Background(), solicitacaoDeTeste(t, arquivosDeTeste(t, 5)))
		if err == nil {
			t.Fatalf("%s: esperava erro", nome)
		}
	}
}

func TestDriverPerfilContextoCanceladoNasEsperas(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	p := perfilDeTeste()
	drv := NovoDriverPerfil(p, DepsDriver{IntervaloPoll: time.Hour, ConectarSessao: func(context.Context) (SessaoCDP, error) { return &sessaoPerfil{estadoSessao: "SEM_LOGADO"}, nil }}).(*DriverPerfil)
	if err := drv.verificarSessao(ctx, &sessaoPerfil{estadoSessao: "SEM_LOGADO"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("verificar sessão cancelada: %v", err)
	}
	if err := drv.executarPreparo(ctx, &sessaoPerfil{preparo: []string{"SEM_BOTAO"}}); !errors.Is(err, context.Canceled) {
		t.Fatalf("preparo cancelado: %v", err)
	}
	dlg := dialogoPerfil{d: drv, sess: &sessaoPerfil{}}
	if _, err := dlg.Aguardar(ctx, time.Second, "antes"); !errors.Is(err, context.Canceled) {
		t.Fatalf("espera inicial cancelada: %v", err)
	}
	if _, err := dlg.Aguardar(ctx, time.Second, ""); !errors.Is(err, context.Canceled) {
		t.Fatalf("espera cancelada: %v", err)
	}
}

func TestDriverPerfilLimiteMenorQueOCabecalhoEArquivoIlegivel(t *testing.T) {
	p := perfilDeTeste()
	p.Recursos.AnexarArquivo, p.Seletores.Anexo, p.LimiteChars = false, "", 5
	if _, err := driverDeTeste(p, &sessaoPerfil{}).Executar(context.Background(), solicitacaoDeTeste(t, arquivosDeTeste(t, 50))); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("limite pequeno: %v", err)
	}
	sol := solicitacaoDeTeste(t, nil)
	sol.Arquivos = []string{filepath.Join(t.TempDir(), "nao-existe.md")}
	p.LimiteChars = 0
	if _, err := driverDeTeste(p, &sessaoPerfil{}).Executar(context.Background(), sol); err == nil {
		t.Fatal("arquivo ilegivel deve falhar")
	}
}

func TestDriverPerfilArquivoVazioGeraUmaMensagemSoComCabecalho(t *testing.T) {
	p := perfilDeTeste()
	p.Recursos.AnexarArquivo, p.Seletores.Anexo = false, ""
	s := &sessaoPerfil{}
	if _, err := driverDeTeste(p, s).Executar(context.Background(), solicitacaoDeTeste(t, arquivosDeTeste(t, 0))); err != nil {
		t.Fatal(err)
	}
	if textos := s.textosEnviados(t); len(textos) != 2 || textos[0] != "Arquivo: doc1.md\n" {
		t.Fatalf("arquivo vazio: %q", textos)
	}
}

func TestDriverPerfilBaixarZipSemPastaOuSemSuporteDeDownload(t *testing.T) {
	sol := solicitacaoDeTeste(t, arquivosDeTeste(t, 5))
	sol.DirPacotes = ""
	s := &sessaoPerfil{}
	res, err := driverDeTeste(perfilDeTeste(), s).Executar(context.Background(), sol)
	if err != nil || len(res.Saidas) != 2 || res.Saidas[1] != filepath.Join(sol.DirSaida, "app1.zip") || s.pastaDown != sol.DirSaida {
		t.Fatalf("sem DirPacotes o zip vai para DirSaida: %+v %v", res.Saidas, err)
	}
	sem := &sessaoPerfil{}
	drv := NovoDriverPerfil(perfilDeTeste(), DepsDriver{IntervaloPoll: time.Millisecond, ConectarSessao: func(context.Context) (SessaoCDP, error) { return semPasta{sem}, nil }})
	if res, err := drv.Executar(context.Background(), solicitacaoDeTeste(t, arquivosDeTeste(t, 5))); err != nil || len(res.Saidas) != 2 {
		t.Fatalf("sessão sem DefinirPastaDownload ainda clica: %+v %v", res.Saidas, err)
	}
	vazio := solicitacaoDeTeste(t, arquivosDeTeste(t, 5))
	vazio.DirPacotes, vazio.DirSaida = "", ""
	p := perfilDeTeste()
	p.Recursos.BaixarZip = true
	var saidas []string
	NovoDriverPerfil(p, DepsDriver{}).(*DriverPerfil).baixarZip(context.Background(), &sessaoPerfil{}, vazio, &saidas)
	if len(saidas) != 0 {
		t.Fatalf("sem pasta nenhuma, nada baixa: %v", saidas)
	}
}

func TestDriverPerfilBaixarZipRecusaPastaInacessivel(t *testing.T) {
	arquivo := filepath.Join(t.TempDir(), "arquivo")
	if err := os.WriteFile(arquivo, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	sol := solicitacaoDeTeste(t, arquivosDeTeste(t, 5))
	sol.DirPacotes = filepath.Join(arquivo, "pacotes")
	res, err := driverDeTeste(perfilDeTeste(), &sessaoPerfil{}).Executar(context.Background(), sol)
	if err != nil || len(res.Saidas) != 1 {
		t.Fatalf("pasta de pacotes inacessível não derruba o item: %+v %v", res.Saidas, err)
	}
}

func TestDriverPerfilTrechoNaoGravaEmDiretorioInacessivel(t *testing.T) {
	if _, err := salvarTrechosCodigo(filepath.Join(t.TempDir(), "nao-existe"), "app", "```go\nx\n```"); err == nil {
		t.Fatal("gravar em pasta ausente deve falhar")
	}
	msg := strings.Repeat("x", 3)
	if got, _ := salvarTrechosCodigo(t.TempDir(), "app", msg); len(got) != 0 {
		t.Fatalf("sem trechos: %v", got)
	}
}

func TestAbrirSessaoUsaAConexaoInjetadaEAUrlDoChat(t *testing.T) {
	s := &sessaoPerfil{}
	got, err := AbrirSessao(context.Background(), DepsDriver{ConectarSessao: func(context.Context) (SessaoCDP, error) { return s, nil }}, "https://chat.teste.org/")
	if err != nil || got != SessaoCDP(s) {
		t.Fatalf("sessão injetada: %v", err)
	}
	var alvo string
	_, err = AbrirSessao(context.Background(), DepsDriver{Porta: 9333, AbrirNavegador: func(context.Context, browser.OpcoesAbertura) error { return nil },
		ConectarAlvo: func(_ context.Context, base, destino string) (SessaoCDP, error) { alvo = destino; return s, nil }}, "https://chat.teste.org/")
	if err != nil || alvo != "https://chat.teste.org/" || len(s.destinos) != 1 {
		t.Fatalf("deve conectar ao alvo e abrir a url: %v %q %v", err, alvo, s.destinos)
	}
}
