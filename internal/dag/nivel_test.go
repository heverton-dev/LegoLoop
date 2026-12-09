package dag_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
)

// dagComNivel monta um DAG mínimo válido; o trecho extra entra logo após o campo name.
func dagComNivel(extra string) []byte {
	return []byte(`{
  "name": "legoloop-teste-nivel",` + extra + `
  "nodes": [
    {
      "id": "n1",
      "type": "skill",
      "ref": "legoloop-x",
      "routing": {"mode": "manual", "model": "sonnet"},
      "output": {"artifact": "out/a.md", "gate": "file_exists('out/a.md')"}
    }
  ]
}`)
}

// AC-E01.1: Parse aceita nivel válido e o guarda no DAG.
func TestParseAceitaNivelValido(t *testing.T) {
	for _, v := range []dag.Nivel{dag.NivelNano, dag.NivelMicro, dag.NivelMacro, dag.NivelHiper, dag.NivelMega} {
		d, err := dag.Parse(dagComNivel(`"nivel": "` + string(v) + `",`))
		if err != nil {
			t.Fatalf("Parse com nivel %s falhou: %v", v, err)
		}
		if d.Nivel != v {
			t.Errorf("d.Nivel = %q, quero %q", d.Nivel, v)
		}
	}
}

// AC-E01.2: Parse recusa nivel desconhecido com ErrNivelInvalido.
func TestParseRecusaNivelDesconhecido(t *testing.T) {
	_, err := dag.Parse(dagComNivel(`"nivel": "GIGA",`))
	if !errors.Is(err, dag.ErrNivelInvalido) {
		t.Fatalf("quero ErrNivelInvalido, obtive %v", err)
	}
	if !strings.Contains(err.Error(), "GIGA") {
		t.Errorf("o erro deve citar o valor recusado: %v", err)
	}
}

// AC-E01.3: DAG sem nivel segue válido, com Nivel vazio, e não grava o campo ao serializar.
func TestParseSemNivelContinuaValido(t *testing.T) {
	d, err := dag.Parse(dagComNivel(``))
	if err != nil {
		t.Fatalf("Parse sem nivel falhou: %v", err)
	}
	if d.Nivel != "" {
		t.Errorf("d.Nivel = %q, quero vazio", d.Nivel)
	}
	raw, err := d.Marshal()
	if err != nil {
		t.Fatalf("Marshal falhou: %v", err)
	}
	if strings.Contains(string(raw), `"nivel":`) {
		t.Errorf("Marshal gravou nivel em DAG que não o declarou:\n%s", raw)
	}
}
