package studioarchitect

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type overlayBuild struct {
	Replace map[string]string `json:"Replace"`
}

// prepararOverlayLoopback gera um arquivo -overlay do Go em tmp trocando binds
// wildcard (:PORT, 0.0.0.0:PORT) por 127.0.0.1 para evitar pop-up do Firewall no Windows.
func prepararOverlayLoopback(dest, tmp string) (string, error) {
	absDest, err := filepath.Abs(dest)
	if err != nil {
		return "", err
	}
	arqs, err := arquivosGo(absDest)
	if err != nil {
		return "", err
	}
	replaces, err := gerarSubstituicoesLoopback(arqs, tmp)
	if err != nil || len(replaces) == 0 {
		return "", err
	}
	raw, err := json.Marshal(overlayBuild{Replace: replaces})
	if err != nil {
		return "", err
	}
	caminho := filepath.Join(tmp, "overlay-loopback.json")
	if err := os.WriteFile(caminho, raw, 0o600); err != nil {
		return "", err
	}
	return caminho, nil
}

func gerarSubstituicoesLoopback(arqs []string, tmp string) (map[string]string, error) {
	replaces := make(map[string]string)
	fset := token.NewFileSet()
	for i, orig := range arqs {
		alterado, mudou, err := reescreverArquivoLoopback(fset, orig)
		if err != nil {
			return nil, err
		}
		if !mudou {
			continue
		}
		copia := filepath.Join(tmp, fmt.Sprintf("loopback_%d.go", i))
		if err := os.WriteFile(copia, alterado, 0o600); err != nil {
			return nil, err
		}
		replaces[orig] = copia
	}
	return replaces, nil
}

func reescreverArquivoLoopback(fset *token.FileSet, caminho string) ([]byte, bool, error) {
	file, err := parser.ParseFile(fset, caminho, nil, parser.ParseComments)
	if err != nil {
		return nil, false, nil // código inválido segue para o erro normal do go build
	}
	varsAddr := coletarVarsAddr(file)
	var mudou bool
	ast.Inspect(file, func(n ast.Node) bool {
		if reescreverNoAddr(n, varsAddr) {
			mudou = true
		}
		return true
	})
	if !mudou {
		return nil, false, nil
	}
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, file); err != nil {
		return nil, false, err
	}
	return buf.Bytes(), true, nil
}

func coletarVarsAddr(file *ast.File) map[string]bool {
	vars := make(map[string]bool)
	registrar := func(e ast.Expr) {
		if id, ok := e.(*ast.Ident); ok {
			vars[id.Name] = true
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		if kv, ok := n.(*ast.KeyValueExpr); ok {
			if id, ok := kv.Key.(*ast.Ident); ok && id.Name == "Addr" {
				registrar(kv.Value)
			}
		}
		if c, ok := n.(*ast.CallExpr); ok {
			if idx, ok := indiceArgEndereco(c); ok && idx < len(c.Args) {
				registrar(c.Args[idx])
			}
		}
		return true
	})
	return vars
}

func indiceArgEndereco(c *ast.CallExpr) (int, bool) {
	sel, ok := c.Fun.(*ast.SelectorExpr)
	if !ok {
		return 0, false
	}
	switch sel.Sel.Name {
	case "ListenAndServe", "ListenAndServeTLS":
		return 0, true
	case "Listen", "ListenPacket", "ListenTCP":
		return 1, true
	}
	return 0, false
}

func reescreverNoAddr(n ast.Node, varsAddr map[string]bool) bool {
	switch x := n.(type) {
	case *ast.KeyValueExpr:
		if id, ok := x.Key.(*ast.Ident); ok && id.Name == "Addr" {
			return reescreverExprLoopback(x.Value)
		}
	case *ast.CallExpr:
		return reescreverChamadaAddr(x)
	case *ast.AssignStmt:
		return reescreverAtribuicaoAddr(x.Lhs, x.Rhs, varsAddr)
	case *ast.ValueSpec:
		return reescreverValueSpecAddr(x, varsAddr)
	}
	return false
}

