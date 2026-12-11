package migrar

import (
	"os"
	"strings"
	"testing"
)

// marcaDagDePlano identifica o DAG que `fabricar plano` gera para cada ciclo do Plano B.
// Esse arquivo é saída do plano, não legado de Processo: regerar o plano muda o hash dele.
const marcaDagDePlano = "_DAG_adequacao-dag-v5-plano-b-ciclo-"

// TestBaselinesIgnoramDagDePlano cobre o AC-F01.1 do ciclo 7: B1, B2 e B3 não listam nem gravam DAG de plano.
func TestBaselinesIgnoramDagDePlano(t *testing.T) {
	for chave := range hashesB3(t) {
		if strings.Contains(chave, marcaDagDePlano) {
			t.Errorf("a coleta dos baselines inclui o DAG de plano %s", chave)
		}
	}
}

// TestArquivosDeBaselineSemDagDePlano garante que os três arquivos gravados não têm linha de DAG de plano.
func TestArquivosDeBaselineSemDagDePlano(t *testing.T) {
	for _, nome := range []string{arquivoBaselineB1, "testdata/baseline_b2.txt", arquivoBaselineB3} {
		b, err := os.ReadFile(nome)
		if err != nil {
			t.Fatal(err)
		}
		for i, linha := range strings.Split(string(b), "\n") {
			if strings.Contains(linha, marcaDagDePlano) {
				t.Errorf("%s linha %d tem DAG de plano: %s", nome, i+1, linha)
			}
		}
	}
}
