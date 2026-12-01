package studiodeploy

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestCoberturaEnvEPacoteBordas(t *testing.T) {
	dir := t.TempDir()
	envArq := filepath.Join(dir, ".env")
	_ = os.WriteFile(envArq, []byte("LAUNCHER_PESSOAL_DOMAIN=laucher.meu.org\nsemigual\n=valor\n"), 0o600)
	p, err := CarregarPerfilEnv(envArq, "", "")
	if err != nil || p.LauncherURL != "https://laucher.meu.org" {
		t.Fatalf("perfil padrao falhou: %+v err=%v", p, err)
	}
	if _, err := CarregarPerfilEnv(envArq, "OUTRO", ""); !errors.Is(err, ErrConfigIncompleta) {
		t.Fatalf("esperava ErrConfigIncompleta para perfil desconhecido")
	}
	if got := extrairDominioBase("dominio", ""); got != "dominio" {
		t.Fatalf("extrairDominioBase fallback falhou: %q", got)
	}

	if _, err := InspecionarEValidarZip(filepath.Join(dir, "nao_existe.zip")); !errors.Is(err, ErrPacoteInvalido) {
		t.Fatalf("esperava ErrPacoteInvalido para zip ausente")
	}
	badZip := filepath.Join(dir, "bad.zip")
	_ = os.WriteFile(badZip, []byte("nao e zip"), 0o600)
	if _, err := InspecionarEValidarZip(badZip); !errors.Is(err, ErrPacoteInvalido) {
		t.Fatalf("esperava ErrPacoteInvalido para zip corrompido")
	}
	zipMin := criarZipTeste(t, dir, "min.zip", map[string]string{
		"Dockerfile":       "FROM scratch",
		"docker-stack.yml": "version: '3.8'",
		".env.example":     "PORT=8080",
	})
	meta, err := InspecionarEValidarZip(zipMin)
	if err != nil || meta.EnvExample != "PORT=8080" || meta.Nome != "Min" {
		t.Fatalf("meta inesperado: %+v err=%v", meta, err)
	}
}

func TestCoberturaLauncherCookieErros(t *testing.T) {
	if c := NovoClienteLauncher("https://x", "a", "b", nil); c == nil {
		t.Fatalf("cliente nil")
	}
	if err := NovoClienteLauncher("http://127.0.0.1:1", "a", "b", nil).Login(); !errors.Is(err, ErrAutenticacaoFalhou) {
		t.Fatalf("esperava erro de conexao no Login")
	}

	dir := t.TempDir()
	zipOk := criarZipTeste(t, dir, "ok.zip", map[string]string{"Dockerfile": "FROM scratch", "docker-stack.yml": "v: 3"})
	meta, _ := InspecionarEValidarZip(zipOk)

	modoResp := "install_500"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/auth/login":
			_, _ = w.Write([]byte(`{"ok":true}`))
		case "/api/admin/apps/install-zip":
			switch modoResp {
			case "install_500":
				w.WriteHeader(http.StatusInternalServerError)
			case "sem_job":
				_, _ = w.Write([]byte(`{"job":""}`))
			default:
				_, _ = w.Write([]byte(`{"job":"j1"}`))
			}
		case "/api/admin/deploy-jobs/j1":
			if modoResp == "job_failed" {
				_, _ = w.Write([]byte(`{"status":"failed","error":"build err"}`))
				return
			}
			_, _ = w.Write([]byte(`{"status":"running"}`))
		}
	}))
	defer srv.Close()

	cli := NovoClienteLauncher(srv.URL, "a", "b", srv.Client())
	cli.PollInterval = time.Millisecond
	if err := cli.PublicarApp(filepath.Join(dir, "falta.zip"), meta, "https://x", false); !errors.Is(err, ErrPacoteInvalido) {
		t.Fatalf("esperava ErrPacoteInvalido para zip ausente")
	}
	if err := cli.PublicarApp(zipOk, meta, "https://x", false); !errors.Is(err, ErrDeployFalhou) {
		t.Fatalf("esperava ErrDeployFalhou em install_500")
	}
	modoResp = "sem_job"
	if err := cli.PublicarApp(zipOk, meta, "https://x", false); !errors.Is(err, ErrDeployFalhou) {
		t.Fatalf("esperava ErrDeployFalhou sem job")
	}
	modoResp = "job_failed"
	if err := cli.PublicarApp(zipOk, meta, "https://x", false); !errors.Is(err, ErrDeployFalhou) {
		t.Fatalf("esperava ErrDeployFalhou quando job falha")
	}
	if err := cli.aguardarJob("j1", 5*time.Millisecond); !errors.Is(err, ErrDeployFalhou) {
		t.Fatalf("esperava timeout quando job fica running")
	}
}

