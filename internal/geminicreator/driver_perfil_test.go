package geminicreator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/chatperfil"
)

// sessaoPerfil é um chat falso: responde cada script pela marca /*nome*/ que ele traz.
type sessaoPerfil struct {
	expressoes  []string
	marcas      []string
	anexos      [][]string
	seletorAnex string
	destinos    []string
	pastaDown   string

	estadoSessao string   // padrão LOGADO
	preparo      []string // respostas do preparo na ordem; repete a última; padrão OK
	envio        string   // padrão OK
	download     string   // padrão OK_DOWNLOAD
	renomear     string   // padrão OK_RENOMEADO
	fixar        string   // padrão OK_FIXADA
	colar        string   // padrão OK:3
	erroAnexar   error
	erroSessao   error
	respostas    map[int]string // texto do chat depois do envio N (base 1)
	sempreVazio  bool
	erroMarca    map[string]error
	jsonRuim     bool

	envios   int
	atual    string
	preparos int
}

var marcasConhecidas = []string{"/*estado-sessao*/", "/*preparo*/", "/*enviar*/", "/*estado-resposta*/", "/*baixar*/", "/*renomear*/", "/*fixar*/", "/*colar-arquivos*/"}

func marcaDe(expr string) string {
	for _, m := range marcasConhecidas {
		if strings.HasPrefix(expr, m) {
			return m
		}
	}
	return "?"
}

func ou(v, padrao string) string {
	if v == "" {
		return padrao
	}
	return v
}

func (s *sessaoPerfil) Navegar(_ context.Context, d string) error {
	s.destinos = append(s.destinos, d)
	return nil
}

func (s *sessaoPerfil) AnexarArquivos(_ context.Context, sel string, arqs []string) error {
	s.seletorAnex = sel
	s.anexos = append(s.anexos, arqs)
	return s.erroAnexar
}

func (s *sessaoPerfil) DefinirPastaDownload(_ context.Context, dir string) error {
	s.pastaDown = dir
	return nil
}

func (s *sessaoPerfil) Fechar() error { return nil }

func (s *sessaoPerfil) Avaliar(_ context.Context, expr string) (string, error) {
	m := marcaDe(expr)
	s.expressoes, s.marcas = append(s.expressoes, expr), append(s.marcas, m)
	if s.erroSessao != nil && m == "/*estado-sessao*/" {
		return "", s.erroSessao
	}
	if e, ok := s.erroMarca[m]; ok {
		return "", e
	}
	if s.jsonRuim && m == "/*estado-resposta*/" {
		return "{nao json", nil
	}
	switch m {
	case "/*estado-sessao*/":
		return ou(s.estadoSessao, "LOGADO"), nil
	case "/*preparo*/":
		return s.responderPreparo(), nil
	case "/*enviar*/":
		return s.responderEnvio(), nil
	case "/*estado-resposta*/":
		texto := s.atual
		if s.sempreVazio {
			texto = ""
		}
		raw, _ := json.Marshal(map[string]any{"texto": texto, "gerando": false})
		return string(raw), nil
	case "/*baixar*/":
		return ou(s.download, "OK_DOWNLOAD"), nil
	case "/*renomear*/":
		return ou(s.renomear, "OK_RENOMEADO"), nil
	case "/*fixar*/":
		return ou(s.fixar, "OK_FIXADA"), nil
	case "/*colar-arquivos*/":
		return ou(s.colar, "OK:3"), nil
	}
	return "", fmt.Errorf("script desconhecido: %.40s", expr)
}

func (s *sessaoPerfil) responderPreparo() string {
	i := s.preparos
	s.preparos++
	if len(s.preparo) == 0 {
		return "OK"
	}
	return s.preparo[min(i, len(s.preparo)-1)]
}

func (s *sessaoPerfil) responderEnvio() string {
	s.envios++
	if r := ou(s.envio, "OK"); r != "OK" {
		return r
	}
	if t, ok := s.respostas[s.envios]; ok {
		s.atual = t
	} else {
		s.atual = fmt.Sprintf("resposta-%d", s.envios)
	}
	return "OK"
}

