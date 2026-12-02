package studioapps_test

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/chatperfil"
	"github.com/heverton-dev/LegoLoop/internal/cli"
	"github.com/heverton-dev/LegoLoop/internal/studiodeploy"
)

// Valores sentinela injetados nas bordas (AC-NF.1): nenhum pode aparecer em arquivo nem em saída.
func sentinelas() []string {
	return []string{"SENTINELA_SENHA_91c3", "SENTINELA_TOKEN_77aa", "SENTINELA_COOKIE_5be2", "SENTINELA_CHAVE_c0de"}
}

func exigirLimpo(t *testing.T, origem, texto string) {
	t.Helper()
	for _, s := range sentinelas() {
		if strings.Contains(texto, s) {
			t.Fatalf("%s vazou o sentinela %s", origem, s)
		}
	}
}

func varrerPasta(t *testing.T, raiz string) int {
	t.Helper()
	arquivos := 0
	err := filepath.WalkDir(raiz, func(caminho string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		raw, errLer := os.ReadFile(caminho)
		if errLer != nil {
			return errLer
		}
		exigirLimpo(t, caminho, string(raw))
		arquivos++
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return arquivos
}

// AC-NF.1: URL de chat com credencial na query ou no userinfo não vira perfil.
func TestVarreduraURLDeChatComCredencialERecusada(t *testing.T) {
	s := sentinelas()
	for _, raw := range []string{
		"https://chat.exemplo.com/c?token=" + s[1],
		"https://chat.exemplo.com/c?access_token=" + s[1],
		"https://chat.exemplo.com/c?API_KEY=" + s[3],
		"https://chat.exemplo.com/c?x=1&password=" + s[0],
		"https://chat.exemplo.com/c?session=" + s[2],
		"https://usuario:" + s[0] + "@chat.exemplo.com/c",
	} {
		if err := chatperfil.ValidarURL(raw); !errors.Is(err, chatperfil.ErrURLInsegura) {
			t.Fatalf("%q deve ser recusada: %v", raw, err)
		}
	}
	if err := chatperfil.ValidarURL("https://chat.exemplo.com/c?model=gpt"); err != nil {
		t.Fatalf("query sem credencial segue valendo: %v", err)
	}
}

// AC-NF.1: o recibo do smoke não guarda token, senha nem cookie vindos da URL ou da resposta.
func TestVarreduraReciboDoSmokeNaoGuardaCredencial(t *testing.T) {
	s := sentinelas()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "sid", Value: s[2]})
		w.Header().Set("X-Token", s[1])
		w.WriteHeader(200)
	}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	ssh := studiodeploy.RunnerRemoto{
		Executar: func(string, string) (string, error) {
			return `{"traefik.enable":"true","traefik.http.routers.a.rule":"Host(` + "`" + u.Hostname() + "`" + `)"}`, nil
		},
		EnviarArquivo: func(string, string, string) error { return nil },
	}
	saida := t.TempDir()
	cfg := studiodeploy.ConfigSmoke{Slug: "agenda", URL: srv.URL + "/?token=" + s[1] + "&key=" + s[3] + "#" + s[2], Servico: "agenda_agenda", DirSaida: saida}
	rec, err := studiodeploy.Smoke(context.Background(), cfg, studiodeploy.DepsSmoke{HTTP: srv.Client(), SSH: ssh, Destino: "root@vps"})
	if err != nil || rec.Status != studiodeploy.StatusSmokeAprovado {
		t.Fatalf("smoke: %+v %v", rec, err)
	}
	if n := varrerPasta(t, saida); n != 1 {
		t.Fatalf("esperava 1 arquivo varrido, achei %d", n)
	}

	cfg.URL = "https://usuario:" + s[0] + "@" + u.Host + "/"
	cfg.DirSaida = t.TempDir()
	if _, err := studiodeploy.Smoke(context.Background(), cfg, studiodeploy.DepsSmoke{HTTP: srv.Client(), SSH: ssh, Destino: "root@vps"}); !errors.Is(err, studiodeploy.ErrSmokeEntrada) {
		t.Fatalf("URL com senha deve ser recusada: %v", err)
	}
	if n := varrerPasta(t, cfg.DirSaida); n != 0 {
		t.Fatalf("URL recusada não grava arquivo: %d", n)
	}
}

// AC-NF.1: o resumo do .env no stdout e no stderr não mostra segredo.
func TestVarreduraConferirEnvNaoMostraSegredo(t *testing.T) {
	s := sentinelas()
	env := filepath.Join(t.TempDir(), ".env")
	conteudo := "CLOUDFLARE_PESSOAL_API_TOKEN=" + s[1] + "\nLAUCHER_STUDIO_APPS_PESSOAL_PASSWORD_MESTRE=" + s[0] + "\nGITHUB_PESSOAL_ACCESS_TOKEN_01=" + s[1] + "\nKF_SSO_SECRET=" + s[3] + "\nVPS_PESSOAL_HOST=vps.exemplo.com\n"
	if err := os.WriteFile(env, []byte(conteudo), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"studio-deploy", "--conferir", "--json", "--env", env},
		{"studio-deploy", "--conferir", "--env", env},
		{"studio-deploy", "--guia", "tudo", "--env", env},
	} {
		var out, errBuf bytes.Buffer
		code := cli.Run(context.Background(), args, cli.Deps{Stdout: &out, Stderr: &errBuf})
		exigirLimpo(t, strings.Join(args, " ")+" stdout", out.String())
		exigirLimpo(t, strings.Join(args, " ")+" stderr", errBuf.String())
		if code != 0 {
			t.Fatalf("%v: code=%d %s", args, code, errBuf.String())
		}
	}
}
