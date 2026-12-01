package studiodeploy

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProvisionarLauncherNovoESwarmDireto(t *testing.T) {
	var cfChamado bool
	cfSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfChamado = true
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(`{"success":true,"result":[]}`))
			return
		}
		_, _ = w.Write([]byte(`{"success":true,"result":{"id":"rec1"}}`))
	}))
	defer cfSrv.Close()

	var comandos []string
	var arquivosEnviados []string
	ssh := RunnerRemoto{
		Executar: func(_, cmd string) (string, error) {
			comandos = append(comandos, cmd)
			return "OK", nil
		},
		EnviarArquivo: func(_, local, remoto string) error {
			arquivosEnviados = append(arquivosEnviados, local+"->"+remoto)
			return nil
		},
	}
	perfil := PerfilEnv{
		DominioBase:    "hevertonperes.org",
		LauncherURL:    "https://laucher-marketing.hevertonperes.org",
		LauncherUser:   "adm@hevertonperes.org",
		LauncherPass:   "SENHA",
		CFToken:        "TOK_CF",
		CFZoneID:       "zone1",
		CFMasterRecord: "vps.hevertonperes.org",
		VPSHost:        "81.17.103.186",
		VPSPort:        "22",
		VPSUser:        "root",
		TraefikNetwork: "network_conexao",
		CertResolver:   "letsencryptresolver",
	}
	if err := ProvisionarLauncher(perfil, "marketing", cfSrv.URL, cfSrv.Client(), ssh); err != nil {
		t.Fatalf("ProvisionarLauncher falhou: %v", err)
	}
	if !cfChamado || len(arquivosEnviados) == 0 || !strings.Contains(strings.Join(comandos, " "), "docker stack deploy") {
		t.Fatalf("esperava CNAME + upload YAML + stack deploy: cf=%v arq=%v cmds=%v", cfChamado, arquivosEnviados, comandos)
	}

	dir := t.TempDir()
	zipPath := criarZipTeste(t, dir, "api-python.zip", map[string]string{
		"Dockerfile":       "FROM python:3.12-slim\n",
		"docker-stack.yml": "version: '3.8'\nservices:\n  api-python:\n    image: api-python:latest\n",
	})
	meta, _ := InspecionarEValidarZip(zipPath)
	comandos = nil
	if err := PublicarSwarmDireto(perfil, zipPath, meta, cfSrv.URL, cfSrv.Client(), ssh); err != nil {
		t.Fatalf("PublicarSwarmDireto falhou: %v", err)
	}
	junto := strings.Join(comandos, "\n")
	if !strings.Contains(junto, "docker build") || !strings.Contains(junto, "docker stack deploy") {
		t.Fatalf("comandos swarm inesperados: %s", junto)
	}
}

func TestSincronizarRepoSateliteGitHub(t *testing.T) {
	var repoCriado bool
	var caminhosEnviados []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/repos/Heverton-web/studio-apps-analistas":
			if !repoCriado {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_, _ = w.Write([]byte(`{"name":"studio-apps-analistas","default_branch":"main"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/user/repos":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["name"] == "studio-apps-analistas" && body["private"] == true {
				repoCriado = true
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"name":"studio-apps-analistas"}`))
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/contents/"):
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodPut && strings.Contains(r.URL.Path, "/contents/"):
			caminhosEnviados = append(caminhosEnviados, r.URL.Path)
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"content":{"sha":"abc"}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	cli := NovoClienteGitHub(srv.URL, "Heverton-web", "TOK_GH", srv.Client())
	meta := MetadadosPacote{
		Slug: "studio-audit",
		Nome: "Studio Audit",
		Arquivos: map[string][]byte{
			"Dockerfile":       []byte("FROM scratch"),
			"docker-stack.yml": []byte("version: '3.8'"),
		},
	}
	repoURL, err := cli.SincronizarSatelite("studio-apps-analistas", meta, "https://audit.hevertonperes.org")
	if err != nil {
		t.Fatalf("SincronizarSatelite falhou: %v", err)
	}
	if !repoCriado || !strings.Contains(repoURL, "studio-apps-analistas") {
		t.Fatalf("repo nao criado: criado=%v url=%q", repoCriado, repoURL)
	}
	joined := strings.Join(caminhosEnviados, "\n")
	for _, esperado := range []string{"apps/studio-audit/Dockerfile", "apps/studio-audit/docker-stack.yml", "apps/index.json", "README.md"} {
		if !strings.Contains(joined, esperado) {
			t.Fatalf("faltou enviar %s em %s", esperado, joined)
		}
	}
}
