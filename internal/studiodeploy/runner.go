package studiodeploy

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/kraften"
)

// Config agrupa os parametros do Processo legoloop-studio-deploy.
type Config struct {
	EnvPath       string
	Perfil        string
	Nicho         string
	Modo          ModoDeploy
	ZipPath       string
	EmProducao    string
	DirSaida      string
	RepoSatelite  string
	LauncherURL   string
	Subdominio    string
	CriarLauncher bool
	CriarDNS      bool
	DryRun        bool
	// ExigirAuditoria liga a trava dos três recibos de auditoria. DirAuditoria troca a pasta dos recibos.
	ExigirAuditoria bool
	DirAuditoria    string
	// ExigirCaderno liga a trava do caderno de auditoria (AC-REA-005): o deploy só segue com o caderno do mesmo zip
	// aprovado pelo operador, na mesma pasta de recibos de DirAuditoria.
	ExigirCaderno bool
}

// Deps permite injetar transporte HTTP, SSH e sonda HTTP em testes hermeticos.
type Deps struct {
	HTTPClient     *http.Client
	CloudflareBase string
	GitHubAPIBase  string
	SSH            RunnerRemoto
	CheckHTTP      func(url string) (int, error)
	PollInterval   time.Duration
}

// Executar realiza pre-voo seguro, deploy (Launcher ou Swarm), GitHub satelite e move o pacote.
func Executar(cfg Config, deps Deps) (ReciboDeploy, error) {
	if cfg.Modo == "" {
		cfg.Modo = ModoLauncher
	}
	perfil, err := CarregarPerfilEnv(cfg.EnvPath, cfg.Perfil, cfg.Nicho)
	if err != nil {
		return ReciboDeploy{}, err
	}
	if strings.TrimSpace(cfg.LauncherURL) != "" {
		perfil.LauncherURL = strings.TrimRight(cfg.LauncherURL, "/")
	}
	meta, err := InspecionarEValidarZip(cfg.ZipPath)
	if err != nil {
		return ReciboDeploy{}, err
	}
	sub := cfg.Subdominio
	if strings.TrimSpace(sub) == "" {
		sub = meta.Slug
	}
	urlPublica := fmt.Sprintf("https://%s.%s", sub, perfil.DominioBase)
	rec := ReciboDeploy{
		AppSlug:    meta.Slug,
		Modo:       cfg.Modo,
		Perfil:     perfil.Nome,
		URLPublica: urlPublica,
		OrigemZip:  cfg.ZipPath,
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
	}
	if cfg.DryRun {
		rec.Status = "dry-run"
		return rec, gravarReciboSeguro(cfg.DirSaida, rec)
	}
	if err := exigirAuditorias(cfg, meta.Slug); err != nil {
		return rec, err
	}
	return concluirExecucaoReal(cfg, deps, perfil, meta, rec)
}

func concluirExecucaoReal(cfg Config, deps Deps, perfil PerfilEnv, meta MetadadosPacote, rec ReciboDeploy) (ReciboDeploy, error) {
	ssh := resolverSSH(deps, perfil)
	if err := publicarConformeModo(cfg, deps, perfil, meta, &rec, ssh); err != nil {
		return rec, err
	}
	if strings.TrimSpace(cfg.RepoSatelite) != "" && perfil.GitHubToken != "" {
		gh := NovoClienteGitHub(deps.GitHubAPIBase, perfil.GitHubUser, perfil.GitHubToken, deps.HTTPClient)
		repoURL, err := gh.SincronizarSatelite(cfg.RepoSatelite, meta, rec.URLPublica)
		if err != nil {
			return rec, err
		}
		rec.RepoSatelite = repoURL
	}
	code, err := verificarSaudeHTTP(deps, rec.URLPublica, perfil.VPSHost)
	if err != nil {
		return rec, err
	}
	rec.HTTPCode = code
	if err := moverParaEmProducao(cfg, &rec); err != nil {
		return rec, err
	}
	rec.Status = "sucesso"
	return rec, gravarReciboSeguro(cfg.DirSaida, rec)
}

