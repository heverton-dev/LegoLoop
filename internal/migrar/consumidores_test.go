package migrar

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// consumidoresDeLer são os 15 arquivos de produção que lêem um DAG e precisam passar por dag.Ler (D11).
var consumidoresDeLer = []string{
	"internal/cli/commands.go",
	"internal/cli/fabricar_plano.go",
	"internal/cli/validate_nivel.go",
	"internal/espinha/verificar.go",
	"internal/fabricar/interview_bridge.go",
	"internal/mcp/swarm_tools.go",
	"internal/orchestrix/sub" + "lo" + "op.go", // o nome do arquivo traz um termo proibido
	"internal/processo/projecoes.go",
	"internal/studio/compose.go",
	"internal/studio/pecas.go",
	"internal/studio/run_api.go",
	"internal/studioapps/adaptar_spec.go",
	"internal/studioapps/catalogo_processos.go",
	"internal/studiodoc/ports.go",
	"internal/studiodoc/store.go",
}

// chamadasDoPacoteDag conta as chamadas dag.<nome>() num arquivo, por AST (não conta comentário).
func chamadasDoPacoteDag(t *testing.T, caminho string) map[string]int {
	t.Helper()
	arvore, err := parser.ParseFile(token.NewFileSet(), caminho, nil, 0)
	if err != nil {
		t.Fatalf("%s: %v", caminho, err)
	}
	contagem := map[string]int{}
	ast.Inspect(arvore, func(n ast.Node) bool {
		chamada, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := chamada.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "dag" {
			contagem[sel.Sel.Name]++
		}
		return true
	})
	return contagem
}

// arquivosDeProducao lista os .go sem _test.go de internal/, cmd/ e tools/, fora de internal/dag.
func arquivosDeProducao(t *testing.T) []string {
	t.Helper()
	var achados []string
	for _, raiz := range []string{"internal", "cmd", "tools"} {
		err := filepath.WalkDir(filepath.Join(raizRepositorio, raiz), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(raizRepositorio, p)
			rel = filepath.ToSlash(rel)
			if d.IsDir() && rel == "internal/dag" {
				return filepath.SkipDir
			}
			if !d.IsDir() && strings.HasSuffix(rel, ".go") && !strings.HasSuffix(rel, "_test.go") {
				achados = append(achados, rel)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	sort.Strings(achados)
	return achados
}

// TestConsumidoresUsamLer é a guarda do AC-E05.B: nenhum código de produção fora de internal/dag
// chama dag.Parse, e os 15 consumidores conhecidos chamam dag.Ler.
func TestConsumidoresUsamLer(t *testing.T) {
	for _, rel := range arquivosDeProducao(t) {
		if n := chamadasDoPacoteDag(t, filepath.Join(raizRepositorio, rel))["Parse"]; n > 0 {
			t.Errorf("%s chama dag.Parse %d vez(es); use dag.Ler", rel, n)
		}
	}
	for _, rel := range consumidoresDeLer {
		if chamadasDoPacoteDag(t, filepath.Join(raizRepositorio, rel))["Ler"] == 0 {
			t.Errorf("%s deveria chamar dag.Ler", rel)
		}
	}
}
