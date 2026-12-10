package processo_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/processo"
)

const arquivoBaseline = "testdata/v5/projetar_baseline.json"

func hashDe(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// hashesProjecao calcula o sha256 de cada projeção legada de um processo.
func hashesProjecao(t *testing.T, p processo.Processo) map[string]string {
	t.Helper()
	pr := projetar(t, p)
	fichas, err := json.Marshal(pr.Fichas)
	if err != nil {
		t.Fatal(err)
	}
	return map[string]string{
		"spec": hashDe([]byte(pr.Spec)), "plan": hashDe([]byte(pr.Plan)), "skill": hashDe([]byte(pr.Skill)),
		"route": hashDe(pr.Route), "dag": hashDe(pr.DAG), "studio": hashDe(pr.Studio),
		"triagem": hashDe(pr.Triagem), "livro": hashDe(pr.Livro), "manual": hashDe([]byte(pr.Manual)),
		"fichas": hashDe(fichas),
	}
}

func casosBaseline() map[string]processo.Processo {
	composto := valido()
	composto.Etapas[1].Natureza = processo.NaturezaProcesso
	composto.Etapas[1].Compoe = "legoloop-outro@1.0.0"
	composto.Etapas[1].Peca = ""
	return map[string]processo.Processo{"tres_etapas": valido(), "quatro_etapas": quatro(), "com_subprocesso": composto}
}

// TestProjetarBaseline prova que Projetar não muda: os hashes ficam gravados antes de a Etapa ganhar o campo Execucao.
// GRAVAR_BASELINE=1 regrava o arquivo.
func TestProjetarBaseline(t *testing.T) {
	obtido := map[string]map[string]string{}
	for nome, p := range casosBaseline() {
		obtido[nome] = hashesProjecao(t, p)
	}
	if os.Getenv("GRAVAR_BASELINE") == "1" {
		b, err := json.MarshalIndent(obtido, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Dir(arquivoBaseline), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(arquivoBaseline, append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	b, err := os.ReadFile(arquivoBaseline)
	if err != nil {
		t.Fatalf("baseline ausente: %v", err)
	}
	var esperado map[string]map[string]string
	if err := json.Unmarshal(b, &esperado); err != nil {
		t.Fatal(err)
	}
	for nome, hs := range obtido {
		for campo, h := range hs {
			if esperado[nome][campo] != h {
				t.Errorf("caso %s, projeção %s mudou: esperado %s, obtido %s", nome, campo, esperado[nome][campo], h)
			}
		}
	}
}
