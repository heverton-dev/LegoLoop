package artefato_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/caminhos"
	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/triagem"
)

func TestCadeiaFabricacaoDAGsCompostosValidos(t *testing.T) {
	processosCompostos := []struct {
		slug        string
		refsEsperad []string
	}{
		{"legoloop-fabricar-pecas", []string{"legoloop-fabricar-peca-unica", "legoloop-canonizar", "legoloop-auditoria-atomica"}},
		{"legoloop-fabricar-processos", []string{"legoloop-fabricar", "legoloop-canonizar", "legoloop-auditoria-processos"}},
		{"legoloop-fabricar-apps", []string{"legoloop-studio-apps", "legoloop-canonizar", "legoloop-auditoria-atomica"}},
		{"legoloop-cadeia-fabricacao", []string{"legoloop-ciclo", "legoloop-fabricar-pecas", "legoloop-fabricar-processos", "legoloop-fabricar-apps", "legoloop-homologacao"}},
		{"legoloop-canonizar", []string{"legoloop-piece-upgrader", "legoloop-fechar"}},
	}

	raiz := filepath.Join("..", "..", caminhos.DirProcessos)
	for _, tc := range processosCompostos {
		dir := filepath.Join(raiz, tc.slug)
		validarProcessoComposto(t, raiz, dir, tc.slug, tc.refsEsperad)
	}
	for _, slug := range []string{"legoloop-piece-upgrader", "legoloop-auditoria-processos"} {
		validarProcessoBase(t, filepath.Join(raiz, slug), slug)
	}
	raizSkills := filepath.Join("..", "..", "skills")
	for _, slug := range []string{
		"legoloop-fabricar-pecas",
		"legoloop-fabricar-processos",
		"legoloop-fabricar-apps",
		"legoloop-cadeia-fabricacao",
		"legoloop-piece-upgrader",
		"legoloop-auditoria-processos",
	} {
		validarSkillDoProcesso(t, raizSkills, slug)
	}
}

func validarSkillDoProcesso(t *testing.T, raizSkills, slug string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(raizSkills, slug, "SKILL.md"))
	if err != nil {
		t.Fatalf("%s: SKILL.md ausente: %v", slug, err)
	}
	if !strings.Contains(string(b), "name: "+slug) {
		t.Errorf("%s: SKILL.md sem frontmatter name: %s", slug, slug)
	}
}

func validarProcessoBase(t *testing.T, dir, slug string) {
	t.Helper()
	raw, err := os.ReadFile(caminhos.CaminhoDAG(dir))
	if err != nil {
		t.Fatalf("%s: falha ao ler grafo: %v", slug, err)
	}
	grafo, err := dag.Parse(raw)
	if err != nil {
		t.Fatalf("%s: grafo inválido: %v", slug, err)
	}
	ids := make([]string, 0, len(grafo.Nodes))
	for _, n := range grafo.Nodes {
		ids = append(ids, n.ID)
	}
	if err := triagem.Conferir(dir, ids); err != nil {
		t.Errorf("%s: triagem inválida: %v", slug, err)
	}
	anti, err := os.ReadFile(filepath.Join(dir, "ANTICORPOS.md"))
	if err != nil || strings.TrimSpace(string(anti)) == "" {
		t.Errorf("%s: ANTICORPOS.md ausente ou vazio (%v)", slug, err)
	}
}

func validarProcessoComposto(t *testing.T, raizProcessos, dir, slug string, refsEsperadas []string) {
	t.Helper()
	raw, err := os.ReadFile(caminhos.CaminhoDAG(dir))
	if err != nil {
		t.Fatalf("%s: falha ao ler grafo: %v", slug, err)
	}
	grafo, err := dag.Parse(raw)
	if err != nil {
		t.Fatalf("%s: grafo inválido: %v", slug, err)
	}
	if len(grafo.Nodes) != len(refsEsperadas) {
		t.Fatalf("%s: esperados %d nós, obtido %d", slug, len(refsEsperadas), len(grafo.Nodes))
	}
	ids := make([]string, 0, len(grafo.Nodes))
	for i, n := range grafo.Nodes {
		ids = append(ids, n.ID)
		if n.Type != dag.TypeSubprocesso || n.Ref != refsEsperadas[i] {
			t.Errorf("%s:%s: esperado subprocesso %q, obtido %q (%q)", slug, n.ID, refsEsperadas[i], n.Type, n.Ref)
		}
		if _, err := os.Stat(caminhos.CaminhoDAG(filepath.Join(raizProcessos, n.Ref))); err != nil {
			t.Errorf("%s:%s: subprocesso %q sem arquivo de grafo: %v", slug, n.ID, n.Ref, err)
		}
	}
	if err := triagem.Conferir(dir, ids); err != nil {
		t.Errorf("%s: triagem inválida: %v", slug, err)
	}
	anti, err := os.ReadFile(filepath.Join(dir, "ANTICORPOS.md"))
	if err != nil || strings.TrimSpace(string(anti)) == "" {
		t.Errorf("%s: ANTICORPOS.md ausente ou vazio (%v)", slug, err)
	}
}
