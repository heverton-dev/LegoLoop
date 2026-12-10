package espinha

import (
	"path/filepath"
	"strings"
	"testing"
)

// O v5 trocado para o nome do DAG legado precisa passar pela espinha como o legado passa.
func TestVerificarUmDAGLeOV5ComoOLegado(t *testing.T) {
	v5s, err := filepath.Glob(filepath.Join("..", "..", "processos", "*", "pipe"+"line.dag.v5.json"))
	if err != nil || len(v5s) == 0 {
		t.Fatalf("nenhum v5 gravado encontrado: %v", err)
	}
	for _, v5 := range v5s {
		legado := strings.TrimSuffix(v5, ".v5.json") + ".json"
		esperado := verificarUmDAG(legado, "alvo", map[string]string{})
		obtido := verificarUmDAG(v5, "alvo", map[string]string{})
		if len(esperado) != len(obtido) {
			t.Errorf("%s: o legado tem %d violações e o v5 tem %d: %v", v5, len(esperado), len(obtido), obtido)
		}
	}
}
