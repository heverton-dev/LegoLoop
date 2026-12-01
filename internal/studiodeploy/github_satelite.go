package studiodeploy

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
)

// ClienteGitHub gerencia o repositorio satelite privado por projeto/estudio.
type ClienteGitHub struct {
	base  string
	owner string
	token string
	hc    *http.Client
}

// NovoClienteGitHub cria o cliente da API REST do GitHub para sincronizar o satelite.
func NovoClienteGitHub(base, owner, token string, hc *http.Client) *ClienteGitHub {
	if strings.TrimSpace(base) == "" {
		base = "https://api.github.com"
	}
	if hc == nil {
		hc = http.DefaultClient
	}
	return &ClienteGitHub{
		base:  strings.TrimRight(base, "/"),
		owner: strings.TrimSpace(owner),
		token: strings.TrimSpace(token),
		hc:    hc,
	}
}

// SincronizarSatelite garante o repositorio privado e envia o codigo para apps/<slug>/.
func (g *ClienteGitHub) SincronizarSatelite(repo string, meta MetadadosPacote, urlPublica string) (string, error) {
	if g.owner == "" || g.token == "" {
		return "", fmt.Errorf("%w: usuario ou token GitHub ausente no .env", ErrConfigIncompleta)
	}
	if err := g.garantirRepositorio(repo); err != nil {
		return "", err
	}
	chaves := make([]string, 0, len(meta.Arquivos))
	for k := range meta.Arquivos {
		chaves = append(chaves, k)
	}
	sort.Strings(chaves)
	for _, rel := range chaves {
		caminho := fmt.Sprintf("apps/%s/%s", meta.Slug, rel)
		if err := g.gravarArquivo(repo, caminho, meta.Arquivos[rel], "sync "+meta.Slug); err != nil {
			return "", err
		}
	}
	if err := g.atualizarIndice(repo, meta, urlPublica); err != nil {
		return "", err
	}
	return fmt.Sprintf("https://github.com/%s/%s", g.owner, repo), nil
}

func (g *ClienteGitHub) garantirRepositorio(repo string) error {
	req, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/repos/%s/%s", g.base, g.owner, repo), nil)
	g.aplicarHeaders(req)
	resp, err := g.hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		return nil
	}
	if resp.StatusCode != http.StatusNotFound {
		return fmt.Errorf("github: status %d ao consultar %s", resp.StatusCode, repo)
	}
	body, _ := json.Marshal(map[string]any{"name": repo, "private": true, "auto_init": true})
	cr, _ := http.NewRequest(http.MethodPost, g.base+"/user/repos", bytes.NewReader(body))
	g.aplicarHeaders(cr)
	resp2, err := g.hc.Do(cr)
	if err != nil {
		return err
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusCreated && resp2.StatusCode != http.StatusOK {
		return fmt.Errorf("github: criar repo %s recusado (%d)", repo, resp2.StatusCode)
	}
	return nil
}

func (g *ClienteGitHub) atualizarIndice(repo string, meta MetadadosPacote, urlPublica string) error {
	idx := map[string]any{
		"apps": map[string]any{
			meta.Slug: map[string]string{"name": meta.Nome, "tagline": meta.Tagline, "url": urlPublica},
		},
	}
	rawIdx, _ := json.MarshalIndent(idx, "", "  ")
	if err := g.gravarArquivo(repo, "apps/index.json", rawIdx, "update index "+meta.Slug); err != nil {
		return err
	}
	readme := fmt.Sprintf("# %s\n\nRepositorio satelite gerenciado pelo legoloop studio-deploy.\n- %s (%s)\n", repo, meta.Nome, urlPublica)
	return g.gravarArquivo(repo, "README.md", []byte(readme), "update README")
}

func (g *ClienteGitHub) gravarArquivo(repo, caminho string, conteudo []byte, msg string) error {
	sha := g.buscarSHA(repo, caminho)
	carga := map[string]any{
		"message": msg,
		"content": base64.StdEncoding.EncodeToString(conteudo),
	}
	if sha != "" {
		carga["sha"] = sha
	}
	raw, _ := json.Marshal(carga)
	req, _ := http.NewRequest(http.MethodPut, fmt.Sprintf("%s/repos/%s/%s/contents/%s", g.base, g.owner, repo, caminho), bytes.NewReader(raw))
	g.aplicarHeaders(req)
	resp, err := g.hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("github: gravar %s status %d", caminho, resp.StatusCode)
	}
	return nil
}

func (g *ClienteGitHub) buscarSHA(repo, caminho string) string {
	req, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/repos/%s/%s/contents/%s", g.base, g.owner, repo, caminho), nil)
	g.aplicarHeaders(req)
	resp, err := g.hc.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	var out struct {
		SHA string `json:"sha"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return ""
	}
	return out.SHA
}

func (g *ClienteGitHub) aplicarHeaders(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+g.token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Content-Type", "application/json")
}
