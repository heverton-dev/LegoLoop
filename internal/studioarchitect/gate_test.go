package studioarchitect

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func execFixo(s Saida, err error) Executor {
	return func(context.Context, string, string, ...string) (Saida, error) { return s, err }
}

func TestChecarVuln(t *testing.T) {
	casos := []struct {
		nome   string
		exec   Executor
		motivo string
		quer   string
		detIn  string
	}{
		{"ausente sem motivo", execFixo(Saida{}, exec.ErrNotFound), "", statusReprovado, "ausente"},
		{"ausente com motivo", execFixo(Saida{}, exec.ErrNotFound), "sem rede no CI", statusDispensado, "sem rede no CI"},
		{"erro tls sem motivo", execFixo(Saida{Codigo: 1, Texto: "fetching vulnerabilities: x509: certificate signed by unknown authority"}, nil), "", statusReprovado, "x509"},
		{"erro tls com motivo", execFixo(Saida{Codigo: 1, Texto: "fetching vulnerabilities: x509: certificate signed by unknown authority"}, nil), "sem CA para vuln.go.dev", statusDispensado, "sem CA para vuln.go.dev"},
		{"presente e limpo", execFixo(Saida{}, nil), "", statusAprovado, ""},
		{"presente e limpo com motivo", execFixo(Saida{}, nil), "ignorado", statusAprovado, ""},
		{"presente com achado", execFixo(Saida{Codigo: 3, Texto: "GO-2026-0001"}, nil), "ignorado", statusReprovado, "GO-2026-0001"},
		{"erro de execução", execFixo(Saida{}, context.DeadlineExceeded), "motivo", statusReprovado, "deadline"},
	}
	for _, c := range casos {
		got := checarVuln(context.Background(), Deps{Exec: c.exec}, t.TempDir(), c.motivo)
		if got.ID != "govulncheck" || got.Status != c.quer || !strings.Contains(got.Detalhe, c.detIn) {
			t.Fatalf("%s: obteve %+v", c.nome, got)
		}
	}
}

func TestChecarVulnChamaGovulncheck(t *testing.T) {
	var nome, args string
	ex := func(_ context.Context, _ string, n string, a ...string) (Saida, error) {
		nome, args = n, strings.Join(a, " ")
		return Saida{}, nil
	}
	checarVuln(context.Background(), Deps{Exec: ex}, t.TempDir(), "")
	if nome != "govulncheck" || args != "./..." {
		t.Fatalf("comando inesperado: %s %s", nome, args)
	}
}

func visualJSON(larguras string, aprovado bool, data string) string {
	ap := "false"
	if aprovado {
		ap = "true"
	}
	return `{"aprovado": ` + ap + `, "larguras": ` + larguras + `, "data": "` + data + `"}`
}

func TestChecarVisual(t *testing.T) {
	data := "2026-12-02T10:00:00Z"
	casos := []struct {
		nome    string
		arquivo string
		motivo  string
		quer    string
	}{
		{"válido", visualJSON("[1280, 390]", true, data), "", statusAprovado},
		{"válido ignora motivo", visualJSON("[390, 1280, 768]", true, data), "x", statusAprovado},
		{"sem arquivo e sem motivo", "", "", statusReprovado},
		{"sem arquivo com motivo", "", "app só de API", statusDispensado},
		{"reprovado no web-qa", visualJSON("[1280, 390]", false, data), "", statusReprovado},
		{"falta 390", visualJSON("[1280]", true, data), "", statusReprovado},
		{"falta 1280", visualJSON("[390]", true, data), "", statusReprovado},
		{"data inválida", visualJSON("[1280, 390]", true, "ontem"), "", statusReprovado},
		{"json inválido", "não é json", "", statusReprovado},
		{"inválido com motivo", visualJSON("[1280]", true, data), "dispensa do operador", statusDispensado},
	}
	for _, c := range casos {
		dest := t.TempDir()
		if c.arquivo != "" {
			escreverArq(t, dest, "visual.json", c.arquivo)
		}
		got := checarVisual(dest, c.motivo)
		if got.ID != "visual-1280-390" || got.Status != c.quer {
			t.Fatalf("%s: obteve %+v", c.nome, got)
		}
		if c.quer == statusDispensado && !strings.Contains(got.Detalhe, c.motivo) {
			t.Fatalf("%s: o motivo deve entrar no detalhe: %+v", c.nome, got)
		}
	}
}

// projetoGate monta uma fundação com os arquivos que o gate exige além dos templates.
func projetoGate(t *testing.T) string {
	t.Helper()
	dest := fundado(t, "agenda")
	escreverArq(t, dest, "Dockerfile", "FROM scratch\nEXPOSE 8080\nUSER 65532:65532\n")
	escreverArq(t, dest, "web/index.html", "<title>Agenda • Gestão</title><p>ok</p>\n")
	escreverArq(t, dest, "web/app.css", "body { min-height: 100dvh; }\n")
	escreverArq(t, dest, "go.mod", "module example.com/agenda\n\ngo 1.24\n")
	escreverArq(t, dest, "internal/app/rotas.go", "package app\n\nimport \"net/http\"\n\n// Rotas registra a operação createItem do manifesto.\nfunc Rotas(mux *http.ServeMux, h http.HandlerFunc) {\n\t_ = http.StatusTooManyRequests\n\tmux.HandleFunc(\"POST /api/v1/items\", h)\n}\n")
	return dest
}

