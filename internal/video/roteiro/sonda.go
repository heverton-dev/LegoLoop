package roteiro

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// RelatorioSondaFontes resume a disponibilidade das fontes conectadas ao projeto.
type RelatorioSondaFontes struct {
	Ativas  []ConectorFonte `json:"ativas"`
	Falhas  []string        `json:"falhas"`
	TotalOk int             `json:"total_ok"`
}

// SondarFontes verifica quais fontes cadastradas respondem com HTTP 200 em até 8s.
func SondarFontes(ctx context.Context, p Projeto, cat CatalogoFontes, client *http.Client) RelatorioSondaFontes {
	if client == nil {
		client = &http.Client{Timeout: 8 * time.Second}
	}
	conectores := cat.ConectoresParaProjeto(p)
	var rel RelatorioSondaFontes
	for _, c := range conectores {
		urlMontada := MontarURLConector(c.URL, p.Nicho)
		if SondaHTTP200(ctx, client, urlMontada) {
			rel.Ativas = append(rel.Ativas, c)
			rel.TotalOk++
		} else {
			rel.Falhas = append(rel.Falhas, c.ID)
		}
	}
	return rel
}

// SondaHTTP200 dispara requisição GET na URL e confirma se status é 200.
func SondaHTTP200(ctx context.Context, client *http.Client, alvo string) bool {
	cctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, alvo, nil)
	if err != nil {
		return false
	}
	req.Header.Set("User-Agent", "LegoLoop-Diorama-Roteiro/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func sondaHTTP200(ctx context.Context, client *http.Client, alvo string) bool {
	return SondaHTTP200(ctx, client, alvo)
}

// MontarURLConector substitui a query pelo nicho escapado para a consulta.
func MontarURLConector(rawURL, nicho string) string {
	return strings.ReplaceAll(rawURL, "{{QUERY}}", url.QueryEscape(strings.TrimSpace(nicho)))
}

func montarURLConector(rawURL, nicho string) string {
	return MontarURLConector(rawURL, nicho)
}