// textosEnviados devolve o terceiro argumento de cada script /*enviar*/.
func (s *sessaoPerfil) textosEnviados(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, e := range s.expressoes {
		if marcaDe(e) != "/*enviar*/" {
			continue
		}
		i := strings.LastIndex(e, ")(")
		var args []string
		if err := json.Unmarshal([]byte("["+e[i+2:len(e)-1]+"]"), &args); err != nil || len(args) != 3 {
			t.Fatalf("argumentos do envio inválidos: %v %v", err, args)
		}
		out = append(out, args[2])
	}
	return out
}

func (s *sessaoPerfil) contar(marca string) int {
	n := 0
	for _, m := range s.marcas {
		if m == marca {
			n++
		}
	}
	return n
}

func (s *sessaoPerfil) ultimoIndice(marca string) int {
	for i := len(s.marcas) - 1; i >= 0; i-- {
		if s.marcas[i] == marca {
			return i
		}
	}
	return -1
}

func (s *sessaoPerfil) primeiroIndice(marca string) int {
	for i, m := range s.marcas {
		if m == marca {
			return i
		}
	}
	return -1
}

func perfilDeTeste() chatperfil.Perfil {
	return chatperfil.Perfil{
		SchemaVersion: chatperfil.SchemaPerfil, ID: "chat-teste", Nome: "Chat Teste", URL: "https://chat.teste.org/",
		Recursos:      chatperfil.Recursos{AnexarArquivo: true, BaixarZip: true, RenomearConversa: true, ModeloVisivel: true},
		Seletores:     chatperfil.Seletores{CaixaTexto: "#caixa", Enviar: "#enviar", Resposta: ".resp", Logado: ".avatar", Anexo: "input[type=file]", Download: "a.zip", Parar: ".parar"},
		Organizacao:   &chatperfil.Organizacao{Menu: ".menu", Renomear: ".ren", Confirmar: ".ok", Fixar: ".pin"},
		Preparo:       []chatperfil.Acao{{ClicarTexto: []string{"modo executor"}, TentativasMax: 3}},
		HostsLogin:    []string{"login.teste.org"},
		EsperaRespSeg: 30,
	}
}

func driverDeTeste(p chatperfil.Perfil, s *sessaoPerfil) Driver {
	return NovoDriverPerfil(p, DepsDriver{
		IntervaloPoll:  time.Millisecond,
		ConectarSessao: func(context.Context) (SessaoCDP, error) { return s, nil },
	})
}

func arquivosDeTeste(t *testing.T, tamanhos ...int) []string {
	t.Helper()
	dir := t.TempDir()
	var out []string
	for i, n := range tamanhos {
		p := filepath.Join(dir, fmt.Sprintf("doc%d.md", i+1))
		if err := os.WriteFile(p, []byte(strings.Repeat(string(rune('a'+i)), n)), 0o600); err != nil {
			t.Fatal(err)
		}
		out = append(out, p)
	}
	return out
}

func solicitacaoDeTeste(t *testing.T, arquivos []string) Solicitacao {
	t.Helper()
	return Solicitacao{
		Alvo: AlvoChrome, Arquivos: arquivos, DirSaida: filepath.Join(t.TempDir(), "saida"), DirPacotes: t.TempDir(),
		Bastao:  Bastao{Slug: "app1", Nome: "App 1", Prompt: "faça o app \"x\"\n</script> `y` ${z}"},
		Timeout: 2 * time.Second,
	}
}

