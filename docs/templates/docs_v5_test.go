package templates_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// textosDialetoV5 são os documentos que precisam descrever o dialeto v5.
var textosDialetoV5 = []string{
	"AGENTS.md", "skills/legoloop-fabricar/SKILL.md", "P*_CRIACAO_NOVOS_*_LEGOLOOP.md",
	"docs/dags/README.md", "docs/templates/README.md",
}

func lerDaRaiz(t *testing.T, rel string) string {
	t.Helper()
	alvo := filepath.Join("..", "..", filepath.FromSlash(rel))
	if achados, err := filepath.Glob(alvo); err == nil && len(achados) == 1 {
		alvo = achados[0]
	}
	b, err := os.ReadFile(alvo)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// tetoAgentsBytes é o teto do AGENTS.md pela lei de governança viva.
const tetoAgentsBytes = 24000

// TestAgentsTeto cobre o critério de teto: o AGENTS.md cabe no teto e a lei do DAG v5 ocupa uma linha.
func TestAgentsTeto(t *testing.T) {
	texto := lerDaRaiz(t, "AGENTS.md")
	if len(texto) > tetoAgentsBytes {
		t.Errorf("AGENTS.md tem %d bytes; o teto é %d", len(texto), tetoAgentsBytes)
	}
	linhas := 0
	for _, l := range strings.Split(texto, "\n") {
		if strings.Contains(l, "--dialeto v5") {
			linhas++
		}
	}
	if linhas != 1 {
		t.Errorf("AGENTS.md cita --dialeto v5 em %d linhas, esperado 1", linhas)
	}
}

// TestDocsDialetoV5 cobre o AC-E05.1: cada texto cita a flag do dialeto e o template v5.
func TestDocsDialetoV5(t *testing.T) {
	for _, rel := range textosDialetoV5 {
		texto := lerDaRaiz(t, rel)
		for _, trecho := range []string{"--dialeto v5", "TEMPLATE_DAG_V5.json"} {
			if !strings.Contains(texto, trecho) {
				t.Errorf("%s não cita %q", rel, trecho)
			}
		}
	}
	for _, rel := range []string{"docs/dags/README.md", "docs/templates/README.md"} {
		if strings.Contains(lerDaRaiz(t, rel), "dag.v1.json") {
			t.Errorf("%s ainda cita dag.v1.json como schema vigente", rel)
		}
	}
}
