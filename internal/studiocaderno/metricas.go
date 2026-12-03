package studiocaderno

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/jail"
)

const (
	statusAprovado = "aprovado"
	statusSemProva = "sem evidência"
)

func reRecurso() *regexp.Regexp {
	return regexp.MustCompile(`(?i)\b(?:src|href)\s*=\s*["']([^"'#?]+\.(?:css|m?js|svg|png|jpe?g|webp|gif|ico|woff2?))(?:\?[^"']*)?["']`)
}

// LerGate resume gate.json do app. Sem o arquivo, o status é "sem evidência": nada é presumido.
func LerGate(dest string) (Gate, error) {
	raw, err := os.ReadFile(filepath.Join(dest, "gate.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return Gate{Status: statusSemProva, GoTest: statusSemProva}, nil
	}
	if err != nil {
		return Gate{}, err
	}
	var g struct {
		Status string `json:"status"`
		Checks []struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"checks"`
	}
	if err := json.Unmarshal(raw, &g); err != nil {
		return Gate{}, fmt.Errorf("gate.json ilegível: %w", err)
	}
	out := Gate{Status: g.Status, GoTest: statusSemProva}
	for _, c := range g.Checks {
		if c.ID == "go-test-race" || c.ID == "go-test" {
			out.GoTest = c.Status
		}
		if c.Status != statusAprovado {
			out.Falhas = append(out.Falhas, c.ID)
		}
	}
	if len(out.Falhas) > 0 {
		out.Status = "reprovado"
	}
	if out.Status == "" {
		out.Status = statusSemProva
	}
	return out, nil
}

// PesoKB soma, em KB, a página da rota e os recursos locais que ela carrega (css, js, imagens, fontes).
// Rotas de hash e a raiz usam index.html; uma página .html usa o próprio arquivo.
func PesoKB(dest string, r Rota) (float64, error) {
	web := filepath.Join(dest, "web")
	pagina := "index.html"
	if strings.HasSuffix(r.Caminho, ".html") {
		pagina = strings.TrimPrefix(r.Caminho, "/")
	}
	alvo, err := jail.DentroDaRaiz(web, pagina)
	if err != nil {
		return 0, err
	}
	raw, err := os.ReadFile(alvo)
	if err != nil {
		return 0, err
	}
	total := int64(len(raw))
	vistos := map[string]bool{}
	for _, m := range reRecurso().FindAllStringSubmatch(string(raw), -1) {
		ref := m[1]
		if strings.Contains(ref, "://") || strings.HasPrefix(ref, "//") || vistos[ref] {
			continue
		}
		vistos[ref] = true
		total += tamanhoLocal(web, ref)
	}
	return math.Round(float64(total)/1024*10) / 10, nil
}

// tamanhoLocal devolve o tamanho do recurso dentro de web/. Recurso ausente ou fora da pasta pesa zero.
func tamanhoLocal(web, ref string) int64 {
	alvo, err := jail.DentroDaRaiz(web, strings.TrimPrefix(ref, "/"))
	if err != nil {
		return 0
	}
	st, err := os.Stat(alvo)
	if err != nil || st.IsDir() {
		return 0
	}
	return st.Size()
}
