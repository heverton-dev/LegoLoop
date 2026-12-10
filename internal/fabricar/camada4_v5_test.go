package fabricar_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
	"github.com/heverton-dev/LegoLoop/internal/fabricar"
	"github.com/heverton-dev/LegoLoop/internal/matriz"
)

// pecasV5 devolve 3 peças: o DAG v5 exige ao menos 3 etapas.
func pecasV5() []matriz.Entrada {
	p := goodPieces()
	dir := os.TempDir()
	gama := skillApta("gama", filepath.Join(dir, "s", "gama", "SKILL.md"), 0.7, "publicar")
	gama.Perfil.CasosDeUso = []string{"entrega"}
	return append(p, gama)
}

func rodarDialeto(t *testing.T, pecas []matriz.Entrada, dialeto string, seco bool) *rig {
	t.Helper()
	r := newRig(t, pecas)
	r.req.Dialeto = dialeto
	r.req.DryRun = seco
	if len(pecas) > 2 {
		r.llm.needs = `{"natureza": "software", "etapas": ["construir", "verificar", "publicar"], "casos": ["tdd", "verificacao-de-qualidade", "entrega"]}`
	}
	return r
}

func TestCamada4V5(t *testing.T) {
	res := rodarDialeto(t, pecasV5(), "v5", true).run(t)
	caminho := res.Artifacts.DagV5Path
	if caminho == "" {
		t.Fatalf("o dialeto v5 deve informar o DAG v5: avisos %v", res.Warnings)
	}
	legado := strings.TrimSuffix(res.Artifacts.DagIsoPath, ".json") + ".v5.json"
	if caminho != legado {
		t.Errorf("o DAG v5 fica ao lado do legado:\n%s\n%s", caminho, legado)
	}
}

func TestCamada4V5Legado(t *testing.T) {
	for _, d := range []string{"", "legado"} {
		res := rodarDialeto(t, pecasV5(), d, true).run(t)
		if res.Artifacts.DagV5Path != "" {
			t.Errorf("dialeto %q não grava DAG v5: %s", d, res.Artifacts.DagV5Path)
		}
		if res.Artifacts.DagIsoPath == "" {
			t.Errorf("dialeto %q mantém o DAG legado", d)
		}
	}
}

func TestCamada4V5Grava(t *testing.T) {
	res := rodarDialeto(t, pecasV5(), "v5", false).run(t)
	b, err := os.ReadFile(res.Artifacts.DagV5Path)
	if err != nil {
		t.Fatalf("o DAG v5 deve existir em disco: %v (avisos %v)", err, res.Warnings)
	}
	if rv := v5.Validar(b, v5.Opcoes{}); !rv.Aprovado {
		t.Errorf("o DAG v5 gravado deve passar no validador: %+v", rv.Erros)
	}
	if _, err := os.Stat(res.Artifacts.DagIsoPath); err != nil {
		t.Errorf("o DAG legado continua gravado: %v", err)
	}
}

func TestCamada4V5Recusa(t *testing.T) {
	for _, d := range []string{"v4", "V5", "v5.3", " v5"} {
		r := rodarDialeto(t, goodPieces(), d, true)
		_, err := fabricar.Fabricar(context.Background(), r.req, r.deps)
		if !errors.Is(err, fabricar.ErrInvalidRequest) {
			t.Errorf("dialeto %q deve falhar com ErrInvalidRequest: %v", d, err)
		}
		if r.llm.total() != 0 {
			t.Errorf("dialeto %q deve falhar antes do LLM (chamadas %d)", d, r.llm.total())
		}
	}
}

func TestCamada4V5Pequeno(t *testing.T) {
	res := rodarDialeto(t, goodPieces(), "v5", true).run(t)
	if res.Artifacts.DagV5Path != "" || res.Artifacts.DagIsoPath == "" {
		t.Errorf("processo pequeno fica só com o DAG legado: %+v", res.Artifacts)
	}
	if !strings.Contains(strings.Join(res.Warnings, "\n"), "DAG v5 exige 3") {
		t.Errorf("processo pequeno deve avisar: %v", res.Warnings)
	}
}
