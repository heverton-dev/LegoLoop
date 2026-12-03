package studiocaderno

import (
	"fmt"
	"regexp"
	"strings"
)

// Validar confere o contrato do caderno (AC-REA-005 e AC-SEP-001) e devolve uma linha por falha.
// Lista vazia significa caderno dentro do contrato.
func Validar(raw []byte) []string {
	h := string(raw)
	var falhas []string
	for _, grupo := range []func(string) []string{validarIdentidade, validarTopo, validarCapa, validarFolhas, validarPlano, validarTipografia} {
		falhas = append(falhas, grupo(h)...)
	}
	return falhas
}

// ausentes devolve uma falha para cada trecho que não aparece em h.
func ausentes(h, escopo string, trechos ...string) []string {
	var out []string
	for _, t := range trechos {
		if !strings.Contains(h, t) {
			out = append(out, fmt.Sprintf("%s: ausente %q", escopo, t))
		}
	}
	return out
}

// exigirPadrao devolve uma falha quando a expressão não casa em h.
func exigirPadrao(h, escopo, expr, descricao string) []string {
	if regexp.MustCompile(expr).MatchString(h) {
		return nil
	}
	return []string{fmt.Sprintf("%s: %s", escopo, descricao)}
}

func validarIdentidade(h string) []string {
	falhas := exigirPadrao(h, "favicon", `<link rel="icon" type="image/svg\+xml" href="data:image/svg\+xml;base64,[A-Za-z0-9+/=]+"`, "favicon SVG da aplicação ausente na aba")
	falhas = append(falhas, exigirPadrao(h, "titulo", `(?s)<title>[^<]*•[^<]*</title>`, "o <title> deve usar o separador •")...)
	falhas = append(falhas, ausentes(h, "layout", "100dvh")...)
	return falhas
}

func validarTopo(h string) []string {
	falhas := ausentes(h, "topo", `<header class="topo" id="topo">`, `<span class="logo"`, `<span class="nome"><b>`, `<i>`, `id="contador"`,
		`<nav class="rotas"`, `data-folha="capa"`, `data-folha="plano"`, `id="btn-imprimir"`, "Imprimir PDF")
	falhas = append(falhas, exigirPadrao(h, "topo", `\.topo\s*\{[^}]*position:\s*sticky`, "o cabeçalho deve ser fixo (position: sticky)")...)
	falhas = append(falhas, exigirPadrao(h, "topo", `\.nome b\s*\{[^}]*font-weight:\s*900`, "o nome deve usar peso 900")...)
	falhas = append(falhas, exigirPadrao(h, "topo", `\.nome i\s*\{[^}]*font-weight:\s*300`, "a palavra do nome deve usar peso 300")...)
	return falhas
}

func validarCapa(h string) []string {
	return ausentes(h, "capa", `id="capa"`, "Pacote auditado", "Passo a Passo para Inicialização Local", "PORT=", "DATA_DIR=", "ADMIN_USER=", "ADMIN_PASS=")
}

func validarFolhas(h string) []string {
	folhas := regexp.MustCompile(`(?s)<section class="folha rota".*?</section>`).FindAllString(h, -1)
	if len(folhas) == 0 {
		return []string{"folhas: nenhuma folha de rota"}
	}
	falhas := exigirPadrao(h, "grade", `\.folha-grid\s*\{[^}]*grid-template-columns:\s*1fr 1fr;[^}]*gap:\s*20px`, "a grade deve usar 1fr 1fr com gap de 20px")
	falhas = append(falhas, ausentes(h, "lightbox", `id="lightbox"`, `role="dialog"`, "Escape")...)
	for _, f := range folhas {
		id := regexp.MustCompile(`id="([^"]+)"`).FindStringSubmatch(f)
		escopo := "folha"
		if id != nil {
			escopo += " " + id[1]
		}
		falhas = append(falhas, validarFolha(f, escopo)...)
	}
	return falhas
}

func validarFolha(f, escopo string) []string {
	falhas := ausentes(f, escopo, "Desktop 1280px", "Mobile 390px", `data-vp="desktop"`, `data-vp="mobile"`, `class="folha-grid"`,
		`class="metricas"`, "Peso", "Contraste WCAG", "studio-gate", "go test",
		"Aprovada", "Requer Iteração", "Incluir Anotação no Prompt", "Ver Prompt Final", "<textarea")
	if !strings.Contains(f, `<img src="data:image/png;base64,`) && !strings.Contains(f, `class="sem-print"`) {
		falhas = append(falhas, escopo+": sem print e sem aviso de print indisponível")
	}
	return falhas
}

func validarPlano(h string) []string {
	falhas := ausentes(h, "plano", `id="plano"`, "Copiar Prompt", `id="btn-copiar"`, "navigator.clipboard", "execCommand('copy')", "localStorage")
	falhas = append(falhas, exigirPadrao(h, "rodada", `const ROUND_ID = 'r[0-9]+';`, "ROUND_ID deve ser 'r1', 'r2', ...")...)
	m := regexp.MustCompile(`id="prompt-final" data-vazio="(true|false)"`).FindStringSubmatch(h)
	if m == nil {
		return append(falhas, "prompt: bloco sem data-vazio")
	}
	desligado := strings.Contains(h, `id="btn-copiar" disabled`)
	switch {
	case m[1] == "true" && (!desligado || !strings.Contains(h, MensagemSemIteracao)):
		falhas = append(falhas, "prompt: sem pendência, o bloco deve mostrar a mensagem de nenhuma iteração e manter Copiar Prompt desabilitado")
	case m[1] == "false" && desligado:
		falhas = append(falhas, "prompt: com pendência, Copiar Prompt deve estar habilitado")
	}
	return falhas
}

func validarTipografia(h string) []string {
	var falhas []string
	if i := strings.IndexAny(h, travessao+meiaRisca); i >= 0 {
		falhas = append(falhas, "AC-SEP-001: travessão encontrado; use apenas o separador •")
	}
	if regexp.MustCompile(`\b(?:alert|confirm|prompt)\s*\(`).MatchString(h) {
		falhas = append(falhas, "AC-UI-001: alert, confirm ou prompt nativo encontrado")
	}
	for _, r := range h {
		if r >= 0x1F000 || (r >= 0x2600 && r <= 0x27BF) {
			falhas = append(falhas, fmt.Sprintf("emoji encontrado: U+%04X", r))
			break
		}
	}
	return falhas
}