func depsGate(t *testing.T, status int) Deps {
	t.Helper()
	srv := servidorHTTP(t, func(w http.ResponseWriter, r *http.Request) {
		if status == http.StatusMovedPermanently {
			http.Redirect(w, r, "/index.html", status)
			return
		}
		if r.Method == http.MethodPost && r.Header.Get("Origin") != "" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Permissions-Policy", "geolocation=()")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.WriteHeader(status)
	})
	var parou bool
	return Deps{
		Exec:   execFixo(Saida{}, nil),
		Agora:  func() time.Time { return time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC) },
		Servir: servirURL(srv.URL, &parou),
	}
}

func TestRodarGateAprovaComDispensasDeclaradas(t *testing.T) {
	dest := projetoGate(t)
	deps := depsGate(t, 200)
	deps.Exec = func(_ context.Context, _, nome string, _ ...string) (Saida, error) {
		if nome == "govulncheck" {
			return Saida{}, exec.ErrNotFound
		}
		return Saida{}, nil
	}
	res, err := RodarGate(context.Background(), Config{Slug: "agenda", Dest: dest}, OpcoesGate{SemVuln: "sem rede", SemVisual: "sem navegador"}, deps)
	if err != nil {
		t.Fatalf("gate deveria aprovar: %v\n%+v", err, res)
	}
	quer := []string{"go-vet", "go-test-race", "arch-vsa", "web-modais", "web-emoji", "web-hex", "manifesto", "stack", "dockerfile", "arquivos-proibidos", "http-raiz", "govulncheck", "visual-1280-390",
		"go-versao", "web-cabecalho-sem-badge", "web-rodape-sem-botao", "web-botnav-svg-palavra", "web-scrollbar", "web-border-left", "web-aria-live",
		"web-title-marcador", "web-100dvh", "rotas-manifesto", "saude-pronto", "seguranca-http", "pdf-cinza-estatico"}
	if len(res.Checks) != len(quer) {
		t.Fatalf("esperava %d checks, obteve %+v", len(quer), res.Checks)
	}
	for i, id := range quer {
		if res.Checks[i].ID != id {
			t.Fatalf("check %d: esperava %s, obteve %s", i, id, res.Checks[i].ID)
		}
	}
	if res.Status != statusAprovado || res.Timestamp != "2026-12-02T10:00:00Z" || res.Slug != "agenda" {
		t.Fatalf("resultado inesperado: %+v", res)
	}
	if res.Checks[11].Status != statusDispensado || res.Checks[12].Status != statusDispensado {
		t.Fatalf("vuln e visual devem estar dispensados: %+v", res.Checks[11:])
	}
}

func TestRodarGateGravaGateJSON(t *testing.T) {
	dest := projetoGate(t)
	res, _ := RodarGate(context.Background(), Config{Slug: "agenda", Dest: dest}, OpcoesGate{SemVuln: "x", SemVisual: "y"}, depsGate(t, 200))
	var got ResultadoGate
	if err := json.Unmarshal([]byte(lerArq(t, dest, "gate.json")), &got); err != nil {
		t.Fatal(err)
	}
	if got.Status != res.Status || len(got.Checks) != len(res.Checks) {
		t.Fatalf("gate.json divergente: %+v", got)
	}
}

func TestRodarGateReprovaEGravaOResultado(t *testing.T) {
	dest := projetoGate(t)
	res, err := RodarGate(context.Background(), Config{Slug: "agenda", Dest: dest}, OpcoesGate{}, depsGate(t, http.StatusMovedPermanently))
	if !errors.Is(err, ErrGateReprovado) {
		t.Fatalf("esperava ErrGateReprovado, obteve %v", err)
	}
	if res.Status != statusReprovado {
		t.Fatalf("status inesperado: %+v", res)
	}
	falhas := map[string]bool{}
	for _, c := range res.Checks {
		if c.Status == statusReprovado {
			falhas[c.ID] = true
		}
	}
	if !falhas["http-raiz"] || !falhas["saude-pronto"] || !falhas["seguranca-http"] || !falhas["visual-1280-390"] || len(falhas) != 4 {
		t.Fatalf("esperava só http-raiz, saude-pronto, seguranca-http e visual reprovados, obteve %v", falhas)
	}
	var got ResultadoGate
	if e := json.Unmarshal([]byte(lerArq(t, dest, "gate.json")), &got); e != nil || got.Status != statusReprovado {
		t.Fatalf("gate.json deve registrar a reprovação: %v %+v", e, got)
	}
}

func TestRodarGateRecusaSlugInvalido(t *testing.T) {
	_, err := RodarGate(context.Background(), Config{Slug: "Agenda", Dest: t.TempDir()}, OpcoesGate{}, Deps{})
	if !errors.Is(err, ErrSlugInvalido) {
		t.Fatalf("esperava ErrSlugInvalido, obteve %v", err)
	}
}

func TestRodarGateDestInexistenteDevolveErroDeGravacao(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "nao-existe")
	_, err := RodarGate(context.Background(), Config{Slug: "agenda", Dest: dest}, OpcoesGate{SemVuln: "x", SemVisual: "y"}, depsGate(t, 200))
	if err == nil || errors.Is(err, ErrGateReprovado) {
		t.Fatalf("esperava erro de gravação de gate.json, obteve %v", err)
	}
}
