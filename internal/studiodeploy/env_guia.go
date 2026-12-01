package studiodeploy

import (
	"fmt"
	"os"
	"strings"
)

// CarregarPerfilEnv le o arquivo .env local e extrai configuracoes sem expor segredos.
func CarregarPerfilEnv(caminhoEnv, perfil, nicho string) (PerfilEnv, error) {
	dados, err := os.ReadFile(caminhoEnv)
	if err != nil {
		return PerfilEnv{}, fmt.Errorf("%w: ler .env %q: %v", ErrConfigIncompleta, caminhoEnv, err)
	}
	vars := parsearEnvKV(string(dados))
	nome := strings.ToUpper(strings.TrimSpace(perfil))
	if nome == "" {
		nome = "PESSOAL"
	}
	if nome != "PESSOAL" && nome != "EMPRESARIAL" {
		return PerfilEnv{}, fmt.Errorf("%w: perfil %q desconhecido", ErrConfigIncompleta, perfil)
	}
	p := montarPerfilBase(vars, nome, nicho)
	p.TemLauncherPass = p.LauncherPass != ""
	p.TemCFToken = p.CFToken != ""
	p.TemGitHubToken = p.GitHubToken != ""
	p.TemSSOSecret = p.SSOSecret != ""
	return p, nil
}

func parsearEnvKV(texto string) map[string]string {
	out := make(map[string]string)
	for _, linha := range strings.Split(strings.ReplaceAll(texto, "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(linha)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		idx := strings.IndexByte(t, '=')
		if idx <= 0 {
			continue
		}
		chave := strings.TrimSpace(t[:idx])
		val := strings.TrimSpace(t[idx+1:])
		if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
			val = val[1 : len(val)-1]
		}
		out[chave] = val
	}
	return out
}

func montarPerfilBase(vars map[string]string, nome, nicho string) PerfilEnv {
	if nome == "EMPRESARIAL" {
		return montarPerfilEmpresarial(vars)
	}
	master := primeiro(vars, "CLOUDFLARE_PESSOAL_MASTER_RECORD", "vps.hevertonperes.org")
	dom := extrairDominioBase(master, vars["COOKIE_PESSOAL_DOMAIN"])
	sub := "laucher"
	if s := strings.ToLower(strings.TrimSpace(nicho)); s != "" {
		sub = "laucher-" + strings.ReplaceAll(s, " ", "-")
	}
	url := fmt.Sprintf("https://%s.%s", sub, dom)
	if u := strings.TrimSpace(vars["LAUNCHER_PESSOAL_DOMAIN"]); u != "" && nicho == "" {
		url = "https://" + strings.TrimPrefix(u, "https://")
	}
	return PerfilEnv{
		Nome:           "PESSOAL",
		DominioBase:    dom,
		LauncherURL:    url,
		LauncherUser:   primeiro(vars, "LAUCHER_STUDIO_APPS_PESSOAL_EMAIL", vars["ADMIN_PROJETO_USER"]),
		LauncherPass:   primeiro(vars, "LAUCHER_STUDIO_APPS_PESSOAL_PASSWORD_MESTRE", vars["ADMIN_PROJETO_PASS"]),
		CFToken:        vars["CLOUDFLARE_PESSOAL_API_TOKEN"],
		CFZoneID:       vars["CLOUDFLARE_PESSOAL_ZONE_ID"],
		CFMasterRecord: master,
		GitHubUser:     primeiro(vars, "GITHUB_PESSOAL_USER_01", vars["GITHUB_PESSOAL_USER_02"]),
		GitHubToken:    primeiro(vars, "GITHUB_PESSOAL_ACCESS_TOKEN_01", vars["GITHUB_PESSOAL_ACCESS_TOKEN_02"]),
		VPSHost:        vars["VPS_PESSOAL_HOST"],
		VPSPort:        primeiro(vars, "VPS_PESSOAL_PORT", "22"),
		VPSUser:        primeiro(vars, "VPS_PESSOAL_USER", "root"),
		VPSSSHKeyPath:  vars["VPS_PESSOAL_SSH_KEY_PATH"],
		SSOSecret:      vars["KF_SSO_SECRET"],
		TraefikNetwork: primeiro(vars, "TRAEFIK_PESSOAL_NETWORK", "network_conexao"),
		CertResolver:   primeiro(vars, "TRAEFIK_PESSOAL_CERTRESOLVER", "letsencryptresolver"),
	}
}

