package processo_test

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/processo"
)

const arquivoBaselineF6 = "testdata/baseline_f6.json"

// dagLegadoScript tem nó script e nó stop_gate: cobre dois tipos além de skill.
const dagLegadoScript = `{"id":"legoloop-y","name":"legoloop-y","description":"prova","version":"1.0.0","nodes":[
 {"id":"a","name":"Etapa A","type":"script","command":["echo","a"],"routing":{"mode":"manual","model":"none"},
  "output":{"artifact":"a.txt","gate":"exit_code == 0"}},
 {"id":"b","name":"Etapa B","type":"stop_gate","depends_on":["a"],"routing":{"mode":"manual","model":"none"},
  "output":{"artifact":"b.txt","gate":"exit_code == 0"}}]}`

// dagLegadoSubprocesso tem nó subprocesso depois de um nó skill.
const dagLegadoSubprocesso = `{"id":"legoloop-z","name":"legoloop-z","description":"prova","version":"1.0.0","nodes":[
 {"id":"a","name":"Etapa A","type":"skill","ref":"skills/x","routing":{"mode":"manual","model":"none"},
  "output":{"artifact":"a.txt","gate":"exit_code == 0"}},
 {"id":"b","name":"Etapa B","type":"subprocesso","ref":"legoloop-x","depends_on":["a"],"routing":{"mode":"manual","model":"none"},
  "output":{"artifact":"b.txt","gate":"exit_code == 0"}}]}`

// TestBaselineF6 prova que o Studio legado não muda de byte. GRAVAR_BASELINE=1 regrava o arquivo.
func TestBaselineF6(t *testing.T) {
	agora := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	obtido := map[string]string{}
	casos := map[string]string{"skill": dagParidadeStudio, "script": dagLegadoScript, "subprocesso": dagLegadoSubprocesso}
	for nome, dagJSON := range casos {
		b, err := processo.DerivarStudio([]byte(dagJSON), agora)
		if err != nil {
			t.Fatalf("%s: %v", nome, err)
		}
		obtido[nome] = hashDe(b)
	}
	if os.Getenv("GRAVAR_BASELINE") == "1" {
		gravarBaselineF6(t, obtido)
		return
	}
	conferirBaselineF6(t, obtido)
}

func gravarBaselineF6(t *testing.T, obtido map[string]string) {
	t.Helper()
	b, err := json.MarshalIndent(obtido, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(arquivoBaselineF6, append(b, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func conferirBaselineF6(t *testing.T, obtido map[string]string) {
	t.Helper()
	b, err := os.ReadFile(arquivoBaselineF6)
	if err != nil {
		t.Fatalf("baseline ausente: %v", err)
	}
	var esperado map[string]string
	if err := json.Unmarshal(b, &esperado); err != nil {
		t.Fatal(err)
	}
	if len(esperado) != len(obtido) {
		t.Fatalf("o baseline tem %d casos e o Studio deu %d", len(esperado), len(obtido))
	}
	for nome, h := range obtido {
		if esperado[nome] != h {
			t.Errorf("%s: hash %s, esperado %s", nome, h, esperado[nome])
		}
	}
}
