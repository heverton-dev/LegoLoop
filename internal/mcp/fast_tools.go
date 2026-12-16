package mcp

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	limiteSaidaFast    = 8800
	maxOutlinePaths    = 40
	maxSearchMatches   = 100
	timeoutCheckPadrao = 60
	timeoutCheckMax    = 300
)

func runFast(tool string, args map[string]any) (string, error) {
	switch tool {
	case "batch_search":
		return wsBatchSearch(args)
	case "quick_outline":
		return wsQuickOutline(args)
	case "read_slices":
		return wsReadSlices(args)
	case "apply_edits":
		return wsApplyEdits(args)
	case "run_checks":
		return wsRunChecks(args)
	}
	return "", fmt.Errorf("fast: ferramenta desconhecida %q (use batch_search, quick_outline, read_slices, apply_edits, run_checks)", tool)
}

func resolverCwdFast(args map[string]any) string {
	cwd := strings.TrimSpace(strArg(args, "cwd", ""))
	if cwd == "" {
		return "."
	}
	return cwd
}

func resolverCaminhoRelativo(cwd, p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(cwd, p)
}

func cortarSaidaLimite(s string, limite int) string {
	if len(s) <= limite {
		return s
	}
	return s[:limite] + fmt.Sprintf("\n[saída truncada: %d bytes omitidos]", len(s)-limite)
}

func ignorarDirFast(nome string) bool {
	switch nome {
	case ".git", "node_modules", ".pytest_cache", "__pycache__", "dist", "vendor", ".venv", ".hyperframes":
		return true
	}
	return false
}

func intArgFast(m map[string]any, key string, padrao int) int {
	v, ok := m[key]
	if !ok || v == nil {
		return padrao
	}
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	case string:
		parsed, err := strconv.Atoi(strings.TrimSpace(n))
		if err == nil {
			return parsed
		}
	}
	return padrao
}

func boolArgFast(m map[string]any, key string, padrao bool) bool {
	v, ok := m[key]
	if !ok || v == nil {
		return padrao
	}
	b, ok := v.(bool)
	if !ok {
		return padrao
	}
	return b
}

// --- 1. batch_search ---

type buscaQuerySpec struct {
	Query      string
	Mode       string
	Glob       string
	MaxResults int
}

func extrairQueriesBatch(args map[string]any) ([]buscaQuerySpec, error) {
	raw, ok := args["queries"].([]any)
	if !ok || len(raw) == 0 {
		if q := strings.TrimSpace(strArg(args, "query", "")); q != "" {
			return []buscaQuerySpec{{
				Query:      q,
				Mode:       strings.ToLower(strArg(args, "mode", "text")),
				Glob:       strArg(args, "glob", ""),
				MaxResults: intArgFast(args, "max_results", 20),
			}}, nil
		}
		return nil, errors.New("ws.batch_search: uso arguments={queries:[{query[,mode,glob,max_results]}][,cwd]}")
	}
	specs := make([]buscaQuerySpec, 0, len(raw))
	for _, item := range raw {
		m, ok := item.(map[string]any)
		if !ok {
			if s, isStr := item.(string); isStr && strings.TrimSpace(s) != "" {
				specs = append(specs, buscaQuerySpec{Query: strings.TrimSpace(s), Mode: "text", MaxResults: 20})
				continue
			}
			continue
		}
		q := strings.TrimSpace(strArg(m, "query", ""))
		if q == "" {
			continue
		}
		mode := strings.ToLower(strings.TrimSpace(strArg(m, "mode", "text")))
		if mode == "" {
			mode = "text"
		}
		maxR := intArgFast(m, "max_results", 20)
		if maxR <= 0 {
			maxR = 20
		}
		if maxR > maxSearchMatches {
			maxR = maxSearchMatches
		}
		specs = append(specs, buscaQuerySpec{
			Query:      q,
			Mode:       mode,
			Glob:       strings.TrimSpace(strArg(m, "glob", "")),
			MaxResults: maxR,
		})
	}
	if len(specs) == 0 {
		return nil, errors.New("ws.batch_search: nenhuma consulta válida em queries")
	}
	return specs, nil
}

func wsBatchSearch(args map[string]any) (string, error) {
	cwd := resolverCwdFast(args)
	specs, err := extrairQueriesBatch(args)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	for i, sp := range specs {
		if i > 0 {
			out.WriteByte('\n')
		}
		bloco, err := executarBuscaUnica(cwd, sp)
		if err != nil {
			out.WriteString(fmt.Sprintf("=== [%d] %s (%s): ERRO %v ===\n", i+1, sp.Query, sp.Mode, err))
			continue
		}
		out.WriteString(bloco)
		if out.Len() >= limiteSaidaFast {
			break
		}
	}
	return cortarSaidaLimite(out.String(), limiteSaidaFast), nil
}

