package chatperfil

import (
	"errors"
	"strings"
	"testing"
)

func perfilValido() Perfil {
	return Perfil{
		SchemaVersion: SchemaPerfil,
		ID:            "chatgpt",
		Nome:          "ChatGPT Web",
		URL:           "https://chatgpt.com/",
		Recursos:      Recursos{AnexarArquivo: true, BaixarZip: true, RenomearConversa: true, ModeloVisivel: true},
		Seletores: Seletores{
			CaixaTexto: "#prompt-textarea", Enviar: "button[data-testid=send-button]", Resposta: "[data-message-author-role=assistant]",
			Logado: "[data-testid=profile-button]", Anexo: "input[type=file]", Download: "a[href$=\".zip\"]",
		},
		Organizacao:   &Organizacao{Menu: "button.menu", Renomear: "button.rename", Confirmar: "button.ok", Fixar: "button.pin"},
		Preparo:       []Acao{{ClicarTexto: []string{"modo executor"}, TentativasMax: 5}},
		HostsLogin:    []string{"accounts.google.com"},
		EsperaRespSeg: 300,
	}
}

func TestValidarAprovaPerfilValido(t *testing.T) {
	if err := Validar(perfilValido()); err != nil {
		t.Fatal(err)
	}
	min := perfilValido()
	min.Recursos = Recursos{}
	min.Seletores.Anexo, min.Seletores.Download = "", ""
	min.Organizacao, min.Preparo, min.HostsLogin = nil, nil, nil
	if err := Validar(min); err != nil {
		t.Fatalf("perfil mínimo deve aprovar: %v", err)
	}
}

func TestValidarReprovaURLInsegura(t *testing.T) {
	for _, u := range []string{"http://chatgpt.com", "file:///etc/passwd", "javascript:alert(1)", "data:text/html,x", "", "https://",
		"https://localhost/", "https://127.0.0.1/", "https://10.0.0.5/", "https://192.168.1.1/", "https://172.16.0.1/",
		"https://169.254.169.254/", "https://[::1]/", "https://intranet.local/", "https://app.internal/", "https://user:senha@chatgpt.com/"} {
		p := perfilValido()
		p.URL = u
		if err := Validar(p); !errors.Is(err, ErrURLInsegura) {
			t.Fatalf("url %q: esperava ErrURLInsegura, obteve %v", u, err)
		}
	}
}

func TestValidarReprovaCamposInvalidos(t *testing.T) {
	casos := map[string]func(*Perfil){
		"schema":                func(p *Perfil) { p.SchemaVersion = "x" },
		"id maiúsculo":          func(p *Perfil) { p.ID = "ChatGPT" },
		"id curto":              func(p *Perfil) { p.ID = "a" },
		"id longo":              func(p *Perfil) { p.ID = strings.Repeat("a", 33) },
		"id com ponto":          func(p *Perfil) { p.ID = "a..b" },
		"id com barra":          func(p *Perfil) { p.ID = "a/b" },
		"nome vazio":            func(p *Perfil) { p.Nome = " " },
		"espera 29":             func(p *Perfil) { p.EsperaRespSeg = 29 },
		"espera 1801":           func(p *Perfil) { p.EsperaRespSeg = 1801 },
		"sem caixa":             func(p *Perfil) { p.Seletores.CaixaTexto = "" },
		"sem enviar":            func(p *Perfil) { p.Seletores.Enviar = "" },
		"sem resposta":          func(p *Perfil) { p.Seletores.Resposta = "" },
		"sem logado":            func(p *Perfil) { p.Seletores.Logado = "" },
		"anexar sem anexo":      func(p *Perfil) { p.Seletores.Anexo = "" },
		"zip sem download":      func(p *Perfil) { p.Seletores.Download = "" },
		"renomear sem org":      func(p *Perfil) { p.Organizacao = nil },
		"renomear sem botao":    func(p *Perfil) { p.Organizacao.Renomear = "" },
		"preparo sem texto":     func(p *Perfil) { p.Preparo = []Acao{{TentativasMax: 3}} },
		"preparo texto vazio":   func(p *Perfil) { p.Preparo = []Acao{{ClicarTexto: []string{" "}, TentativasMax: 3}} },
		"preparo tentativas 0":  func(p *Perfil) { p.Preparo = []Acao{{ClicarTexto: []string{"x"}, TentativasMax: 0}} },
		"preparo tentativas 41": func(p *Perfil) { p.Preparo = []Acao{{ClicarTexto: []string{"x"}, TentativasMax: 41}} },
		"host de login vazio":   func(p *Perfil) { p.HostsLogin = []string{""} },
		"host de login url":     func(p *Perfil) { p.HostsLogin = []string{"https://x.com"} },
		"limite negativo":       func(p *Perfil) { p.LimiteChars = -1 },
	}
	for nome, mudar := range casos {
		p := perfilValido()
		mudar(&p)
		if err := Validar(p); !errors.Is(err, ErrPerfilInvalido) {
			t.Fatalf("%s: esperava ErrPerfilInvalido, obteve %v", nome, err)
		}
	}
}

func TestValidarAceitaLimitesDeEspera(t *testing.T) {
	for _, s := range []int{30, 1800} {
		p := perfilValido()
		p.EsperaRespSeg = s
		if err := Validar(p); err != nil {
			t.Fatalf("espera %d deve aprovar: %v", s, err)
		}
	}
	p := perfilValido()
	p.Preparo = []Acao{{ClicarTexto: []string{"x"}, TentativasMax: 1}, {ClicarTexto: []string{"y"}, TentativasMax: 40}}
	if err := Validar(p); err != nil {
		t.Fatalf("tentativas 1 e 40 devem aprovar: %v", err)
	}
}

func TestDecodificarReprovaCampoDesconhecido(t *testing.T) {
	bom := `{"schema_version":"chat_perfil.v1","id":"meu-chat","nome":"Meu","url":"https://exemplo.org/",` +
		`"recursos":{},"seletores":{"caixa_texto":"a","enviar":"b","resposta":"c","logado":"d"},"espera_resposta_seg":60}`
	p, err := Decodificar([]byte(bom))
	if err != nil || p.ID != "meu-chat" {
		t.Fatalf("perfil válido: %+v %v", p, err)
	}
	ruim := strings.Replace(bom, `"nome"`, `"campo_novo":1,"nome"`, 1)
	if _, err := Decodificar([]byte(ruim)); !errors.Is(err, ErrPerfilInvalido) {
		t.Fatalf("campo desconhecido deve reprovar: %v", err)
	}
	for _, raw := range []string{"{nao json", "", bom + " lixo"} {
		if _, err := Decodificar([]byte(raw)); !errors.Is(err, ErrPerfilInvalido) {
			t.Fatalf("%q deve reprovar: %v", raw, err)
		}
	}
	invalido := strings.Replace(bom, "https://", "http://", 1)
	if _, err := Decodificar([]byte(invalido)); !errors.Is(err, ErrURLInsegura) {
		t.Fatalf("url insegura deve reprovar: %v", err)
	}
}
