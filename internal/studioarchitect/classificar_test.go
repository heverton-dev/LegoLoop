package studioarchitect

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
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
	sem, err := Classificar(Config{Slug: "agenda", Porte: PorteMicro, Dest: t.TempDir()})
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
	com, err := Classificar(Config{Slug: "agenda", Porte: PorteMicro, Legado: true, Dest: t.TempDir()})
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

func TestClassificarCarregaTierDBEEdgePorPorte(t *testing.T) {
	casos := []struct {
		porte Porte
		edge  bool
		n02   []string
		n04   []string
	}{
		{PorteMicro, false, []string{"CORE-GO", "CORE-OPS"}, []string{"CORE-GO", "CORE-UI"}},
		{PorteMicro, true, []string{"CORE-GO", "CORE-OPS"}, []string{"CORE-GO", "CORE-UI", "EDGE-OFFLINE"}},
		{PorteMedio, false, []string{"CORE-GO", "CORE-OPS", "TIER-DB"}, []string{"CORE-GO", "CORE-UI", "TIER-DB"}},
		{PorteMacro, true, []string{"CORE-GO", "CORE-OPS", "TIER-DB"}, []string{"CORE-GO", "CORE-UI", "TIER-DB", "EDGE-OFFLINE"}},
	}
	for _, c := range casos {
		got, err := Classificar(Config{Slug: "agenda", Porte: c.porte, Edge: c.edge, Dest: t.TempDir()})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got.Modulos["n02"], c.n02) || !reflect.DeepEqual(got.Modulos["n04"], c.n04) || got.Edge != c.edge {
			t.Fatalf("%s edge=%v: obteve %+v", c.porte, c.edge, got)
		}
	}
}

func somaArq(t *testing.T, caminho string) string {
	t.Helper()
	raw, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatal(err)
	}
	soma := sha256.Sum256(raw)
	return hex.EncodeToString(soma[:])
}

func TestClassificarGravaSpecAppEBastaoComSHA256(t *testing.T) {
	dest, ins := t.TempDir(), t.TempDir()
	spec := filepath.Join(ins, "spec_01_agenda.md")
	bastao := filepath.Join(ins, "bastao.md")
	escreverArq(t, ins, "spec_01_agenda.md", "# spec do app\n")
	escreverArq(t, ins, "bastao.md", "# bastao\n")
	c, err := Classificar(Config{Slug: "agenda", Porte: PorteMicro, SpecApp: spec, Bastao: bastao, Dest: dest})
	if err != nil {
		t.Fatal(err)
	}
	if c.SpecApp == nil || c.SpecApp.SHA256 != somaArq(t, spec) || c.Bastao == nil || c.Bastao.SHA256 != somaArq(t, bastao) {
		t.Fatalf("refs inesperadas: %+v", c)
	}
	var got Classificacao
	if err := json.Unmarshal([]byte(lerArq(t, dest, "porte.json")), &got); err != nil {
		t.Fatal(err)
	}
	if got.SpecApp.Caminho != filepath.ToSlash(spec) || got.SpecApp.SHA256 != c.SpecApp.SHA256 || got.Bastao.Caminho != filepath.ToSlash(bastao) {
		t.Fatalf("porte.json divergente: %+v", got)
	}
}

func TestClassificarSemInsumosNaoGravaRefs(t *testing.T) {
	dest := t.TempDir()
	c, err := Classificar(Config{Slug: "agenda", Porte: PorteMicro, Dest: dest})
	if err != nil || c.SpecApp != nil || c.Bastao != nil {
		t.Fatalf("sem flags não há refs: %+v %v", c, err)
	}
	if strings.Contains(lerArq(t, dest, "porte.json"), "spec_app") {
		t.Fatal("porte.json não deve citar spec_app sem a flag")
	}
}

func TestClassificarInsumoAusenteNaoGravaPorte(t *testing.T) {
	ins := t.TempDir()
	escreverArq(t, ins, "ok.md", "x\n")
	casos := map[string]Config{
		"spec-app ausente": {SpecApp: filepath.Join(ins, "nao-existe.md")},
		"bastao ausente":   {Bastao: filepath.Join(ins, "nao-existe.md")},
		"spec-app pasta":   {SpecApp: ins},
	}
	for nome, cfg := range casos {
		cfg.Slug, cfg.Porte, cfg.Dest = "agenda", PorteMicro, t.TempDir()
		_, err := Classificar(cfg)
		if !errors.Is(err, ErrInsumoAusente) {
			t.Fatalf("%s: esperava ErrInsumoAusente, obteve %v", nome, err)
		}
		if _, e := os.Stat(filepath.Join(cfg.Dest, "porte.json")); !os.IsNotExist(e) {
			t.Fatalf("%s: porte.json não deve existir: %v", nome, e)
		}
	}
}

