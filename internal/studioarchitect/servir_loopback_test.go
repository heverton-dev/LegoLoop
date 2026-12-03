package studioarchitect

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestEnvServidorIncluiHostLoopback(t *testing.T) {
	env := envServidor("54321", "/tmp/dados")
	tem := func(kv string) bool {
		for _, item := range env {
			if item == kv {
				return true
			}
		}
		return false
	}
	for _, quer := range []string{"PORT=54321", "HOST=127.0.0.1", "BIND_HOST=127.0.0.1", "LISTEN_HOST=127.0.0.1", "DATA_DIR=/tmp/dados"} {
		if !tem(quer) {
			t.Fatalf("envServidor sem %q", quer)
		}
	}
}

func TestPrepararOverlayLoopbackReescreveWildcards(t *testing.T) {
	dest := t.TempDir()
	tmp := t.TempDir()
	serverGo := `package platform

import (
	"fmt"
	"net"
	"net/http"
)

func sub(port string) {
	_ = &http.Server{Addr: ":" + port}
	_ = http.ListenAndServe(":8080", nil)
	_, _ = net.Listen("tcp", fmt.Sprintf(":%s", port))
	addr := "0.0.0.0:" + port
	_ = &http.Server{Addr: addr}
	_ = net.JoinHostPort("", port)
}
`
	escreverArq(t, dest, "internal/platform/server.go", serverGo)
	overlay, err := prepararOverlayLoopback(dest, tmp)
	if err != nil {
		t.Fatal(err)
	}
	if overlay == "" {
		t.Fatal("esperava overlay gerado para binds wildcard")
	}
	raw, err := os.ReadFile(overlay)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Replace map[string]string `json:"Replace"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	orig := filepath.Join(dest, "internal", "platform", "server.go")
	subst, ok := doc.Replace[orig]
	if !ok {
		t.Fatalf("overlay sem entrada para %s: %+v", orig, doc.Replace)
	}
	alterado, err := os.ReadFile(subst)
	if err != nil {
		t.Fatal(err)
	}
	txt := string(alterado)
	for _, quer := range []string{`"127.0.0.1:" + port`, `"127.0.0.1:8080"`, `fmt.Sprintf("127.0.0.1:%s"`, `net.JoinHostPort("127.0.0.1", port)`} {
		if !strings.Contains(txt, quer) {
			t.Fatalf("código reescrito deveria conter %q:\n%s", quer, txt)
		}
	}
	if strings.Contains(txt, `"0.0.0.0:"`) {
		t.Fatalf("ainda restou 0.0.0.0:\n%s", txt)
	}
}

func TestPrepararOverlayLoopbackIgnoraCodigoSeguroENaoAlteraOutrosDoisPontos(t *testing.T) {
	dest := t.TempDir()
	tmp := t.TempDir()
	seguro := `package main

import (
	"net"
	"net/http"
	"strings"
)

func main() {
	_ = strings.Split("a:b", ":")
	_ = ":" + "texto"
	_ = &http.Server{Addr: net.JoinHostPort("127.0.0.1", "8080")}
	_ = http.ListenAndServe("127.0.0.1:8080", nil)
}
`
	escreverArq(t, dest, "cmd/server/main.go", seguro)
	overlay, err := prepararOverlayLoopback(dest, tmp)
	if err != nil {
		t.Fatal(err)
	}
	if overlay != "" {
		t.Fatalf("código já seguro não deve gerar overlay, gerou %q", overlay)
	}
}

func TestServirRealComWildcardEscutaEmLoopback(t *testing.T) {
	pularEmShort(t)
	mainWildcard := `package main

import (
	"net"
	"net/http"
	"os"
)

func main() {
	ln, err := net.Listen("tcp", ":"+os.Getenv("PORT"))
	if err != nil {
		os.Exit(1)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(ln.Addr().String() + "|" + os.Getenv("HOST")))
	})
	_ = http.Serve(ln, mux)
}
`
	dest := appReal(t, mainWildcard)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	url, parar, err := servirReal(ExecutorGo)(ctx, dest)
	if err != nil {
		t.Fatal(err)
	}
	defer parar()
	if codigo, err := sondarRaiz(ctx, url, tentativasSonda, intervaloSonda); err != nil || codigo != 200 {
		t.Fatalf("esperava 200, obteve %d e %v", codigo, err)
	}
	resp, err := http.Get(url + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if !strings.HasSuffix(string(body), "|127.0.0.1") {
		t.Fatalf("esperava HOST=127.0.0.1, obteve %q", string(body))
	}
	if runtime.GOOS == "windows" && !strings.HasPrefix(string(body), "127.0.0.1:") {
		t.Fatalf("no Windows o bind deve ser em 127.0.0.1, obteve %q", string(body))
	}
}
