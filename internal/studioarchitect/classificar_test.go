package studioarchitect

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestClassificarPorteDecideMotor(t *testing.T) {
	casos := []struct {
		porte Porte
		tier  int
		motor string
	}{
		{PorteMicro, 1, "json_atomico"},
		{PorteMedio, 2, "sqlite_wal"},
		{PorteMacro, 3, "postgres_pgx"},
	}
	for _, c := range casos {
		got, err := Classificar(Config{Slug: "agenda", Porte: c.porte, Dest: t.TempDir()})
		if err != nil {
			t.Fatalf("porte %s: %v", c.porte, err)
		}
		if got.Tier != c.tier || got.Motor != c.motor || got.Porte != c.porte {
			t.Fatalf("porte %s: obteve %+v", c.porte, got)
		}
	}
}

func TestClassificarPorteInvalido(t *testing.T) {
	for _, p := range []Porte{"", "grande", "MICRO", "micro "} {
		_, err := Classificar(Config{Slug: "agenda", Porte: p, Dest: t.TempDir()})
		if !errors.Is(err, ErrPorteInvalido) {
			t.Fatalf("porte %q: esperava ErrPorteInvalido, obteve %v", p, err)
		}
	}
}

func TestClassificarSlugInvalido(t *testing.T) {
	for _, s := range []string{"", "Agenda", "minha-agenda", "minha agenda", "agenda2", "a/b", "..", "agendá"} {
		_, err := Classificar(Config{Slug: s, Porte: PorteMicro, Dest: t.TempDir()})
		if !errors.Is(err, ErrSlugInvalido) {
			t.Fatalf("slug %q: esperava ErrSlugInvalido, obteve %v", s, err)
		}
	}
}

func TestClassificarModulosLazy(t *testing.T) {
	sem, err := Classificar(Config{Slug: "agenda", Porte: PorteMedio, Dest: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	quer := map[string][]string{
		"n02": {"CORE-GO", "CORE-OPS"},
		"n04": {"CORE-GO", "CORE-UI"},
		"n05": {"QUALITY"},
	}
	if !reflect.DeepEqual(sem.Modulos, quer) {
		t.Fatalf("sem legado: obteve %v", sem.Modulos)
	}
	com, err := Classificar(Config{Slug: "agenda", Porte: PorteMedio, Legado: true, Dest: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	quer["n02"] = []string{"CORE-GO", "CORE-OPS", "REFACTOR"}
	if !reflect.DeepEqual(com.Modulos, quer) || !com.Legado {
		t.Fatalf("com legado: obteve %+v", com)
	}
}

func TestClassificarGravaPorteJSON(t *testing.T) {
	dest := t.TempDir()
	want, err := Classificar(Config{Slug: "agenda", Porte: PorteMacro, Dest: dest})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dest, "porte.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) == 0 || raw[0] != '{' {
		t.Fatalf("porte.json deve começar com { sem BOM: %q", raw[:min(len(raw), 8)])
	}
	var got Classificacao
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round-trip divergente: %+v != %+v", got, want)
	}
}

func TestClassificarDestInexistente(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "nao-existe")
	if _, err := Classificar(Config{Slug: "agenda", Porte: PorteMicro, Dest: dest}); err == nil {
		t.Fatal("dest inexistente deve falhar")
	}
}

func TestClassificarNaoDeixaTemporario(t *testing.T) {
	dest := t.TempDir()
	if _, err := Classificar(Config{Slug: "agenda", Porte: PorteMicro, Dest: dest}); err != nil {
		t.Fatal(err)
	}
	nomes, err := os.ReadDir(dest)
	if err != nil {
		t.Fatal(err)
	}
	if len(nomes) != 1 || nomes[0].Name() != "porte.json" {
		t.Fatalf("esperava só porte.json, obteve %v", nomes)
	}
}