func TestSpecDoArchitectEmendaDatada(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "docs", "specs", "2026-12-02_SPEC_STUDIO_ARCHITECT.md"))
	if err != nil {
		t.Fatal(err)
	}
	texto := string(raw)
	cab := regexp.MustCompile(`(?m)^status:\s*(\w+)`).FindStringSubmatch(texto)
	corpo := regexp.MustCompile(`(?m)^> \*\*Status:\*\*\s*(\w+)`).FindStringSubmatch(texto)
	if cab == nil || corpo == nil || cab[1] != corpo[1] {
		t.Fatalf("cabeçalho e corpo devem mostrar o mesmo status: %v %v", cab, corpo)
	}
	for _, quer := range []string{"Emenda 1 (2026-12-02)", "spec_suite_studio_apps_v8.md", "--spec-app", "--bastao", "gate_test.go", "MAPA_MODULOS.md", "23 checks"} {
		if !strings.Contains(texto, quer) {
			t.Fatalf("a emenda deve citar %q", quer)
		}
	}
}

func insumosDoHarness(t *testing.T) (spec, bastao, mestre string) {
	t.Helper()
	ins := t.TempDir()
	escreverArq(t, ins, "spec_01_agenda.md", "# spec do app\n")
	escreverArq(t, ins, "bastao.md", "# bastao\n")
	escreverArq(t, ins, "spec_v8.md", "# spec v8\n")
	return filepath.Join(ins, "spec_01_agenda.md"), filepath.Join(ins, "bastao.md"), filepath.Join(ins, "spec_v8.md")
}

// AC-E03.3: porte.json registra spec_app, bastao e spec_mestre, cada um com SHA-256.
func TestClassificarGravaSpecMestreComSHA256(t *testing.T) {
	spec, bastao, mestre := insumosDoHarness(t)
	dest := t.TempDir()
	c, err := Classificar(Config{Slug: "agenda", Porte: PorteMicro, SpecApp: spec, Bastao: bastao, SpecMestre: mestre, Dest: dest})
	if err != nil {
		t.Fatal(err)
	}
	if c.SpecMestre == nil || c.SpecMestre.SHA256 != somaArq(t, mestre) || c.SpecMestre.Caminho != filepath.ToSlash(mestre) {
		t.Fatalf("spec_mestre: %+v", c.SpecMestre)
	}
	if !strings.Contains(lerArq(t, dest, "porte.json"), "spec_mestre") {
		t.Fatal("porte.json deve citar spec_mestre")
	}
	if _, err := Classificar(Config{Slug: "agenda", Porte: PorteMicro, SpecMestre: filepath.Join(dest, "nao-existe.md"), Dest: t.TempDir()}); !errors.Is(err, ErrInsumoAusente) {
		t.Fatalf("spec mestre ausente: %v", err)
	}
}

// O n02 do architect só aprova com as três entradas presentes e íntegras.
func TestValidarEntradasDoHarnessExigeAsTresComHashQueConfere(t *testing.T) {
	spec, bastao, mestre := insumosDoHarness(t)
	dest := t.TempDir()
	if err := ValidarEntradasHarness(dest); !errors.Is(err, ErrInsumoAusente) {
		t.Fatalf("sem porte.json: %v", err)
	}
	parciais := []Config{{SpecApp: spec, Bastao: bastao}, {SpecApp: spec, SpecMestre: mestre}, {Bastao: bastao, SpecMestre: mestre}}
	for i, p := range parciais {
		p.Slug, p.Porte, p.Dest = "agenda", PorteMicro, t.TempDir()
		if _, err := Classificar(p); err != nil {
			t.Fatal(err)
		}
		if err := ValidarEntradasHarness(p.Dest); !errors.Is(err, ErrInsumoAusente) {
			t.Fatalf("parcial %d: esperava ErrInsumoAusente, obteve %v", i, err)
		}
	}
	cheio := Config{Slug: "agenda", Porte: PorteMicro, SpecApp: spec, Bastao: bastao, SpecMestre: mestre, Dest: dest}
	if _, err := Classificar(cheio); err != nil {
		t.Fatal(err)
	}
	if err := ValidarEntradasHarness(dest); err != nil {
		t.Fatalf("as três presentes: %v", err)
	}
	if err := os.WriteFile(bastao, []byte("# bastao alterado\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ValidarEntradasHarness(dest); !errors.Is(err, ErrInsumoAusente) || !strings.Contains(err.Error(), "sha256") {
		t.Fatalf("hash que não confere: %v", err)
	}
	if err := os.Remove(spec); err != nil {
		t.Fatal(err)
	}
	if err := ValidarEntradasHarness(dest); !errors.Is(err, ErrInsumoAusente) {
		t.Fatalf("arquivo sumiu: %v", err)
	}
	escreverArq(t, dest, "porte.json", "{nao json")
	if err := ValidarEntradasHarness(dest); !errors.Is(err, ErrInsumoAusente) {
		t.Fatalf("porte.json inválido: %v", err)
	}
}
