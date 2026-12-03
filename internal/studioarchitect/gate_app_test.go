package studioarchitect

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
)

func manifestoComOps(ops string) string {
	return `{"schema":"studio-app/1","slug":"studio-agenda","name":"Studio Agenda","version":"1.0.0","category":"Produtividade",` +
		`"api":{"basePath":"/api/v1","health":"/health"},"operations":[` + ops + `]}`
}

const opCriar = `{"id":"createItem","method":"POST","path":"/items"}`

func TestChecarRotasManifesto(t *testing.T) {
	casos := []struct {
		nome, manifesto, codigo string
		proibe                  bool
		detalhe                 string
	}{
		{"casam", manifestoComOps(opCriar), `mux.HandleFunc("POST /api/v1/items", h)`, false, ""},
		{"sem metodo casa", manifestoComOps(opCriar), `mux.HandleFunc("/api/v1/items", h)`, false, ""},
		{"rota extra", manifestoComOps(opCriar), "mux.HandleFunc(\"POST /api/v1/items\", h)\nmux.HandleFunc(\"GET /api/v1/ping\", h)", true, "GET /api/v1/ping ausente do studio-app.json"},
		{"operacao sem rota", manifestoComOps(opCriar), `mux.HandleFunc("GET /{$}", h)`, true, "createItem sem rota"},
		{"metodo diferente", manifestoComOps(opCriar), `mux.HandleFunc("GET /api/v1/items", h)`, true, "GET /api/v1/items ausente"},
		{"fora do basePath ignora", manifestoComOps(opCriar), "mux.HandleFunc(\"POST /api/v1/items\", h)\nmux.HandleFunc(\"GET /health\", h)\nmux.Handle(\"/web/\", h)", false, ""},
		{"raw string", manifestoComOps(opCriar), "mux.Handle(`POST /api/v1/items`, h)", false, ""},
		{"sem operacoes e sem rotas", manifestoComOps(""), "package x", false, ""},
		{"manifesto invalido", "{nao json", `mux.HandleFunc("GET /api/v1/x", h)`, true, "studio-app.json"},
	}
	for _, c := range casos {
		dest := t.TempDir()
		escreverArq(t, dest, "studio-app.json", c.manifesto)
		escreverArq(t, dest, "internal/app/rotas.go", "package app\n\nfunc r() {\n"+c.codigo+"\n}\n")
		got := checarRotasManifesto(dest)
		if got.ID != "rotas-manifesto" || (got.Status == statusReprovado) != c.proibe || !strings.Contains(got.Detalhe, c.detalhe) {
			t.Fatalf("%s: proibe=%v, obteve %+v", c.nome, c.proibe, got)
		}
	}
}

func TestChecarRotasManifestoIgnoraTestesESemManifesto(t *testing.T) {
	dest := t.TempDir()
	escreverArq(t, dest, "studio-app.json", manifestoComOps(opCriar))
	escreverArq(t, dest, "internal/app/rotas.go", "package app\n\nfunc r() { mux.HandleFunc(\"POST /api/v1/items\", h) }\n")
	escreverArq(t, dest, "internal/app/rotas_test.go", "package app\n\nfunc r() { mux.HandleFunc(\"GET /api/v1/so-teste\", h) }\n")
	if c := checarRotasManifesto(dest); c.Status != statusAprovado {
		t.Fatalf("rota de _test.go deve ser ignorada: %+v", c)
	}
	if c := checarRotasManifesto(t.TempDir()); c.Status != statusReprovado {
		t.Fatalf("sem studio-app.json deve reprovar: %+v", c)
	}
}

func depsSaude(t *testing.T, codigos map[string]int, sobe bool) Deps {
	t.Helper()
	srv := servidorHTTP(t, func(w http.ResponseWriter, r *http.Request) {
		c, ok := codigos[r.URL.Path]
		if !ok {
			c = http.StatusNotFound
		}
		w.WriteHeader(c)
	})
	var parou bool
	if !sobe {
		return Deps{Servir: func(context.Context, string) (string, func(), error) { return "", nil, errors.New("sem binario") }}
	}
	return Deps{Servir: servirURL(srv.URL, &parou)}
}

func TestChecarSaudePronto(t *testing.T) {
	casos := []struct {
		nome    string
		codigos map[string]int
		sobe    bool
		proibe  bool
		detalhe string
	}{
		{"200 e 200", map[string]int{"/health": 200, "/ready": 200}, true, false, ""},
		{"200 e 503", map[string]int{"/health": 200, "/ready": 503}, true, false, ""},
		{"health ausente", map[string]int{"/ready": 200}, true, true, "/health devolveu 404"},
		{"ready ausente", map[string]int{"/health": 200}, true, true, "/ready devolveu 404"},
		{"health 503", map[string]int{"/health": 503, "/ready": 200}, true, true, "/health devolveu 503"},
		{"ready 500", map[string]int{"/health": 200, "/ready": 500}, true, true, "/ready devolveu 500"},
		{"nao sobe", nil, false, true, "o app não subiu"},
	}
	for _, c := range casos {
		got := checarSaudePronto(context.Background(), depsSaude(t, c.codigos, c.sobe), t.TempDir())
		if got.ID != "saude-pronto" || (got.Status == statusReprovado) != c.proibe || !strings.Contains(got.Detalhe, c.detalhe) {
			t.Fatalf("%s: proibe=%v, obteve %+v", c.nome, c.proibe, got)
		}
	}
}

