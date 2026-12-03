package videorea

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func compileBookPDF(bookDir, slug, repoRoot string) error {
	if err := assembleBookMarkdown(bookDir); err != nil {
		return err
	}
	pandocBin, errP := exec.LookPath("pandoc")
	typstBin, errT := exec.LookPath("typst")
	if errP != nil || errT != nil || typstBin == "" {
		return nil
	}
	hasTemplate := prepareBookTemplateAssets(bookDir, repoRoot)
	outName := fmt.Sprintf("%s.pdf", slug)
	args := []string{"livro.md", "--pdf-engine", "typst", "-o", outName}
	if hasTemplate {
		args = []string{"livro.md", "--template", "ativos/livro.typst", "--pdf-engine", "typst", "-o", outName}
	}
	cmd := exec.Command(pandocBin, args...)
	cmd.Dir = bookDir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("videorea: falha compilando PDF LegoPress (%v): %s", err, strings.TrimSpace(string(out)))
	}
	return validateCompiledPDF(filepath.Join(bookDir, outName))
}

func assembleBookMarkdown(bookDir string) error {
	partOrder := []string{
		"00-frontmatter.md",
		"01-fundacao.md",
		"02-matriz-original.md",
		"03-guias-autorais.md",
		"04-arquitetura-dag.md",
		"05-operacao-e-execucao.md",
	}
	var buf strings.Builder
	for i, name := range partOrder {
		data, err := os.ReadFile(filepath.Join(bookDir, "partes", name))
		if err != nil {
			return err
		}
		text := string(data)
		if i > 0 {
			text = sanitizeBodyHorizontalRules(text)
		}
		buf.WriteString(text)
		buf.WriteString("\n\n")
	}
	return os.WriteFile(filepath.Join(bookDir, "livro.md"), []byte(buf.String()), 0o644)
}

func sanitizeBodyHorizontalRules(body string) string {
	lines := strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) == "---" {
			lines[i] = "***"
		}
	}
	return strings.Join(lines, "\n")
}

func prepareBookTemplateAssets(bookDir, repoRoot string) bool {
	tmplSrc := findTemplateAsset(repoRoot, filepath.Join("docs", "templates", "TEMPLATE_BOOK.typst"))
	if tmplSrc == "" {
		return false
	}
	ativosDir := filepath.Join(bookDir, "ativos")
	if err := copyFile(tmplSrc, filepath.Join(ativosDir, "livro.typst")); err != nil {
		return false
	}
	svgSrc := findTemplateAsset(repoRoot, filepath.Join("ativos", "lego_cover_blocks.svg"))
	if svgSrc != "" {
		_ = copyFile(svgSrc, filepath.Join(ativosDir, "lego_cover_blocks.svg"))
	} else {
		minimalSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="120" height="40"><rect width="36" height="36" rx="4" fill="#16a34a"/></svg>`
		_ = os.WriteFile(filepath.Join(ativosDir, "lego_cover_blocks.svg"), []byte(minimalSVG), 0o644)
	}
	return true
}

func findTemplateAsset(repoRoot, rel string) string {
	candidates := []string{filepath.Join(repoRoot, rel)}
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, filepath.Join(wd, rel))
	}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c
		}
	}
	return ""
}

func validateCompiledPDF(pdfPath string) error {
	data, err := os.ReadFile(pdfPath)
	if err != nil {
		return err
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) || !bytes.Contains(data, []byte("endobj")) {
		return fmt.Errorf("videorea: PDF gerado em %s é inválido", pdfPath)
	}
	return nil
}
