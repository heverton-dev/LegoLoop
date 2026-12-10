package espinha

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// O swap guarda o legado em .legoloop-bak/. A coleta não pode contar esse DAG como outro Processo.
func TestColetarDAGsIgnoraBackupDoSwap(t *testing.T) {
	dirProc := t.TempDir()
	nome := "pipe" + "line.dag.json"
	for _, rel := range []string{"x/" + nome, "x/.legoloop-bak/" + nome, "y/" + nome} {
		caminho := filepath.Join(dirProc, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(caminho, []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	lista, err := coletarDAGsProcessos(dirProc)
	if err != nil {
		t.Fatal(err)
	}
	if len(lista) != 2 {
		t.Errorf("esperava 2 DAGs, vieram %d: %v", len(lista), lista)
	}
}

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
