package v5

import "testing"

// rodarSuite valida cada fixture da suíte e compara a decisão do Go com a esperada.
func rodarSuite(t *testing.T, suite string, esperado int) {
	t.Helper()
	n := 0
	for _, e := range carregarExpectativas(t) {
		if e.Suite != suite {
			continue
		}
		n++
		entrada := lerCaso(t, e.Arquivo)
		t.Run(e.Caso, func(t *testing.T) {
			r := Validar(entrada, Opcoes{})
			decisao := "FAIL"
			if r.Aprovado {
				decisao = "PASS"
			}
			if decisao != e.Go {
				t.Errorf("obtive %s, esperava %s (erros: %v)", decisao, e.Go, r.Erros)
			}
		})
	}
	if n != esperado {
		t.Fatalf("suíte %s tem %d casos, esperava %d", suite, n, esperado)
	}
}

func TestSuiteBase(t *testing.T) { rodarSuite(t, "base-v5.3", 38) }

func TestSuiteEndurecida(t *testing.T) { rodarSuite(t, "endurecida-go", 13) }

// TestSuiteLinters cobre o achado A7 da v5.4 (linter determinístico em nó agêntico).
func TestSuiteLinters(t *testing.T) { rodarSuite(t, "linters-v5.4", 7) }