func TestChecarPdfCinzaCSS(t *testing.T) {
	p := func(decl string) string { return "a{}\n@media print {\n  a { " + decl + " }\n}\n" }
	rodarCasosWeb(t, "pdf-cinza-estatico", checarPdfCinza, []casoWeb{
		{"web/app.css", p("color: #ff0000;"), true, "web/app.css:3"},
		{"web/app.css", p("border: 1px solid #D1D5DB;"), true, "web/app.css:3"},
		{"web/app.css", p("color: rgb(255, 0, 0);"), true, "web/app.css:3"},
		{"web/app.css", p("color: hsl(200, 50%, 50%);"), true, "web/app.css:3"},
		{"web/app.css", p("color: red;"), true, "web/app.css:3"},
		{"web/app.css", p("color: var(--kf-app-brand);"), true, "web/app.css:3"},
		{"web/app.css", p("background: var(--kf-status-ok);"), true, "web/app.css:3"},
		{"web/app.css", p("color: #333; background: #FFF; border-color: #bfbfbf;"), false, ""},
		{"web/app.css", p("color: rgb(10, 10, 10); background: rgba(0,0,0,.5);"), false, ""},
		{"web/app.css", p("color: hsl(0, 0%, 50%); border-color: black; fill: gray;"), false, ""},
		{"web/app.css", p("color: var(--kf-pdf-ink); background: var(--kf-pdf-paper);"), false, ""},
		{"web/app.css", "a { color: red; background: #f00 }\n", false, ""},
		{"web/app.css", "@media print {\n #fade { display: none }\n}\n", false, ""},
		{"web/tokens/tokens.css", ":root {\n --kf-pdf-ink: #123456;\n}\n", true, "web/tokens/tokens.css:2"},
		{"web/tokens/tokens.css", ":root { --kf-pdf-ink: #000000; --kf-pdf-rule: #BFBFBF; }\n", false, ""},
	})
}

func TestChecarPdfCinzaCodigoGo(t *testing.T) {
	casos := []struct {
		codigo  string
		proibe  bool
		detalhe string
	}{
		{"// gera pdf\nconst a = \"%PDF-1.4\"\nconst c = \"1 0 0 rg\"\n", true, "internal/pdf/doc.go:3"},
		{"// gera pdf\nconst c = \"0.2 0.4 0.2 RG\"\n", true, "internal/pdf/doc.go:2"},
		{"// gera pdf\nfunc f(p *P) { p.SetFillColor(255, 0, 0) }\n", true, "internal/pdf/doc.go:2"},
		{"// gera pdf\nconst c = \"1 0 0 0 k\"\n", true, "internal/pdf/doc.go:2"},
		{"// gera pdf\nconst c = \"0.2 0.2 0.2 rg 0 0 0 1 k\"\n", false, ""},
		{"// gera pdf\nfunc f(p *P) { p.SetTextColor(20, 20, 20) }\n", false, ""},
		{"package outro\nconst c = \"1 0 0 rg\"\n", false, ""},
	}
	for _, c := range casos {
		dest := t.TempDir()
		escreverArq(t, dest, "internal/pdf/doc.go", c.codigo)
		got := checarPdfCinza(dest)
		if got.ID != "pdf-cinza-estatico" || (got.Status == statusReprovado) != c.proibe || !strings.Contains(got.Detalhe, c.detalhe) {
			t.Fatalf("%q: proibe=%v, obteve %+v", c.codigo, c.proibe, got)
		}
	}
}

func TestChecarSegurancaHTTPExigeHeadersCSRFERRateLimit(t *testing.T) {
	dest := projetoGate(t)
	escreverArq(t, dest, "internal/app/rotas.go", "package app\n\nimport \"net/http\"\n\nfunc Rotas(mux *http.ServeMux, h http.HandlerFunc) {\n\tmux.HandleFunc(\"POST /api/v1/items\", h)\n}\n")
	srv := servidorHTTP(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	var parou bool
	got := checarSegurancaHTTP(context.Background(), Deps{Servir: servirURL(srv.URL, &parou)}, dest)
	if got.ID != "seguranca-http" || got.Status != statusReprovado || !strings.Contains(got.Detalhe, "StatusTooManyRequests") {
		t.Fatalf("esperava reprovacao por rate-limit/headers/csrf, obteve %+v", got)
	}
}

func TestRodarGateTemVinteESeisChecks(t *testing.T) {
	dest := projetoGate(t)
	res, err := RodarGate(context.Background(), Config{Slug: "agenda", Dest: dest}, OpcoesGate{SemVuln: "x", SemVisual: "y"}, depsGate(t, 200))
	if err != nil || len(res.Checks) != 26 {
		t.Fatalf("esperava 26 checks aprovados, obteve %d e %v\n%+v", len(res.Checks), err, res.Checks)
	}
}
