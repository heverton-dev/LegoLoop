package studiocaderno

import (
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
)

//go:embed assets
var assetsFS embed.FS

// semTravessao troca travessão e meia-risca pelo separador circular (AC-SEP-001).
func semTravessao(s string) string {
	return regexp.MustCompile(`\s*[`+travessao+meiaRisca+`](?:\s*[`+travessao+meiaRisca+`])*\s*`).ReplaceAllString(s, " • ")
}

// tx escapa texto visível e remove o travessão.
func tx(s string) string { return html.EscapeString(semTravessao(s)) }

// ptbr formata número com vírgula decimal.
func ptbr(v float64, casas int) string {
	return strings.Replace(strconv.FormatFloat(v, 'f', casas, 64), ".", ",", 1)
}

// limparDados tira o travessão de todo texto que o caderno mostra.
func limparDados(d Dados) Dados {
	d.Nome, d.Logo = semTravessao(d.Nome), semTravessao(d.Logo)
	folhas := make([]Folha, len(d.Folhas))
	for i, f := range d.Folhas {
		f.Rota.Titulo = semTravessao(f.Rota.Titulo)
		folhas[i] = f
	}
	d.Folhas = folhas
	pend := make([]Pendencia, len(d.Pendencias))
	for i, p := range d.Pendencias {
		pend[i] = Pendencia{Rota: p.Rota, Texto: semTravessao(p.Texto)}
	}
	d.Pendencias = pend
	return d
}

// Renderizar monta o caderno em um HTML só, sem recurso externo, que abre por file://.
func Renderizar(d Dados) ([]byte, error) {
	d = limparDados(d)
	css, err := assetsFS.ReadFile("assets/caderno.css")
	if err != nil {
		return nil, err
	}
	js, err := assetsFS.ReadFile("assets/caderno.js")
	if err != nil {
		return nil, err
	}
	dadosJSON, err := dadosParaJS(d)
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	b.WriteString("<!doctype html>\n<html lang=\"pt-BR\">\n" + cabecaHTML(d, string(css)) + "<body>\n" + topoHTML(d) + "<main>\n" + capaHTML(d))
	for _, f := range d.Folhas {
		b.WriteString(folhaHTML(d, f))
	}
	b.WriteString(planoHTML(d) + "</main>\n" + rodapeHTML() + scriptsHTML(d, dadosJSON, string(js)) + "</body>\n</html>\n")
	return []byte(b.String()), nil
}

func cabecaHTML(d Dados, css string) string {
	icone := base64.StdEncoding.EncodeToString([]byte(d.Logo))
	return "<head>\n<meta charset=\"utf-8\">\n<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n" +
		"<title>Caderno de Auditoria • " + tx(d.Nome) + "</title>\n" +
		"<link rel=\"icon\" type=\"image/svg+xml\" href=\"data:image/svg+xml;base64," + icone + "\">\n" +
		"<style>\n" + css + "</style>\n<style>:root { --kf-app-brand: " + html.EscapeString(d.Cor) + "; }</style>\n</head>\n"
}

// partirNome separa "Studio Concur" em "Studio" e "Concur" para os pesos 900 e 300 do cabeçalho.
func partirNome(nome string) (string, string) {
	partes := strings.Fields(nome)
	if len(partes) < 2 {
		return nome, ""
	}
	return partes[0], strings.Join(partes[1:], " ")
}

func topoHTML(d Dados) string {
	primeiro, resto := partirNome(d.Nome)
	var b strings.Builder
	b.WriteString("<header class=\"topo\" id=\"topo\">\n<span class=\"logo\" aria-hidden=\"true\">" + d.Logo + "</span>\n")
	fmt.Fprintf(&b, "<span class=\"nome\"><b>%s</b> <i>%s</i></span>\n", tx(primeiro), tx(resto))
	fmt.Fprintf(&b, "<span class=\"contador\" id=\"contador\">Folha 1 de %d</span>\n", len(d.Folhas)+2)
	b.WriteString("<nav class=\"rotas\" aria-label=\"Folhas do caderno\">\n<button type=\"button\" data-folha=\"capa\">Capa</button>\n")
	for _, f := range d.Folhas {
		fmt.Fprintf(&b, "<button type=\"button\" data-folha=\"%s\">%s</button>\n", f.ID, tx(f.Rota.Titulo))
	}
	b.WriteString("<button type=\"button\" data-folha=\"plano\">Plano &amp; Prompt</button>\n</nav>\n")
	b.WriteString("<button type=\"button\" class=\"btn\" id=\"btn-imprimir\">" + iconeImprimir() + "Imprimir PDF</button>\n</header>\n")
	return b.String()
}

func iconeImprimir() string {
	return `<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M7 9V4h10v5M7 17H5a1 1 0 0 1-1-1v-5a2 2 0 0 1 2-2h12a2 2 0 0 1 2 2v5a1 1 0 0 1-1 1h-2M7 14h10v6H7z"/></svg>`
}

func rodapeHTML() string {
	return "<footer class=\"app-credits\"><span>Licença MIT</span><span>© 2026 Desenvolvido por Heverton Eduardo Peres</span></footer>\n"
}

type dadosJS struct {
	Slug       string      `json:"slug"`
	Nome       string      `json:"nome"`
	Comando    string      `json:"comando"`
	Folhas     []Folha     `json:"folhas"`
	Pendencias []Pendencia `json:"pendencias"`
}

// ComandoDeRegeracao é o comando que o prompt manda rodar ao fim da iteração.
func ComandoDeRegeracao(d Dados) string {
	c := "legoloop studio-caderno gerar --slug " + d.Slug
	if d.Onda != "" {
		c += " --onda " + d.Onda
	}
	return c
}

func dadosParaJS(d Dados) (string, error) {
	folhas, pend := d.Folhas, d.Pendencias
	if folhas == nil {
		folhas = []Folha{}
	}
	if pend == nil {
		pend = []Pendencia{}
	}
	raw, err := json.Marshal(dadosJS{Slug: d.Slug, Nome: d.Nome, Comando: ComandoDeRegeracao(d), Folhas: folhas, Pendencias: pend})
	return string(raw), err
}

func scriptsHTML(d Dados, dadosJSON, js string) string {
	return "<div class=\"lightbox\" id=\"lightbox\" role=\"dialog\" aria-modal=\"true\" aria-label=\"Print ampliado\">" +
		"<button type=\"button\" class=\"btn fechar\">Fechar (Esc)</button><img alt=\"\"></div>\n" +
		"<div class=\"toast\" id=\"toast\" role=\"status\" aria-live=\"polite\"></div>\n" +
		"<script type=\"application/json\" id=\"dados\">" + dadosJSON + "</script>\n" +
		"<script>const ROUND_ID = '" + d.Rodada + "';</script>\n<script>\n" + js + "</script>\n"
}
