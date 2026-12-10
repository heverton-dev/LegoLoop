package v5

import "testing"

func TestFluxoContrato(t *testing.T) {
	for _, nome := range []string{"A5_contrato_de_descendente", "A5_contrato_nao_registrado"} {
		exigeCodigo(t, nome, Validar(casoPorNome(t, nome), Opcoes{}), ErrV5A5)
	}
	for _, nome := range []string{"A5_ancestral_transitivo", "A5_pai_mais_avo"} {
		exigeAprovado(t, nome, Validar(casoPorNome(t, nome), Opcoes{}))
	}
}

func TestAncestrais(t *testing.T) {
	g := grafo{deps: map[string][]string{"c": {"b"}, "b": {"a"}, "a": {"c"}, "d": {"x"}}}
	if got := g.ancestrais("c"); !got["a"] || !got["b"] {
		t.Errorf("ancestrais de c: %v", got)
	}
	if got := g.ancestrais("d"); len(got) != 1 || !got["x"] {
		t.Errorf("ancestrais de d: %v", got)
	}
}

func TestTransitivoSemDependencia(t *testing.T) {
	semDep := func(r map[string]any) { no(r, 2)["depends_on"] = []any{} }
	exigeCodigo(t, "sem dependência", Validar(mutar(t, semDep), Opcoes{}), ErrV5A5)
}
