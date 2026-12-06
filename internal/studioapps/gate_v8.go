package studioapps

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var reHeaderBlock = regexp.MustCompile(`(?is)<header\b[^>]*>.*?</header>`)

// ValidarContratoV8 verifica mecanicamente se um Studio App cumpre as leis da spec v8.
func ValidarContratoV8(raiz string) []string {
	var violacoes []string
	violacoes = append(violacoes, validarTokensV8(raiz)...)
	violacoes = append(violacoes, validarHTMLV8(raiz)...)
	violacoes = append(violacoes, validarCSSV8(raiz)...)
	violacoes = append(violacoes, validarAuthEBuildV8(raiz)...)
	return violacoes
}

func validarTokensV8(raiz string) []string {
	raw, err := os.ReadFile(filepath.Join(raiz, "web", "tokens", "tokens.css"))
	if err != nil {
		return []string{"web/tokens/tokens.css ausente"}
	}
	txt := string(raw)
	obrig := []string{"--kf-app-brand", "--kf-scroll-thumb", "--kf-surface-canvas", "--kf-text-primary"}
	var errs []string
	for _, tok := range obrig {
		if !strings.Contains(txt, tok) {
			errs = append(errs, "token obrigatorio ausente: "+tok)
		}
	}
	return errs
}

func validarHTMLV8(raiz string) []string {
	raw, err := os.ReadFile(filepath.Join(raiz, "web", "index.html"))
	if err != nil {
		return []string{"web/index.html ausente"}
	}
	txt := string(raw)
	var errs []string
	if hdr := reHeaderBlock.FindString(txt); hdr != "" {
		low := strings.ToLower(hdr)
		if strings.Contains(low, "<input") || strings.Contains(low, "badge") {
			errs = append(errs, "AC-HEADER-001: input ou badge proibido dentro de <header>")
		}
	}
	if !strings.Contains(txt, "app-credits") {
		errs = append(errs, "AC-FOOTER-001: rodape .app-credits ausente")
	}
	if !strings.Contains(txt, "app-botnav") || !strings.Contains(txt, "<svg") {
		errs = append(errs, "AC-BOTNAV-001: .app-botnav com SVG ausente")
	}
	return errs
}

func validarCSSV8(raiz string) []string {
	raw, err := os.ReadFile(filepath.Join(raiz, "web", "styles.css"))
	if err != nil {
		return []string{"web/styles.css ausente"}
	}
	txt := string(raw)
	var errs []string
	if !strings.Contains(txt, "100dvh") {
		errs = append(errs, "AC-UI-001: 100dvh ausente em web/styles.css")
	}
	if !strings.Contains(txt, "--kf-scroll-thumb") || !strings.Contains(txt, "3px") {
		errs = append(errs, "AC-SCROLL-001: regra de scrollbar 3px com --kf-scroll-thumb ausente")
	}
	if !strings.Contains(txt, "flex-shrink: 0") && !strings.Contains(txt, "flex-shrink:0") {
		errs = append(errs, "AC-FLEX-SHRINK-001: flex-shrink: 0 obrigatorio para evitar esmagamento em gavetas/modais")
	}
	return errs
}

func validarAuthEBuildV8(raiz string) []string {
	var errs []string
	authRaw, err := os.ReadFile(filepath.Join(raiz, "internal", "platform", "auth", "auth.go"))
	if err != nil || !strings.Contains(strings.ToLower(string(authRaw)), "hmac") {
		errs = append(errs, "AC-AUTH-001: auth.go deve assinar sessao com HMAC")
	}
	if buildRaw, err := os.ReadFile(filepath.Join(raiz, "build.bat")); err == nil {
		if !strings.Contains(string(buildRaw), "-H=windowsgui") {
			errs = append(errs, "AC-DESKTOP-WIN-001: build.bat deve gerar executavel -H=windowsgui")
		}
	}
	if _, err := os.Stat(filepath.Join(raiz, "web", "icon.ico")); err != nil {
		errs = append(errs, "AC-DESKTOP-WIN-001: web/icon.ico ausente")
	}
	return errs
}
