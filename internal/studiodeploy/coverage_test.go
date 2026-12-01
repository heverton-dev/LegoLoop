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
	code, err := verificarSaudeHTTP(Deps{PollInterval: time.Millisecond}, httpOK.URL, "")
	if err != nil || code != 200 {
		t.Fatalf("verificarSaudeHTTP real falhou: code=%d err=%v", code, err)
	}
	if _, err := verificarSaudeHTTP(Deps{CheckHTTP: func(string) (int, error) { return 502, nil }}, "http://x", ""); !errors.Is(err, ErrDeployFalhou) {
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

func TestCoberturaFinalAcima95(t *testing.T) {
	dir := t.TempDir()
	envAspas := filepath.Join(dir, "aspas.env")
	_ = os.WriteFile(envAspas, []byte("# comentario\nVPS_PESSOAL_HOST=\"81.17.103.186\"\nVPS_PESSOAL_USER='root'\n"), 0o600)
	p, err := CarregarPerfilEnv(envAspas, "PESSOAL", "")
	if err != nil || p.VPSHost != "81.17.103.186" || p.VPSUser != "root" {
		t.Fatalf("parse aspas falhou: %+v err=%v", p, err)
	}

	// Erros em Executar: env invalido, zip invalido, github erro, health erro, emProducao arquivo, dirSaida arquivo
	if _, err := Executar(Config{EnvPath: filepath.Join(dir, "falta")}, Deps{}); err == nil {
		t.Fatalf("esperava erro com env ausente")
	}
	if _, err := Executar(Config{EnvPath: envAspas, ZipPath: filepath.Join(dir, "falta.zip")}, Deps{}); err == nil {
		t.Fatalf("esperava erro com zip ausente")
	}

	// Runner: conclui deploy mas falha GitHub, Health, moverParaEmProducao e gravarReciboSeguro
	envCompleto := filepath.Join(dir, "ok.env")
	_ = os.WriteFile(envCompleto, []byte(envExemplo), 0o600)
	zipOk := criarZipTeste(t, dir, "app.zip", map[string]string{"Dockerfile": "FROM scratch", "docker-stack.yml": "v: 3"})
	arqBloqueio := filepath.Join(dir, "eh_arquivo")
	_ = os.WriteFile(arqBloqueio, []byte("x"), 0o600)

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

	// Erro no GitHub satelite
	if _, err := Executar(Config{
		EnvPath: envCompleto, ZipPath: zipOk, LauncherURL: srvL.URL, RepoSatelite: "sat",
	}, Deps{HTTPClient: srvL.Client(), GitHubAPIBase: "http://127.0.0.1:1", PollInterval: time.Millisecond}); err == nil {
		t.Fatalf("esperava erro quando GitHub satelite falha")
	}
	// Erro no CheckHTTP
	if _, err := Executar(Config{
		EnvPath: envCompleto, ZipPath: zipOk, LauncherURL: srvL.URL,
	}, Deps{HTTPClient: srvL.Client(), PollInterval: time.Millisecond, CheckHTTP: func(string) (int, error) { return 500, nil }}); err == nil {
		t.Fatalf("esperava erro quando CheckHTTP retorna 500")
	}
	// Erro moverParaEmProducao (EmProducao aponta para arquivo regular)
	if _, err := Executar(Config{
		EnvPath: envCompleto, ZipPath: zipOk, LauncherURL: srvL.URL, EmProducao: arqBloqueio,
	}, Deps{HTTPClient: srvL.Client(), PollInterval: time.Millisecond, CheckHTTP: func(string) (int, error) { return 200, nil }}); err == nil {
		t.Fatalf("esperava erro ao mover para arquivo regular")
	}
	// Erro gravarReciboSeguro (DirSaida aponta para arquivo regular)
	if _, err := Executar(Config{
		EnvPath: envCompleto, ZipPath: zipOk, DirSaida: arqBloqueio, DryRun: true,
	}, Deps{}); err == nil {
		t.Fatalf("esperava erro ao gravar recibo em arquivo regular")
	}

	// GitHub garantirRepositorio status 500 e Create 422
	srvGH500 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/repos/u/r" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusUnprocessableEntity)
	}))
	defer srvGH500.Close()
	if err := NovoClienteGitHub(srvGH500.URL, "u", "t", srvGH500.Client()).garantirRepositorio("r"); err == nil {
		t.Fatalf("esperava erro 500 em garantirRepositorio")
	}

	srvGH422 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/repos/u/r" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusUnprocessableEntity)
	}))
	defer srvGH422.Close()
	if err := NovoClienteGitHub(srvGH422.URL, "u", "t", srvGH422.Client()).garantirRepositorio("r"); err == nil {
		t.Fatalf("esperava erro 422 ao criar repo")
	}

	// Launcher aguardarJob erro de conexao
	if err := NovoClienteLauncher("http://127.0.0.1:1", "a", "b", nil).aguardarJob("j1", time.Second); err == nil {
		t.Fatalf("esperava erro de conexao em aguardarJob")
	}

	// NovoRunnerSSH contra porta fechada local (127.0.0.1:1)
	sshLocal := NovoRunnerSSH(PerfilEnv{VPSHost: "127.0.0.1", VPSPort: "1", VPSUser: "u"})
	_, _ = sshLocal.Executar("u@127.0.0.1", "echo ok")
	_ = sshLocal.EnviarArquivo("u@127.0.0.1", envAspas, "/tmp/x")
}

