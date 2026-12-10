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

const arquivoBaselineB2 = "testdata/baseline_b2.txt"

// arquivosDeEstado são os arquivos de execução de cada Processo, que o ciclo 2 não pode mudar (D6).
var arquivosDeEstado = []string{"triagem.json", "memoria_execucao.json", "anticorpos.json", "progresso.json"}

// hashesEstado devolve o SHA-256 dos arquivos de estado que existem em cada Processo.
func hashesEstado(t *testing.T) map[string]string {
	t.Helper()
	obtido := map[string]string{}
	for _, nome := range arquivosDeEstado {
		achados, err := filepath.Glob(filepath.Join(raizRepositorio, "processos", "*", nome))
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range achados {
			guardarHash(t, obtido, c)
		}
	}
	return obtido
}

func guardarHash(t *testing.T, destino map[string]string, caminho string) {
	t.Helper()
	b, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatal(err)
	}
	soma := sha256.Sum256(b)
	rel, err := filepath.Rel(raizRepositorio, caminho)
	if err != nil {
		t.Fatal(err)
	}
	destino[filepath.ToSlash(rel)] = hex.EncodeToString(soma[:])
}

// hashesB2 junta os DAGs legados e os arquivos de estado.
func hashesB2(t *testing.T) map[string]string {
	t.Helper()
	todos := hashesLegados(t)
	for c, h := range hashesEstado(t) {
		todos[c] = h
	}
	return todos
}

// TestBaselineB2 prova que nenhum DAG legado nem arquivo de estado muda de byte.
// GRAVAR_BASELINE=1 regrava o arquivo. Arquivo novo não reprova.
func TestBaselineB2(t *testing.T) {
	obtido := hashesB2(t)
	if os.Getenv("GRAVAR_BASELINE") == "1" {
		gravarLinhasB2(t, obtido)
		return
	}
	conferirLinhasB2(t, obtido)
}

func gravarLinhasB2(t *testing.T, obtido map[string]string) {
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
	if err := os.WriteFile(arquivoBaselineB2, []byte(sb.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

func conferirLinhasB2(t *testing.T, obtido map[string]string) {
	t.Helper()
	b, err := os.ReadFile(arquivoBaselineB2)
	if err != nil {
		t.Fatalf("baseline ausente: %v (rode com GRAVAR_BASELINE=1)", err)
	}
	linhas := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(linhas) < 10 {
		t.Fatalf("baseline pequeno demais: %d linhas", len(linhas))
	}
	for _, linha := range linhas {
		campos := strings.SplitN(linha, "  ", 2)
		if len(campos) == 2 && obtido[campos[1]] != campos[0] {
			t.Errorf("%s mudou ou sumiu", campos[1])
		}
	}
}

// TestBaselineB2CobreEstado garante que o baseline inclui arquivos de estado, não só DAGs.
func TestBaselineB2CobreEstado(t *testing.T) {
	b, err := os.ReadFile(arquivoBaselineB2)
	if err != nil {
		t.Skip("baseline ainda não gravado")
	}
	if !strings.Contains(string(b), "/triagem.json") || !strings.Contains(string(b), "/memoria_execucao.json") {
		t.Error("o baseline não cobre os arquivos de estado")
	}
}
