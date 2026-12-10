package processo

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

// processoArvoreV5 monta n etapas em árvore binária (a etapa i depende da etapa (i-1)/2), o que gera ondas paralelas.
func processoArvoreV5(n int) Processo {
	p := Processo{
		Nome: "legoloop-gerado", Versao: "1.4.2", Natureza: "software", Objetivo: "Construir com TDD.",
		CriadoEm: time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC),
	}
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("E%03d", i+1)
		e := Etapa{
			ID: id, Titulo: "Etapa " + id, Tipo: "construir", Peca: "aidd-tdd",
			Produz: Artefato{Caminho: "out/" + id + ".md", Tipo: "markdown"}, Gate: "file_exists('out/" + id + ".md')",
		}
		if i > 0 {
			e.Depende = []string{fmt.Sprintf("E%03d", (i-1)/2+1)}
		}
		p.Etapas = append(p.Etapas, e)
	}
	return p
}

// trechoDaSpecV5 devolve o JSON do trecho cercado da subseção 3.1.
func trechoDaSpecV5(t *testing.T, spec string) map[string]any {
	t.Helper()
	i := strings.Index(spec, tituloAnaliseV5)
	if i < 0 {
		t.Fatal("a SPEC não tem a subseção 3.1")
	}
	resto := spec[i:]
	ini := strings.Index(resto, "```json\n")
	fim := strings.Index(resto[ini+8:], "\n```")
	if ini < 0 || fim < 0 {
		t.Fatal("a subseção 3.1 não tem trecho json cercado")
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(resto[ini+8:ini+8+fim]), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestSpecConformacao(t *testing.T) {
	tiers := map[int]string{3: "micro", 7: "micro", 8: "standard", 18: "standard", 19: "enterprise"}
	for n, tier := range tiers {
		p := processoArvoreV5(n)
		ord, err := p.Ordem()
		if err != nil {
			t.Fatal(err)
		}
		spec, err := projetarSpecV5(p, ord)
		if err != nil {
			t.Fatalf("%d etapas: %v", n, err)
		}
		trecho := trechoDaSpecV5(t, spec)
		if trecho["complexity_tier"] != tier {
			t.Errorf("%d etapas: tier %v, esperado %s", n, trecho["complexity_tier"], tier)
		}
		dag, err := GerarDAGV5(p)
		if err != nil {
			t.Fatal(err)
		}
		var d struct {
			Analise map[string]any `json:"process_conformation_analysis"`
		}
		if err := json.Unmarshal(dag, &d); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(trecho, d.Analise) {
			t.Errorf("%d etapas: o trecho da SPEC difere do trecho do DAG", n)
		}
		if a, b, c := strings.Index(spec, "## 3."), strings.Index(spec, tituloAnaliseV5), strings.Index(spec, "## 4."); !(a < b && b < c) {
			t.Errorf("%d etapas: a subseção 3.1 está fora da Seção 3", n)
		}
	}
	for _, n := range []int{0, 1, 2} {
		p := processoArvoreV5(n)
		spec, err := projetarSpecV5(p, p.Etapas)
		if !errors.Is(err, ErrV5Pequeno) || spec != "" {
			t.Errorf("%d etapas: erro %v", n, err)
		}
	}
}

// TestSpecV5Render: o plangen aceita a SPEC v5 como aceita a legada, sem aviso novo; a legada não ganhou a subseção.
func TestSpecV5Render(t *testing.T) {
	p := processoArvoreV5(8)
	ord, err := p.Ordem()
	if err != nil {
		t.Fatal(err)
	}
	legada := projetarSpec(p, ord)
	if strings.Contains(legada, tituloAnaliseV5) {
		t.Fatal("a SPEC legada ganhou a subseção 3.1")
	}
	v5spec, err := projetarSpecV5(p, ord)
	if err != nil {
		t.Fatal(err)
	}
	agora := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	pl0, err := projetarPlano(p, ord, legada, agora)
	if err != nil {
		t.Fatal(err)
	}
	pl1, err := projetarPlano(p, ord, v5spec, agora)
	if err != nil {
		t.Fatalf("o plangen recusou a SPEC v5: %v", err)
	}
	if len(pl1.avisos) != len(pl0.avisos) {
		t.Errorf("avisos: legada %v, v5 %v", pl0.avisos, pl1.avisos)
	}
}
