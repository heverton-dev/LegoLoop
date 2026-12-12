package suggest

import (
	"fmt"
	"os"
	"strings"
)

// FormatarMarkdownComposicao gera um documento Markdown estruturado com as sugestões de composição.
func FormatarMarkdownComposicao(res ResultadoComposicao) string {
	var sb strings.Builder
	titulo := "Geral"
	if strings.TrimSpace(res.Tema) != "" {
		titulo = strings.TrimSpace(res.Tema)
	}
	fmt.Fprintf(&sb, "# Sugestões de Composição — %s\n\n", titulo)
	if len(res.Sugestoes) == 0 {
		sb.WriteString("Nenhuma composição encontrada para os critérios informados.\n")
		return sb.String()
	}
	for _, s := range res.Sugestoes {
		escreverSecaoSugestao(&sb, s)
	}
	return sb.String()
}

func escreverSecaoSugestao(sb *strings.Builder, s SugestaoComposicao) {
	pecas := make([]string, len(s.Pecas))
	for i, p := range s.Pecas {
		pecas[i] = "`" + p + "`"
	}
	fmt.Fprintf(sb, "## [%d] %s\n\n", s.Indice, s.NomeSugerido)
	fmt.Fprintf(sb, "- **Nome sugerido:** `%s`\n", s.NomeSugerido)
	fmt.Fprintf(sb, "- **Peças e processos:** %s\n", strings.Join(pecas, ", "))
	fmt.Fprintf(sb, "- **O que faz:** %s\n", s.ResumoParagrafo)
	fmt.Fprintf(sb, "- **Entrega:** %s\n", s.ResultadoFinal)
	fmt.Fprintf(sb, "- **Nota:** %.1f/10 (Combo: `%s`, ~%.1fs)\n\n", s.Nota, s.ComboEstimado, s.LatenciaEstS)
}

// GravarMarkdownTemporario salva o Markdown estruturado em arquivo temporário e retorna seu caminho.
func GravarMarkdownTemporario(res ResultadoComposicao) (string, error) {
	f, err := os.CreateTemp("", "legoloop-sugestoes-*.md")
	if err != nil {
		return "", err
	}
	caminho := f.Name()
	if err := f.Close(); err != nil {
		return "", err
	}
	if err := os.WriteFile(caminho, []byte(FormatarMarkdownComposicao(res)), 0o600); err != nil {
		return "", err
	}
	return caminho, nil
}
