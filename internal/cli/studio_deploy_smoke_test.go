package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/studiodeploy"
)

func sshFalsoCLI(saida string, comandos *[]string) studiodeploy.RunnerRemoto {
	return studiodeploy.RunnerRemoto{
		Executar: func(destino, comando string) (string, error) {
			*comandos = append(*comandos, comando)
			return saida, nil
		},
		EnviarArquivo: func(string, string, string) error { return nil },
	}
}

// AC-E06.10: studio-deploy smoke grava SMOKE_RECEIPT.json e sai 0 com os três checks aprovados.
func TestStudioDeploySmokeAprovaEGravaORecibo(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) }))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	var cmds []string
	deps := &studiodeploy.DepsSmoke{HTTP: srv.Client(), Destino: "root@vps",
		SSH: sshFalsoCLI(`{"traefik.enable":"true","traefik.http.routers.a.rule":"Host(`+"`"+u.Hostname()+"`"+`)"}`, &cmds)}
	saida := t.TempDir()
	var out, errBuf bytes.Buffer
	args := []string{"smoke", "--slug", "agenda", "--url", srv.URL + "/", "--saida", saida, "--json"}
	if code := cmdStudioDeploy(context.Background(), args, Deps{Stdout: &out, Stderr: &errBuf, DeploySmoke: deps}); code != 0 {
		t.Fatalf("code=%d %s %s", code, out.String(), errBuf.String())
	}
	var rec studiodeploy.ReciboSmoke
	if err := json.Unmarshal(out.Bytes(), &rec); err != nil || rec.Status != "aprovado" || rec.Servico != "agenda_agenda" {
		t.Fatalf("saída: %s %v", out.String(), err)
	}
	if _, err := os.Stat(filepath.Join(saida, "SMOKE_RECEIPT.json")); err != nil {
		t.Fatal(err)
	}
	if len(cmds) != 1 || !strings.Contains(cmds[0], "docker service inspect agenda_agenda") {
		t.Fatalf("ssh: %v", cmds)
	}
}

func TestStudioDeploySmokeReprovadoSaiComUmEIndicaOReverter(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(503) }))
	defer srv.Close()
	var cmds []string
	deps := &studiodeploy.DepsSmoke{HTTP: srv.Client(), Destino: "root@vps", SSH: sshFalsoCLI("{}", &cmds)}
	var out, errBuf bytes.Buffer
	args := []string{"smoke", "--slug", "agenda", "--url", srv.URL + "/", "--servico", "agenda_web"}
	if code := cmdStudioDeploy(context.Background(), args, Deps{Stdout: &out, Stderr: &errBuf, DeploySmoke: deps}); code != 1 {
		t.Fatalf("code=%d %s", code, errBuf.String())
	}
	if !strings.Contains(errBuf.String(), "studio-deploy reverter") {
		t.Fatalf("deve sugerir o reverter: %q", errBuf.String())
	}
}

func TestStudioDeploySmokeDryRunNaoPrecisaDoEnv(t *testing.T) {
	var out, errBuf bytes.Buffer
	args := []string{"smoke", "--slug", "agenda", "--url", "https://agenda.exemplo.com/", "--dry-run", "--env", filepath.Join(t.TempDir(), "nao-existe.env")}
	if code := cmdStudioDeploy(context.Background(), args, Deps{Stdout: &out, Stderr: &errBuf}); code != 0 {
		t.Fatalf("code=%d %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "docker service inspect agenda_agenda") || !strings.Contains(out.String(), "GET https://agenda.exemplo.com/") {
		t.Fatalf("dry-run deve listar as ações: %q", out.String())
	}
}

// AC-E06.11: studio-deploy reverter faz o rollback, devolve o zip e grava status revertido.
func TestStudioDeployReverterFazRollbackEMoveOZip(t *testing.T) {
	raiz := t.TempDir()
	em, para := filepath.Join(raiz, "em-producao"), filepath.Join(raiz, "para-deploy")
	_ = os.MkdirAll(em, 0o755)
	_ = os.WriteFile(filepath.Join(em, "agenda.zip"), []byte("zip"), 0o600)
	var cmds []string
	deps := &studiodeploy.DepsSmoke{Destino: "root@vps", SSH: sshFalsoCLI("", &cmds)}
	var out, errBuf bytes.Buffer
	args := []string{"reverter", "--slug", "agenda", "--zip", "agenda.zip", "--em-producao", em, "--para-deploy", para, "--saida", raiz}
	if code := cmdStudioDeploy(context.Background(), args, Deps{Stdout: &out, Stderr: &errBuf, DeploySmoke: deps}); code != 0 {
		t.Fatalf("code=%d %s", code, errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(para, "agenda.zip")); err != nil {
		t.Fatalf("zip deve voltar: %v", err)
	}
	raw, _ := os.ReadFile(filepath.Join(raiz, "SMOKE_RECEIPT.json"))
	if !strings.Contains(string(raw), `"status": "revertido"`) || len(cmds) != 1 || cmds[0] != "docker service rollback agenda_agenda" {
		t.Fatalf("recibo=%s cmds=%v", raw, cmds)
	}
}

func TestStudioDeployReverterDryRunListaAsAcoes(t *testing.T) {
	raiz := t.TempDir()
	em := filepath.Join(raiz, "em-producao")
	_ = os.MkdirAll(em, 0o755)
	_ = os.WriteFile(filepath.Join(em, "agenda.zip"), []byte("zip"), 0o600)
	var out, errBuf bytes.Buffer
	args := []string{"reverter", "--slug", "agenda", "--zip", "agenda.zip", "--em-producao", em, "--para-deploy", filepath.Join(raiz, "para-deploy"), "--dry-run"}
	if code := cmdStudioDeploy(context.Background(), args, Deps{Stdout: &out, Stderr: &errBuf}); code != 0 {
		t.Fatalf("code=%d %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "docker service rollback agenda_agenda") || !strings.Contains(out.String(), "mover") {
		t.Fatalf("ações: %q", out.String())
	}
	if _, err := os.Stat(filepath.Join(em, "agenda.zip")); err != nil {
		t.Fatalf("dry-run não move: %v", err)
	}
}

func TestStudioDeploySubcomandosRecusamEntradaEEnvAusente(t *testing.T) {
	casos := [][]string{
		{"smoke"},
		{"smoke", "--slug", "agenda"},
		{"smoke", "--slug", "agenda", "--url", "https://a.exemplo.com/", "--env", filepath.Join(t.TempDir(), "falta.env")},
		{"reverter", "--slug", "agenda"},
		{"reverter", "--slug", "agenda", "--zip", "a.zip", "--em-producao", "x", "--para-deploy", "y", "--env", filepath.Join(t.TempDir(), "falta.env")},
		{"smoke", "--nao-existe"},
	}
	for _, args := range casos {
		var out, errBuf bytes.Buffer
		if code := cmdStudioDeploy(context.Background(), args, Deps{Stdout: &out, Stderr: &errBuf}); code == 0 || errBuf.Len() == 0 {
			t.Fatalf("%v deve falhar com mensagem: code=%d", args, code)
		}
	}
}

func TestUsoStudioDeployCitaSmokeEReverter(t *testing.T) {
	for _, quer := range []string{"studio-deploy smoke", "studio-deploy reverter"} {
		if !strings.Contains(usoStudioDeploy, quer) {
			t.Fatalf("o uso deve citar %s", quer)
		}
	}
}
