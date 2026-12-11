package v5

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"testing"
)

const (
	script53 = "oraculo/validate_dag_ir_v5.3.py"
	script54 = "oraculo54/validate_dag_ir_v5.4.py"
	schema54 = "oraculo54/dag-ir-v5.4.schema.json"
)

func decisaoGo(t *testing.T, arquivo string) string {
	t.Helper()
	if Validar(lerCaso(t, arquivo), Opcoes{}).Aprovado {
		return "PASS"
	}
	return "FAIL"
}

// TestParidadePython54 compara Go e Python em cada caso da suíte linters-v5.4.
// Casos marcados com oráculo 5.3 usam o validador Python v5.3 (prova que o 5.3 não mudou).
func TestParidadePython54(t *testing.T) {
	exigePython(t)
	n := 0
	for _, e := range carregarExpectativas(t) {
		if e.Suite != "linters-v5.4" {
			continue
		}
		n++
		script := script54
		if e.Oraculo == "5.3" {
			script = script53
		}
		saida, _, err := rodarPython(t, filepath.FromSlash(script), filepath.Join("testdata", "casos", e.Arquivo))
		if err != nil {
			t.Fatalf("%s: python falhou: %v", e.Caso, err)
		}
		var r struct {
			Status string `json:"status"`
		}
		if err := json.Unmarshal([]byte(saida), &r); err != nil {
			t.Fatalf("%s: saída do python inválida: %v", e.Caso, err)
		}
		if go5 := decisaoGo(t, e.Arquivo); r.Status != go5 || r.Status != e.Python {
			t.Errorf("%s: python=%s go=%s esperado_python=%s", e.Caso, r.Status, go5, e.Python)
		}
	}
	if n != 7 {
		t.Fatalf("suíte linters-v5.4 tem %d casos, esperava 7", n)
	}
}

// TestOraculoSchema54 aplica o schema v5.4 aos casos do oráculo 5.4: o schema reprova se e só se o Go reprova.
func TestOraculoSchema54(t *testing.T) {
	exigePython(t)
	if _, cod, _ := rodarPython(t, "-c", "import jsonschema"); cod != 0 {
		t.Skip("pacote jsonschema ausente")
	}
	args := []string{filepath.Join("testdata", "oraculo_schema.py"), filepath.FromSlash(schema54)}
	var alvos []expectativa
	for _, e := range carregarExpectativas(t) {
		if e.Suite == "linters-v5.4" && e.Oraculo == "5.4" {
			alvos = append(alvos, e)
			args = append(args, filepath.Join("testdata", "casos", e.Arquivo))
		}
	}
	saida, cod, err := rodarPython(t, args...)
	if err != nil || cod != 0 {
		t.Fatalf("oraculo_schema.py falhou (código %d, erro %v): %s", cod, err, saida)
	}
	var achados map[string][]string
	if err := json.Unmarshal([]byte(saida), &achados); err != nil {
		t.Fatalf("saída inválida: %v", err)
	}
	for _, e := range alvos {
		decisaoSchema := "PASS"
		if len(achados[filepath.Join("testdata", "casos", e.Arquivo)]) > 0 {
			decisaoSchema = "FAIL"
		}
		if decisaoSchema != decisaoGo(t, e.Arquivo) {
			t.Errorf("%s: schema=%s go=%s", e.Caso, decisaoSchema, decisaoGo(t, e.Arquivo))
		}
	}
}

func idsDoCadastro() []string {
	var ids []string
	for _, l := range Linters() {
		ids = append(ids, l.ID)
	}
	sort.Strings(ids)
	return ids
}

func igual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestEspelhoLinters garante os mesmos ids no cadastro Go, no enum do schema v5.4 e no Python v5.4.
func TestEspelhoLinters(t *testing.T) {
	cadastro := idsDoCadastro()

	brutoSchema, err := os.ReadFile(filepath.FromSlash(schema54))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Properties struct {
			Nodes struct {
				Items struct {
					Properties struct {
						Linters struct {
							Items struct {
								Enum []string `json:"enum"`
							} `json:"items"`
						} `json:"deterministic_linters"`
					} `json:"properties"`
				} `json:"items"`
			} `json:"nodes"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(brutoSchema, &doc); err != nil {
		t.Fatal(err)
	}
	enum := doc.Properties.Nodes.Items.Properties.Linters.Items.Enum
	sort.Strings(enum)
	if !igual(cadastro, enum) {
		t.Errorf("enum do schema %v difere do cadastro %v", enum, cadastro)
	}

	brutoPy, err := os.ReadFile(filepath.FromSlash(script54))
	if err != nil {
		t.Fatal(err)
	}
	bloco := regexp.MustCompile(`LINTER_IDS = \{([^}]*)\}`).FindSubmatch(brutoPy)
	if bloco == nil {
		t.Fatal("LINTER_IDS ausente no Python v5.4")
	}
	var py []string
	for _, m := range regexp.MustCompile(`"([^"]+)"`).FindAllSubmatch(bloco[1], -1) {
		py = append(py, string(m[1]))
	}
	sort.Strings(py)
	if !igual(cadastro, py) {
		t.Errorf("LINTER_IDS do Python %v difere do cadastro %v", py, cadastro)
	}
}
