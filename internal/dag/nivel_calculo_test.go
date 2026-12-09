package dag_test

import (
	"fmt"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
)

func folha(id string) dag.Node { return dag.Node{ID: id, Type: dag.TypeSkill} }

func filho(id, ref string) dag.Node {
	return dag.Node{ID: id, Type: dag.TypeSubprocesso, Ref: ref}
}

// acervo devolve um Resolver em memória.
func acervo(m map[string][]dag.Node) dag.Resolver {
	return func(ref string) ([]dag.Node, error) {
		ns, ok := m[ref]
		if !ok {
			return nil, fmt.Errorf("ref %q ausente", ref)
		}
		return ns, nil
	}
}

func calcular(t *testing.T, nodes []dag.Node, r dag.Resolver) dag.Nivel {
	t.Helper()
	n, err := dag.CalcularNivel(nodes, r)
	if err != nil {
		t.Fatalf("CalcularNivel falhou: %v", err)
	}
	return n
}

// AC-E02.1 (D3 revisada): sem nó subprocesso, o nível vem da faixa de etapas.
func TestCalcularNivelSemSubprocessoUsaAFaixaDeEtapas(t *testing.T) {
	casos := []struct {
		etapas int
		want   dag.Nivel
	}{{1, dag.NivelNano}, {3, dag.NivelNano}, {4, dag.NivelMicro}, {6, dag.NivelMacro}, {11, dag.NivelHiper}, {16, dag.NivelMega}}
	for _, c := range casos {
		var nos []dag.Node
		for i := 0; i < c.etapas; i++ {
			nos = append(nos, folha(fmt.Sprintf("f%d", i)))
		}
		if got := calcular(t, nos, nil); got != c.want {
			t.Errorf("%d nós planos: quero %s, obtive %s", c.etapas, c.want, got)
		}
	}
}

// Um filho plano com mais etapas conta pela faixa; o pai composto sobe um nível acima dele.
func TestCalcularNivelPaiSobeAcimaDoFilhoPlano(t *testing.T) {
	r := acervo(map[string][]dag.Node{"plano6": {folha("a"), folha("b"), folha("c"), folha("d"), folha("e"), folha("f")}})
	if got := calcular(t, []dag.Node{filho("s", "plano6")}, r); got != dag.NivelHiper {
		t.Errorf("pai de um MACRO plano: quero HIPER, obtive %s", got)
	}
}

// AC-E02.2: dois subprocessos NANO formam MICRO.
func TestCalcularNivelDoisNanosFormamMicro(t *testing.T) {
	r := acervo(map[string][]dag.Node{"legoloop-a": {folha("x")}, "legoloop-b": {folha("y")}})
	got := calcular(t, []dag.Node{filho("s1", "legoloop-a"), filho("s2", "legoloop-b")}, r)
	if got != dag.NivelMicro {
		t.Errorf("quero MICRO, obtive %s", got)
	}
}

// AC-E02.3: filhos MICRO, MACRO e HIPER sobem para MACRO, HIPER e MEGA.
func TestCalcularNivelSobeUmNivelPorCamada(t *testing.T) {
	r := acervo(map[string][]dag.Node{
		"nano":  {folha("x")},
		"micro": {filho("a", "nano"), filho("b", "nano")},
		"macro": {filho("a", "micro"), filho("b", "micro")},
		"hiper": {filho("a", "macro"), filho("b", "macro")},
	})
	casos := []struct {
		ref  string
		want dag.Nivel
	}{{"nano", dag.NivelMicro}, {"micro", dag.NivelMacro}, {"macro", dag.NivelHiper}, {"hiper", dag.NivelMega}}
	for _, c := range casos {
		if got := calcular(t, []dag.Node{filho("s", c.ref)}, r); got != c.want {
			t.Errorf("pai de %s: quero %s, obtive %s", c.ref, c.want, got)
		}
	}
}

// AC-E02.4: profundidade 5 ou mais é MEGA e nunca passa disso.
func TestCalcularNivelProfundidadeNaoPassaDeMega(t *testing.T) {
	m := map[string][]dag.Node{"n0": {folha("x")}}
	for i := 1; i <= 8; i++ {
		m[fmt.Sprintf("n%d", i)] = []dag.Node{filho("c", fmt.Sprintf("n%d", i-1))}
	}
	r := acervo(m)
	for i := 3; i <= 8; i++ {
		got := calcular(t, []dag.Node{filho("s", fmt.Sprintf("n%d", i))}, r)
		if got != dag.NivelMega {
			t.Errorf("profundidade com n%d: quero MEGA, obtive %s", i, got)
		}
	}
}

// AC-E02.7: a mesma entrada dá o mesmo nível, sem E/S além do resolvedor.
func TestCalcularNivelEhDeterministico(t *testing.T) {
	r := acervo(map[string][]dag.Node{"a": {folha("x")}})
	nodes := []dag.Node{filho("s1", "a"), filho("s2", "a")}
	primeiro := calcular(t, nodes, r)
	for i := 0; i < 20; i++ {
		if got := calcular(t, nodes, r); got != primeiro {
			t.Fatalf("chamada %d: %s diverge de %s", i, got, primeiro)
		}
	}
}
