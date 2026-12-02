package studiodeploy

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/kraften"
)

// RunnerRemoto abstrai comandos SSH e envio SCP para a VPS Swarm.
type RunnerRemoto struct {
	Executar      func(destinoSSH, comando string) (string, error)
	EnviarArquivo func(destinoSSH, local, remoto string) error
}

// NovoRunnerSSH cria o runner padrao usando ssh e scp do sistema.
func NovoRunnerSSH(p PerfilEnv) RunnerRemoto {
	return RunnerRemoto{
		Executar: func(destino, comando string) (string, error) {
			args := argsBaseSSH(p, false)
			args = append(args, destino, comando)
			ctx, cancel := context.WithTimeout(context.Background(), prazoComandoRemoto())
			defer cancel()
			out, err := exec.CommandContext(ctx, "ssh", args...).CombinedOutput()
			return string(out), err
		},
		EnviarArquivo: func(destino, local, remoto string) error {
			args := argsBaseSSH(p, true)
			args = append(args, local, destino+":"+remoto)
			ctx, cancel := context.WithTimeout(context.Background(), prazoComandoRemoto())
			defer cancel()
			out, err := exec.CommandContext(ctx, "scp", args...).CombinedOutput()
			if err != nil {
				return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
			}
			return nil
		},
	}
}

func argsBaseSSH(p PerfilEnv, ehSCP bool) []string {
	var args []string
	if strings.TrimSpace(p.VPSSSHKeyPath) != "" {
		args = append(args, "-i", p.VPSSSHKeyPath)
	}
	if strings.TrimSpace(p.VPSPort) != "" {
		flagPorta := "-p"
		if ehSCP {
			flagPorta = "-P"
		}
		args = append(args, flagPorta, p.VPSPort)
	}
	return append(args, "-o", "BatchMode=yes", "-o", "ConnectTimeout=8", "-o", "ServerAliveInterval=5", "-o", "ServerAliveCountMax=2", "-o", "StrictHostKeyChecking=accept-new")
}

// prazoComandoRemoto limita cada chamada ssh ou scp: nenhuma chamada fica esperando sem fim.
func prazoComandoRemoto() time.Duration { return 5 * time.Minute }

// ProvisionarLauncher garante o CNAME e sobe um servico Launcher novo na VPS Swarm.
func ProvisionarLauncher(p PerfilEnv, nicho, cfBase string, hc *http.Client, ssh RunnerRemoto) error {
	if p.CFToken == "" || p.CFZoneID == "" || p.VPSHost == "" || p.LauncherPass == "" {
		return fmt.Errorf("%w: faltam credenciais CF, VPS ou Launcher no .env", ErrConfigIncompleta)
	}
	slugNicho := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(nicho), " ", "-"))
	fqdn := strings.TrimPrefix(strings.TrimPrefix(p.LauncherURL, "https://"), "http://")
	cf := kraften.NovoCloudflareClient(cfBasePadrao(cfBase), p.CFZoneID, p.CFToken, hc)
	if err := cf.EnsureCNAME(fqdn, p.CFMasterRecord); err != nil {
		return err
	}
	yaml := montarStackLauncherYAML(p, slugNicho, fqdn)
	tmpDir, err := os.MkdirTemp("", "sd-launcher-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)
	arqLocal := filepath.Join(tmpDir, "launcher-stack.yml")
	if err := os.WriteFile(arqLocal, []byte(yaml), 0o600); err != nil {
		return err
	}
	destino := p.VPSUser + "@" + p.VPSHost
	remoto := fmt.Sprintf("/tmp/launcher-%s-stack.yml", slugNicho)
	if err := ssh.EnviarArquivo(destino, arqLocal, remoto); err != nil {
		return err
	}
	cmd := fmt.Sprintf("docker stack deploy -c %s launcher_%s", remoto, strings.ReplaceAll(slugNicho, "-", "_"))
	if out, err := ssh.Executar(destino, cmd); err != nil {
		return fmt.Errorf("%w: %s", ErrDeployFalhou, strings.TrimSpace(out))
	}
	return nil
}

