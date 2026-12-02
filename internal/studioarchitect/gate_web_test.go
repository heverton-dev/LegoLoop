package studioarchitect

import (
	"strings"
	"testing"
)

func escreverArq(t *testing.T, dest, rel, conteudo string) {
	t.Helper()
	if err := gravarBytes(dest, rel, []byte(conteudo)); err != nil {
		t.Fatal(err)
	}
}

func TestChecarModaisReprovaChamadaNativa(t *testing.T) {
	dest := t.TempDir()
	escreverArq(t, dest, "web/app.js", "function x() {\n  window.alert('oi')\n}\n")
	c := checarModais(dest)
	if c.ID != "web-modais" || c.Status != statusReprovado || !strings.Contains(c.Detalhe, "web/app.js:2") {
		t.Fatalf("check inesperado: %+v", c)
	}
}

func TestChecarModaisCadaChamada(t *testing.T) {
	for _, s := range []string{"alert(1)", "confirm (1)", "x.prompt(1)"} {
		dest := t.TempDir()
		escreverArq(t, dest, "web/index.html", "<script>"+s+"</script>")
		if c := checarModais(dest); c.Status != statusReprovado {
			t.Fatalf("%q deve reprovar: %+v", s, c)
		}
	}
}

func TestChecarModaisLimpo(t *testing.T) {
	dest := t.TempDir()
	escreverArq(t, dest, "web/app.js", "function confirmDelete() { showPrompt() }\n")
	escreverArq(t, dest, "web/style.css", "/* alert( */\n")
	escreverArq(t, dest, "web/index.html", "<p>ok</p>\n")
	if c := checarModais(dest); c.Status != statusAprovado {
		t.Fatalf("web limpo deve aprovar: %+v", c)
	}
}

func TestChecksWebReprovamSemPastaWeb(t *testing.T) {
	for _, f := range []func(string) Check{checarModais, checarEmojis, checarHex} {
		c := f(t.TempDir())
		if c.Status != statusReprovado || !strings.Contains(c.Detalhe, "web/ ausente") {
			t.Fatalf("sem web/ deve reprovar: %+v", c)
		}
	}
}

func TestChecarEmojis(t *testing.T) {
	casos := []struct {
		texto  string
		proibe bool
	}{
		{"Olá \U0001F600", true},
		{"✅ pronto", true},
		{"⚠ atenção", true},
		{"© 2026 → • é ç", false},
	}
	for _, c := range casos {
		dest := t.TempDir()
		escreverArq(t, dest, "web/index.html", "<p>"+c.texto+"</p>\n")
		got := checarEmojis(dest)
		if got.ID != "web-emoji" || (got.Status == statusReprovado) != c.proibe {
			t.Fatalf("%q: proibe=%v, obteve %+v", c.texto, c.proibe, got)
		}
	}
}

func TestChecarHex(t *testing.T) {
	casos := []struct {
		css    string
		proibe bool
	}{
		{"a { color: #FFF; }", true},
		{"a{border:1px solid #1a2b3c}", true},
		{"a { color: #11223344; }", true},
		{"a { color: var(--kf-text-primary); }", false},
		{"#fade { margin: 0 }", false},
		{"a { color: #12345; }", false},
		{"a { color: rgb(1, 2, 3); }", false},
	}
	for _, c := range casos {
		dest := t.TempDir()
		escreverArq(t, dest, "web/style.css", c.css+"\n")
		got := checarHex(dest)
		if got.ID != "web-hex" || (got.Status == statusReprovado) != c.proibe {
			t.Fatalf("%q: proibe=%v, obteve %+v", c.css, c.proibe, got)
		}
	}
}

func TestChecarHexIgnoraTokensCSS(t *testing.T) {
	dest := t.TempDir()
	escreverArq(t, dest, "web/tokens/tokens.css", ":root { --kf-a: #FFFFFF; }\n")
	escreverArq(t, dest, "web/style.css", "a { color: var(--kf-a); }\n")
	if c := checarHex(dest); c.Status != statusAprovado {
		t.Fatalf("tokens.css deve ser ignorado: %+v", c)
	}
}

func TestChecksWebLimitamOsAchadosNoDetalhe(t *testing.T) {
	dest := t.TempDir()
	var b strings.Builder
	for i := 0; i < 20; i++ {
		b.WriteString("alert(1)\n")
	}
	escreverArq(t, dest, "web/app.js", b.String())
	c := checarModais(dest)
	if n := strings.Count(c.Detalhe, "web/app.js:"); n != limiteAchados {
		t.Fatalf("esperava %d achados, obteve %d", limiteAchados, n)
	}
}
