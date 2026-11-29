package artefato

import (
	"testing"
	"time"
)

var dia = time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)

func TestDatado(t *testing.T) {
	casos := map[string]bool{
		"2026-11-28_SPEC_TEMA.md": true,
		"SPEC.md":                 false,
		"PLAN_APROVADO.md":        false,
		"INTENT.md":               false,
		"26-11-28_SPEC_X.md":      false,
	}
	for nome, quer := range casos {
		if got := Datado(nome); got != quer {
			t.Errorf("Datado(%q) = %v, quer %v", nome, got, quer)
		}
	}
}

func TestDerivarTrocaOTipoQuandoOEntradaEDatada(t *testing.T) {
	got := Derivar("2026-11-28_INTENT_AUTONOMIA.md", "INTENT", "SPEC", ".md", dia, "# t")
	if got != "2026-11-28_SPEC_AUTONOMIA.md" {
		t.Fatalf("got %q", got)
	}
}

func TestDerivarNuncaDevolveNomeSemData(t *testing.T) {
	doc := "---\ndate: 2026-11-20\n---\n\n# 📋 SPEC: Autonomia por graduação de Stop-Gates\n"
	casos := []struct{ base, de, para, ext, texto, quer string }{
		{"INTENT.md", "INTENT", "SPEC", ".md", doc, "2026-11-20_SPEC_AUTONOMIA_POR_GRADUA_O_DE_STOP.md"},
		{"SPEC.md", "SPEC", "PLAN", ".md", "# sem data\n", "2026-11-28_PLAN_SEM_DATA.md"},
		{"SPEC.md", "SPEC", "ROUTE", ".json", "", "2026-11-28_ROUTE_GERADA.json"},
	}
	for _, c := range casos {
		if got := Derivar(c.base, c.de, c.para, c.ext, dia, c.texto); got != c.quer {
			t.Errorf("Derivar(%q) = %q, quer %q", c.base, got, c.quer)
		}
	}
}

func TestDerivarTrocaExtensaoDoNomeDatado(t *testing.T) {
	got := Derivar("2026-11-28_SPEC_TEMA.md", "SPEC", "ROUTE", ".json", dia, "")
	if got != "2026-11-28_ROUTE_TEMA.json" {
		t.Fatalf("got %q", got)
	}
}

func TestNomeMontaONomeDatado(t *testing.T) {
	casos := []struct{ tipo, tema, ext, quer string }{
		{"INTENT", "first-brands-reverso", ".md", "2026-11-28_INTENT_FIRST_BRANDS_REVERSO.md"},
		{"ROUTE", "Tema com acentuação", ".json", "2026-11-28_ROUTE_TEMA_COM_ACENTUA_O.json"},
		{"SPEC", "", ".md", "2026-11-28_SPEC_GERADA.md"},
	}
	for _, c := range casos {
		if got := Nome(dia, c.tipo, c.tema, c.ext); got != c.quer {
			t.Errorf("Nome(%q,%q) = %q, quer %q", c.tipo, c.tema, got, c.quer)
		}
	}
}
