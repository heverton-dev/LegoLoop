package studioarchitect

import (
	"context"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const mainServidor = `package main

import (
	"net/http"
	"os"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		b, _ := os.ReadFile("web/index.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'self'")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Permissions-Policy", "geolocation=()")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		_, _ = w.Write(b)
	})
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("POST /api/v1/items", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != "" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if r.Header.Get("X-RateLimit-Test") == "1" {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusCreated)
	})
	_ = http.ListenAndServe("127.0.0.1:"+os.Getenv("PORT"), mux)
}
`

const mainRedirect = `package main

import (
	"net/http"
	"os"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/index.html", http.StatusMovedPermanently)
	})
	_ = http.ListenAndServe("127.0.0.1:"+os.Getenv("PORT"), mux)
}
`

func pularEmShort(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("integração com go real: pulada em -short")
	}
}

// appReal monta uma fundação completa com go.mod e cmd/server/main.go.
func appReal(t *testing.T, main string) string {
	t.Helper()
	dest := projetoGate(t)
	escreverArq(t, dest, "go.mod", "module example.com/agenda\n\ngo 1.24\n")
	escreverArq(t, dest, "cmd/server/main.go", main)
	return dest
}

func TestServirRealSobeOAppEEncerra(t *testing.T) {
	pularEmShort(t)
	dest := appReal(t, mainServidor)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	url, parar, err := servirReal(ExecutorGo)(ctx, dest)
	if err != nil {
		t.Fatal(err)
	}
	codigo, err := sondarRaiz(ctx, url, tentativasSonda, intervaloSonda)
	if err != nil || codigo != 200 {
		parar()
		t.Fatalf("esperava 200, obteve %d e %v", codigo, err)
	}
	parar()
	if _, err := http.Get(url + "/"); err == nil {
		t.Fatal("o servidor deve estar encerrado depois de parar")
	}
}

func TestServirRealFalhaNoBuild(t *testing.T) {
	pularEmShort(t)
	dest := appReal(t, "package main\n\nfunc main() { x := }\n")
	_, _, err := servirReal(ExecutorGo)(context.Background(), dest)
	if err == nil || !strings.Contains(err.Error(), "go build") {
		t.Fatalf("esperava erro de go build, obteve %v", err)
	}
}

func TestServirRealSemCmdServer(t *testing.T) {
	pularEmShort(t)
	dest := appReal(t, mainServidor)
	if err := os.RemoveAll(filepath.Join(dest, "cmd")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := servirReal(ExecutorGo)(context.Background(), dest); err == nil {
		t.Fatal("sem cmd/server deve falhar")
	}
}

func TestServirRealRespeitaExecutorComErro(t *testing.T) {
	falha := execFixo(Saida{}, context.DeadlineExceeded)
	if _, _, err := servirReal(falha)(context.Background(), t.TempDir()); err == nil {
		t.Fatal("erro do executor deve propagar")
	}
}

func TestChecarRaizRealAprovaEReprova301(t *testing.T) {
	pularEmShort(t)
	ok := checarRaiz(context.Background(), Deps{}, appReal(t, mainServidor))
	if ok.Status != statusAprovado {
		t.Fatalf("GET / deve devolver 200: %+v", ok)
	}
	ruim := checarRaiz(context.Background(), Deps{}, appReal(t, mainRedirect))
	if ruim.Status != statusReprovado || !strings.Contains(ruim.Detalhe, "301") {
		t.Fatalf("GET / com 301 deve reprovar: %+v", ruim)
	}
}

func TestRodarGateReal(t *testing.T) {
	pularEmShort(t)
	dest := appReal(t, mainServidor)
	semVuln := func(ctx context.Context, dir, nome string, args ...string) (Saida, error) {
		if nome == "govulncheck" {
			return Saida{}, exec.ErrNotFound
		}
		return ExecutorGo(ctx, dir, nome, args...)
	}
	res, err := RodarGate(context.Background(), Config{Slug: "agenda", Dest: dest}, OpcoesGate{SemVuln: "teste", SemVisual: "teste"}, Deps{Exec: semVuln})
	if err != nil {
		t.Fatalf("gate real deveria aprovar: %v\n%+v", err, res)
	}
	if res.Status != statusAprovado || len(res.Checks) != 26 {
		t.Fatalf("resultado inesperado: %+v", res)
	}
}

func TestServirRealExportadoSobeOAppEEncerra(t *testing.T) {
	pularEmShort(t)
	dest := appReal(t, mainServidor)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	url, parar, err := ServirReal(ExecutorGo)(ctx, dest)
	if err != nil {
		t.Fatal(err)
	}
	defer parar()
	if codigo, err := sondarRaiz(ctx, url, tentativasSonda, intervaloSonda); err != nil || codigo != 200 {
		t.Fatalf("esperava 200, obteve %d e %v", codigo, err)
	}
}
