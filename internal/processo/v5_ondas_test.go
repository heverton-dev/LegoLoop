package processo

import (
	"regexp"
	"strings"
	"testing"
)

var reIDNoV5 = regexp.MustCompile(`^n[0-9]{2,3}_[a-z0-9_]+$`)

func TestIDsV5(t *testing.T) {
	casos := []struct {
		indice, total int
		id, quer      string
	}{
		{1, 3, "TICK-01.1", "n01_tick_01_1"},
		{2, 3, "SG-E1", "n02_sg_e1"},
		{3, 3, "Coleta Dados", "n03_coleta_dados"},
		{4, 9, "ação/única", "n04_acao_unica"},
		{5, 9, "@@@", "n05_etapa"},
		{99, 99, "x", "n99_x"},
		{7, 100, "x", "n007_x"},
		{100, 100, "x", "n100_x"},
		{3, 9, "n01_coleta", "n03_coleta"},
		{12, 120, "N005_Validação", "n012_validacao"},
		{2, 9, "n01_n02_x", "n02_n02_x"},
		{4, 9, "n07_", "n04_etapa"},
		{5, 9, "n7_x", "n05_n7_x"},
		{6, 9, "nome_x", "n06_nome_x"},
	}
	for _, c := range casos {
		got := idV5(c.indice, c.total, c.id)
		if got != c.quer || !reIDNoV5.MatchString(got) {
			t.Errorf("idV5(%d,%d,%q) = %q, esperado %q", c.indice, c.total, c.id, got, c.quer)
		}
	}
	if idV5(1, 5, "a-b") == idV5(2, 5, "a_b") {
		t.Error("ids parecidos colidiram")
	}
}

func etapaV5(id string, deps ...string) Etapa {
	return Etapa{ID: id, Depende: deps}
}

func TestOndasGeradas(t *testing.T) {
	casos := []struct {
		nome  string
		etapa []Etapa
		quer  map[string]int
		total int
	}{
		{"cadeia", []Etapa{etapaV5("a"), etapaV5("b", "a"), etapaV5("c", "b")}, map[string]int{"a": 0, "b": 1, "c": 2}, 3},
		{"fan-out", []Etapa{etapaV5("a"), etapaV5("b", "a"), etapaV5("c", "a")}, map[string]int{"a": 0, "b": 1, "c": 1}, 2},
		{"fan-in", []Etapa{etapaV5("a"), etapaV5("b"), etapaV5("c", "a", "b")}, map[string]int{"a": 0, "b": 0, "c": 1}, 2},
		{"losango", []Etapa{etapaV5("a"), etapaV5("b", "a"), etapaV5("c", "a"), etapaV5("d", "b", "c")}, map[string]int{"a": 0, "b": 1, "c": 1, "d": 2}, 3},
		{"caminho longo e curto", []Etapa{etapaV5("a"), etapaV5("b", "a"), etapaV5("c", "b"), etapaV5("d", "a", "c")},
			map[string]int{"a": 0, "b": 1, "c": 2, "d": 3}, 4},
	}
	for _, c := range casos {
		ondas, total := ondasV5(c.etapa)
		for id, w := range c.quer {
			if ondas[id] != w {
				t.Errorf("%s: onda de %s = %d, esperado %d", c.nome, id, ondas[id], w)
			}
		}
		if total != c.total {
			t.Errorf("%s: %d ondas, esperado %d", c.nome, total, c.total)
		}
	}
}

func TestTierV5(t *testing.T) {
	casos := map[int]string{3: "micro", 7: "micro", 8: "standard", 18: "standard", 19: "enterprise", 40: "enterprise"}
	for n, quer := range casos {
		if got := tierV5(n); got != quer {
			t.Errorf("tierV5(%d) = %q, esperado %q", n, got, quer)
		}
	}
	r := racionalV5(8, "standard", 3)
	for _, parte := range []string{"8 etapas", "standard", "8 a 18", "3 ondas"} {
		if !strings.Contains(r, parte) {
			t.Errorf("justificativa sem %q: %s", parte, r)
		}
	}
	if strings.Contains(r, "{{") {
		t.Errorf("justificativa com marcador: %s", r)
	}
}
