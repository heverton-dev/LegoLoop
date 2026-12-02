package studiodeploy

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/studioaudit"
)

// cenarioDeploy monta o .env, o zip do app sped e uma pasta de auditorias vazia.
func cenarioDeploy(t *testing.T) (Config, string) {
	t.Helper()
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	if err := os.WriteFile(envPath, []byte(envExemplo), 0o600); err != nil {
		t.Fatal(err)
	}
	paraDeploy := filepath.Join(dir, "pacotes", "para-deploy")
	if err := os.MkdirAll(paraDeploy, 0o755); err != nil {
		t.Fatal(err)
	}
	zip := criarZipTeste(t, paraDeploy, "studio-sped.zip", map[string]string{
		"Dockerfile": "FROM golang:1.24\n", "docker-stack.yml": "version: '3.8'\n", "web/index.html": "<title>Studio SPED • Fiscal</title>",
	})
	aud := filepath.Join(dir, "auditoria")
	return Config{EnvPath: envPath, Perfil: "PESSOAL", Nicho: "analistas", Modo: ModoSwarm, ZipPath: zip, DirSaida: dir, ExigirAuditoria: true, DirAuditoria: aud}, aud
}

func gravarRecibos(t *testing.T, dir, slug, sha string) {
	t.Helper()
	for _, tp := range studioaudit.Tipos() {
		r, err := studioaudit.NovoRecibo(tp, slug, sha, []studioaudit.Check{{ID: "c", Status: studioaudit.StatusAprovado}}, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		if err := studioaudit.GravarRecibo(dir, r); err != nil {
			t.Fatal(err)
		}
	}
}

// sshQueConta registra qualquer toque na VPS e encerra o deploy com um erro conhecido.
func sshQueConta(t *testing.T, chamadas *int) Deps {
	t.Helper()
	cf := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"success":true,"result":[]}`)) }))
	t.Cleanup(cf.Close)
	return Deps{CloudflareBase: cf.URL, HTTPClient: cf.Client(), SSH: RunnerRemoto{
		Executar:      func(string, string) (string, error) { *chamadas++; return "", errors.New("vps tocada") },
		EnviarArquivo: func(string, string, string) error { *chamadas++; return errors.New("vps tocada") },
	}}
}

// AC-E06.8: sem os 3 recibos aprovados, o deploy não toca a VPS.
func TestDeployRecusaSemRecibosENaoTocaAVPS(t *testing.T) {
	cfg, _ := cenarioDeploy(t)
	var toques int
	if _, err := Executar(cfg, sshQueConta(t, &toques)); !errors.Is(err, studioaudit.ErrAuditoriaAusente) || toques != 0 {
		t.Fatalf("sem recibos: %v toques=%d", err, toques)
	}
}

func TestDeployRecusaReciboReprovado(t *testing.T) {
	cfg, aud := cenarioDeploy(t)
	sha, err := studioaudit.SHA256Arquivo(cfg.ZipPath)
	if err != nil {
		t.Fatal(err)
	}
	gravarRecibos(t, aud, "sped", sha)
	r, _ := studioaudit.NovoRecibo(studioaudit.TipoCiber, "sped", sha, []studioaudit.Check{{ID: "govulncheck", Status: studioaudit.StatusReprovado, Detalhe: "GO-1"}}, time.Now())
	if err := studioaudit.GravarRecibo(aud, r); err != nil {
		t.Fatal(err)
	}
	var toques int
	if _, err := Executar(cfg, sshQueConta(t, &toques)); !errors.Is(err, studioaudit.ErrAuditoriaAusente) || toques != 0 {
		t.Fatalf("reprovado: %v toques=%d", err, toques)
	}
}

func TestDeployRecusaReciboDeOutroZip(t *testing.T) {
	cfg, aud := cenarioDeploy(t)
	gravarRecibos(t, aud, "sped", "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc")
	var toques int
	if _, err := Executar(cfg, sshQueConta(t, &toques)); !errors.Is(err, studioaudit.ErrAuditoriaDesatualizada) || toques != 0 {
		t.Fatalf("zip diferente: %v toques=%d", err, toques)
	}
}

func TestDeploySegueComOsTresRecibosDoMesmoZip(t *testing.T) {
	cfg, aud := cenarioDeploy(t)
	sha, err := studioaudit.SHA256Arquivo(cfg.ZipPath)
	if err != nil {
		t.Fatal(err)
	}
	gravarRecibos(t, aud, "sped", sha)
	var toques int
	_, err = Executar(cfg, sshQueConta(t, &toques))
	if errors.Is(err, studioaudit.ErrAuditoriaAusente) || errors.Is(err, studioaudit.ErrAuditoriaDesatualizada) || toques == 0 {
		t.Fatalf("com os recibos o deploy segue até a VPS: %v toques=%d", err, toques)
	}
}

func TestDeployUsaAPastaPadraoDeAuditoriaEAceitaDispensaDeclarada(t *testing.T) {
	cfg, _ := cenarioDeploy(t)
	cfg.DirAuditoria = ""
	var toques int
	err := func() error { _, e := Executar(cfg, sshQueConta(t, &toques)); return e }()
	if !errors.Is(err, studioaudit.ErrAuditoriaAusente) || toques != 0 {
		t.Fatalf("pasta padrão vazia: %v", err)
	}
	gravarRecibos(t, filepath.Join(filepath.Dir(cfg.ZipPath), "auditoria", "sped"), "sped", mustSHA(t, cfg.ZipPath))
	if _, err := Executar(cfg, sshQueConta(t, &toques)); errors.Is(err, studioaudit.ErrAuditoriaAusente) || toques == 0 {
		t.Fatalf("recibos na pasta padrão: %v", err)
	}
	sem, _ := cenarioDeploy(t)
	sem.ExigirAuditoria = false
	toques = 0
	if _, err := Executar(sem, sshQueConta(t, &toques)); errors.Is(err, studioaudit.ErrAuditoriaAusente) || toques == 0 {
		t.Fatalf("sem a exigência o Processo antigo segue: %v", err)
	}
}

func mustSHA(t *testing.T, caminho string) string {
	t.Helper()
	soma, err := studioaudit.SHA256Arquivo(caminho)
	if err != nil {
		t.Fatal(err)
	}
	return soma
}

func TestDryRunNaoExigeAuditoriaPoisNaoTocaAVPS(t *testing.T) {
	cfg, _ := cenarioDeploy(t)
	cfg.DryRun = true
	rec, err := Executar(cfg, Deps{})
	if err != nil || rec.Status != "dry-run" {
		t.Fatalf("dry-run: %+v %v", rec, err)
	}
}
