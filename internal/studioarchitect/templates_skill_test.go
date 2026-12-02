package studioarchitect

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A skill guarda uma cópia dos templates para o agente ler. O motor embute os mesmos
// arquivos. Este teste impede que as duas cópias se afastem.
func TestTemplatesDaSkillIguaisAosEmbutidos(t *testing.T) {
	entradas, err := templatesFS.ReadDir("templates")
	if err != nil {
		t.Fatal(err)
	}
	if len(entradas) != 7 {
		t.Fatalf("esperava 7 templates embutidos, obteve %d", len(entradas))
	}
	for _, e := range entradas {
		embutido, err := templatesFS.ReadFile("templates/" + e.Name())
		if err != nil {
			t.Fatal(err)
		}
		copia, err := os.ReadFile(filepath.Join("..", "..", "skills", "legoloop-studio-architect", "templates", e.Name()))
		if err != nil {
			t.Fatalf("a skill deve ter %s: %v", e.Name(), err)
		}
		if !bytes.Equal(embutido, copia) {
			t.Fatalf("%s difere entre a skill e o motor", e.Name())
		}
	}
}

// A SKILL carrega [TIER-DB] e [EDGE-OFFLINE] por seção de referência que existe no disco.
func TestSkillCarregaTierDBEEdgeOffline(t *testing.T) {
	base := filepath.Join("..", "..", "skills", "legoloop-studio-architect")
	raw, err := os.ReadFile(filepath.Join(base, "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	quer := map[string]string{
		"[TIER-DB]":      "references/go-vsa-architecture.md",
		"[EDGE-OFFLINE]": "references/design-system-pwa.md",
	}
	for tag, arq := range quer {
		linha := ""
		for _, l := range strings.Split(string(raw), "\n") {
			if strings.Contains(l, tag) && strings.Contains(l, arq) {
				linha = l
			}
		}
		if linha == "" {
			t.Fatalf("a SKILL deve ligar %s a %s", tag, arq)
		}
		if _, err := os.Stat(filepath.Join(base, filepath.FromSlash(arq))); err != nil {
			t.Fatalf("referência ausente: %v", err)
		}
	}
	for _, trecho := range []string{"`--edge`", "MAPA_MODULOS.md", "gate_test.go"} {
		if !strings.Contains(string(raw), trecho) {
			t.Fatalf("a SKILL deve citar %s", trecho)
		}
	}
}
