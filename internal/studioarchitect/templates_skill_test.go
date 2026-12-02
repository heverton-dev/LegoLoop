package studioarchitect

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// A skill guarda uma cópia dos templates para o agente ler. O motor embute os mesmos
// arquivos. Este teste impede que as duas cópias se afastem.
func TestTemplatesDaSkillIguaisAosEmbutidos(t *testing.T) {
	entradas, err := templatesFS.ReadDir("templates")
	if err != nil {
		t.Fatal(err)
	}
	if len(entradas) != 5 {
		t.Fatalf("esperava 5 templates embutidos, obteve %d", len(entradas))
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
