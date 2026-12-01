package studiodeploy

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestExecutarModoLauncherDryRunEMoveParaEmProducao(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	_ = os.WriteFile(envPath, []byte(envExemplo), 0o600)

	paraDeploy := filepath.Join(dir, "pacotes", "para-deploy")
	emProd := filepath.Join(dir, "pacotes", "em-producao")
	_ = os.MkdirAll(paraDeploy, 0o755)
	_ = os.MkdirAll(emProd, 0o755)

	zipPath := criarZipTeste(t, paraDeploy, "studio-sped.zip", map[string]string{
		"Dockerfile":       "FROM golang:1.22\n",
		"docker-stack.yml": "version: '3.8'\n",
		"web/index.html":   "<title>Studio SPED • Fiscal</title>",
	})

	// 1. Dry-run nao move arquivo e nao expoe segredos
	cfgDry := Config{
		EnvPath:    envPath,
		Perfil:     "PESSOAL",
		Nicho:      "analistas",
		Modo:       ModoLauncher,
		ZipPath:    zipPath,
		DirSaida:   dir,
		DryRun:     true,
		EmProducao: emProd,
	}
	recDry, err := Executar(cfgDry, Deps{})
	if err != nil || recDry.Status != "dry-run" {
		t.Fatalf("dry-run falhou: err=%v rec=%+v", err, recDry)
	}
	if _, err := os.Stat(zipPath); err != nil {
		t.Fatalf("dry-run nao deveria mover arquivo: %v", err)
	}

	// 2. Execucao real (simulada) via Launcher + GitHub satelite + move para em-producao
	srvLauncher := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/auth/login":
			http.SetCookie(w, &http.Cookie{Name: "kf_session", Value: "ok", Path: "/"})
			_, _ = w.Write([]byte(`{"user":{"email":"ok"}}`))
		case "/api/admin/apps/install-zip":
			_, _ = w.Write([]byte(`{"job":"j1"}`))
		case "/api/admin/deploy-jobs/j1":
			_, _ = w.Write([]byte(`{"status":"done"}`))
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer srvLauncher.Close()

	srvGH := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/repos/"):
			_, _ = w.Write([]byte(`{"name":"studio-apps-analistas"}`))
		case r.Method == http.MethodPut:
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"content":{"sha":"1"}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srvGH.Close()

	cfgReal := Config{
		EnvPath:      envPath,
		Perfil:       "PESSOAL",
		Nicho:        "analistas",
		Modo:         ModoLauncher,
		ZipPath:      zipPath,
		DirSaida:     dir,
		EmProducao:   emProd,
		RepoSatelite: "studio-apps-analistas",
		LauncherURL:  srvLauncher.URL,
	}
	deps := Deps{
		HTTPClient:    srvLauncher.Client(),
		GitHubAPIBase: srvGH.URL,
		PollInterval:  time.Millisecond,
		CheckHTTP:     func(string) (int, error) { return 200, nil },
	}
	rec, err := Executar(cfgReal, deps)
	if err != nil || rec.Status != "sucesso" || rec.HTTPCode != 200 {
		t.Fatalf("execucao real falhou: err=%v rec=%+v", err, rec)
	}
	if _, err := os.Stat(zipPath); !os.IsNotExist(err) {
		t.Fatalf("origem ainda existe apos mover: %v", err)
	}
	if _, err := os.Stat(filepath.Join(emProd, "studio-sped.zip")); err != nil {
		t.Fatalf("arquivo nao movido para em-producao: %v", err)
	}
	rawRec, err := os.ReadFile(filepath.Join(dir, "DEPLOY_RECEIPT.json"))
	if err != nil {
		t.Fatalf("recibo nao gravado: %v", err)
	}
	var lido ReciboDeploy
	if err := json.Unmarshal(rawRec, &lido); err != nil || lido.DestinoZip == "" {
		t.Fatalf("recibo JSON invalido: %+v err=%v", lido, err)
	}
}