func reescreverChamadaAddr(c *ast.CallExpr) bool {
	sel, ok := c.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	if sel.Sel.Name == "JoinHostPort" && len(c.Args) == 2 {
		return reescreverHostJoin(c.Args[0])
	}
	if idx, ok := indiceArgEndereco(c); ok && idx < len(c.Args) {
		return reescreverExprLoopback(c.Args[idx])
	}
	return false
}

func reescreverAtribuicaoAddr(lhs, rhs []ast.Expr, varsAddr map[string]bool) bool {
	var mudou bool
	for i := 0; i < len(lhs) && i < len(rhs); i++ {
		if id, ok := lhs[i].(*ast.Ident); ok && varsAddr[id.Name] {
			if reescreverExprLoopback(rhs[i]) {
				mudou = true
			}
		}
	}
	return mudou
}

func reescreverValueSpecAddr(v *ast.ValueSpec, varsAddr map[string]bool) bool {
	var mudou bool
	for i := 0; i < len(v.Names) && i < len(v.Values); i++ {
		if varsAddr[v.Names[i].Name] && reescreverExprLoopback(v.Values[i]) {
			mudou = true
		}
	}
	return mudou
}

func reescreverExprLoopback(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.BasicLit:
		return reescreverLitAddr(x)
	case *ast.BinaryExpr:
		if x.Op == token.ADD {
			if lit, ok := x.X.(*ast.BasicLit); ok {
				return reescreverPrefixoLit(lit)
			}
		}
	case *ast.CallExpr:
		return reescreverChamadaFormato(x)
	}
	return false
}

func reescreverChamadaFormato(c *ast.CallExpr) bool {
	sel, ok := c.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	if sel.Sel.Name == "JoinHostPort" && len(c.Args) == 2 {
		return reescreverHostJoin(c.Args[0])
	}
	if sel.Sel.Name == "Sprintf" && len(c.Args) >= 1 {
		if lit, ok := c.Args[0].(*ast.BasicLit); ok {
			return reescreverPrefixoLit(lit)
		}
	}
	return false
}

func reescreverHostJoin(host ast.Expr) bool {
	lit, ok := host.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return false
	}
	val, err := strconv.Unquote(lit.Value)
	if err != nil {
		return false
	}
	if val == "" || val == "0.0.0.0" || val == "::" {
		lit.Value = strconv.Quote("127.0.0.1")
		return true
	}
	return false
}

func reescreverLitAddr(lit *ast.BasicLit) bool {
	if lit.Kind != token.STRING {
		return false
	}
	val, err := strconv.Unquote(lit.Value)
	if err != nil {
		return false
	}
	novo, ok := substituirEnderecoWildcard(val)
	if !ok {
		return false
	}
	lit.Value = strconv.Quote(novo)
	return true
}

func reescreverPrefixoLit(lit *ast.BasicLit) bool {
	if lit.Kind != token.STRING {
		return false
	}
	val, err := strconv.Unquote(lit.Value)
	if err != nil {
		return false
	}
	for _, pref := range []string{":", "0.0.0.0:", "[::]:"} {
		if val == pref || (strings.HasPrefix(val, pref) && strings.HasPrefix(val[len(pref):], "%")) {
			lit.Value = strconv.Quote("127.0.0.1:" + val[len(pref):])
			return true
		}
	}
	return false
}

func substituirEnderecoWildcard(val string) (string, bool) {
	for _, pref := range []string{":", "0.0.0.0:", "[::]:"} {
		if strings.HasPrefix(val, pref) {
			porta := val[len(pref):]
			if porta != "" && apenasDigitos(porta) {
				return "127.0.0.1:" + porta, true
			}
		}
	}
	return "", false
}

func apenasDigitos(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