func exigirSintaxeJS(t *testing.T, s *sessaoPerfil) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node ausente; a sintaxe dos scripts não é conferida")
	}
	vistos := map[string]bool{}
	for i, e := range s.expressoes {
		if vistos[s.marcas[i]] {
			continue
		}
		vistos[s.marcas[i]] = true
		arq := filepath.Join(t.TempDir(), "s.js")
		if err := os.WriteFile(arq, []byte(e+";\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		out, err := exec.CommandContext(ctx, node, "--check", arq).CombinedOutput()
		cancel()
		if err != nil {
			t.Fatalf("script %s com sintaxe inválida: %v\n%s", s.marcas[i], err, out)
		}
	}
}

func TestDriverPerfilExecutaOProcessoCompleto(t *testing.T) {
	s := &sessaoPerfil{}
	arqs := arquivosDeTeste(t, 10, 20, 30)
	sol := solicitacaoDeTeste(t, arqs)
	sol.RodadasAprimoramento = 1
	sol.PromptsPorRodada = []string{"ideias"}
	sol.PromptsFinais = []string{"final"}
	sol.TituloConversa, sol.FixarConversa = "Título", true
	res, err := driverDeTeste(perfilDeTeste(), s).Executar(context.Background(), sol)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != "sucesso" || res.RodadasExecutadas != 1 || res.TituloConversa != "Título" || !res.ConversaFixada || res.Modelo != "" {
		t.Fatalf("resultado inesperado: %+v", res)
	}
	quer := []string{sol.Bastao.Prompt, "ideias", "final"}
	if got := s.textosEnviados(t); strings.Join(got, "|") != strings.Join(quer, "|") {
		t.Fatalf("ordem dos prompts: %q", got)
	}
	if len(s.anexos) != 1 || len(s.anexos[0]) != 3 || s.seletorAnex != "input[type=file]" {
		t.Fatalf("os 3 arquivos vão ao seletor de anexo: %v %s", s.anexos, s.seletorAnex)
	}
	if drv := driverDeTeste(perfilDeTeste(), s).(*DriverPerfil); drv.chrome.URLGemini != "https://chat.teste.org/" {
		t.Fatalf("a conexão deve abrir a url do perfil: %s", drv.chrome.URLGemini)
	}
	if i, j, k := s.primeiroIndice("/*estado-sessao*/"), s.primeiroIndice("/*preparo*/"), s.primeiroIndice("/*enviar*/"); !(i < j && j < k) {
		t.Fatalf("ordem: sessão, preparo, envio: %v", s.marcas)
	}
	resp, err := os.ReadFile(filepath.Join(sol.DirSaida, "app1-resposta.md"))
	if err != nil || string(resp) != "resposta-3" {
		t.Fatalf("resposta salva: %q %v", resp, err)
	}
	if s.pastaDown != sol.DirPacotes || len(res.Saidas) != 2 || res.Saidas[1] != filepath.Join(sol.DirPacotes, "app1.zip") {
		t.Fatalf("saídas: %v pasta=%s", res.Saidas, s.pastaDown)
	}
	exigirSintaxeJS(t, s)
}

func TestDriverPerfilFallbackSemAnexoCortaEmMensagens(t *testing.T) {
	p := perfilDeTeste()
	p.Recursos.AnexarArquivo, p.Seletores.Anexo, p.LimiteChars = false, "", 8000
	s := &sessaoPerfil{}
	sol := solicitacaoDeTeste(t, arquivosDeTeste(t, 7000, 7000, 6000))
	if _, err := driverDeTeste(p, s).Executar(context.Background(), sol); err != nil {
		t.Fatal(err)
	}
	textos := s.textosEnviados(t)
	if len(textos) != 4 || len(s.anexos) != 0 {
		t.Fatalf("3 mensagens de arquivo e o prompt, sem anexo: %d %v", len(textos), s.anexos)
	}
	for i, m := range textos[:3] {
		if n := len([]rune(m)); n > 8000 || !strings.HasPrefix(m, fmt.Sprintf("Arquivo: doc%d.md\n", i+1)) {
			t.Fatalf("mensagem %d com %d caracteres e início %.20q", i+1, n, m)
		}
	}
	if textos[3] != sol.Bastao.Prompt {
		t.Fatalf("o prompt vai por último: %q", textos[3])
	}
	if s.primeiroIndice("/*estado-resposta*/") < s.ultimoIndice("/*enviar*/") {
		t.Fatalf("a espera da resposta só começa depois da última mensagem: %v", s.marcas)
	}
}

func TestDriverPerfilFallbackDividePArquivoMaiorQueOLimite(t *testing.T) {
	p := perfilDeTeste()
	p.Recursos.AnexarArquivo, p.Seletores.Anexo, p.LimiteChars = false, "", 8000
	s := &sessaoPerfil{}
	sol := solicitacaoDeTeste(t, arquivosDeTeste(t, 20000))
	if _, err := driverDeTeste(p, s).Executar(context.Background(), sol); err != nil {
		t.Fatal(err)
	}
	textos := s.textosEnviados(t)
	if len(textos) != 4 {
		t.Fatalf("20.000 caracteres em 3 partes mais o prompt: %d", len(textos))
	}
	total := 0
	for _, m := range textos[:3] {
		cab := "Arquivo: doc1.md\n"
		if !strings.HasPrefix(m, cab) || len([]rune(m)) > 8000 {
			t.Fatalf("parte inválida: %d %.20q", len([]rune(m)), m)
		}
		total += len([]rune(m)) - len([]rune(cab))
	}
	if total != 20000 {
		t.Fatalf("as partes devem somar o arquivo todo: %d", total)
	}
}

func TestDriverPerfilFallbackSemLimiteEnviaUmaMensagemPorArquivo(t *testing.T) {
	p := perfilDeTeste()
	p.Recursos.AnexarArquivo, p.Seletores.Anexo = false, ""
	s := &sessaoPerfil{}
	if _, err := driverDeTeste(p, s).Executar(context.Background(), solicitacaoDeTeste(t, arquivosDeTeste(t, 50000, 10))); err != nil {
		t.Fatal(err)
	}
	if n := len(s.textosEnviados(t)); n != 3 {
		t.Fatalf("2 arquivos e o prompt: %d", n)
	}
}

func TestDriverPerfilFallbackSemZipGravaOsTrechosDeCodigo(t *testing.T) {
	p := perfilDeTeste()
	p.Recursos.BaixarZip, p.Seletores.Download = false, ""
	s := &sessaoPerfil{respostas: map[int]string{1: "texto\n```go\npackage main\n```\nmais\n```\nsem linguagem\n```\nfim"}}
	sol := solicitacaoDeTeste(t, arquivosDeTeste(t, 5))
	res, err := driverDeTeste(p, s).Executar(context.Background(), sol)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Saidas) != 3 || s.contar("/*baixar*/") != 0 {
		t.Fatalf("resposta e 2 trechos, sem download: %v", res.Saidas)
	}
	go1, err := os.ReadFile(filepath.Join(sol.DirSaida, "app1-trecho-01.go"))
	if err != nil || strings.TrimSpace(string(go1)) != "package main" {
		t.Fatalf("trecho 1: %q %v", go1, err)
	}
	if _, err := os.Stat(filepath.Join(sol.DirSaida, "app1-trecho-02.txt")); err != nil {
		t.Fatalf("trecho 2 sem linguagem vira .txt: %v", err)
	}
}

