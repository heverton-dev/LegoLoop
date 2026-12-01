package studiodeploy

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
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
	code, err := verificarSaudeHTTP(deps, rec.URLPublica)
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
	cli := NovoClienteLauncher(perfil.LauncherURL, perfil.LauncherUser, perfil.LauncherPass, deps.HTTPClient)
	if deps.PollInterval > 0 {
		cli.PollInterval = deps.PollInterval
	}
	return cli.PublicarApp(cfg.ZipPath, meta, rec.URLPublica, cfg.CriarDNS)
}

func resolverSSH(deps Deps, perfil PerfilEnv) RunnerRemoto {
	if deps.SSH.Executar != nil && deps.SSH.EnviarArquivo != nil {
		return deps.SSH
	}
	return NovoRunnerSSH(perfil)
}

func verificarSaudeHTTP(deps Deps, urlPublica string) (int, error) {
	chk := deps.CheckHTTP
	if chk == nil {
		chk = func(u string) (int, error) {
			hc := &http.Client{Timeout: 10 * time.Second}
			resp, err := hc.Get(u)
			if err != nil {
				return 0, err
			}
			_ = resp.Body.Close()
			return resp.StatusCode, nil
		}
	}
	code, err := chk(urlPublica)
	if err != nil || code < 200 || code >= 400 {
		return code, fmt.Errorf("%w: HTTP %d (%v)", ErrDeployFalhou, code, err)
	}
	return code, nil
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
