package chatperfil

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const textoDificil = "linha 1\n\"aspas\" 'simples' </script> `crase` ${x}"

func perfilDificil() Perfil {
	p := perfilValido()
	p.Seletores.CaixaTexto = `div[data-x="a'b"]`
	p.Seletores.Parar = `button[aria-label="</script>"]`
	p.Organizacao = &Organizacao{Menu: `button[x="1"]`, Renomear: `button[y='2']`, Confirmar: `button.ok`, Fixar: `button.pin`}
	p.HostsLogin = []string{"accounts.google.com", "login.x.org"}
	return p
}

func scriptsDoPerfil(t *testing.T, p Perfil) map[string]string {
	t.Helper()
	itens, _ := json.Marshal([]map[string]string{{"nome": "a.md", "b64": "AAA="}})
	return map[string]string{
		"coletar":  JSColetarElementos(),
		"enviar":   JSEnviarPrompt(p, textoDificil),
		"resposta": JSUltimaResposta(p),
		"sessao":   JSEstadoSessao(p),
		"preparo":  JSPreparo(Acao{ClicarTexto: []string{" Modo Executor ", `"x"`}, TentativasMax: 3}),
		"estado":   JSEstadoResposta(p),
		"baixar":   JSBaixarZip(p),
		"renomear": JSRenomear(p, textoDificil),
		"fixar":    JSFixar(p),
		"colar":    JSColarArquivos(p, itens),
	}
}

func TestScriptsDeAcaoLevamEntradaComoJSONETemMarca(t *testing.T) {
	p := perfilDificil()
	s := scriptsDoPerfil(t, p)
	marcas := map[string]string{"sessao": "/*estado-sessao*/", "preparo": "/*preparo*/", "estado": "/*estado-resposta*/", "baixar": "/*baixar*/", "renomear": "/*renomear*/", "fixar": "/*fixar*/", "colar": "/*colar-arquivos*/", "enviar": "/*enviar*/"}
	for nome, marca := range marcas {
		if !strings.HasPrefix(s[nome], marca) {
			t.Fatalf("script %s deve começar com %s", nome, marca)
		}
	}
	casos := map[string][]string{
		"sessao":   {`["accounts.google.com","login.x.org"]`, p.Seletores.Logado},
		"preparo":  {`["modo executor","\"x\""]`},
		"estado":   {p.Seletores.Resposta, p.Seletores.Parar},
		"baixar":   {p.Seletores.Download},
		"renomear": {p.Organizacao.Menu, p.Organizacao.Renomear, p.Organizacao.Confirmar, textoDificil},
		"fixar":    {p.Organizacao.Menu, p.Organizacao.Fixar},
		"colar":    {p.Seletores.CaixaTexto, `"b64":"AAA="`},
	}
	for nome, args := range casos {
		for _, a := range args {
			quer := a
			if !strings.HasPrefix(a, "[") && !strings.HasPrefix(a, `"b64`) {
				raw, _ := json.Marshal(a)
				quer = string(raw)
			}
			if !strings.Contains(s[nome], quer) {
				t.Fatalf("script %s deve levar %s como JSON", nome, quer)
			}
		}
	}
	for nome, js := range s {
		if strings.Contains(js, "</script>") {
			t.Fatalf("script %s com </script> cru", nome)
		}
	}
}

func TestScriptsDeAcaoSemListaNulaDeHosts(t *testing.T) {
	p := perfilValido()
	p.HostsLogin = nil
	if js := JSEstadoSessao(p); !strings.Contains(js, "([], ") {
		t.Fatalf("hosts nulos devem virar lista vazia: %s", js)
	}
}

func TestTodosOsScriptsTemSintaxeJavaScriptValida(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node ausente; a sintaxe dos scripts não é conferida")
	}
	for nome, js := range scriptsDoPerfil(t, perfilDificil()) {
		arq := filepath.Join(t.TempDir(), nome+".js")
		if err := os.WriteFile(arq, []byte(js+";\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		out, err := exec.CommandContext(ctx, node, "--check", arq).CombinedOutput()
		cancel()
		if err != nil {
			t.Fatalf("script %s com sintaxe inválida: %v\n%s", nome, err, out)
		}
	}
}

func TestJSONTextoIgualAoEncodingJSON(t *testing.T) {
	casos := []string{"", "simples", textoDificil, "\t\r\n\b\f", "\x01\x1f", "</script>&<>", "  ", "acentuação ção 😀", `a\b"c`}
	for _, s := range casos {
		raw, _ := json.Marshal(s)
		if got := jsonTexto(s); got != string(raw) {
			t.Fatalf("jsonTexto(%q) = %s, encoding/json dá %s", s, got, raw)
		}
	}
	if jsonLista(nil) != "[]" || jsonLista([]string{"a", "b"}) != `["a","b"]` {
		t.Fatal("jsonLista inesperada")
	}
	if argumentosJSON() != "" || argumentosJSON("a", "b") != `"a", "b"` {
		t.Fatal("argumentosJSON inesperado")
	}
}

func TestRenomearEFixarSemOrganizacaoUsamSeletoresVazios(t *testing.T) {
	p := perfilValido()
	p.Organizacao = nil
	if js := JSRenomear(p, "t"); !strings.Contains(js, `("", "", "", "t")`) {
		t.Fatalf("renomear sem organização: %s", js)
	}
	if js := JSFixar(p); !strings.Contains(js, `("", "")`) {
		t.Fatalf("fixar sem organização: %s", js)
	}
}