func TestDriverPerfilModeloOculto(t *testing.T) {
	p := perfilDeTeste()
	p.Recursos.ModeloVisivel = false
	res, err := driverDeTeste(p, &sessaoPerfil{}).Executar(context.Background(), solicitacaoDeTeste(t, arquivosDeTeste(t, 5)))
	if err != nil || res.Modelo != "oculto" {
		t.Fatalf("modelo deve ser oculto: %+v %v", res, err)
	}
}

func TestDriverPerfilSessaoBloqueada(t *testing.T) {
	for _, estado := range []string{"BLOQUEADO", "SEM_LOGADO"} {
		s := &sessaoPerfil{estadoSessao: estado}
		res, err := driverDeTeste(perfilDeTeste(), s).Executar(context.Background(), solicitacaoDeTeste(t, arquivosDeTeste(t, 5)))
		if !errors.Is(err, ErrSessaoBloqueada) || res.Status != "erro" || s.contar("/*enviar*/") != 0 {
			t.Fatalf("%s: esperava ErrSessaoBloqueada sem enviar nada: %v %+v", estado, err, res)
		}
	}
}

func TestDriverPerfilSeletorAusenteNomeiaOSeletorENaoEnviaMais(t *testing.T) {
	casos := map[string]string{"SEM_BOTAO": "#enviar", "SEM_CAIXA": "#caixa"}
	for resp, sel := range casos {
		s := &sessaoPerfil{envio: resp}
		res, err := driverDeTeste(perfilDeTeste(), s).Executar(context.Background(), solicitacaoDeTeste(t, arquivosDeTeste(t, 5)))
		if !errors.Is(err, ErrSeletorAusente) || !strings.Contains(err.Error(), sel) || res.Status != "erro" {
			t.Fatalf("%s: o erro deve nomear %s: %v", resp, sel, err)
		}
		if s.contar("/*enviar*/") != 1 || s.contar("/*estado-resposta*/") != 0 {
			t.Fatalf("%s: nada mais pode ser enviado: %v", resp, s.marcas)
		}
	}
}

