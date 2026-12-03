package studioarchitect

import (
	"context"
	"errors"
	"os"
	"path/filepath"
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

func TestChecarGoVersao(t *testing.T) {
	casos := []struct {
		gomod  string
		aprova bool
	}{
		{"module a\n\ngo 1.23\n", false},
		{"module a\n\ngo 1.22.4\n", false},
		{"module a\n\ngo 1.24\n", true},
		{"module a\n\ngo 1.27.0\n", true},
		{"module a\n\ngo 2.0\n", true},
		{"module a\n", false},
	}
	for _, c := range casos {
		dest := t.TempDir()
		escreverArq(t, dest, "go.mod", c.gomod)
		got := checarGoVersao(dest)
		if got.ID != "go-versao" || (got.Status == statusAprovado) != c.aprova {
			t.Fatalf("%q: aprova=%v, obteve %+v", c.gomod, c.aprova, got)
		}
	}
	if got := checarGoVersao(t.TempDir()); got.Status != statusReprovado || !strings.Contains(got.Detalhe, "go.mod ausente") {
		t.Fatalf("sem go.mod deve reprovar: %+v", got)
	}
}

// casoWeb descreve um check de design: arquivo, conteúdo e se deve reprovar.
type casoWeb struct {
	arq, conteudo string
	proibe        bool
	linha         string
}

func rodarCasosWeb(t *testing.T, id string, f func(string) Check, casos []casoWeb) {
	t.Helper()
	for _, c := range casos {
		dest := t.TempDir()
		escreverArq(t, dest, c.arq, c.conteudo)
		got := f(dest)
		if got.ID != id || (got.Status == statusReprovado) != c.proibe {
			t.Fatalf("%s %q: proibe=%v, obteve %+v", id, c.conteudo, c.proibe, got)
		}
		if c.proibe && !strings.Contains(got.Detalhe, c.linha) {
			t.Fatalf("%s: detalhe deve citar %s: %+v", id, c.linha, got)
		}
	}
}

func TestChecarCabecalhoSemBadge(t *testing.T) {
	rodarCasosWeb(t, "web-cabecalho-sem-badge", checarCabecalho, []casoWeb{
		{"web/index.html", "<body>\n<header>\n<span class=\"badge\">novo</span>\n</header>", true, "web/index.html:3"},
		{"web/index.html", "<header><b class=\"kf-chip x\">a</b></header>", true, "web/index.html:1"},
		{"web/index.html", "<header><i class=\"pill\"></i></header>", true, "web/index.html:1"},
		{"web/index.html", "<header><i class=\"tag\"></i></header>", true, "web/index.html:1"},
		{"web/index.html", "<header><button class=\"icon-btn\">T</button><nav class=\"tagline\"></nav></header>", false, ""},
		{"web/index.html", "<main><span class=\"badge\">ok</span></main>", false, ""},
	})
}

func TestChecarRodapeSemBotao(t *testing.T) {
	rodarCasosWeb(t, "web-rodape-sem-botao", checarRodape, []casoWeb{
		{"web/index.html", "<footer class=\"app-credits\">\n<button>Sair</button>\n</footer>", true, "web/index.html:2"},
		{"web/index.html", "<footer><a href=\"/x\" role=\"button\">x</a></footer>", true, "web/index.html:1"},
		{"web/index.html", "<footer><a class=\"btn\" href=\"/\">x</a></footer>", true, "web/index.html:1"},
		{"web/index.html", "<footer><span class=\"badge\">v1</span></footer>", true, "web/index.html:1"},
		{"web/index.html", "<footer class=\"app-credits\"><span>Licença MIT</span><span>© 2026</span></footer>", false, ""},
		{"web/index.html", "<main><button>Salvar</button></main>", false, ""},
	})
}

func TestChecarBotnavSvgPalavra(t *testing.T) {
	nav := func(itens string) string { return "<nav class=\"app-botnav\">\n" + itens + "\n</nav>" }
	svg := "<svg viewBox=\"0 0 1 1\"><title>x</title></svg>"
	rodarCasosWeb(t, "web-botnav-svg-palavra", checarBotnav, []casoWeb{
		{"web/index.html", nav("<button>" + svg + "</button>"), true, "web/index.html:2"},
		{"web/index.html", nav("<button>Painel</button>"), true, "web/index.html:2"},
		{"web/index.html", nav("<a href=\"/\" aria-label=\"Painel\">" + svg + "</a>"), true, "web/index.html:2"},
		{"web/index.html", nav("<button>" + svg + "<span>Painel</span></button><a href=\"/c\">" + svg + " Config</a>"), false, ""},
		{"web/index.html", "<nav class=\"abas\"><button>Painel</button></nav>", false, ""},
	})
}

func TestChecarScrollbar(t *testing.T) {
	rodarCasosWeb(t, "web-scrollbar", checarScrollbar, []casoWeb{
		{"web/app.css", "a{}\n::-webkit-scrollbar { width: 8px }", true, "web/app.css:2"},
		{"web/app.css", "::-webkit-scrollbar { height: 3.5px }", true, "web/app.css:1"},
		{"web/app.css", "* { scrollbar-width: auto }", true, "web/app.css:1"},
		{"web/app.css", "* { scrollbar-color: red blue }", true, "web/app.css:1"},
		{"web/app.css", "::-webkit-scrollbar-thumb { background: var(--kf-text-faint) }", true, "web/app.css:1"},
		{"web/app.css", "* { scrollbar-width: thin; scrollbar-color: var(--kf-scroll-thumb) transparent }\n::-webkit-scrollbar { width: 3px }\n::-webkit-scrollbar-thumb { background: var(--kf-scroll-thumb) }\n@media (max-width: 480px) { * { scrollbar-width: none } ::-webkit-scrollbar { display: none } }", false, ""},
		{"web/tokens/tokens.css", ":root { --kf-a: #FFF; }", true, "--kf-scroll-thumb"},
		{"web/tokens/tokens.css", ":root { --kf-scroll-thumb: rgba(17,24,39,0.60); }", true, "alfa"},
		{"web/tokens/tokens.css", ":root { --kf-scroll-thumb: rgba(17,24,39,0.30); }\n[data-theme=\"dark\"] { --kf-scroll-thumb: rgba(250,250,250,0.3); }", false, ""},
	})
}

func TestChecarBorderLeft(t *testing.T) {
	rodarCasosWeb(t, "web-border-left", checarBorderLeft, []casoWeb{
		{"web/app.css", ".a{}\n.painel { border-left: 4px solid var(--kf-status-ok) }", true, "web/app.css:2"},
		{"web/index.html", "<div style=\"border-left:2px solid red\"></div>", true, "web/index.html:1"},
		{"web/app.css", ".drawer { border-left: 0.8px solid var(--kf-border-subtle) }", false, ""},
		{"web/app.css", ".a { border-left: 3px solid transparent }", false, ""},
		{"web/app.css", ".a { border-left: 1px solid var(--kf-border-subtle) }", false, ""},
		{"web/app.css", ".a { border-top: 4px solid var(--kf-status-ok) }", false, ""},
	})
}

func TestChecarAriaLive(t *testing.T) {
	rodarCasosWeb(t, "web-aria-live", checarAriaLive, []casoWeb{
		{"web/index.html", "<body>\n<div id=\"t\" class=\"kf-toast\"></div>", true, "web/index.html:2"},
		{"web/index.html", "<div class=\"app toast\"\n role=\"status\"></div>", true, "web/index.html:1"},
		{"web/index.html", "<div class=\"kf-toast\" aria-live=\"polite\"></div>", false, ""},
		{"web/index.html", "<div class=\"kf-toast\"\n aria-live=\"assertive\"></div>", false, ""},
		{"web/index.html", "<div class=\"toolbar\"></div>", false, ""},
	})
}

func TestTemplateTokensTemScrollEPdf(t *testing.T) {
	raw, err := templatesFS.ReadFile("templates/tokens.css.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	for _, tok := range []string{"--kf-scroll-thumb: rgba(17, 24, 39, 0.30)", "--kf-scroll-thumb: rgba(250, 250, 250, 0.30)", "--kf-pdf-ink: #000000", "--kf-pdf-ink-soft: #4D4D4D", "--kf-pdf-rule: #BFBFBF", "--kf-pdf-paper: #FFFFFF"} {
		if !strings.Contains(string(raw), tok) {
			t.Fatalf("tokens.css.tmpl sem %q", tok)
		}
	}
}

func TestTextosNaoCitamGo122ComoMinimo(t *testing.T) {
	for _, rel := range []string{"../../skills/legoloop-studio-architect/SKILL.md", "templates/AGENTS.md.tmpl", "../../skills/legoloop-studio-architect/references/go-vsa-architecture.md", "../../docs/manuals/2026-12-02_MANUAL_STUDIO_ARCHITECT.md"} {
		raw, err := os.ReadFile(filepath.FromSlash(rel))
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if strings.Contains(string(raw), "1.22") {
			t.Fatalf("%s ainda cita 1.22", rel)
		}
	}
}

func TestRodarGateReprovaCabecalhoComBadge(t *testing.T) {
	dest := projetoGate(t)
	escreverArq(t, dest, "web/index.html", "<body>\n<header>\n<span class=\"badge\">v1</span>\n</header>\n</body>\n")
	res, err := RodarGate(context.Background(), Config{Slug: "agenda", Dest: dest}, OpcoesGate{SemVuln: "x", SemVisual: "y"}, depsGate(t, 200))
	if !errors.Is(err, ErrGateReprovado) {
		t.Fatalf("esperava ErrGateReprovado, obteve %v", err)
	}
	for _, c := range res.Checks {
		if c.ID == "web-cabecalho-sem-badge" && c.Status == statusReprovado && strings.Contains(c.Detalhe, "web/index.html:3") {
			return
		}
	}
	t.Fatalf("gate deve nomear arquivo e linha: %+v", res.Checks)
}

func TestChecagensDeDesignCobremAsRegrasDaV8(t *testing.T) {
	dest := t.TempDir()
	escreverArq(t, dest, "web/index.html", "<title>Agenda • Gestão</title><p>ok</p>\n")
	escreverArq(t, dest, "web/app.css", "body { min-height: 100dvh; }\n")
	quer := []string{"web-modais", "web-emoji", "web-hex", "web-cabecalho-sem-badge", "web-rodape-sem-botao", "web-botnav-svg-palavra", "web-scrollbar", "web-border-left", "web-aria-live", "pdf-cinza-estatico", "web-title-marcador", "web-100dvh"}
	got := ChecagensDeDesign(dest)
	if len(got) != len(quer) {
		t.Fatalf("esperava %d checagens, obteve %d", len(quer), len(got))
	}
	for i, c := range got {
		if c.ID != quer[i] || c.Status != statusAprovado {
			t.Fatalf("checagem %d: %+v", i, c)
		}
	}
}

func TestChecarTituloMarcadorE100dvhReprovamAusentes(t *testing.T) {
	dest := t.TempDir()
	escreverArq(t, dest, "web/index.html", "<title>Agenda</title>\n")
	escreverArq(t, dest, "web/app.css", "body { height: 100vh; }\n")
	if got := checarTituloMarcador(dest); got.ID != "web-title-marcador" || got.Status != statusReprovado {
		t.Fatalf("esperava web-title-marcador reprovado, obteve %+v", got)
	}
	if got := checar100dvh(dest); got.ID != "web-100dvh" || got.Status != statusReprovado {
		t.Fatalf("esperava web-100dvh reprovado, obteve %+v", got)
	}
}
