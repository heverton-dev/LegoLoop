package v5

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func lerTemplate(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("oraculo", "pipeline.dag.ir.v5.3.template.json"))
	if err != nil {
		t.Fatalf("lendo template: %v", err)
	}
	return b
}

func TestTemplate(t *testing.T) {
	template := lerTemplate(t)
	exigeCodigo(t, "template sem a opção", Validar(template, Opcoes{}), ErrV5Marcador)
	exigeAprovado(t, "template com a opção", Validar(template, Opcoes{PermitirMarcadores: true}))
	exigeAprovado(t, "resolvido", Validar(casoPorNome(t, "base_resolvido"), Opcoes{}))
}

func TestMarcadoresExtras(t *testing.T) {
	protocolo := func(r map[string]any) { r["_harness_conformation_protocol"] = map[string]any{"x": "y"} }
	exigeCodigo(t, "protocolo sem opção", Validar(mutar(t, protocolo), Opcoes{}), ErrV5Marcador)
	exigeAprovado(t, "protocolo com opção", Validar(mutar(t, protocolo), Opcoes{PermitirMarcadores: true}))
	marca := func(r map[string]any) { sub(r, "metadata")["domain"] = "{{DOMINIO}}" }
	exigeCodigo(t, "marcador solto", Validar(mutar(t, marca), Opcoes{}), ErrV5Marcador)
}

func TestTemMarcador(t *testing.T) {
	casos := map[string]bool{"{{A}}": true, "x {{A_B}} y": true, "{{}}": false, "{A}": false, "{{A}": false, "": false,
		"{{}}{{a}}": true, "{{{a}}": true, "{{a}b}}": false, strings.Repeat("{{", 300000): false}
	for s, quer := range casos {
		if temMarcador(s) != quer {
			t.Errorf("%q: esperava %v", s, quer)
		}
	}
}
