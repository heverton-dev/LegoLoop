package dag

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVideoEstudioDAG(t *testing.T) {
	caminho := filepath.Join("..", "..", "processos", "legoloop-video-estudio", "pipeline.dag.json")
	b, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatalf("lendo %s: %v", caminho, err)
	}
	d, err := Ler(b)
	if err != nil {
		t.Fatalf("Ler(%s): %v", caminho, err)
	}
	if len(d.Nodes) != 9 {
		t.Fatalf("len(Nodes) = %d, esperava 9", len(d.Nodes))
	}
	for _, id := range []string{"e00_preflight", "e08_entrega"} {
		n := d.Node(id)
		if n == nil || n.Type != TypeScript {
			t.Fatalf("nó %s deve ser %q, obtido %+v", id, TypeScript, n)
		}
	}
	gateNode := d.Node("e05_prompts_gate")
	if gateNode == nil || gateNode.Type != TypeStopGate {
		t.Fatalf("nó e05_prompts_gate deve ser %q, obtido %+v", TypeStopGate, gateNode)
	}
	estudo := d.Node("e02_estudo_estilo")
	if estudo == nil || estudo.Routing.Combo != "t-visao-128k" {
		t.Fatalf("nó e02_estudo_estilo deve usar combo t-visao-128k, obtido %+v", estudo)
	}
	entrega := d.Node("e08_entrega")
	if !strings.Contains(entrega.Output.Gate, "schema_valid('schemas/video_entrega.v1.json', 'out/08_entrega.json')") {
		t.Fatalf("gate de e08_entrega sem schema_valid esperado: %s", entrega.Output.Gate)
	}
}
