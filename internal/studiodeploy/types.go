package studiodeploy

import "errors"

var (
	// ErrConfigIncompleta indica .env ausente, perfil invalido ou variaveis faltantes.
	ErrConfigIncompleta = errors.New("studiodeploy: configuracao incompleta no .env")
	// ErrPacoteInvalido indica pacote .zip ausente, com Zip Slip ou sem Dockerfile/YAML.
	ErrPacoteInvalido = errors.New("studiodeploy: pacote zip invalido ou sem Dockerfile e stack YAML")
	// ErrAutenticacaoFalhou indica recusa no login por cookie do Launcher.
	ErrAutenticacaoFalhou = errors.New("studiodeploy: falha ao autenticar no Launcher")
	// ErrDeployFalhou indica erro na publicacao, no Swarm ou nos gates binarios.
	ErrDeployFalhou = errors.New("studiodeploy: falha na publicacao ou nos gates")
)

// ModoDeploy define se a publicacao vai pelo Launcher ou via Swarm direto.
type ModoDeploy string

const (
	ModoLauncher ModoDeploy = "launcher"
	ModoSwarm    ModoDeploy = "swarm"
)

// ProvedorGuia identifica o topico de instrucao passo a passo para edicao manual do .env.
type ProvedorGuia string

const (
	GuiaCloudflare ProvedorGuia = "cloudflare"
	GuiaGitHub     ProvedorGuia = "github"
	GuiaVPS        ProvedorGuia = "vps"
	GuiaLauncher   ProvedorGuia = "launcher"
	GuiaTudo       ProvedorGuia = "tudo"
)

// PerfilEnv agrupa configuracoes lidas do .env sem serializar segredos em JSON.
type PerfilEnv struct {
	Nome            string `json:"perfil"`
	DominioBase     string `json:"dominio_base"`
	LauncherURL     string `json:"launcher_url"`
	LauncherUser    string `json:"launcher_user"`
	LauncherPass    string `json:"-"`
	CFToken         string `json:"-"`
	CFZoneID        string `json:"cf_zone_id"`
	CFMasterRecord  string `json:"cf_master_record"`
	GitHubUser      string `json:"github_user"`
	GitHubToken     string `json:"-"`
	VPSHost         string `json:"vps_host"`
	VPSPort         string `json:"vps_port"`
	VPSUser         string `json:"vps_user"`
	VPSSSHKeyPath   string `json:"vps_ssh_key_path"`
	SSOSecret       string `json:"-"`
	TraefikNetwork  string `json:"traefik_network"`
	CertResolver    string `json:"cert_resolver"`
	TemLauncherPass bool   `json:"tem_launcher_pass"`
	TemCFToken      bool   `json:"tem_cf_token"`
	TemGitHubToken  bool   `json:"tem_github_token"`
	TemSSOSecret    bool   `json:"tem_sso_secret"`
}

// MetadadosPacote concentra o que foi extraido do pacote .zip antes do deploy.
type MetadadosPacote struct {
	Slug           string
	Nome           string
	Tagline        string
	Cor            string
	DockerfilePath string
	StackPath      string
	EnvExample     string
	Arquivos       map[string][]byte
}

// ReciboDeploy registra a prova final sem incluir tokens, senhas ou chaves.
type ReciboDeploy struct {
	AppSlug      string     `json:"app_slug"`
	Modo         ModoDeploy `json:"modo"`
	Perfil       string     `json:"perfil"`
	URLPublica   string     `json:"url_publica"`
	RepoSatelite string     `json:"repo_satelite,omitempty"`
	OrigemZip    string     `json:"origem_zip"`
	DestinoZip   string     `json:"destino_zip,omitempty"`
	LauncherNovo bool       `json:"launcher_novo,omitempty"`
	HTTPCode     int        `json:"http_code"`
	Status       string     `json:"status"`
	Timestamp    string     `json:"timestamp"`
}