func TestCoberturaSSHEGitHubErros(t *testing.T) {
	p := PerfilEnv{VPSPort: "2222", VPSSSHKeyPath: "/k"}
	if got := argsBaseSSH(p, false); !reflect.DeepEqual(got[:4], []string{"-i", "/k", "-p", "2222"}) {
		t.Fatalf("argsBaseSSH ssh incorreto: %v", got)
	}
	if got := argsBaseSSH(p, true); !reflect.DeepEqual(got[:4], []string{"-i", "/k", "-P", "2222"}) {
		t.Fatalf("argsBaseSSH scp incorreto: %v", got)
	}
	_ = NovoRunnerSSH(p)

	if err := ProvisionarLauncher(PerfilEnv{}, "mkt", "", nil, RunnerRemoto{}); !errors.Is(err, ErrConfigIncompleta) {
		t.Fatalf("esperava ErrConfigIncompleta sem credenciais")
	}
	if err := PublicarSwarmDireto(PerfilEnv{}, "z", MetadadosPacote{}, "", nil, RunnerRemoto{}); !errors.Is(err, ErrConfigIncompleta) {
		t.Fatalf("esperava ErrConfigIncompleta sem VPSHost")
	}

	sshFalha := RunnerRemoto{
		EnviarArquivo: func(_, _, _ string) error { return errors.New("scp err") },
		Executar:      func(_, _ string) (string, error) { return "fail", errors.New("ssh err") },
	}
	pOk := PerfilEnv{CFToken: "t", CFZoneID: "z", CFMasterRecord: "vps.x", VPSHost: "1.2.3.4", VPSUser: "root", LauncherPass: "p", DominioBase: "x", LauncherURL: "https://l.x"}
	cfOk := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"success":true,"result":[]}`)) }))
	defer cfOk.Close()
	if err := ProvisionarLauncher(pOk, "mkt", cfOk.URL, cfOk.Client(), sshFalha); err == nil {
		t.Fatalf("esperava erro scp em ProvisionarLauncher")
	}
	sshExecFalha := RunnerRemoto{
		EnviarArquivo: func(_, _, _ string) error { return nil },
		Executar:      func(_, _ string) (string, error) { return "boom", errors.New("ssh err") },
	}
	if err := ProvisionarLauncher(pOk, "mkt", cfOk.URL, cfOk.Client(), sshExecFalha); !errors.Is(err, ErrDeployFalhou) {
		t.Fatalf("esperava ErrDeployFalhou em ProvisionarLauncher")
	}
	if err := PublicarSwarmDireto(pOk, "z", MetadadosPacote{Slug: "s", StackPath: "y"}, cfOk.URL, cfOk.Client(), sshExecFalha); !errors.Is(err, ErrDeployFalhou) {
		t.Fatalf("esperava ErrDeployFalhou em PublicarSwarmDireto")
	}

	// GitHub: sem token, status 500, SHA existente + Put erro
	if _, err := NovoClienteGitHub("", "", "", nil).SincronizarSatelite("r", MetadadosPacote{}, "u"); !errors.Is(err, ErrConfigIncompleta) {
		t.Fatalf("esperava ErrConfigIncompleta no GitHub")
	}
	srvGH500 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/repos/u/r/contents/") && r.Method == http.MethodGet {
			_, _ = w.Write([]byte(`{"sha":"oldsha"}`))
			return
		}
		if r.URL.Path == "/repos/u/r" {
			_, _ = w.Write([]byte(`{"name":"r"}`))
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srvGH500.Close()
	gh := NovoClienteGitHub(srvGH500.URL, "u", "tok", srvGH500.Client())
	if _, err := gh.SincronizarSatelite("r", MetadadosPacote{Slug: "s", Arquivos: map[string][]byte{"a": []byte("1")}}, "https://u"); err == nil {
		t.Fatalf("esperava erro 500 no Put do GitHub")
	}
}

func TestCoberturaRunnerSwarmEProvisionamento(t *testing.T) {
	dir := t.TempDir()
	envArq := filepath.Join(dir, ".env")
	_ = os.WriteFile(envArq, []byte(envExemplo), 0o600)
	zipPath := criarZipTeste(t, dir, "app-py.zip", map[string]string{"Dockerfile": "FROM python:3.12", "docker-stack.yml": "v: 3"})

	cfOk := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"success":true,"result":[]}`)) }))
	defer cfOk.Close()
	httpOK := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
	defer httpOK.Close()

	sshOK := RunnerRemoto{
		EnviarArquivo: func(_, _, _ string) error { return nil },
		Executar:      func(_, _ string) (string, error) { return "ok", nil },
	}
	// Modo Swarm direto + verificarSaudeHTTP real (sem CheckHTTP mock)
	code, err := verificarSaudeHTTP(Deps{}, httpOK.URL)
	if err != nil || code != 200 {
		t.Fatalf("verificarSaudeHTTP real falhou: code=%d err=%v", code, err)
	}
	if _, err := verificarSaudeHTTP(Deps{CheckHTTP: func(string) (int, error) { return 502, nil }}, "http://x"); !errors.Is(err, ErrDeployFalhou) {
		t.Fatalf("esperava ErrDeployFalhou para HTTP 502")
	}

	rec, err := Executar(Config{
		EnvPath:  envArq,
		Perfil:   "PESSOAL",
		Nicho:    "marketing",
		Modo:     ModoSwarm,
		ZipPath:  zipPath,
		DirSaida: dir,
	}, Deps{CloudflareBase: cfOk.URL, HTTPClient: cfOk.Client(), SSH: sshOK, CheckHTTP: func(string) (int, error) { return 200, nil }})
	if err != nil || rec.Modo != ModoSwarm || rec.Status != "sucesso" {
		t.Fatalf("ModoSwarm falhou: err=%v rec=%+v", err, rec)
	}

	// Provisionar Launcher novo + Launcher falso
	srvL := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/auth/login":
			_, _ = w.Write([]byte(`{"ok":true}`))
		case "/api/admin/apps/install-zip":
			_, _ = w.Write([]byte(`{"job":"j1"}`))
		case "/api/admin/deploy-jobs/j1":
			_, _ = w.Write([]byte(`{"status":"done"}`))
		}
	}))
	defer srvL.Close()
	recL, err := Executar(Config{
		EnvPath:       envArq,
		Perfil:        "PESSOAL",
		Nicho:         "marketing",
		Modo:          ModoLauncher,
		CriarLauncher: true,
		LauncherURL:   srvL.URL,
		ZipPath:       zipPath,
		DirSaida:      dir,
	}, Deps{CloudflareBase: cfOk.URL, HTTPClient: srvL.Client(), SSH: sshOK, PollInterval: time.Millisecond, CheckHTTP: func(string) (int, error) { return 200, nil }})
	if err != nil || !recL.LauncherNovo {
		t.Fatalf("ProvisionarLauncher via Executar falhou: err=%v rec=%+v", err, recL)
	}
}