func executarBuscaUnica(cwd string, sp buscaQuerySpec) (string, error) {
	var re *regexp.Regexp
	var err error
	switch sp.Mode {
	case "regex":
		re, err = regexp.Compile(sp.Query)
		if err != nil {
			return "", fmt.Errorf("regex inválido %q: %w", sp.Query, err)
		}
	case "symbol":
		pat := `\b(?:func|type|class|def|interface|struct|enum|const|let|var|function)\b[^\n]*\b` + regexp.QuoteMeta(sp.Query) + `\b`
		re, err = regexp.Compile(pat)
		if err != nil {
			return "", err
		}
	case "text", "glob":
	default:
		return "", fmt.Errorf("mode inválido %q (use text, regex, glob, symbol)", sp.Mode)
	}

	var hits []string
	walkErr := filepath.WalkDir(cwd, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return nil
		}
		if d.IsDir() {
			if path != cwd && ignorarDirFast(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if len(hits) >= sp.MaxResults {
			return filepath.SkipAll
		}
		rel, errRel := filepath.Rel(cwd, path)
		if errRel != nil {
			rel = path
		}
		relSlash := filepath.ToSlash(rel)
		if sp.Mode == "glob" {
			okBase, _ := filepath.Match(sp.Query, d.Name())
			okRel, _ := filepath.Match(sp.Query, relSlash)
			if okBase || okRel {
				hits = append(hits, relSlash)
			}
			return nil
		}
		if sp.Glob != "" {
			okBase, _ := filepath.Match(sp.Glob, d.Name())
			okRel, _ := filepath.Match(sp.Glob, relSlash)
			if !okBase && !okRel {
				return nil
			}
		}
		info, infoErr := d.Info()
		if infoErr != nil || info.Size() > 512*1024 {
			return nil
		}
		data, rErr := os.ReadFile(path)
		if rErr != nil || strings.ContainsRune(string(data), '\x00') {
			return nil
		}
		linhas := strings.Split(string(data), "\n")
		for idx, linha := range linhas {
			matched := false
			if re != nil {
				matched = re.MatchString(linha)
			} else {
				matched = strings.Contains(linha, sp.Query)
			}
			if matched {
				trecho := strings.TrimSpace(strings.TrimRight(linha, "\r"))
				if len(trecho) > 160 {
					trecho = trecho[:160] + "..."
				}
				hits = append(hits, fmt.Sprintf("%s:%d: %s", relSlash, idx+1, trecho))
				if len(hits) >= sp.MaxResults {
					return filepath.SkipAll
				}
			}
		}
		return nil
	})
	if walkErr != nil {
		return "", walkErr
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("=== [%s] %q (%d match(es)) ===\n", sp.Mode, sp.Query, len(hits)))
	for _, h := range hits {
		b.WriteString(h)
		b.WriteByte('\n')
	}
	return b.String(), nil
}

// --- 2. quick_outline ---

func wsQuickOutline(args map[string]any) (string, error) {
	cwd := resolverCwdFast(args)
	paths := stringListArg(args, "paths")
	if len(paths) == 0 {
		if single := strings.TrimSpace(strArg(args, "path", "")); single != "" {
			paths = []string{single}
		}
	}
	if len(paths) == 0 {
		return "", errors.New("ws.quick_outline: uso arguments={paths:[...][,cwd]}")
	}
	if len(paths) > maxOutlinePaths {
		paths = paths[:maxOutlinePaths]
	}

	var out strings.Builder
	for i, p := range paths {
		if i > 0 {
			out.WriteByte('\n')
		}
		full := resolverCaminhoRelativo(cwd, p)
		itens, err := extrairOutlineArquivo(full)
		if err != nil {
			out.WriteString(fmt.Sprintf("=== %s (erro: %v) ===\n", p, err))
			continue
		}
		out.WriteString(fmt.Sprintf("=== %s (%d símbolo(s)) ===\n", p, len(itens)))
		for _, it := range itens {
			out.WriteString(it)
			out.WriteByte('\n')
		}
		if out.Len() >= limiteSaidaFast {
			break
		}
	}
	return cortarSaidaLimite(out.String(), limiteSaidaFast), nil
}

