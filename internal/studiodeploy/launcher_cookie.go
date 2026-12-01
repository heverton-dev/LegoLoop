package studiodeploy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ClienteLauncher conversa com o studio-launcher-go via cookie de sessao (/api/auth/login).
type ClienteLauncher struct {
	base         string
	email        string
	password     string
	hc           *http.Client
	PollInterval time.Duration
}

// NovoClienteLauncher cria cliente HTTP com cookie jar para autenticar no Launcher.
func NovoClienteLauncher(base, email, password string, hc *http.Client) *ClienteLauncher {
	jar, _ := cookiejar.New(nil)
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second, Jar: jar}
	} else {
		copia := *hc
		if copia.Jar == nil {
			copia.Jar = jar
		}
		hc = &copia
	}
	return &ClienteLauncher{
		base:         strings.TrimRight(base, "/"),
		email:        email,
		password:     password,
		hc:           hc,
		PollInterval: time.Second,
	}
}

// Login autentica em POST /api/auth/login e armazena o cookie de sessao no jar.
func (c *ClienteLauncher) Login() error {
	payload, _ := json.Marshal(map[string]string{
		"email":    c.email,
		"password": c.password,
	})
	resp, err := c.hc.Post(c.base+"/api/auth/login", "application/json", bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("%w: %v", ErrAutenticacaoFalhou, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: status %d", ErrAutenticacaoFalhou, resp.StatusCode)
	}
	return nil
}

// PublicarApp autentica, envia o .zip no campo "package" com URL explicita e aguarda o job.
func (c *ClienteLauncher) PublicarApp(zipPath string, meta MetadadosPacote, urlPublica string, criarDNS bool) error {
	if err := c.Login(); err != nil {
		return err
	}
	endpoint := c.base + "/api/admin/apps/install-zip"
	if id := c.buscarAppID(meta.Slug); id != "" {
		endpoint = fmt.Sprintf("%s/api/admin/apps/%s/update-zip", c.base, id)
	}
	corpo, ctype, err := montarMultipartPackage(zipPath, meta, urlPublica, criarDNS)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, endpoint, corpo)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", ctype)
	return c.enviarEAguardar(req)
}

func (c *ClienteLauncher) enviarEAguardar(req *http.Request) error {
	resp, err := c.hc.Do(req)
	if err != nil {
		return fmt.Errorf("%w: upload: %v", ErrDeployFalhou, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("%w: upload status %d", ErrDeployFalhou, resp.StatusCode)
	}
	var out struct {
		ID  string `json:"id"`
		Job string `json:"job"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return fmt.Errorf("%w: resposta invalida do Launcher", ErrDeployFalhou)
	}
	jobID := out.ID
	if jobID == "" {
		jobID = out.Job
	}
	if jobID == "" {
		return fmt.Errorf("%w: job ausente na resposta", ErrDeployFalhou)
	}
	return c.aguardarJob(jobID, 120*time.Second)
}

func (c *ClienteLauncher) buscarAppID(slug string) string {
	resp, err := c.hc.Get(c.base + "/api/admin/state")
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	var st struct {
		Apps []struct {
			ID   string `json:"id"`
			Slug string `json:"slug"`
		} `json:"apps"`
	}
	if json.NewDecoder(resp.Body).Decode(&st) != nil {
		return ""
	}
	for _, a := range st.Apps {
		if strings.EqualFold(a.Slug, slug) {
			return a.ID
		}
	}
	return ""
}

func montarMultipartPackage(zipPath string, meta MetadadosPacote, urlPublica string, criarDNS bool) (*bytes.Buffer, string, error) {
	dados, err := os.ReadFile(zipPath)
	if err != nil {
		return nil, "", fmt.Errorf("%w: ler %q: %v", ErrPacoteInvalido, zipPath, err)
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range map[string]string{
		"name":      meta.Nome,
		"slug":      meta.Slug,
		"tagline":   meta.Tagline,
		"url":       urlPublica,
		"color":     meta.Cor,
		"createDns": fmt.Sprintf("%t", criarDNS),
	} {
		if wErr := w.WriteField(k, v); wErr != nil {
			return nil, "", wErr
		}
	}
	fw, err := w.CreateFormFile("package", filepath.Base(zipPath))
	if err != nil {
		return nil, "", err
	}
	if _, err := io.Copy(fw, bytes.NewReader(dados)); err != nil {
		return nil, "", err
	}
	if cErr := w.Close(); cErr != nil {
		return nil, "", cErr
	}
	return &buf, w.FormDataContentType(), nil
}

func (c *ClienteLauncher) aguardarJob(jobID string, timeout time.Duration) error {
	prazo := time.Now().Add(timeout)
	for time.Now().Before(prazo) {
		resp, err := c.hc.Get(c.base + "/api/admin/deploy-jobs/" + jobID)
		if err != nil {
			return err
		}
		var st struct {
			Status string `json:"status"`
			Error  string `json:"error"`
		}
		dErr := json.NewDecoder(resp.Body).Decode(&st)
		resp.Body.Close()
		if dErr != nil {
			return dErr
		}
		if st.Status == "done" || st.Status == "success" {
			return nil
		}
		if st.Status == "error" || st.Status == "failed" {
			return fmt.Errorf("%w: job %s (%s)", ErrDeployFalhou, jobID, st.Error)
		}
		time.Sleep(c.PollInterval)
	}
	return fmt.Errorf("%w: timeout no job %s", ErrDeployFalhou, jobID)
}
