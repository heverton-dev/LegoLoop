package studiodeploy

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const envExemplo = `
LAUNCHER_PROJETO_DOMAIN=laucher.vpsconexao.org
COOKIE_PROJETO_DOMAIN=.vpsconexao.org
ADMIN_PROJETO_USER=admin@empresa.com
ADMIN_PROJETO_PASS=SEGREDO_EMPRESA_123
VPS_EMPRESARIAL_HOST=10.0.0.1
VPS_EMPRESARIAL_USER=root
CLOUDFLARE_EMPRESARIAL_API_TOKEN=CF_TOKEN_EMP_SECRETO
CLOUDFLARE_EMPRESARIAL_ZONE_ID=zone_emp
CLOUDFLARE_EMPRESARIAL_MASTER_RECORD=server.vpsconexao.org
GITHUB_EMPRESARIAL_USER=EmpOrg
GITHUB_EMPRESARIAL_ACCESS_TOKEN=ghp_SEGREDO_EMP

#-- PESSOAL
CLOUDFLARE_PESSOAL_API_TOKEN=CF_TOKEN_PESSOAL_SECRETO
CLOUDFLARE_PESSOAL_ZONE_ID=zone_pessoal
CLOUDFLARE_PESSOAL_MASTER_RECORD=vps.hevertonperes.org
LAUCHER_STUDIO_APPS_PESSOAL_EMAIL=pessoal@hevertonperes.org
LAUCHER_STUDIO_APPS_PESSOAL_PASSWORD_MESTRE=SENHA_MESTRE_SECRETA
GITHUB_PESSOAL_USER_01=Heverton-web
GITHUB_PESSOAL_ACCESS_TOKEN_01=ghp_SEGREDO_PESSOAL_01
VPS_PESSOAL_HOST=81.17.103.186
VPS_PESSOAL_PORT=22
VPS_PESSOAL_USER=root
VPS_PESSOAL_SSH_KEY_PATH=/home/user/.ssh/id_ed25519
`

func TestCarregarPerfilEnvZeroVazamento(t *testing.T) {
	dir := t.TempDir()
	arq := filepath.Join(dir, ".env")
	if err := os.WriteFile(arq, []byte(envExemplo), 0o600); err != nil {
		t.Fatalf("gravar .env: %v", err)
	}
	p, err := CarregarPerfilEnv(arq, "PESSOAL", "analistas")
	if err != nil {
		t.Fatalf("CarregarPerfilEnv PESSOAL falhou: %v", err)
	}
	if p.DominioBase != "hevertonperes.org" || p.VPSHost != "81.17.103.186" || p.GitHubUser != "Heverton-web" {
		t.Fatalf("campos publicos incorretos: %+v", p)
	}
	if p.LauncherURL != "https://laucher-analistas.hevertonperes.org" {
		t.Fatalf("LauncherURL inesperada: %q", p.LauncherURL)
	}
	if !p.TemCFToken || !p.TemGitHubToken || !p.TemLauncherPass {
		t.Fatalf("indicadores booleanos deveriam ser true: %+v", p)
	}
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("marshal perfil: %v", err)
	}
	resumo := p.ResumoSeguro()
	for _, segredo := range []string{"CF_TOKEN_PESSOAL_SECRETO", "SENHA_MESTRE_SECRETA", "ghp_SEGREDO_PESSOAL_01", "SEGREDO_EMPRESA_123"} {
		if strings.Contains(string(raw), segredo) || strings.Contains(resumo, segredo) {
			t.Fatalf("segredo %q vazou em JSON ou resumo", segredo)
		}
	}

	emp, err := CarregarPerfilEnv(arq, "EMPRESARIAL", "")
	if err != nil || emp.DominioBase != "vpsconexao.org" || emp.GitHubUser != "EmpOrg" {
		t.Fatalf("perfil EMPRESARIAL inesperado: %+v err=%v", emp, err)
	}
	if _, err := CarregarPerfilEnv(filepath.Join(dir, "nao_existe"), "PESSOAL", ""); !errors.Is(err, ErrConfigIncompleta) {
		t.Fatalf("esperava ErrConfigIncompleta para ausente, obteve: %v", err)
	}
}

func TestGerarGuiaEdicaoPorProvedor(t *testing.T) {
	caminho := `C:\projeto\.env`
	casos := map[ProvedorGuia]string{
		GuiaCloudflare: "CLOUDFLARE_PESSOAL_API_TOKEN",
		GuiaGitHub:     "GITHUB_PESSOAL_ACCESS_TOKEN_01",
		GuiaVPS:        "VPS_PESSOAL_HOST",
		GuiaLauncher:   "LAUCHER_STUDIO_APPS_PESSOAL_EMAIL",
		GuiaTudo:       "CLOUDFLARE_PESSOAL_ZONE_ID",
	}
	for prov, chave := range casos {
		txt, err := GerarGuiaEdicao(prov, caminho)
		if err != nil {
			t.Fatalf("guia %s falhou: %v", prov, err)
		}
		if !strings.Contains(txt, chave) || !strings.Contains(txt, caminho) || !strings.Contains(strings.ToLower(txt), "chat") {
			t.Fatalf("guia %s incompleto: %s", prov, txt)
		}
	}
	if _, err := GerarGuiaEdicao(ProvedorGuia("desconhecido"), caminho); !errors.Is(err, ErrConfigIncompleta) {
		t.Fatalf("esperava ErrConfigIncompleta para provedor invalido")
	}
}
