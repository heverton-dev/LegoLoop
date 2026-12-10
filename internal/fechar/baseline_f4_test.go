package fechar_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/fechar"
)

const arquivoBaselineF4 = "testdata/baseline_f4.json"

// resumoFechar devolve o que o fechamento diz de cada etapa, sem o caminho do repositório e sem a duração.
func resumoFechar(res *fechar.Result, repo string) string {
	var sb strings.Builder
	for _, e := range res.Etapas {
		det := strings.ReplaceAll(e.Detalhe, repo, "<repo>")
		fmt.Fprintf(&sb, "%d|%s|%s|%s\n", e.Etapa, e.Nome, e.Status, det)
	}
	return sb.String()
}

// TestBaselineF4 prova que o fechamento sem DAG v5 não muda: o hash do resumo de cada caso fica gravado.
// GRAVAR_BASELINE=1 regrava o arquivo.
func TestBaselineF4(t *testing.T) {
	obtido := map[string]string{}
	casos := map[string]func(t *testing.T, repo string){
		"citado":  func(t *testing.T, repo string) { semearDocs(t, repo, "citado"); semearDAG(t, repo, "citado") },
		"ausente": func(t *testing.T, repo string) {},
		"mudo": func(t *testing.T, repo string) {
			semearDocs(t, repo, "mudo")
			semearDAG(t, repo, "mudo")
			escrever(t, filepath.Join(repo, "skills", "legoloop-mudo", "SKILL.md"),
				"---\nname: legoloop-mudo\ndescription: Skill de teste\n---\n# legoloop-mudo\n"+strings.Repeat("Passo operacional com resultado verificavel.\n", 12))
		},
	}
	for nome, monta := range casos {
		repo := t.TempDir()
		monta(t, repo)
		h := sha256.Sum256([]byte(resumoFechar(fecharSlug(t, repo, nome), repo)))
		obtido[nome] = hex.EncodeToString(h[:])
	}
	if os.Getenv("GRAVAR_BASELINE") == "1" {
		b, err := json.MarshalIndent(obtido, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(arquivoBaselineF4, append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	b, err := os.ReadFile(arquivoBaselineF4)
	if err != nil {
		t.Fatalf("baseline ausente: %v", err)
	}
	var esperado map[string]string
	if err := json.Unmarshal(b, &esperado); err != nil {
		t.Fatal(err)
	}
	for nome, h := range obtido {
		if esperado[nome] != h {
			t.Errorf("%s mudou: esperado %s, obtido %s", nome, esperado[nome], h)
		}
	}
}
