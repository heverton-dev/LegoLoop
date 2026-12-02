package studiodeploy

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// SchemaSmoke é a versão do SMOKE_RECEIPT.json.
const SchemaSmoke = "smoke_receipt.v1"

// Status do recibo de smoke.
const (
	StatusSmokeAprovado  = "aprovado"
	StatusSmokeReprovado = "reprovado"
	StatusSmokeRevertido = "revertido"
	StatusSmokeDryRun    = "dry-run"
)

var (
	// ErrSmokeReprovado indica que um check do smoke test falhou (o recibo fica gravado).
	ErrSmokeReprovado = errors.New("studiodeploy: smoke test reprovado")
	// ErrSmokeEntrada indica entrada inválida no smoke ou no reverter.
	ErrSmokeEntrada = errors.New("studiodeploy: entrada invalida no smoke")
	// ErrReverterFalhou indica falha no docker service rollback ou ao mover o zip.
	ErrReverterFalhou = errors.New("studiodeploy: reverter falhou")
)

// ChecagemSmoke é o resultado de uma verificação do smoke test.
type ChecagemSmoke struct {
	ID      string `json:"id"`
	Status  string `json:"status"`
	Detalhe string `json:"detalhe,omitempty"`
}

// ReciboSmoke é o SMOKE_RECEIPT.json: checks do smoke, ações do dry-run ou o resultado do reverter.
type ReciboSmoke struct {
	SchemaVersion string          `json:"schema_version"`
	Slug          string          `json:"slug"`
	URL           string          `json:"url,omitempty"`
	Servico       string          `json:"servico"`
	Status        string          `json:"status"`
	Checks        []ChecagemSmoke `json:"checks,omitempty"`
	Acoes         []string        `json:"acoes,omitempty"`
	CriadoEm      string          `json:"criado_em"`
}

// ConfigSmoke agrupa os parâmetros do smoke test pós-deploy.
type ConfigSmoke struct {
	Slug, URL, Servico, DirSaida string
	MinDiasCert                  int
	DryRun                       bool
	Agora                        func() time.Time
}

// DepsSmoke injeta o cliente HTTP e o SSH. Destino é usuario@host da VPS.
type DepsSmoke struct {
	HTTP    *http.Client
	SSH     RunnerRemoto
	Destino string
}

// DepsSmokeReais monta o SSH real (usuario@host do .env) para o smoke e o reverter.
func DepsSmokeReais(envPath, perfil, nicho string) (DepsSmoke, error) {
	p, err := CarregarPerfilEnv(envPath, perfil, nicho)
	if err != nil {
		return DepsSmoke{}, err
	}
	if strings.TrimSpace(p.VPSHost) == "" {
		return DepsSmoke{}, fmt.Errorf("%w: host da VPS ausente no .env", ErrConfigIncompleta)
	}
	return DepsSmoke{SSH: NovoRunnerSSH(p), Destino: p.VPSUser + "@" + p.VPSHost}, nil
}

func validarSlugEServico(slug, servico string) error {
	if !regexp.MustCompile(`^[a-z]+$`).MatchString(slug) {
		return fmt.Errorf("%w: slug %q deve ser uma palavra de a a z", ErrSmokeEntrada, slug)
	}
	if !regexp.MustCompile(`^[a-z0-9_-]+$`).MatchString(servico) {
		return fmt.Errorf("%w: serviço %q com caractere proibido", ErrSmokeEntrada, servico)
	}
	return nil
}

func agoraDe(f func() time.Time) time.Time {
	if f == nil {
		return time.Now().UTC()
	}
	return f().UTC()
}

// Smoke confere GET / em HTTPS com 200 sem redirecionamento, o certificado e a rota Traefik ativa.
func Smoke(ctx context.Context, cfg ConfigSmoke, deps DepsSmoke) (ReciboSmoke, error) {
	if err := validarSlugEServico(cfg.Slug, cfg.Servico); err != nil {
		return ReciboSmoke{}, err
	}
	u, err := url.Parse(cfg.URL)
	if err != nil || u.Host == "" {
		return ReciboSmoke{}, fmt.Errorf("%w: URL inválida", ErrSmokeEntrada)
	}
	if u.User != nil {
		return ReciboSmoke{}, fmt.Errorf("%w: a URL não pode trazer usuário nem senha", ErrSmokeEntrada)
	}
	agora := agoraDe(cfg.Agora)
	rec := ReciboSmoke{SchemaVersion: SchemaSmoke, Slug: cfg.Slug, URL: urlSemSegredo(u), Servico: cfg.Servico, CriadoEm: agora.Format(time.RFC3339)}
	dias := max(cfg.MinDiasCert, 7)
	if cfg.DryRun {
		rec.Status = StatusSmokeDryRun
		rec.Acoes = acoesSmoke(cfg, deps, u, dias)
		return rec, nil
	}
	https, tlsCheck := checarHTTPS(ctx, deps.HTTP, cfg.URL, agora, dias)
	rec.Checks = []ChecagemSmoke{https, tlsCheck, checarRotaTraefik(deps, cfg.Servico, u.Hostname())}
	rec.Status = StatusSmokeAprovado
	for _, c := range rec.Checks {
		if c.Status == StatusSmokeReprovado {
			rec.Status = StatusSmokeReprovado
		}
	}
	if err := gravarReciboSmoke(cfg.DirSaida, rec); err != nil {
		return rec, err
	}
	if rec.Status == StatusSmokeReprovado {
		return rec, ErrSmokeReprovado
	}
	return rec, nil
}

