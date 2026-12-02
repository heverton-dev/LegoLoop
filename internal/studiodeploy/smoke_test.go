package studiodeploy

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type sshGravador struct {
	comandos []string
	saida    string
	err      error
}

func (g *sshGravador) runner() RunnerRemoto {
	return RunnerRemoto{
		Executar: func(destino, comando string) (string, error) {
			g.comandos = append(g.comandos, destino+" "+comando)
			return g.saida, g.err
		},
		EnviarArquivo: func(string, string, string) error { return nil },
	}
}

func servidorTLS(t *testing.T, h http.HandlerFunc) (*httptest.Server, string) {
	t.Helper()
	srv := httptest.NewTLSServer(h)
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	return srv, u.Hostname()
}

func rotaTraefik(host string) string {
	return `{"traefik.enable":"true","traefik.http.routers.agenda.rule":"Host(` + "`" + host + "`" + `)"}`
}

func configSmoke(t *testing.T, srv *httptest.Server) ConfigSmoke {
	t.Helper()
	return ConfigSmoke{Slug: "agenda", URL: srv.URL + "/", Servico: "agenda_agenda", DirSaida: t.TempDir()}
}

func statusDoCheck(r ReciboSmoke, id string) string {
	for _, c := range r.Checks {
		if c.ID == id {
			return c.Status
		}
	}
	return "ausente"
}

// AC-E06.10: HTTPS 200 sem redirecionamento, certificado com 7 dias ou mais e rota Traefik ativa.
func TestSmokeAprovaComHTTPS200CertificadoERota(t *testing.T) {
	srv, host := servidorTLS(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) })
	ssh := &sshGravador{saida: rotaTraefik(host)}
	cfg := configSmoke(t, srv)
	rec, err := Smoke(context.Background(), cfg, DepsSmoke{HTTP: srv.Client(), SSH: ssh.runner(), Destino: "root@vps"})
	if err != nil || rec.Status != StatusSmokeAprovado {
		t.Fatalf("rec=%+v err=%v", rec, err)
	}
	for _, id := range []string{"https-200", "tls-validade", "rota-traefik"} {
		if statusDoCheck(rec, id) != "aprovado" {
			t.Fatalf("check %s: %+v", id, rec.Checks)
		}
	}
	raw, errLer := os.ReadFile(filepath.Join(cfg.DirSaida, "SMOKE_RECEIPT.json"))
	if errLer != nil {
		t.Fatal(errLer)
	}
	var lido ReciboSmoke
	if err := json.Unmarshal(raw, &lido); err != nil || lido.Status != StatusSmokeAprovado || lido.Slug != "agenda" {
		t.Fatalf("recibo gravado: %s %v", raw, err)
	}
	if len(ssh.comandos) != 1 || !strings.Contains(ssh.comandos[0], "docker service inspect agenda_agenda") {
		t.Fatalf("comando ssh: %v", ssh.comandos)
	}
}

func TestSmokeReprovaRedirecionamentoEStatusDiferenteDe200(t *testing.T) {
	casos := map[string]func(http.ResponseWriter, *http.Request){
		"redirecionamento": func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/outra", http.StatusFound) },
		"status 503":       func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(503) },
	}
	for nome, h := range casos {
		srv, host := servidorTLS(t, h)
		rec, err := Smoke(context.Background(), configSmoke(t, srv), DepsSmoke{HTTP: srv.Client(), SSH: (&sshGravador{saida: rotaTraefik(host)}).runner(), Destino: "root@vps"})
		if !errors.Is(err, ErrSmokeReprovado) || rec.Status != StatusSmokeReprovado || statusDoCheck(rec, "https-200") != "reprovado" {
			t.Fatalf("%s: rec=%+v err=%v", nome, rec, err)
		}
	}
}

func TestSmokeReprovaHTTPSemTLS(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) }))
	t.Cleanup(srv.Close)
	cfg := ConfigSmoke{Slug: "agenda", URL: srv.URL + "/", Servico: "agenda_agenda", DirSaida: t.TempDir()}
	rec, err := Smoke(context.Background(), cfg, DepsSmoke{HTTP: srv.Client(), SSH: (&sshGravador{saida: rotaTraefik("127.0.0.1")}).runner(), Destino: "root@vps"})
	if !errors.Is(err, ErrSmokeReprovado) || statusDoCheck(rec, "https-200") != "reprovado" || statusDoCheck(rec, "tls-validade") != "reprovado" {
		t.Fatalf("http puro deve reprovar: %+v %v", rec, err)
	}
}

func TestSmokeReprovaCertificadoComMenosDeSeteDias(t *testing.T) {
	srv, host := servidorTLS(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) })
	vencimento := srv.Certificate().NotAfter
	cfg := configSmoke(t, srv)
	cfg.Agora = func() time.Time { return vencimento.Add(-3 * 24 * time.Hour) }
	rec, err := Smoke(context.Background(), cfg, DepsSmoke{HTTP: srv.Client(), SSH: (&sshGravador{saida: rotaTraefik(host)}).runner(), Destino: "root@vps"})
	if !errors.Is(err, ErrSmokeReprovado) || statusDoCheck(rec, "tls-validade") != "reprovado" || statusDoCheck(rec, "https-200") != "aprovado" {
		t.Fatalf("3 dias de validade: %+v %v", rec, err)
	}
	cfg.Agora = func() time.Time { return vencimento.Add(-8 * 24 * time.Hour) }
	if rec, err := Smoke(context.Background(), cfg, DepsSmoke{HTTP: srv.Client(), SSH: (&sshGravador{saida: rotaTraefik(host)}).runner(), Destino: "root@vps"}); err != nil || rec.Status != StatusSmokeAprovado {
		t.Fatalf("8 dias de validade: %+v %v", rec, err)
	}
}