func extrairOutlineArquivo(caminho string) ([]string, error) {
	ext := strings.ToLower(filepath.Ext(caminho))
	if ext == ".go" {
		return outlineGoAST(caminho)
	}
	raw, err := os.ReadFile(caminho)
	if err != nil {
		return nil, err
	}
	linhas := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	switch ext {
	case ".py":
		return outlineRegexLinhas(linhas, `^\s*(?:async\s+)?(?:def|class)\s+[A-Za-z_][A-Za-z0-9_]*`), nil
	case ".ts", ".tsx", ".js", ".jsx", ".mjs":
		return outlineRegexLinhas(linhas, `^\s*(?:export\s+)?(?:default\s+)?(?:async\s+)?(?:function|class|interface|type|enum)\s+[A-Za-z_$][A-Za-z0-9_$]*`), nil
	case ".md":
		return outlineRegexLinhas(linhas, `^#{1,4}\s+.+`), nil
	case ".json":
		return outlineRegexLinhas(linhas, `^\s{0,2}"[^"]+"\s*:`), nil
	case ".yaml", ".yml":
		return outlineRegexLinhas(linhas, `^[A-Za-z0-9_-]+\s*:`), nil
	default:
		return outlineRegexLinhas(linhas, `^\s*(?:func|def|class|type|fn|pub\s+fn|struct|interface)\s+[A-Za-z_][A-Za-z0-9_]*`), nil
	}
}

func outlineGoAST(caminho string) ([]string, error) {
	fset := token.NewFileSet()
	arq, err := parser.ParseFile(fset, caminho, nil, 0)
	if err != nil {
		return nil, err
	}
	var itens []string
	for _, decl := range arq.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			l1 := fset.Position(d.Pos()).Line
			l2 := fset.Position(d.End()).Line
			prefix := "func "
			if d.Recv != nil && len(d.Recv.List) > 0 {
				prefix = "method "
			}
			itens = append(itens, fmt.Sprintf("L%d-%d: %s%s", l1, l2, prefix, d.Name.Name))
		case *ast.GenDecl:
			if d.Tok != token.TYPE {
				continue
			}
			for _, spec := range d.Specs {
				if ts, ok := spec.(*ast.TypeSpec); ok {
					l1 := fset.Position(ts.Pos()).Line
					l2 := fset.Position(ts.End()).Line
					itens = append(itens, fmt.Sprintf("L%d-%d: type %s", l1, l2, ts.Name.Name))
				}
			}
		}
	}
	return itens, nil
}

func outlineRegexLinhas(linhas []string, pattern string) []string {
	re := regexp.MustCompile(pattern)
	var itens []string
	for i, linha := range linhas {
		if re.MatchString(linha) {
			txt := strings.TrimRight(linha, " \t{:")
			if len(txt) > 120 {
				txt = txt[:120] + "..."
			}
			itens = append(itens, fmt.Sprintf("L%d: %s", i+1, txt))
		}
	}
	return itens
}

// --- 3. read_slices ---

func wsReadSlices(args map[string]any) (string, error) {
	cwd := resolverCwdFast(args)
	raw, ok := args["slices"].([]any)
	if !ok || len(raw) == 0 {
		return "", errors.New("ws.read_slices: uso arguments={slices:[{path,start_line[,end_line]}][,cwd]}")
	}
	var out strings.Builder
	for i, item := range raw {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		p := strings.TrimSpace(strArg(m, "path", ""))
		if p == "" {
			continue
		}
		startLine := intArgFast(m, "start_line", 1)
		if startLine < 1 {
			startLine = 1
		}
		endLine := intArgFast(m, "end_line", startLine+119)
		if endLine < startLine {
			endLine = startLine + 119
		}

		full := resolverCaminhoRelativo(cwd, p)
		rawBytes, err := os.ReadFile(full)
		if err != nil {
			if i > 0 {
				out.WriteByte('\n')
			}
			out.WriteString(fmt.Sprintf("=== %s (erro: %v) ===\n", p, err))
			continue
		}
		linhas := strings.Split(strings.ReplaceAll(string(rawBytes), "\r\n", "\n"), "\n")
		if startLine > len(linhas) {
			startLine = len(linhas)
		}
		if endLine > len(linhas) {
			endLine = len(linhas)
		}
		if i > 0 {
			out.WriteByte('\n')
		}
		out.WriteString(fmt.Sprintf("=== %s:%d-%d ===\n", p, startLine, endLine))
		for ln := startLine; ln <= endLine && ln >= 1; ln++ {
			out.WriteString(fmt.Sprintf("%d: %s\n", ln, linhas[ln-1]))
			if out.Len() >= limiteSaidaFast {
				return cortarSaidaLimite(out.String(), limiteSaidaFast), nil
			}
		}
	}
	return cortarSaidaLimite(out.String(), limiteSaidaFast), nil
}

