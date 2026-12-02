package cli

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/studiodeploy"
)

func TestCmdStudioDeployGuiaConferirEDryRun(t *testing.T) {
	dir := t.TempDir()
	envArq := filepath.Join(dir, ".env")
	_ = os.WriteFile(envArq, []byte("CLOUDFLARE_PESSOAL_API_TOKEN=TOK_SECRETO\nCLOUDFLARE_PESSOAL_MASTER_RECORD=vps.hevertonperes.org\nVPS_PESSOAL_HOST=81.17.103.186\n"), 0o600)

	// 1. --guia cloudflare
	var out, errBuf bytes.Buffer
	code := cmdStudioDeploy(context.Background(), []string{"--guia", "cloudflare", "--env", envArq}, Deps{Stdout: &out, Stderr: &errBuf})
	if code != 0 || !strings.Contains(out.String(), "CLOUDFLARE_PESSOAL_API_TOKEN") {
		t.Fatalf("guia falhou: code=%d out=%s err=%s", code, out.String(), errBuf.String())
	}

	// 2. --conferir --json (sem vazar TOK_SECRETO)
	out.Reset()
	code = cmdStudioDeploy(context.Background(), []string{"--conferir", "--env", envArq, "--nicho", "analistas", "--json"}, Deps{Stdout: &out, Stderr: &errBuf})
	if code != 0 || strings.Contains(out.String(), "TOK_SECRETO") || !strings.Contains(out.String(), "laucher-analistas.hevertonperes.org") {
		t.Fatalf("conferir inseguro ou incorreto: code=%d out=%s", code, out.String())
	}

	// 3. --dry-run --json com .zip valido
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for k, v := range map[string]string{"Dockerfile": "FROM scratch", "docker-stack.yml": "version: '3.8'"} {
		w, _ := zw.Create(k)
		_, _ = w.Write([]byte(v))
	}
	_ = zw.Close()
	zipArq := filepath.Join(dir, "studio-sped.zip")
	_ = os.WriteFile(zipArq, buf.Bytes(), 0o600)

	out.Reset()
	code = cmdStudioDeploy(context.Background(), []string{"--env", envArq, "--nicho", "analistas", "--zip", zipArq, "--dry-run", "--json"}, Deps{Stdout: &out, Stderr: &errBuf})
	if code != 0 {
		t.Fatalf("dry-run falhou: code=%d err=%s", code, errBuf.String())
	}
	var rec studiodeploy.ReciboDeploy
	if err := json.Unmarshal(out.Bytes(), &rec); err != nil || rec.URLPublica != "https://studio-sped.hevertonperes.org" {
		t.Fatalf("recibo inesperado: %+v err=%v", rec, err)
	}
}

func TestCmdStudioDeploySemZip(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := cmdStudioDeploy(context.Background(), nil, Deps{Stdout: &out, Stderr: &errBuf}); code != 2 {
		t.Fatalf("esperava exit 2 sem --zip, obteve %d", code)
	}
}

func pacoteParaTrava(t *testing.T) (envArq, zipArq string) {
	t.Helper()
	dir := t.TempDir()
	envArq = filepath.Join(dir, ".env")
	_ = os.WriteFile(envArq, []byte("CLOUDFLARE_PESSOAL_API_TOKEN=TOK\nCLOUDFLARE_PESSOAL_MASTER_RECORD=vps.hevertonperes.org\nVPS_PESSOAL_HOST=81.17.103.186\n"), 0o600)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for k, v := range map[string]string{"Dockerfile": "FROM scratch", "docker-stack.yml": "version: '3.8'"} {
		w, _ := zw.Create(k)
		_, _ = w.Write([]byte(v))
	}
	_ = zw.Close()
	zipArq = filepath.Join(dir, "studio-sped.zip")
	_ = os.WriteFile(zipArq, buf.Bytes(), 0o600)
	return envArq, zipArq
}

// AC-E06.8: o studio-deploy exige os 3 recibos por padrão e sai com 1 sem eles.
func TestCmdStudioDeployExigeAuditoriaPorPadrao(t *testing.T) {
	envArq, zipArq := pacoteParaTrava(t)
	var out, errBuf bytes.Buffer
	code := cmdStudioDeploy(context.Background(), []string{"--env", envArq, "--nicho", "analistas", "--zip", zipArq}, Deps{Stdout: &out, Stderr: &errBuf})
	if code != 1 || !strings.Contains(errBuf.String(), "recibo de auditoria ausente") {
		t.Fatalf("sem recibos: code=%d err=%s", code, errBuf.String())
	}
}

func TestCmdStudioDeployDispensaDeclaradaFicaRegistrada(t *testing.T) {
	envArq, zipArq := pacoteParaTrava(t)
	var out, errBuf bytes.Buffer
	code := cmdStudioDeploy(context.Background(), []string{"--env", envArq, "--nicho", "analistas", "--zip", zipArq, "--dry-run", "--sem-auditoria", "teste hermetico", "--auditoria", t.TempDir()}, Deps{Stdout: &out, Stderr: &errBuf})
	if code != 0 || !strings.Contains(errBuf.String(), "trava de auditoria dispensada: teste hermetico") {
		t.Fatalf("dispensa: code=%d err=%s", code, errBuf.String())
	}
}