const tmplStackLauncherYAML = `version: "3.8"
services:
  %s:
    image: studio-launcher:latest
    environment:
      - PORT=8080
      - DATA_DIR=/data
      - TZ=America/Sao_Paulo
      - LAUNCHER_DOMAIN=%s
      - LAUNCHER_PROJETO_DOMAIN=%s
      - COOKIE_DOMAIN=.%s
      - COOKIE_PROJETO_DOMAIN=.%s
      - ADMIN_USER=%s
      - ADMIN_PASS=%s
      - ADMIN_PROJETO_USER=%s
      - ADMIN_PROJETO_PASS=%s
      - KF_SSO_SECRET=%s
    volumes:
      - %s:/data
      - /var/run/docker.sock:/var/run/docker.sock
    networks:
      - %s
    deploy:
      mode: replicated
      replicas: 1
      placement:
        constraints:
          - node.role == manager
      labels:
        - "traefik.enable=true"
        - "traefik.http.routers.%s.rule=Host(%s)"
        - "traefik.http.routers.%s.entrypoints=websecure"
        - "traefik.http.routers.%s.tls=true"
        - "traefik.http.routers.%s.tls.certresolver=%s"
        - "traefik.http.services.%s.loadbalancer.server.port=8080"
        - "traefik.docker.network=%s"
volumes:
  %s:
networks:
  %s:
    external: true
`

func montarStackLauncherYAML(p PerfilEnv, nicho, fqdn string) string {
	svc := "launcher-" + nicho
	vol := "launcher_" + strings.ReplaceAll(nicho, "-", "_") + "_data"
	return fmt.Sprintf(tmplStackLauncherYAML,
		svc, fqdn, fqdn, p.DominioBase, p.DominioBase, p.LauncherUser, p.LauncherPass,
		p.LauncherUser, p.LauncherPass, p.SSOSecret, vol, p.TraefikNetwork,
		svc, "`"+fqdn+"`", svc, svc, svc, p.CertResolver, svc, p.TraefikNetwork, vol, p.TraefikNetwork)
}

// PublicarSwarmDireto sobe qualquer aplicacao com Dockerfile e stack YAML direto na VPS.
func PublicarSwarmDireto(p PerfilEnv, zipPath string, meta MetadadosPacote, cfBase string, hc *http.Client, ssh RunnerRemoto) error {
	if p.VPSHost == "" {
		return fmt.Errorf("%w: VPS_HOST ausente no .env", ErrConfigIncompleta)
	}
	if p.CFToken != "" && p.CFZoneID != "" && p.DominioBase != "" {
		cf := kraften.NovoCloudflareClient(cfBasePadrao(cfBase), p.CFZoneID, p.CFToken, hc)
		if err := cf.EnsureCNAME(meta.Slug+"."+p.DominioBase, p.CFMasterRecord); err != nil {
			return err
		}
	}
	destino := p.VPSUser + "@" + p.VPSHost
	remZip := fmt.Sprintf("/tmp/%s.zip", meta.Slug)
	if err := ssh.EnviarArquivo(destino, zipPath, remZip); err != nil {
		return err
	}
	remDir := fmt.Sprintf("/tmp/sd-%s", meta.Slug)
	cmd := fmt.Sprintf("mkdir -p %s && (command -v unzip >/dev/null && unzip -o %s -d %s || busybox unzip -o %s -d %s) && cd %s && docker build -t %s:latest . && docker stack deploy -c %s %s",
		remDir, remZip, remDir, remZip, remDir, remDir, meta.Slug, meta.StackPath, meta.Slug)
	if out, err := ssh.Executar(destino, cmd); err != nil {
		return fmt.Errorf("%w: %s", ErrDeployFalhou, strings.TrimSpace(out))
	}
	return nil
}