// --- 4. apply_edits ---

type editHunkFast struct {
	Path       string
	OldText    string
	NewText    string
	ReplaceAll bool
}

func extrairEditsFast(args map[string]any) ([]editHunkFast, error) {
	raw, ok := args["edits"].([]any)
	if !ok || len(raw) == 0 {
		return nil, errors.New("ws.apply_edits: uso arguments={edits:[{path,old_text,new_text[,replace_all]}][,best_effort,cwd]}")
	}
	edits := make([]editHunkFast, 0, len(raw))
	for _, item := range raw {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		p := strings.TrimSpace(strArg(m, "path", ""))
		oldTxt := strArg(m, "old_text", "")
		if oldTxt == "" {
			oldTxt = strArg(m, "old", "")
		}
		newTxt := strArg(m, "new_text", "")
		if newTxt == "" && strArg(m, "new", "") != "" {
			newTxt = strArg(m, "new", "")
		}
		if p == "" || oldTxt == "" {
			return nil, errors.New("ws.apply_edits: cada edição requer path e old_text não vazio")
		}
		edits = append(edits, editHunkFast{
			Path:       p,
			OldText:    oldTxt,
			NewText:    newTxt,
			ReplaceAll: boolArgFast(m, "replace_all", false),
		})
	}
	if len(edits) == 0 {
		return nil, errors.New("ws.apply_edits: nenhuma edição válida fornecida")
	}
	return edits, nil
}

func wsApplyEdits(args map[string]any) (string, error) {
	cwd := resolverCwdFast(args)
	edits, err := extrairEditsFast(args)
	if err != nil {
		return "", err
	}
	bestEffort := boolArgFast(args, "best_effort", false)

	porArquivo := map[string][]editHunkFast{}
	var ordem []string
	for _, ed := range edits {
		full := resolverCaminhoRelativo(cwd, ed.Path)
		if _, exists := porArquivo[full]; !exists {
			ordem = append(ordem, full)
		}
		porArquivo[full] = append(porArquivo[full], ed)
	}
	sort.Strings(ordem)

	type planoArquivo struct {
		full         string
		rel          string
		novoConteudo string
		trocas       int
	}
	var prontos []planoArquivo
	var falhas []string

	for _, full := range ordem {
		lista := porArquivo[full]
		rel := lista[0].Path
		raw, rErr := os.ReadFile(full)
		if rErr != nil {
			falhas = append(falhas, fmt.Sprintf("%s: %v", rel, rErr))
			continue
		}
		buf := string(raw)
		trocas := 0
		var errArq error
		for idx, ed := range lista {
			n := strings.Count(buf, ed.OldText)
			if n == 0 {
				errArq = fmt.Errorf("%s (hunk %d): trecho não encontrado", rel, idx+1)
				break
			}
			if n > 1 && !ed.ReplaceAll {
				errArq = fmt.Errorf("%s (hunk %d): %d ocorrências sem replace_all", rel, idx+1, n)
				break
			}
			buf = strings.ReplaceAll(buf, ed.OldText, ed.NewText)
			trocas += n
		}
		if errArq != nil {
			falhas = append(falhas, errArq.Error())
			continue
		}
		prontos = append(prontos, planoArquivo{full: full, rel: rel, novoConteudo: buf, trocas: trocas})
	}

	if len(falhas) > 0 && !bestEffort {
		return "", fmt.Errorf("ws.apply_edits abortado (nenhum arquivo alterado): %s", strings.Join(falhas, "; "))
	}

	totalTrocas := 0
	var gravados []string
	for _, pl := range prontos {
		if wErr := os.WriteFile(pl.full, []byte(pl.novoConteudo), 0o644); wErr != nil {
			falhas = append(falhas, fmt.Sprintf("%s: escrita falhou: %v", pl.rel, wErr))
			continue
		}
		totalTrocas += pl.trocas
		gravados = append(gravados, fmt.Sprintf("%s (%d)", pl.rel, pl.trocas))
	}

	resumo := fmt.Sprintf("aplicadas %d substituições em %d arquivo(s): %s", totalTrocas, len(gravados), strings.Join(gravados, ", "))
	if len(falhas) > 0 {
		return "", fmt.Errorf("%s | falhas: %s", resumo, strings.Join(falhas, "; "))
	}
	return cortarSaidaLimite(resumo, limiteSaidaFast), nil
}

