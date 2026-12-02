package studioaudit

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestClienteHTTPPadraoNaoSegueRedirecionamento(t *testing.T) {
	cli := clienteHTTP(nil)
	if cli == nil || cli.Timeout != 5*time.Second || cli.CheckRedirect == nil {
		t.Fatalf("cliente padrão: %+v", cli)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/outro", http.StatusFound) }))
	defer srv.Close()
	resp, err := clienteHTTP(srv.Client()).Get(srv.URL)
	if err != nil || resp.StatusCode != http.StatusFound {
		t.Fatalf("o redirecionamento não é seguido: %v", err)
	}
	_ = resp.Body.Close()
}

func TestResumirLimitaOsAchadosEConta(t *testing.T) {
	var achados []string
	for i := 0; i < 25; i++ {
		achados = append(achados, fmt.Sprintf("a%d.go:1", i))
	}
	r := resumir(achados)
	if !strings.HasPrefix(r, "25 ocorrências") || strings.Contains(r, "a10.go") || !strings.Contains(r, "a9.go") {
		t.Fatalf("resumo: %s", r)
	}
}

func TestChecksHTTPComServidorInalcancavel(t *testing.T) {
	cli := clienteHTTP(nil)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if ch := checarCabecalhos(ctx, cli, "http://127.0.0.1:1"); ch.Status != StatusReprovado {
		t.Fatalf("cabeçalhos: %+v", ch)
	}
	dest := t.TempDir()
	escreverDest(t, dest, "studio-app.json", manifestoCiber)
	if ch := checarCSRF(ctx, cli, "http://127.0.0.1:1", dest); ch.Status != StatusReprovado || !strings.Contains(ch.Detalhe, "falhou") {
		t.Fatalf("csrf: %+v", ch)
	}
	escreverDest(t, dest, "studio-app.json", "{nao json")
	if ch := checarCSRF(ctx, cli, "http://127.0.0.1:1", dest); ch.Status != StatusReprovado {
		t.Fatalf("manifesto inválido: %+v", ch)
	}
	escreverDest(t, dest, "studio-app.json", `{"api":{"basePath":"/a"},"operations":[{"method":"PO ST","path":"/x"}]}`)
	if ch := checarCSRF(ctx, cli, "http://127.0.0.1:1", dest); ch.Status != StatusReprovado {
		t.Fatalf("método inválido: %+v", ch)
	}
	if err := esperarApp(ctx, cli, "http://[::1"); err == nil {
		t.Fatal("url inválida deve falhar")
	}
}

func TestEsperarAppRespeitaOContexto(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := esperarApp(ctx, clienteHTTP(nil), "http://127.0.0.1:1"); err == nil {
		t.Fatal("contexto cancelado deve falhar")
	}
}

func TestPercorrerZipCitaEntradasDeTextoEIgnoraExemplo(t *testing.T) {
	zipCom := zipTexto(t, map[string]string{"a/.env.example": "X=1", "b.txt": "ok"})
	achados, err := percorrerZip(zipCom, func(onde string, _ []byte) []string { return []string{onde} })
	if err != nil || len(achados) != 1 || !strings.HasSuffix(achados[0], "!b.txt") {
		t.Fatalf("entradas: %v %v", achados, err)
	}
	ruim := filepath.Join(t.TempDir(), "x.zip")
	_ = os.WriteFile(ruim, []byte("não é zip"), 0o600)
	if _, err := percorrerZip(ruim, nil); err == nil {
		t.Fatal("zip corrompido deve falhar")
	}
}