// urlSemSegredo devolve esquema, host e caminho. Query e fragmento nunca entram no recibo.
func urlSemSegredo(u *url.URL) string {
	limpa := url.URL{Scheme: u.Scheme, Host: u.Host, Path: u.Path}
	return limpa.String()
}

func acoesSmoke(cfg ConfigSmoke, deps DepsSmoke, u *url.URL, dias int) []string {
	return []string{
		fmt.Sprintf("GET %s em HTTPS: exigir 200 sem redirecionamento", urlSemSegredo(u)),
		fmt.Sprintf("ler o certificado TLS de %s: exigir ao menos %d dias de validade", u.Hostname(), dias),
		fmt.Sprintf("ssh %s: %s", deps.Destino, comandoInspecionar(cfg.Servico)),
	}
}

func comandoInspecionar(servico string) string {
	return "docker service inspect " + servico + " --format '{{json .Spec.Labels}}'"
}

type respostaHTTPS struct {
	codigo   int
	location string
	certs    []*x509.Certificate
}

func pedirHTTPS(ctx context.Context, base *http.Client, alvo string) (respostaHTTPS, error) {
	cli := http.Client{Timeout: 15 * time.Second}
	if base != nil {
		cli = *base
	}
	cli.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, alvo, nil)
	if err != nil {
		return respostaHTTPS{}, err
	}
	resp, err := cli.Do(req)
	if err != nil {
		return respostaHTTPS{}, err
	}
	out := respostaHTTPS{codigo: resp.StatusCode, location: resp.Header.Get("Location")}
	if resp.TLS != nil {
		out.certs = resp.TLS.PeerCertificates
	}
	return out, resp.Body.Close()
}

func checarHTTPS(ctx context.Context, cli *http.Client, alvo string, agora time.Time, dias int) (ChecagemSmoke, ChecagemSmoke) {
	const idHTTPS, idTLS = "https-200", "tls-validade"
	reprova := func(id, det string) ChecagemSmoke {
		return ChecagemSmoke{ID: id, Status: StatusSmokeReprovado, Detalhe: det}
	}
	if !strings.HasPrefix(alvo, "https://") {
		det := "a URL não usa HTTPS"
		return reprova(idHTTPS, det), reprova(idTLS, det)
	}
	r, err := pedirHTTPS(ctx, cli, alvo)
	if err != nil {
		det := "GET falhou: " + err.Error()
		return reprova(idHTTPS, det), reprova(idTLS, det)
	}
	https := ChecagemSmoke{ID: idHTTPS, Status: StatusSmokeAprovado, Detalhe: "GET / devolveu 200 sem redirecionamento"}
	if r.codigo != http.StatusOK {
		https = reprova(idHTTPS, fmt.Sprintf("GET / devolveu %d (location %q), esperado 200 sem redirecionamento", r.codigo, r.location))
	}
	return https, checarCertificado(r.certs, agora, dias)
}

func checarCertificado(certs []*x509.Certificate, agora time.Time, dias int) ChecagemSmoke {
	const id = "tls-validade"
	if len(certs) == 0 {
		return ChecagemSmoke{ID: id, Status: StatusSmokeReprovado, Detalhe: "a resposta não trouxe certificado TLS"}
	}
	restante := certs[0].NotAfter.Sub(agora)
	if restante < time.Duration(dias)*24*time.Hour {
		return ChecagemSmoke{ID: id, Status: StatusSmokeReprovado, Detalhe: fmt.Sprintf("certificado vence em %d dias, mínimo %d", int(restante.Hours()/24), dias)}
	}
	return ChecagemSmoke{ID: id, Status: StatusSmokeAprovado, Detalhe: fmt.Sprintf("certificado vence em %d dias", int(restante.Hours()/24))}
}

func checarRotaTraefik(deps DepsSmoke, servico, host string) ChecagemSmoke {
	const id = "rota-traefik"
	out, err := deps.SSH.Executar(deps.Destino, comandoInspecionar(servico))
	if err != nil {
		return ChecagemSmoke{ID: id, Status: StatusSmokeReprovado, Detalhe: fmt.Sprintf("ssh falhou: %v: %s", err, strings.TrimSpace(out))}
	}
	var rotulos map[string]string
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &rotulos); err != nil {
		return ChecagemSmoke{ID: id, Status: StatusSmokeReprovado, Detalhe: "rótulos do serviço ilegíveis: " + err.Error()}
	}
	if rotulos["traefik.enable"] != "true" {
		return ChecagemSmoke{ID: id, Status: StatusSmokeReprovado, Detalhe: "traefik.enable não é true"}
	}
	literal := "Host(`" + host + "`)"
	for chave, valor := range rotulos {
		if strings.HasSuffix(chave, ".rule") && strings.Contains(valor, literal) {
			return ChecagemSmoke{ID: id, Status: StatusSmokeAprovado, Detalhe: "rota " + literal + " ativa"}
		}
	}
	return ChecagemSmoke{ID: id, Status: StatusSmokeReprovado, Detalhe: "nenhuma regra com " + literal}
}

// gravarReciboSmoke grava SMOKE_RECEIPT.json de forma atômica. Sem pasta de saída, não grava.
func gravarReciboSmoke(dir string, rec ReciboSmoke) error {
	if strings.TrimSpace(dir) == "" {
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	alvo := filepath.Join(dir, "SMOKE_RECEIPT.json")
	tmp := alvo + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, alvo)
}