func TestDriverPerfilPreparoTentaAteAcharOBotao(t *testing.T) {
	s := &sessaoPerfil{preparo: []string{"SEM_BOTAO", "SEM_BOTAO", "OK"}}
	if _, err := driverDeTeste(perfilDeTeste(), s).Executar(context.Background(), solicitacaoDeTeste(t, arquivosDeTeste(t, 5))); err != nil {
		t.Fatal(err)
	}
	if s.contar("/*preparo*/") != 3 {
		t.Fatalf("3 tentativas esperadas: %d", s.contar("/*preparo*/"))
	}
	f := &sessaoPerfil{preparo: []string{"SEM_BOTAO"}}
	_, err := driverDeTeste(perfilDeTeste(), f).Executar(context.Background(), solicitacaoDeTeste(t, arquivosDeTeste(t, 5)))
	if err == nil || !strings.Contains(err.Error(), "modo executor") || f.contar("/*preparo*/") != 3 || f.contar("/*enviar*/") != 0 {
		t.Fatalf("preparo sem botão deve falhar citando o texto: %v", err)
	}
}

func TestDriverPerfilAnexoFalhaUsaColagemEDepoisFalha(t *testing.T) {
	s := &sessaoPerfil{erroAnexar: errors.New("sem input")}
	if _, err := driverDeTeste(perfilDeTeste(), s).Executar(context.Background(), solicitacaoDeTeste(t, arquivosDeTeste(t, 5))); err != nil || s.contar("/*colar-arquivos*/") != 1 {
		t.Fatalf("a colagem deve resgatar o anexo: %v %v", err, s.marcas)
	}
	f := &sessaoPerfil{erroAnexar: errors.New("sem input"), colar: "SEM_CAIXA"}
	_, err := driverDeTeste(perfilDeTeste(), f).Executar(context.Background(), solicitacaoDeTeste(t, arquivosDeTeste(t, 5)))
	if err == nil || !strings.Contains(err.Error(), "sem input") || f.contar("/*enviar*/") != 0 {
		t.Fatalf("anexo e colagem falhos devem parar o envio: %v", err)
	}
}

func TestDriverPerfilTimeoutSemResposta(t *testing.T) {
	s := &sessaoPerfil{sempreVazio: true}
	sol := solicitacaoDeTeste(t, arquivosDeTeste(t, 5))
	sol.Timeout = 30 * time.Millisecond
	res, err := driverDeTeste(perfilDeTeste(), s).Executar(context.Background(), sol)
	if !errors.Is(err, ErrTimeoutGeracao) || res.Status != "timeout" {
		t.Fatalf("esperava timeout: %v %+v", err, res)
	}
}

