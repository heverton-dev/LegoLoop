package studioarchitect

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func servidorHTTP(t *testing.T, h http.HandlerFunc) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv
}

func servirURL(url string, parou *bool) Servidor {
	return func(context.Context, string) (string, func(), error) {
		return url, func() { *parou = true }, nil
	}
}

func TestSondarRaizDevolve200(t *testing.T) {
	srv := servidorHTTP(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	codigo, err := sondarRaiz(context.Background(), srv.URL, 2, time.Millisecond)
	if err != nil || codigo != 200 {
		t.Fatalf("esperava 200, obteve %d e %v", codigo, err)
	}
}

func TestSondarRaizNaoSegueRedirect(t *testing.T) {
	srv := servidorHTTP(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/index.html", http.StatusMovedPermanently)
	})
	codigo, err := sondarRaiz(context.Background(), srv.URL, 2, time.Millisecond)
	if err != nil || codigo != 301 {
		t.Fatalf("esperava 301 sem seguir, obteve %d e %v", codigo, err)
	}
}

func TestSondarRaizEsgotaTentativas(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()
	if _, err := sondarRaiz(context.Background(), url, 2, time.Millisecond); err == nil {
		t.Fatal("servidor fechado deve esgotar as tentativas")
	}
}

func TestSondarRaizRespeitaContexto(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := sondarRaiz(ctx, url, 50, time.Second); !errors.Is(err, context.Canceled) {
		t.Fatalf("esperava context.Canceled, obteve %v", err)
	}
}

func TestSondarRaizURLInvalida(t *testing.T) {
	if _, err := sondarRaiz(context.Background(), "http://host invalido", 1, 0); err == nil {
		t.Fatal("URL inválida deve falhar")
	}
}

func TestIniciarServidorFalhaQuandoOBinarioNaoExiste(t *testing.T) {
	tmp := t.TempDir()
	_, _, err := iniciarServidor(context.Background(), tmp, tmp, filepath.Join(tmp, "nao-existe"), "")
	if err == nil {
		t.Fatal("binário inexistente deve falhar ao iniciar")
	}
}

func TestTituloPoeAPrimeiraLetraEmMaiuscula(t *testing.T) {
	if titulo("agenda") != "Agenda" || titulo("") != "" {
		t.Fatalf("título inesperado: %q %q", titulo("agenda"), titulo(""))
	}
}

func TestChecarRaizAprovaEEncerraOServidor(t *testing.T) {
	srv := servidorHTTP(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	var parou bool
	c := checarRaiz(context.Background(), Deps{Servir: servirURL(srv.URL, &parou)}, t.TempDir())
	if c.ID != "http-raiz" || c.Status != statusAprovado || !parou {
		t.Fatalf("esperava aprovado e servidor encerrado: %+v parou=%v", c, parou)
	}
}

func TestChecarRaizReprova301(t *testing.T) {
	srv := servidorHTTP(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/index.html", http.StatusMovedPermanently)
	})
	var parou bool
	c := checarRaiz(context.Background(), Deps{Servir: servirURL(srv.URL, &parou)}, t.TempDir())
	if c.Status != statusReprovado || !strings.Contains(c.Detalhe, "301") || !parou {
		t.Fatalf("301 deve reprovar e encerrar o servidor: %+v", c)
	}
}

func TestChecarRaizReprovaQuandoNaoSobe(t *testing.T) {
	falha := func(context.Context, string) (string, func(), error) { return "", nil, errors.New("build quebrou") }
	c := checarRaiz(context.Background(), Deps{Servir: falha}, t.TempDir())
	if c.Status != statusReprovado || !strings.Contains(c.Detalhe, "build quebrou") {
		t.Fatalf("falha ao subir deve reprovar: %+v", c)
	}
}

func TestChecarRaizReprovaComContextoCancelado(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var parou bool
	c := checarRaiz(ctx, Deps{Servir: servirURL(url, &parou)}, t.TempDir())
	if c.Status != statusReprovado || !parou {
		t.Fatalf("contexto cancelado deve reprovar e encerrar: %+v", c)
	}
}
