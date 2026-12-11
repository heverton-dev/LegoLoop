package migrar

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

const (
	arquivoBaselineB1 = "testdata/baseline_b1.txt"
	raizRepositorio   = "../.."
)

// caminhosLegados lista os DAGs legados: um por processo e todos os JSON de docs/dags.
func caminhosLegados(t *testing.T) []string {
	t.Helper()
	padroes := []string{
		filepath.Join(raizRepositorio, "processos", "*", nomeDagProcesso),
		filepath.Join(raizRepositorio, "docs", "dags", "*.json"),
	}
	var todos []string
	for _, p := range padroes {
		achados, err := filepath.Glob(p)
		if err != nil {
			t.Fatal(err)
		}
		todos = append(todos, semDagDePlano(achados)...)
	}
	return todos
}

// semDagDePlano tira os DAGs que `fabricar plano` gera por ciclo: não são legado de Processo (ciclo 7, D1).
func semDagDePlano(caminhos []string) []string {
	var uteis []string
	for _, c := range caminhos {
		if !strings.Contains(filepath.Base(c), marcaDagDePlano) {
			uteis = append(uteis, c)
		}
	}
	return uteis
}

// hashesLegados devolve o SHA-256 de cada DAG legado, com o caminho relativo à raiz como chave.
func hashesLegados(t *testing.T) map[string]string {
	t.Helper()
	obtido := map[string]string{}
	for _, c := range caminhosLegados(t) {
		fonte := c
		if filepath.Base(c) == nomeDagProcesso {
			fonte = caminhoDoLegado(filepath.Dir(c)) // depois do swap o legado está em .legoloop-bak/
		}
		b, err := os.ReadFile(fonte)
		if err != nil {
			t.Fatal(err)
		}
		soma := sha256.Sum256(b)
		rel, err := filepath.Rel(raizRepositorio, c)
		if err != nil {
			t.Fatal(err)
		}
		obtido[filepath.ToSlash(rel)] = hex.EncodeToString(soma[:])
	}
	return obtido
}

// TestBaselineB1 prova que nenhum DAG legado muda de byte. GRAVAR_BASELINE=1 regrava o arquivo.
func TestBaselineB1(t *testing.T) {
	obtido := hashesLegados(t)
	if os.Getenv("GRAVAR_BASELINE") == "1" {
		gravarBaselineB1(t, obtido)
		return
	}
	conferirBaselineB1(t, obtido)
}

// gravarBaselineB1 grava uma linha "hash  caminho" por arquivo, em ordem de caminho.
func gravarBaselineB1(t *testing.T, obtido map[string]string) {
	t.Helper()
	caminhos := make([]string, 0, len(obtido))
	for c := range obtido {
		caminhos = append(caminhos, c)
	}
	sort.Strings(caminhos)
	var sb strings.Builder
	for _, c := range caminhos {
		sb.WriteString(obtido[c] + "  " + c + "\n")
	}
	if err := os.MkdirAll(filepath.Dir(arquivoBaselineB1), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(arquivoBaselineB1, []byte(sb.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

// conferirBaselineB1 reprova se um arquivo gravado sumiu ou mudou. Arquivo novo não reprova.
func conferirBaselineB1(t *testing.T, obtido map[string]string) {
	t.Helper()
	b, err := os.ReadFile(arquivoBaselineB1)
	if err != nil {
		t.Fatalf("baseline ausente: %v (rode com GRAVAR_BASELINE=1)", err)
	}
	esperado := map[string]string{}
	for _, linha := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		campos := strings.SplitN(linha, "  ", 2)
		if len(campos) == 2 {
			esperado[campos[1]] = campos[0]
		}
	}
	if len(esperado) == 0 {
		t.Fatal("baseline vazio")
	}
	for caminho, hash := range esperado {
		if obtido[caminho] != hash {
			t.Errorf("%s mudou ou sumiu", caminho)
		}
	}
}