func TestCoberturaExtraAcima95(t *testing.T) {
	p := PerfilEnv{VPSHost: "1.2.3.4", VPSPort: "22", VPSUser: "root", CFToken: "t", CFZoneID: "z", CFMasterRecord: "v.x", LauncherPass: "p", LauncherURL: "https://l.x", DominioBase: "x"}
	cf500 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) }))
	defer cf500.Close()

	sshOK := RunnerRemoto{
		EnviarArquivo: func(_, _, _ string) error { return nil },
		Executar:      func(_, _ string) (string, error) { return "ok", nil },
	}
	if err := ProvisionarLauncher(p, "mkt", cf500.URL, cf500.Client(), sshOK); err == nil {
		t.Fatalf("esperava erro CNAME em ProvisionarLauncher")
	}
	if err := PublicarSwarmDireto(p, "z", MetadadosPacote{Slug: "s"}, cf500.URL, cf500.Client(), sshOK); err == nil {
		t.Fatalf("esperava erro CNAME em PublicarSwarmDireto")
	}
	pSemCF := PerfilEnv{VPSHost: "1.2.3.4", VPSUser: "root"}
	sshErrSCP := RunnerRemoto{
		EnviarArquivo: func(_, _, _ string) error { return errors.New("scp") },
		Executar:      func(_, _ string) (string, error) { return "", nil },
	}
	if err := PublicarSwarmDireto(pSemCF, "z", MetadadosPacote{Slug: "s"}, "", nil, sshErrSCP); err == nil {
		t.Fatalf("esperava erro SCP em PublicarSwarmDireto")
	}

	// GitHub: atualizarIndice erro no README + buscarSHA erro de rede
	srvGHReadmeErr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut && strings.HasSuffix(r.URL.Path, "README.md") {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if r.Method == http.MethodPut {
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"content":{"sha":"1"}}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srvGHReadmeErr.Close()
	gh := NovoClienteGitHub(srvGHReadmeErr.URL, "u", "t", srvGHReadmeErr.Client())
	if err := gh.atualizarIndice("r", MetadadosPacote{Slug: "s", Nome: "S"}, "https://u"); err == nil {
		t.Fatalf("esperava erro em README.md")
	}
	if sha := NovoClienteGitHub("http://127.0.0.1:1", "u", "t", nil).buscarSHA("r", "x"); sha != "" {
		t.Fatalf("esperava sha vazio em erro de rede")
	}

	// Launcher PublicarApp erro upload de rede
	srvLogin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/auth/login" {
			_, _ = w.Write([]byte(`{"ok":true}`))
			return
		}
		hj, ok := w.(http.Hijacker)
		if ok {
			c, _, _ := hj.Hijack()
			_ = c.Close()
		}
	}))
	defer srvLogin.Close()
	dir := t.TempDir()
	zipOk := criarZipTeste(t, dir, "z.zip", map[string]string{"Dockerfile": "FROM scratch", "docker-stack.yml": "v: 3"})
	meta, _ := InspecionarEValidarZip(zipOk)
	if err := NovoClienteLauncher(srvLogin.URL, "a", "b", srvLogin.Client()).PublicarApp(zipOk, meta, "https://u", false); err == nil {
		t.Fatalf("esperava erro de conexao no upload")
	}
}

func TestCobertura95Porcento(t *testing.T) {
	dir := t.TempDir()
	envArq := filepath.Join(dir, "ok.env")
	_ = os.WriteFile(envArq, []byte(envExemplo), 0o600)
	zipOk := criarZipTeste(t, dir, "z.zip", map[string]string{"Dockerfile": "FROM scratch", "docker-stack.yml": "v: 3"})

	// Falha em CriarLauncher dentro de Executar
	cf500 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) }))
	defer cf500.Close()
	if _, err := Executar(Config{EnvPath: envArq, CriarLauncher: true, Nicho: "mkt", ZipPath: zipOk}, Deps{CloudflareBase: cf500.URL, HTTPClient: cf500.Client()}); err == nil {
		t.Fatalf("esperava erro em CriarLauncher")
	}

	// SincronizarSatelite falhando em atualizarIndice (apps/index.json retorna 500)
	srvGHIdx := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/repos/u/r":
			_, _ = w.Write([]byte(`{"name":"r"}`))
		case r.Method == http.MethodPut && strings.Contains(r.URL.Path, "index.json"):
			w.WriteHeader(http.StatusInternalServerError)
		case r.Method == http.MethodPut:
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"content":{"sha":"1"}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srvGHIdx.Close()
	gh := NovoClienteGitHub(srvGHIdx.URL, "u", "t", srvGHIdx.Client())
	if _, err := gh.SincronizarSatelite("r", MetadadosPacote{Slug: "s", Arquivos: map[string][]byte{"a": []byte("1")}}, "https://u"); err == nil {
		t.Fatalf("esperava erro em atualizarIndice")
	}
}

func TestCoberturaAguardarJobJSONInvalido(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("{invalido"))
	}))
	defer srv.Close()
	if err := NovoClienteLauncher(srv.URL, "a", "b", srv.Client()).aguardarJob("j1", time.Second); err == nil {
		t.Fatalf("esperava erro de JSON invalido em aguardarJob")
	}
}