// --- 5. run_checks ---

type checkCmdSpec struct {
	Name    string
	Command string
	Cwd     string
}

type checkResultado struct {
	Name       string
	ExitCode   int
	DurationMs int64
	Output     string
}

func extrairChecksFast(args map[string]any, cwdPadrao string) ([]checkCmdSpec, error) {
	raw, ok := args["commands"].([]any)
	if !ok || len(raw) == 0 {
		return nil, errors.New("ws.run_checks: uso arguments={commands:[cmd|{name,command[,cwd]}][,timeout_sec,compact,cwd]}")
	}
	specs := make([]checkCmdSpec, 0, len(raw))
	for i, item := range raw {
		switch v := item.(type) {
		case string:
			cmdTxt := strings.TrimSpace(v)
			if cmdTxt != "" {
				specs = append(specs, checkCmdSpec{
					Name:    fmt.Sprintf("check-%d", i+1),
					Command: cmdTxt,
					Cwd:     cwdPadrao,
				})
			}
		case map[string]any:
			cmdTxt := strings.TrimSpace(strArg(v, "command", ""))
			if cmdTxt == "" {
				continue
			}
			nome := strings.TrimSpace(strArg(v, "name", fmt.Sprintf("check-%d", i+1)))
			subCwd := strings.TrimSpace(strArg(v, "cwd", cwdPadrao))
			specs = append(specs, checkCmdSpec{Name: nome, Command: cmdTxt, Cwd: subCwd})
		}
	}
	if len(specs) == 0 {
		return nil, errors.New("ws.run_checks: nenhum comando válido em commands")
	}
	return specs, nil
}

func executarCheckUnico(ctx context.Context, sp checkCmdSpec) checkResultado {
	inicio := time.Now()
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "powershell", "-NoProfile", "-NonInteractive", "-Command", sp.Command)
	} else {
		cmd = exec.CommandContext(ctx, shellDisponivel(), "-c", sp.Command)
	}
	if sp.Cwd != "" && sp.Cwd != "." {
		cmd.Dir = sp.Cwd
	}
	out, err := cmd.CombinedOutput()
	exitCode := 0
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = 1
		}
	}
	return checkResultado{
		Name:       sp.Name,
		ExitCode:   exitCode,
		DurationMs: time.Since(inicio).Milliseconds(),
		Output:     strings.TrimSpace(string(out)),
	}
}

func wsRunChecks(args map[string]any) (string, error) {
	cwdPadrao := resolverCwdFast(args)
	specs, err := extrairChecksFast(args, cwdPadrao)
	if err != nil {
		return "", err
	}
	timeoutSec := intArgFast(args, "timeout_sec", timeoutCheckPadrao)
	if timeoutSec <= 0 {
		timeoutSec = timeoutCheckPadrao
	}
	if timeoutSec > timeoutCheckMax {
		timeoutSec = timeoutCheckMax
	}
	compact := boolArgFast(args, "compact", true)

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSec)*time.Second)
	defer cancel()

	resultados := make([]checkResultado, len(specs))
	var wg sync.WaitGroup
	for i, sp := range specs {
		wg.Add(1)
		go func(idx int, spec checkCmdSpec) {
			defer wg.Done()
			resultados[idx] = executarCheckUnico(ctx, spec)
		}(i, sp)
	}
	wg.Wait()

	var out strings.Builder
	falhou := false
	for _, r := range resultados {
		status := "PASS"
		if r.ExitCode != 0 {
			status = "FAIL"
			falhou = true
		}
		out.WriteString(fmt.Sprintf("[%s] %s (exit=%d, %dms)\n", status, r.Name, r.ExitCode, r.DurationMs))
		if r.Output != "" && (!compact || r.ExitCode != 0) {
			trecho := resumoLinhasFinais(r.Output, 12)
			out.WriteString(trecho)
			out.WriteByte('\n')
		}
	}
	texto := cortarSaidaLimite(strings.TrimSpace(out.String()), limiteSaidaFast)
	if falhou {
		return "", errors.New(texto)
	}
	return texto, nil
}

func resumoLinhasFinais(s string, maxLinhas int) string {
	linhas := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	if len(linhas) <= maxLinhas {
		return strings.Join(linhas, "\n")
	}
	return "...\n" + strings.Join(linhas[len(linhas)-maxLinhas:], "\n")
}
