package processo_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/processo"
)

const arquivoGerarBaseline = "testdata/v5/gerar_baseline.json"

func mistoV5() processo.Processo {
	misto := cadeiaV5(6)
	misto.Etapas[1].Execucao = processo.ExecDeterministico
	misto.Etapas[2].Execucao = processo.ExecBarreira
	misto.Etapas[3].Execucao = processo.ExecHumano
	misto.Etapas[4].Natureza, misto.Etapas[4].Compoe, misto.Etapas[4].Peca = processo.NaturezaProcesso, "legoloop-outro@1.0.0", ""
	misto.Etapas[5].Produz.Esquema = "schemas/saida.json"
	return misto
}

// casosGerarV5 é o corpus do plano de adequação 3: 3, 7, 8, 18 e 19 etapas, o caso misto e o processo real legoloop-fabricar.
func casosGerarV5(t *testing.T) map[string]processo.Processo {
	t.Helper()
	casos := map[string]processo.Processo{"misto": mistoV5()}
	for _, n := range []int{3, 7, 8, 18, 19} {
		casos[fmt.Sprintf("cadeia_%03d", n)] = cadeiaV5(n)
	}
	b, err := os.ReadFile(filepath.Join("..", "..", "processos", "legoloop-fabricar.processo.json"))
	if err != nil {
		t.Fatal(err)
	}
	var real processo.Processo
	if err := json.Unmarshal(b, &real); err != nil {
		t.Fatal(err)
	}
	casos["legoloop_fabricar"] = real
	return casos
}

// TestGerarBaseline prova que GerarDAGV5 não muda com o refator do montador. GRAVAR_BASELINE=1 regrava o arquivo.
func TestGerarBaseline(t *testing.T) {
	obtido := map[string]string{}
	for nome, p := range casosGerarV5(t) {
		b, err := processo.GerarDAGV5(p)
		if err != nil {
			t.Fatalf("%s: %v", nome, err)
		}
		obtido[nome] = hashDe(b)
	}
	if os.Getenv("GRAVAR_BASELINE") == "1" {
		b, err := json.MarshalIndent(obtido, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(arquivoGerarBaseline, append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	b, err := os.ReadFile(arquivoGerarBaseline)
	if err != nil {
		t.Fatalf("baseline ausente: %v", err)
	}
	var esperado map[string]string
	if err := json.Unmarshal(b, &esperado); err != nil {
		t.Fatal(err)
	}
	if len(esperado) != len(obtido) {
		t.Errorf("o baseline tem %d casos, o corpus tem %d", len(esperado), len(obtido))
	}
	for nome, h := range obtido {
		if esperado[nome] != h {
			t.Errorf("caso %s mudou: esperado %s, obtido %s", nome, esperado[nome], h)
		}
	}
}