func TestSmokeRotaTraefikReprovaSemHostLiteralOuSemEnable(t *testing.T) {
	srv, host := servidorTLS(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) })
	ruins := map[string]string{
		"sem enable":    `{"traefik.http.routers.a.rule":"Host(` + "`" + host + "`" + `)"}`,
		"outro host":    rotaTraefik("outro.exemplo.com"),
		"regex":         `{"traefik.enable":"true","traefik.http.routers.a.rule":"HostRegexp(` + "`" + `.+` + "`" + `)"}`,
		"json quebrado": "nao e json",
		"vazio":         "",
	}
	for nome, saida := range ruins {
		rec, err := Smoke(context.Background(), configSmoke(t, srv), DepsSmoke{HTTP: srv.Client(), SSH: (&sshGravador{saida: saida}).runner(), Destino: "root@vps"})
		if !errors.Is(err, ErrSmokeReprovado) || statusDoCheck(rec, "rota-traefik") != "reprovado" {
			t.Fatalf("%s: %+v %v", nome, rec, err)
		}
	}
	erroSSH := &sshGravador{err: errors.New("ssh caiu")}
	rec, err := Smoke(context.Background(), configSmoke(t, srv), DepsSmoke{HTTP: srv.Client(), SSH: erroSSH.runner(), Destino: "root@vps"})
	if !errors.Is(err, ErrSmokeReprovado) || !strings.Contains(detalheDoCheck(rec, "rota-traefik"), "ssh caiu") {
		t.Fatalf("erro de ssh: %+v %v", rec, err)
	}
}

func detalheDoCheck(r ReciboSmoke, id string) string {
	for _, c := range r.Checks {
		if c.ID == id {
			return c.Detalhe
		}
	}
	return ""
}

func TestSmokeRecusaEntradaInvalida(t *testing.T) {
	base := ConfigSmoke{Slug: "agenda", URL: "https://agenda.exemplo.com/", Servico: "agenda_agenda", DirSaida: t.TempDir()}
	invalidos := map[string]func(*ConfigSmoke){
		"slug":      func(c *ConfigSmoke) { c.Slug = "../x" },
		"serviço":   func(c *ConfigSmoke) { c.Servico = "a; rm -rf /" },
		"url":       func(c *ConfigSmoke) { c.URL = "::" },
		"url vazia": func(c *ConfigSmoke) { c.URL = "" },
	}
	for nome, mut := range invalidos {
		cfg := base
		mut(&cfg)
		if _, err := Smoke(context.Background(), cfg, DepsSmoke{SSH: (&sshGravador{}).runner(), Destino: "root@vps"}); !errors.Is(err, ErrSmokeEntrada) {
			t.Fatalf("%s: %v", nome, err)
		}
	}
}

// AC-E06.10: --dry-run lista as ações sem executar nada.
func TestSmokeDryRunListaAcoesSemExecutar(t *testing.T) {
	ssh := &sshGravador{}
	cfg := ConfigSmoke{Slug: "agenda", URL: "https://agenda.exemplo.com/", Servico: "agenda_agenda", DirSaida: t.TempDir(), DryRun: true}
	rec, err := Smoke(context.Background(), cfg, DepsSmoke{SSH: ssh.runner(), Destino: "root@vps"})
	if err != nil || rec.Status != StatusSmokeDryRun || len(rec.Acoes) != 3 {
		t.Fatalf("dry-run: %+v %v", rec, err)
	}
	if len(ssh.comandos) != 0 {
		t.Fatalf("dry-run não executa: %v", ssh.comandos)
	}
	if _, err := os.Stat(filepath.Join(cfg.DirSaida, "SMOKE_RECEIPT.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("dry-run não grava recibo: %v", err)
	}
}

func TestSmokePastaDeSaidaImpossivelDevolveErro(t *testing.T) {
	srv, host := servidorTLS(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) })
	arq := filepath.Join(t.TempDir(), "arquivo")
	_ = os.WriteFile(arq, []byte("x"), 0o600)
	cfg := configSmoke(t, srv)
	cfg.DirSaida = filepath.Join(arq, "sub")
	if _, err := Smoke(context.Background(), cfg, DepsSmoke{HTTP: srv.Client(), SSH: (&sshGravador{saida: rotaTraefik(host)}).runner(), Destino: "root@vps"}); err == nil || errors.Is(err, ErrSmokeReprovado) {
		t.Fatalf("erro de gravação: %v", err)
	}
}

// AC-E06.10: toda chamada ssh/scp usa os 4 parâmetros de AC-PROC-003 e timeout.
func TestArgsBaseSSHTrazOsQuatroParametrosDeProcesso(t *testing.T) {
	for _, scp := range []bool{false, true} {
		args := strings.Join(argsBaseSSH(PerfilEnv{}, scp), " ")
		for _, quer := range []string{"BatchMode=yes", "ConnectTimeout=8", "ServerAliveInterval=5", "ServerAliveCountMax=2"} {
			if !strings.Contains(args, quer) {
				t.Fatalf("scp=%v falta %s em %s", scp, quer, args)
			}
		}
	}
	if prazoComandoRemoto() <= 0 || prazoComandoRemoto() > 10*time.Minute {
		t.Fatalf("prazo do ssh: %v", prazoComandoRemoto())
	}
}
