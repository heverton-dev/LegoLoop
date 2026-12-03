package studiocaderno

import "testing"

// AC-SEP-001: o travessão vira o separador circular sem deixar espaço duplicado.
func TestSemTravessaoColapsaOsEspacos(t *testing.T) {
	casos := map[string]string{
		"a " + travessao + " b":           "a • b",
		"a  " + travessao + "  b":         "a • b",
		"a" + travessao + "b":             "a • b",
		"a " + meiaRisca + "b":            "a • b",
		"sem travessão aqui":              "sem travessão aqui",
		"x" + travessao + travessao + "y": "x • y",
	}
	for entrada, quer := range casos {
		if got := semTravessao(entrada); got != quer {
			t.Errorf("semTravessao(%q) = %q, quer %q", entrada, got, quer)
		}
	}
}
