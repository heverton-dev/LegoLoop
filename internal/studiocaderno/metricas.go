package studiocaderno

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/jail"
)

const (
	statusAprovado   = "aprovado"
	statusDispensado = "dispensado"
	statusSemProva   = "sem evidência"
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
		Status string        `json:"status"`
		Checks []checkDoGate `json:"checks"`
	}
	if err := json.Unmarshal(raw, &g); err != nil {
		return Gate{}, fmt.Errorf("gate.json ilegível: %w", err)
	}
	return resumirGate(g.Status, g.Checks), nil
}

type checkDoGate struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

// resumirGate separa os checks em aprovados, dispensados com motivo e falhos. Qualquer check fora desses dois
// primeiros estados reprova o gate, mesmo que o status do topo diga aprovado.
func resumirGate(status string, checks []checkDoGate) Gate {
	out := Gate{Status: status, GoTest: statusSemProva}
	for _, c := range checks {
		if c.ID == "go-test-race" || c.ID == "go-test" {
			out.GoTest = c.Status
		}
		switch c.Status {
		case statusAprovado:
		case statusDispensado:
			out.Dispensados = append(out.Dispensados, c.ID)
		default:
			out.Falhas = append(out.Falhas, c.ID)
		}
	}
	if len(out.Falhas) > 0 {
		out.Status = "reprovado"
	}
	if out.Status == "" {
		out.Status = statusSemProva
	}
	return out
}

// SHA256DoPacote calcula o SHA-256 de <dest>/studio-<slug>.zip, o pacote que as auditorias leram e o deploy publica.
// Sem o zip devolve o nome e a soma vazia; o chamador decide o que isso significa.
func SHA256DoPacote(dest, slug string) (string, string, error) {
	nome := "studio-" + slug + ".zip"
	alvo, err := jail.DentroDaRaiz(dest, nome)
	if err != nil {
		return nome, "", err
	}
	f, err := os.Open(alvo)
	if errors.Is(err, fs.ErrNotExist) {
		return nome, "", nil
	}
	if err != nil {
		return nome, "", err
	}
	h := sha256.New()
	_, errCopia := io.Copy(h, f)
	if errFecha := f.Close(); errCopia == nil {
		errCopia = errFecha
	}
	if errCopia != nil {
		return nome, "", errCopia
	}
	return nome, hex.EncodeToString(h.Sum(nil)), nil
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