func TestDriverPerfilOrganizacaoEDownloadNaoFalhamOExecutar(t *testing.T) {
	s := &sessaoPerfil{renomear: "SEM_MENU", fixar: "SEM_PIN", download: "SEM_DOWNLOAD"}
	sol := solicitacaoDeTeste(t, arquivosDeTeste(t, 5))
	sol.TituloConversa, sol.FixarConversa = "T", true
	res, err := driverDeTeste(perfilDeTeste(), s).Executar(context.Background(), sol)
	if err != nil || res.TituloConversa != "" || res.ConversaFixada || len(res.Saidas) != 1 {
		t.Fatalf("falha de organização ou de download não derruba o item: %+v %v", res, err)
	}
	sem := perfilDeTeste()
	sem.Organizacao, sem.Recursos.RenomearConversa = nil, false
	s2 := &sessaoPerfil{}
	if _, err := driverDeTeste(sem, s2).Executar(context.Background(), sol); err != nil || s2.contar("/*renomear*/")+s2.contar("/*fixar*/") != 0 {
		t.Fatalf("sem organização não chama renomear nem fixar: %v %v", err, s2.marcas)
	}
}

func TestDriverPerfilFalhasDeEntradaESessao(t *testing.T) {
	invalido := perfilDeTeste()
	invalido.URL = "http://x.org"
	s := &sessaoPerfil{}
	if _, err := driverDeTeste(invalido, s).Executar(context.Background(), solicitacaoDeTeste(t, arquivosDeTeste(t, 5))); !errors.Is(err, chatperfil.ErrURLInsegura) || len(s.marcas) != 0 {
		t.Fatalf("perfil inválido não toca a sessão: %v", err)
	}
	abrir := NovoDriverPerfil(perfilDeTeste(), DepsDriver{ConectarSessao: func(context.Context) (SessaoCDP, error) { return nil, errors.New("sem chrome") }})
	if res, err := abrir.Executar(context.Background(), solicitacaoDeTeste(t, arquivosDeTeste(t, 5))); err == nil || res.Status != "erro" {
		t.Fatalf("falha ao abrir: %v %+v", err, res)
	}
	caiu := &sessaoPerfil{erroSessao: errors.New("cdp caiu")}
	if _, err := driverDeTeste(perfilDeTeste(), caiu).Executar(context.Background(), solicitacaoDeTeste(t, arquivosDeTeste(t, 5))); err == nil || !strings.Contains(err.Error(), "cdp caiu") {
		t.Fatalf("erro ao verificar sessão: %v", err)
	}
	ruim := solicitacaoDeTeste(t, arquivosDeTeste(t, 5))
	ruim.Arquivos = []string{filepath.Join(t.TempDir(), "nao-existe.md")}
	falhaArq := &sessaoPerfil{erroAnexar: errors.New("x")}
	if _, err := driverDeTeste(perfilDeTeste(), falhaArq).Executar(context.Background(), ruim); err == nil {
		t.Fatal("arquivo ausente deve falhar")
	}
}

func TestDriverPerfilFalhaAoGravarASaida(t *testing.T) {
	sol := solicitacaoDeTeste(t, arquivosDeTeste(t, 5))
	arquivo := filepath.Join(t.TempDir(), "arquivo")
	if err := os.WriteFile(arquivo, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	sol.DirSaida = filepath.Join(arquivo, "saida")
	if res, err := driverDeTeste(perfilDeTeste(), &sessaoPerfil{}).Executar(context.Background(), sol); err == nil || res.Status != "erro" {
		t.Fatalf("saída inacessível deve falhar: %v %+v", err, res)
	}
}

func TestDriverPerfilAguardaRespostaNovaNosFollowUps(t *testing.T) {
	s := &sessaoPerfil{}
	sol := solicitacaoDeTeste(t, arquivosDeTeste(t, 5))
	sol.GruposPrompts = []GrupoPrompt{{Prompt: "direto", Rodadas: ptrInt(2)}}
	res, err := driverDeTeste(perfilDeTeste(), s).Executar(context.Background(), sol)
	if err != nil || res.RodadasExecutadas != 2 || len(s.textosEnviados(t)) != 3 {
		t.Fatalf("2 rodadas diretas depois do prompt inicial: %+v %v", res, err)
	}
}
