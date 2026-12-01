package studiodeploy

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func criarZipTeste(t *testing.T, dir, nome string, arquivos map[string]string) string {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for k, v := range arquivos {
		w, err := zw.Create(k)
		if err != nil {
			t.Fatalf("criar entrada zip %s: %v", k, err)
		}
		if _, err := w.Write([]byte(v)); err != nil {
			t.Fatalf("escrever entrada zip %s: %v", k, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("fechar zip: %v", err)
	}
	arq := filepath.Join(dir, nome)
	if err := os.WriteFile(arq, buf.Bytes(), 0o600); err != nil {
		t.Fatalf("gravar zip: %v", err)
	}
	return arq
}

func TestInspecionarEValidarZipAgnostico(t *testing.T) {
	dir := t.TempDir()
	zipNode := criarZipTeste(t, dir, "app-node.zip", map[string]string{
		"Dockerfile":       "FROM node:22-alpine\nCMD [\"node\",\"server.js\"]\n",
		"docker-stack.yml": "version: '3.8'\nservices:\n  app:\n    image: app-node:latest\n",
		"web/index.html":   "<title>App Node • Teste</title>",
	})
	meta, err := InspecionarEValidarZip(zipNode)
	if err != nil {
		t.Fatalf("zip Node valido falhou: %v", err)
	}
	if meta.Slug != "app-node" || meta.Nome != "App Node" || meta.DockerfilePath != "Dockerfile" {
		t.Fatalf("metadados inesperados: %+v", meta)
	}

	zipSemDocker := criarZipTeste(t, dir, "sem-docker.zip", map[string]string{"README.md": "oi"})
	if _, err := InspecionarEValidarZip(zipSemDocker); !errors.Is(err, ErrPacoteInvalido) {
		t.Fatalf("esperava ErrPacoteInvalido sem Dockerfile, obteve: %v", err)
	}

	zipTraversal := criarZipTeste(t, dir, "slip.zip", map[string]string{"../fora.txt": "x", "Dockerfile": "FROM scratch", "docker-stack.yml": "version: '3'"})
	if _, err := InspecionarEValidarZip(zipTraversal); !errors.Is(err, ErrPacoteInvalido) {
		t.Fatalf("esperava ErrPacoteInvalido para Zip Slip, obteve: %v", err)
	}
}

func TestClienteLauncherCookieLoginEInstallZip(t *testing.T) {
	dir := t.TempDir()
	zipPath := criarZipTeste(t, dir, "studio-audit.zip", map[string]string{
		"Dockerfile":       "FROM golang:1.22\n",
		"docker-stack.yml": "version: '3.8'\n",
		"web/index.html":   "<title>Studio Audit • Auditoria</title><style>:root{--kf-app-brand:#FAE8FF}</style>",
	})
	meta, err := InspecionarEValidarZip(zipPath)
	if err != nil {
		t.Fatalf("inspecionar: %v", err)
	}

	var logou, enviouPackage, urlRecebida string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/auth/login":
			var req map[string]string
			_ = json.NewDecoder(r.Body).Decode(&req)
			if req["password"] != "SENHA_OK" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			logou = req["email"]
			http.SetCookie(w, &http.Cookie{Name: "kf_session", Value: "tok_123", Path: "/"})
			_, _ = w.Write([]byte(`{"user":{"email":"` + req["email"] + `"}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/admin/apps/install-zip":
			c, err := r.Cookie("kf_session")
			if err != nil || c.Value != "tok_123" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			if err := r.ParseMultipartForm(10 << 20); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			f, hdr, err := r.FormFile("package")
			if err != nil || hdr == nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_ = f.Close()
			enviouPackage = hdr.Filename
			urlRecebida = r.FormValue("url")
			_, _ = w.Write([]byte(`{"job":"job-42"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/admin/deploy-jobs/job-42":
			_, _ = w.Write([]byte(`{"status":"done"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	cli := NovoClienteLauncher(srv.URL, "adm@hevertonperes.org", "SENHA_OK", srv.Client())
	cli.PollInterval = time.Millisecond
	if err := cli.PublicarApp(zipPath, meta, "https://audit.hevertonperes.org", true); err != nil {
		t.Fatalf("PublicarApp falhou: %v", err)
	}
	if logou != "adm@hevertonperes.org" || !strings.HasSuffix(enviouPackage, "studio-audit.zip") || urlRecebida != "https://audit.hevertonperes.org" {
		t.Fatalf("chamada incorreta: logou=%q pkg=%q url=%q", logou, enviouPackage, urlRecebida)
	}

	cliBad := NovoClienteLauncher(srv.URL, "adm@hevertonperes.org", "ERRADA", srv.Client())
	if err := cliBad.PublicarApp(zipPath, meta, "https://audit.hevertonperes.org", true); !errors.Is(err, ErrAutenticacaoFalhou) {
		t.Fatalf("esperava ErrAutenticacaoFalhou, obteve: %v", err)
	}
}
