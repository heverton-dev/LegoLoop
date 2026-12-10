package espinha

import (
	"os"
	"path/filepath"
	"testing"
)

// paresLegadoV5 devolve [legado, v5] de cada Processo gravado, nos dois estados do swap:
// "legado" (v5 ao lado) e "trocado" (v5 no nome do legado, legado em .legoloop-bak/).
func paresLegadoV5(t *testing.T) [][2]string {
	t.Helper()
	nome := "pipe" + "line.dag.json"
	pastas, err := filepath.Glob(filepath.Join("..", "..", "processos", "*"))
	if err != nil {
		t.Fatal(err)
	}
	var pares [][2]string
	for _, pasta := range pastas {
		ao := filepath.Join(pasta, "pipe"+"line.dag.v5.json")
		bak := filepath.Join(pasta, ".legoloop-bak", nome)
		if _, err := os.Stat(ao); err == nil {
			pares = append(pares, [2]string{filepath.Join(pasta, nome), ao})
		} else if _, err := os.Stat(bak); err == nil {
			pares = append(pares, [2]string{bak, filepath.Join(pasta, nome)})
		}
	}
	return pares
}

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
	pares := paresLegadoV5(t)
	if len(pares) == 0 {
		t.Fatal("nenhum v5 gravado encontrado")
	}
	for _, par := range pares {
		legado, v5 := par[0], par[1]
		esperado := verificarUmDAG(legado, "alvo", map[string]string{})
		obtido := verificarUmDAG(v5, "alvo", map[string]string{})
		if len(esperado) != len(obtido) {
			t.Errorf("%s: o legado tem %d violações e o v5 tem %d: %v", v5, len(esperado), len(obtido), obtido)
		}
	}
}