func publicarConformeModo(cfg Config, deps Deps, perfil PerfilEnv, meta MetadadosPacote, rec *ReciboDeploy, ssh RunnerRemoto) error {
	if cfg.Modo == ModoSwarm {
		return PublicarSwarmDireto(perfil, cfg.ZipPath, meta, deps.CloudflareBase, deps.HTTPClient, ssh)
	}
	if cfg.CriarLauncher {
		if err := ProvisionarLauncher(perfil, cfg.Nicho, deps.CloudflareBase, deps.HTTPClient, ssh); err != nil {
			return err
		}
		rec.LauncherNovo = true
	}
	if cfg.CriarDNS && perfil.CFToken != "" && perfil.CFZoneID != "" {
		fqdn := strings.TrimPrefix(strings.TrimPrefix(rec.URLPublica, "https://"), "http://")
		cf := kraften.NovoCloudflareClient(cfBasePadrao(deps.CloudflareBase), perfil.CFZoneID, perfil.CFToken, deps.HTTPClient)
		if err := cf.EnsureCNAME(fqdn, perfil.CFMasterRecord); err != nil {
			return err
		}
	}
	cli := NovoClienteLauncher(perfil.LauncherURL, perfil.LauncherUser, perfil.LauncherPass, deps.HTTPClient)
	if deps.PollInterval > 0 {
		cli.PollInterval = deps.PollInterval
	}
	return cli.PublicarApp(cfg.ZipPath, meta, rec.URLPublica, cfg.CriarDNS)
}

func cfBasePadrao(base string) string {
	if strings.TrimSpace(base) == "" {
		return "https://api.cloudflare.com/client/v4"
	}
	return base
}

func resolverSSH(deps Deps, perfil PerfilEnv) RunnerRemoto {
	if deps.SSH.Executar != nil && deps.SSH.EnviarArquivo != nil {
		return deps.SSH
	}
	return NovoRunnerSSH(perfil)
}

func verificarSaudeHTTP(deps Deps, urlPublica, vpsHost string) (int, error) {
	chk := deps.CheckHTTP
	if chk == nil {
		chk = func(u string) (int, error) {
			return sondarComSNI(u, vpsHost, deps.PollInterval)
		}
	}
	code, err := chk(urlPublica)
	if err != nil || code < 200 || code >= 400 {
		return code, fmt.Errorf("%w: HTTP %d (%v)", ErrDeployFalhou, code, err)
	}
	return code, nil
}

func sondarComSNI(urlPublica, vpsHost string, espera time.Duration) (int, error) {
	if espera <= 0 {
		espera = 4 * time.Second
	}
	hc := clienteHTTPSComFallbackVPS(vpsHost)
	var ultimoCode int
	var ultimoErr error
	for i := 0; i < 6; i++ {
		resp, err := hc.Get(urlPublica)
		if err == nil {
			ultimoCode = resp.StatusCode
			resp.Body.Close()
			if ultimoCode >= 200 && ultimoCode < 400 {
				return ultimoCode, nil
			}
		} else {
			ultimoErr = err
		}
		time.Sleep(espera)
	}
	return ultimoCode, ultimoErr
}

func clienteHTTPSComFallbackVPS(vpsHost string) *http.Client {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
	}
	if strings.TrimSpace(vpsHost) != "" {
		d := &net.Dialer{Timeout: 8 * time.Second}
		tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
			if conn, err := d.DialContext(ctx, network, addr); err == nil {
				return conn, nil
			}
			_, port, _ := net.SplitHostPort(addr)
			if port == "" {
				port = "443"
			}
			return d.DialContext(ctx, network, net.JoinHostPort(vpsHost, port))
		}
	}
	return &http.Client{Timeout: 10 * time.Second, Transport: tr}
}

func moverParaEmProducao(cfg Config, rec *ReciboDeploy) error {
	if strings.TrimSpace(cfg.EmProducao) == "" {
		return nil
	}
	if err := os.MkdirAll(cfg.EmProducao, 0o755); err != nil {
		return err
	}
	dst := filepath.Join(cfg.EmProducao, filepath.Base(cfg.ZipPath))
	if err := os.Rename(cfg.ZipPath, dst); err != nil {
		return fmt.Errorf("studiodeploy: mover para em-producao: %w", err)
	}
	rec.DestinoZip = dst
	return nil
}

func gravarReciboSeguro(dirSaida string, rec ReciboDeploy) error {
	if strings.TrimSpace(dirSaida) == "" {
		return nil
	}
	if err := os.MkdirAll(dirSaida, 0o755); err != nil {
		return err
	}
	dados, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	alvo := filepath.Join(dirSaida, "DEPLOY_RECEIPT.json")
	tmp := alvo + ".tmp"
	if err := os.WriteFile(tmp, dados, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, alvo)
}
