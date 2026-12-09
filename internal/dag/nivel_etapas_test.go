package dag_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/dag"
)

func TestContarEtapasContaFolhasExpandindoSubprocessos(t *testing.T) {
	r := acervo(map[string][]dag.Node{
		"a": {folha("x"), folha("y")},
		"b": {filho("p", "a"), folha("z")},
	})
	got, err := dag.ContarEtapas([]dag.Node{folha("1"), filho("s", "b")}, r)
	if err != nil {
		t.Fatalf("ContarEtapas falhou: %v", err)
	}
	if got != 4 { // 1 + (x, y, z)
		t.Errorf("quero 4 folhas, obtive %d", got)
	}
}

// D2: faixas 1-3 NANO, 4-5 MICRO, 6-10 MACRO, 11-15 HIPER, 16+ MEGA.
func TestFaixaPorEtapas(t *testing.T) {
	casos := []struct {
		etapas int
		want   dag.Nivel
	}{
		{0, dag.NivelNano}, {1, dag.NivelNano}, {3, dag.NivelNano},
		{4, dag.NivelMicro}, {5, dag.NivelMicro},
		{6, dag.NivelMacro}, {10, dag.NivelMacro},
		{11, dag.NivelHiper}, {15, dag.NivelHiper},
		{16, dag.NivelMega}, {500, dag.NivelMega},
	}
	for _, c := range casos {
		if got := dag.FaixaPorEtapas(c.etapas); got != c.want {
			t.Errorf("FaixaPorEtapas(%d) = %s, quero %s", c.etapas, got, c.want)
		}
	}
}

// AC-NF.1: 1000 nós com resolvedor em memória terminam em até 100 ms.
func TestCalcularNivelDesempenho1000Nos(t *testing.T) {
	m := map[string][]dag.Node{}
	var nodes []dag.Node
	for i := 0; i < 1000; i++ {
		ref := fmt.Sprintf("legoloop-f%d", i%50)
		m[ref] = []dag.Node{folha("x"), folha("y")}
		nodes = append(nodes, filho(fmt.Sprintf("s%d", i), ref))
	}
	r := acervo(m)
	ini := time.Now()
	nivel, err := dag.CalcularNivel(nodes, r)
	gasto := time.Since(ini)
	if err != nil {
		t.Fatalf("CalcularNivel falhou: %v", err)
	}
	if nivel != dag.NivelMicro {
		t.Errorf("quero MICRO, obtive %s", nivel)
	}
	if gasto > 100*time.Millisecond {
		t.Errorf("CalcularNivel levou %v, teto 100ms", gasto)
	}
	ini = time.Now()
	if _, err := dag.ContarEtapas(nodes, r); err != nil {
		t.Fatalf("ContarEtapas falhou: %v", err)
	}
	if gasto := time.Since(ini); gasto > 100*time.Millisecond {
		t.Errorf("ContarEtapas levou %v, teto 100ms", gasto)
	}
}