func montarPerfilEmpresarial(vars map[string]string) PerfilEnv {
	master := primeiro(vars, "CLOUDFLARE_EMPRESARIAL_MASTER_RECORD", "server.vpsconexao.org")
	dom := extrairDominioBase(master, vars["COOKIE_PROJETO_DOMAIN"])
	launcherDom := primeiro(vars, "LAUNCHER_PROJETO_DOMAIN", "laucher."+dom)
	return PerfilEnv{
		Nome:           "EMPRESARIAL",
		DominioBase:    dom,
		LauncherURL:    "https://" + strings.TrimPrefix(launcherDom, "https://"),
		LauncherUser:   vars["ADMIN_PROJETO_USER"],
		LauncherPass:   vars["ADMIN_PROJETO_PASS"],
		CFToken:        vars["CLOUDFLARE_EMPRESARIAL_API_TOKEN"],
		CFZoneID:       vars["CLOUDFLARE_EMPRESARIAL_ZONE_ID"],
		CFMasterRecord: master,
		GitHubUser:     vars["GITHUB_EMPRESARIAL_USER"],
		GitHubToken:    vars["GITHUB_EMPRESARIAL_ACCESS_TOKEN"],
		VPSHost:        vars["VPS_EMPRESARIAL_HOST"],
		VPSPort:        primeiro(vars, "VPS_EMPRESARIAL_PORT", "22"),
		VPSUser:        primeiro(vars, "VPS_EMPRESARIAL_USER", "root"),
		SSOSecret:      vars["KF_SSO_SECRET"],
		TraefikNetwork: primeiro(vars, "TRAEFIK_EMPRESARIAL_NETWORK", "network_conexao"),
		CertResolver:   primeiro(vars, "TRAEFIK_EMPRESARIAL_CERTRESOLVER", "letsencryptresolver"),
	}
}

func extrairDominioBase(master, cookieDomain string) string {
	c := strings.TrimPrefix(strings.TrimSpace(cookieDomain), ".")
	if c != "" {
		return c
	}
	if i := strings.IndexByte(master, '.'); i >= 0 && i+1 < len(master) {
		return master[i+1:]
	}
	return master
}

func primeiro(vars map[string]string, chave, padrao string) string {
	if v := strings.TrimSpace(vars[chave]); v != "" {
		return v
	}
	return padrao
}

// ResumoSeguro devolve o estado mascarado do perfil sem jamais expor senhas ou tokens.
func (p PerfilEnv) ResumoSeguro() string {
	return fmt.Sprintf(
		"Perfil: %s | Dominio: %s | Launcher: %s | VPS: %s@%s:%s | GitHub: %s | TokenCF=%v | TokenGitHub=%v | SenhaLauncher=%v",
		p.Nome, p.DominioBase, p.LauncherURL, p.VPSUser, p.VPSHost, p.VPSPort, p.GitHubUser,
		p.TemCFToken, p.TemGitHubToken, p.TemLauncherPass,
	)
}

// GerarGuiaEdicao entrega o manual passo a passo para editar segredos no .env com seguranca.
func GerarGuiaEdicao(prov ProvedorGuia, caminhoEnv string) (string, error) {
	aviso := fmt.Sprintf("SEGURANCA: Nunca cole chaves ou senhas no chat.\nEdite localmente o arquivo: %s\n\n", caminhoEnv)
	switch prov {
	case GuiaCloudflare:
		return aviso + guiaCloudflare(), nil
	case GuiaGitHub:
		return aviso + guiaGitHub(), nil
	case GuiaVPS:
		return aviso + guiaVPS(), nil
	case GuiaLauncher:
		return aviso + guiaLauncher(), nil
	case GuiaTudo:
		return aviso + guiaCloudflare() + "\n" + guiaGitHub() + "\n" + guiaVPS() + "\n" + guiaLauncher(), nil
	default:
		return "", fmt.Errorf("%w: provedor de guia %q invalido", ErrConfigIncompleta, prov)
	}
}

func guiaCloudflare() string {
	return "[CLOUDFLARE]\n1. Acesse dash.cloudflare.com -> Perfil -> API Tokens -> Create Token (Edit zone DNS).\n2. Copie o Zone ID na pagina Overview do dominio.\n3. Salve no .env:\n   CLOUDFLARE_PESSOAL_API_TOKEN=...\n   CLOUDFLARE_PESSOAL_ZONE_ID=...\n   CLOUDFLARE_PESSOAL_MASTER_RECORD=vps.seu-dominio.org\n"
}

func guiaGitHub() string {
	return "[GITHUB]\n1. Acesse github.com -> Settings -> Developer settings -> Personal access tokens -> Fine-grained ou Classic (escopo repo).\n2. Salve no .env:\n   GITHUB_PESSOAL_USER_01=seu-usuario\n   GITHUB_PESSOAL_ACCESS_TOKEN_01=...\n"
}

func guiaVPS() string {
	return "[VPS SWARM]\n1. Pegue o IPv4 da VPS no painel do provedor e a chave privada SSH local.\n2. Salve no .env:\n   VPS_PESSOAL_HOST=0.0.0.0\n   VPS_PESSOAL_PORT=22\n   VPS_PESSOAL_USER=root\n   VPS_PESSOAL_SSH_KEY_PATH=C:/Users/.../.ssh/sua_chave\n"
}

func guiaLauncher() string {
	return "[LAUNCHER]\n1. Defina o e-mail superadmin, senha e segredo SSO no .env:\n   LAUCHER_STUDIO_APPS_PESSOAL_EMAIL=...\n   LAUCHER_STUDIO_APPS_PESSOAL_PASSWORD_MESTRE=...\n   KF_SSO_SECRET=...\n"
}
