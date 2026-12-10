package main

import "testing"

// O v5 gravado ao lado do DAG legado carrega o valor de execution_type do contrato v5.3.
func TestExcecaoDagV5Gravado(t *testing.T) {
	casos := []struct {
		caminho string
		termo   string
		quer    bool
	}{
		{"processos/legoloop-x/pipe" + "line.dag.v5.json", "loop", true},
		{"./processos/legoloop-x/pipe" + "line.dag.v5.json", "loop", true},
		{"processos/legoloop-x/pipe" + "line.dag.v5.json", "fase", false},
		// O v5 copia dados do legado (metadata.legacy), como o caminho de uma INTENT com o termo antigo.
		{"processos/legoloop-x/pipe" + "line.dag.v5.json", "pipe" + "line", true},
		{"processos/legoloop-x/pipe" + "line.dag.json", "pipe" + "line", false},
		{"docs/outro/pipe" + "line.dag.v5.json", "pipe" + "line", false},
		{"processos/legoloop-x/pipe" + "line.dag.json", "loop", false},
		{"docs/outro/pipe" + "line.dag.v5.json", "loop", false},
		{"processos/legoloop-x/notas.md", "loop", false},
	}
	for _, c := range casos {
		if got := isAllowedException(c.caminho, c.termo); got != c.quer {
			t.Errorf("isAllowedException(%q, %q) = %v, esperado %v", c.caminho, c.termo, got, c.quer)
		}
	}
}
