package migrar

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// excecoesLeituraBruta lista os arquivos de produção que leem o DAG sem dag.Ler e o motivo (D9 do ciclo 4).
// Um arquivo novo que leia o DAG sem dag.Ler reprova o teste; uma exceção que deixa de valer também.
var excecoesLeituraBruta = map[string]string{
	"internal/cli/validate_studio.go": "só confere o <slug>.studio.json derivado; o piloto não tem esse documento, então o swap não o afeta",
	"internal/migrar/migrar.go":       "núcleo do migrador do dialeto antigo; AC-NF.2 proíbe diff e lê o legado por definição",
	"internal/renomear/arquivos.go":   "troca de texto genérico em JSON ao renomear um Processo; não interpreta nós nem tipos",
}

// marcasDoNomeDoDAG são os jeitos de o código citar o arquivo do DAG.
var marcasDoNomeDoDAG = []string{"ArquivoDAG", "ArquivoProcessoDAG", "nomeDagProcesso", "pipe" + "line.dag"}

// chamadasDe conta as chamadas <pkg>.<nome>() de um arquivo, por AST.
func chamadasDe(t *testing.T, caminho, pkg string) map[string]int {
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
		if sel, ok := chamada.Fun.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok && id.Name == pkg {
				contagem[sel.Sel.Name]++
			}
		}
		return true
	})
	return contagem
}

// leDAGSemLer diz se o arquivo cita o nome do DAG, lê arquivo, decodifica JSON e não usa dag.Ler,
// legadoDoV5 nem dagbruto.DoLegado.
func leDAGSemLer(t *testing.T, rel string) bool {
	t.Helper()
	caminho := filepath.Join(raizRepositorio, rel)
	b, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatal(err)
	}
	cita := false
	for _, m := range marcasDoNomeDoDAG {
		cita = cita || strings.Contains(string(b), m)
	}
	if !cita || strings.Contains(string(b), "legadoDoV5(") || strings.Contains(string(b), "dagbruto.DoLegado(") {
		return false
	}
	os_, js := chamadasDe(t, caminho, "os"), chamadasDe(t, caminho, "json")
	le := os_["ReadFile"]+os_["Open"] > 0
	return le && js["Unmarshal"]+js["NewDecoder"] > 0 && chamadasDe(t, caminho, "dag")["Ler"] == 0
}

// TestLeituraBrutaDoDAG é a guarda do AC-E04.1: todo ponto de produção que lê o DAG sem dag.Ler
// tem exceção com motivo, e nenhuma exceção está velha.
func TestLeituraBrutaDoDAG(t *testing.T) {
	achados := map[string]bool{}
	for _, rel := range arquivosDeProducao(t) {
		if leDAGSemLer(t, rel) {
			achados[rel] = true
		}
	}
	var sobras []string
	for rel := range achados {
		if excecoesLeituraBruta[rel] == "" {
			sobras = append(sobras, rel)
		}
	}
	sort.Strings(sobras)
	for _, rel := range sobras {
		t.Errorf("%s lê o DAG sem dag.Ler e não tem exceção com motivo", rel)
	}
	for rel := range excecoesLeituraBruta {
		if !achados[rel] {
			t.Errorf("exceção velha: %s já não lê o DAG sem dag.Ler", rel)
		}
	}
}
