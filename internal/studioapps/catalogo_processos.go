package studioapps

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/caminhos"
	"github.com/heverton-dev/LegoLoop/internal/dag"
)

// ListarProcessosCanonicos varre processos/<slug>/ (e o cofre, se informado) e devolve
// apenas Processos que possuem DAG parseável e SPEC legível não vazia.
func ListarProcessosCanonicos(raiz, vault string) ([]ProcessoCanonico, error) {
	encontrados := map[string]ProcessoCanonico{}
	if strings.TrimSpace(raiz) != "" {
		coletarProcessosPasta(raiz, filepath.Join(raiz, caminhos.DirProcessos), encontrados)
	}
	if strings.TrimSpace(vault) != "" {
		coletarProcessosCofre(raiz, filepath.Join(vault, caminhos.DirProcessos), encontrados)
	}
	lista := make([]ProcessoCanonico, 0, len(encontrados))
	for _, p := range encontrados {
		lista = append(lista, p)
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].Slug < lista[j].Slug })
	return lista, nil
}

func coletarProcessosPasta(raiz, dirProcessos string, destino map[string]ProcessoCanonico) {
	entradas, err := os.ReadDir(dirProcessos)
	if err != nil {
		return
	}
	for _, en := range entradas {
		if !en.IsDir() {
			continue
		}
		slug := en.Name()
		dagPath := filepath.Join(dirProcessos, slug, caminhos.ArquivoDAG)
		if proc, ok := montarProcessoCanonico(raiz, slug, dagPath); ok {
			destino[slug] = proc
		}
	}
}

func coletarProcessosCofre(raiz, dirCofre string, destino map[string]ProcessoCanonico) {
	entradas, err := os.ReadDir(dirCofre)
	if err != nil {
		return
	}
	for _, en := range entradas {
		if en.IsDir() || !strings.HasSuffix(en.Name(), ".dag.json") {
			continue
		}
		slug := strings.TrimSuffix(en.Name(), ".dag.json")
		if _, jaExiste := destino[slug]; jaExiste {
			continue
		}
		dagPath := filepath.Join(dirCofre, en.Name())
		if proc, ok := montarProcessoCanonico(raiz, slug, dagPath); ok {
			destino[slug] = proc
		}
	}
}

func montarProcessoCanonico(raiz, slug, dagPath string) (ProcessoCanonico, bool) {
	raw, err := os.ReadFile(dagPath)
	if err != nil {
		return ProcessoCanonico{}, false
	}
	grafo, err := dag.Parse(raw)
	if err != nil {
		return ProcessoCanonico{}, false
	}
	specPath := localizarSpecDoProcesso(raiz, filepath.Dir(dagPath), slug, grafo)
	if specPath == "" {
		return ProcessoCanonico{}, false
	}
	return ProcessoCanonico{
		Slug:      slug,
		Descricao: strings.TrimSpace(grafo.Description),
		Spec:      specPath,
		DAG:       dagPath,
	}, true
}

func localizarSpecDoProcesso(raiz, dirDAG, slug string, grafo *dag.DAG) string {
	if specRef, ok := grafo.UpstreamSignatures["spec"].(string); ok && strings.TrimSpace(specRef) != "" {
		cand := filepath.FromSlash(strings.TrimSpace(specRef))
		if !filepath.IsAbs(cand) && raiz != "" {
			cand = filepath.Join(raiz, cand)
		}
		if arquivoNaoVazio(cand) {
			return cand
		}
	}
	for _, local := range []string{"SPEC.md", "spec.md"} {
		cand := filepath.Join(dirDAG, local)
		if arquivoNaoVazio(cand) {
			return cand
		}
	}
	return localizarSpecEmDocs(raiz, slug)
}

func localizarSpecEmDocs(raiz, slug string) string {
	if strings.TrimSpace(raiz) == "" {
		return ""
	}
	dirSpecs := filepath.Join(raiz, "docs", "specs")
	entradas, err := os.ReadDir(dirSpecs)
	if err != nil {
		return ""
	}
	tema := strings.ToUpper(strings.ReplaceAll(strings.TrimPrefix(slug, "legoloop-"), "-", "_"))
	var achados []string
	for _, en := range entradas {
		if en.IsDir() || !strings.HasSuffix(strings.ToLower(en.Name()), ".md") {
			continue
		}
		nomeUpper := strings.ToUpper(en.Name())
		if strings.Contains(nomeUpper, "_SPEC_"+tema) || strings.Contains(nomeUpper, "SPEC_"+tema) {
			cand := filepath.Join(dirSpecs, en.Name())
			if arquivoNaoVazio(cand) {
				achados = append(achados, cand)
			}
		}
	}
	if len(achados) == 0 {
		return ""
	}
	sort.Strings(achados)
	return achados[len(achados)-1]
}

func arquivoNaoVazio(caminho string) bool {
	dados, err := os.ReadFile(caminho)
	return err == nil && strings.TrimSpace(string(dados)) != ""
}

// CarregarPaletaBloqueadaCatalogo lê as cores já registradas em CATALOGO_SUITE.json
// para impedir colisão de cor WCAG AAA com aplicativos já publicados.
func CarregarPaletaBloqueadaCatalogo(caminhoCatalogo string) []string {
	if strings.TrimSpace(caminhoCatalogo) == "" {
		return nil
	}
	raw, err := os.ReadFile(caminhoCatalogo)
	if err != nil {
		return nil
	}
	var cat struct {
		Apps []struct {
			Cor string `json:"cor"`
		} `json:"apps"`
	}
	if json.Unmarshal(raw, &cat) != nil {
		return nil
	}
	var cores []string
	for _, app := range cat.Apps {
		if cor := strings.TrimSpace(app.Cor); cor != "" {
			cores = append(cores, cor)
		}
	}
	return cores
}
