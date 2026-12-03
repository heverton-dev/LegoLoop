package studiocaderno

import (
	"fmt"
	"html"
	"strconv"
	"strings"
)

func classeNivel(nivel string) string {
	switch nivel {
	case nivelAAA:
		return "ok"
	case nivelAA, nivelSemMedicao:
		return "warn"
	}
	return "crit"
}

func classeStatus(status string) string {
	switch status {
	case statusAprovado:
		return "ok"
	case "reprovado":
		return "crit"
	}
	return "warn"
}

func metrica(rotulo, valor, classe string) string {
	return fmt.Sprintf("<div class=\"metrica\"><span>%s</span><strong class=\"%s\">%s</strong></div>", tx(rotulo), classe, tx(valor))
}

// valorContraste mostra a razão e o nível, ou só "sem medição" quando nenhum par pôde ser medido.
func valorContraste(c Contraste) string {
	if c.Pares == 0 {
		return c.Nivel
	}
	return ptbr(c.Razao, 2) + ":1 • " + c.Nivel
}

func capaHTML(d Dados) string {
	var b strings.Builder
	b.WriteString("<section class=\"folha ativa\" id=\"capa\" data-titulo=\"Capa\">\n<div class=\"capa\">\n")
	fmt.Fprintf(&b, "<div><h1>Caderno de Auditoria</h1><p class=\"sub\">%s • rodada %s • %s</p></div>\n", tx(d.Nome), tx(d.Rodada), tx(d.Data))
	b.WriteString(blocoExplicacao() + blocoPassoAPasso(d) + blocoResumo(d) + "</div>\n</section>\n")
	return b.String()
}

func blocoExplicacao() string {
	return `<div class="cartao"><h3>O que é este caderno</h3>
<p>Este caderno mostra cada tela do aplicativo como o usuário a vê, no computador e no celular.</p>
<p>Ele traz medidas reais de peso, contraste e testes. Você decide se cada tela está aprovada ou precisa de ajuste.</p></div>
<div class="cartao"><h3>Como auditar em quatro passos</h3>
<ol><li>Escolha uma folha na barra do topo.</li>
<li>Alterne entre Desktop 1280px e Mobile 390px e clique no print para ampliar.</li>
<li>Marque Aprovada ou Requer Iteração e escreva sua anotação.</li>
<li>Abra a última aba, Plano &amp; Prompt, e copie o prompt.</li></ol></div>
`
}

// blocoPassoAPasso mostra o comando exato para subir o binário, a porta, o DATA_DIR e as credenciais de teste.
func blocoPassoAPasso(d Dados) string {
	linux := fmt.Sprintf("./build.sh\nPORT=%s DATA_DIR=./data ADMIN_USER=%s ADMIN_PASS=%s ./%s", PortaPadrao, UsuarioTeste, SenhaTeste, d.Binario)
	win := fmt.Sprintf(".\\build.bat\n$env:PORT='%s'; $env:DATA_DIR='./data'; $env:ADMIN_USER='%s'; $env:ADMIN_PASS='%s'; .\\%s.exe", PortaPadrao, UsuarioTeste, SenhaTeste, d.Binario)
	return `<div class="cartao passos" id="inicializacao"><h3>Passo a Passo para Inicialização Local</h3>
<ol><li>Abra o terminal na pasta do aplicativo, a que tem o arquivo <code>build.sh</code>.</li>
<li>Compile o binário com <code>build.sh</code> (Linux e macOS) ou <code>build.bat</code> (Windows).</li>
<li>Suba o binário com o comando do seu sistema, mostrado abaixo.</li>
<li>Abra <code>http://localhost:` + PortaPadrao + `</code> no navegador e entre com o usuário <code>` + UsuarioTeste + `</code> e a senha <code>` + SenhaTeste + `</code>.</li></ol>
<pre>Linux e macOS
` + html.EscapeString(linux) + `

Windows (PowerShell)
` + html.EscapeString(win) + `</pre>
<p>A porta padrão é ` + PortaPadrao + `. Se ela estiver ocupada, troque o valor de PORT. Os dados ficam na pasta de DATA_DIR.</p>
<p>Estas credenciais servem só para teste no seu computador. Em produção, defina outras.</p></div>
`
}

func contarPrints(d Dados) int {
	n := 0
	for _, f := range d.Folhas {
		if f.Desktop != "" {
			n++
		}
		if f.Mobile != "" {
			n++
		}
	}
	return n
}

func blocoResumo(d Dados) string {
	prints, total := contarPrints(d), 2*len(d.Folhas)
	classePrints := "ok"
	if prints < total {
		classePrints = "crit"
	}
	var b strings.Builder
	b.WriteString("<div class=\"cartao\"><h3>Resumo da rodada</h3>\n<div class=\"resumo\">")
	b.WriteString(metrica("Folhas de rota", strconv.Itoa(len(d.Folhas)), "") + metrica("Prints reais", fmt.Sprintf("%d de %d", prints, total), classePrints))
	b.WriteString(metricaDoPacote(d) + metricaDeDispensados(d))
	b.WriteString(metrica("studio-gate", d.Gate.Status, classeStatus(d.Gate.Status)) + metrica("go test", d.Gate.GoTest, classeStatus(d.Gate.GoTest)))
	b.WriteString(metrica("Pendências técnicas", strconv.Itoa(len(d.Pendencias)), classeSePendencias(len(d.Pendencias))) + "</div>")
	b.WriteString(listaPendencias(d.Pendencias, "") + "</div>\n")
	return b.String()
}

// metricaDoPacote mostra o zip que o caderno certifica e os 12 primeiros caracteres do SHA-256.
func metricaDoPacote(d Dados) string {
	if d.ZipSHA256 == "" {
		return metrica("Pacote auditado", d.ZipNome+" • ausente", "crit")
	}
	return metrica("Pacote auditado", d.ZipNome+" • "+d.ZipSHA256[:12], "ok")
}

// metricaDeDispensados mostra o que o gate dispensou com motivo. Sem dispensa, não mostra nada.
func metricaDeDispensados(d Dados) string {
	if len(d.Gate.Dispensados) == 0 {
		return ""
	}
	return metrica("Checks dispensados", strings.Join(d.Gate.Dispensados, ", "), "warn")
}

func classeSePendencias(n int) string {
	if n == 0 {
		return "ok"
	}
	return "warn"
}

// listaPendencias lista as pendências da rota (ou do app inteiro, com rota vazia).
func listaPendencias(pend []Pendencia, rota string) string {
	var b strings.Builder
	for _, p := range pend {
		if p.Rota == rota {
			b.WriteString("<li>" + tx(p.Texto) + "</li>")
		}
	}
	if b.Len() == 0 {
		return ""
	}
	return "<ul class=\"pendencias\">" + b.String() + "</ul>"
}

func folhaHTML(d Dados, f Folha) string {
	titulo := tx(f.Rota.Titulo)
	var b strings.Builder
	fmt.Fprintf(&b, "<section class=\"folha rota\" id=\"%s\" data-rota=\"%s\" data-titulo=\"%s\">\n", f.ID, html.EscapeString(f.Rota.Caminho), titulo)
	fmt.Fprintf(&b, "<div class=\"folha-topo\"><div><h2>%s</h2><code>%s</code></div>\n", titulo, html.EscapeString(f.Rota.Caminho))
	b.WriteString("<div class=\"alternador\" role=\"group\" aria-label=\"Largura do print\">")
	b.WriteString("<button type=\"button\" class=\"btn\" data-vp=\"desktop\" aria-pressed=\"true\">Desktop 1280px</button>")
	b.WriteString("<button type=\"button\" class=\"btn\" data-vp=\"mobile\" aria-pressed=\"false\">Mobile 390px</button></div></div>\n")
	b.WriteString(metricasHTML(d, f))
	b.WriteString("<div class=\"folha-grid\">\n<div class=\"prints\">" + figuraHTML(f, "desktop", f.Desktop) + figuraHTML(f, "mobile", f.Mobile) + "</div>\n")
	b.WriteString(painelHTML(d, f) + "</div>\n</section>\n")
	return b.String()
}

func metricasHTML(d Dados, f Folha) string {
	return "<div class=\"metricas\">" +
		metrica("Peso", ptbr(f.PesoKB, 1)+" KB", "") +
		metrica("Contraste WCAG AAA", valorContraste(f.Contraste), classeNivel(f.Contraste.Nivel)) +
		metrica("studio-gate", d.Gate.Status, classeStatus(d.Gate.Status)) +
		metrica("go test", d.Gate.GoTest, classeStatus(d.Gate.GoTest)) + "</div>\n"
}

// figuraHTML mostra o print real ou, sem ele, o aviso de que a captura falhou.
func figuraHTML(f Folha, vp, uri string) string {
	largura, rotulo, extra, oculto := LarguraDesktop, "Desktop", "", ""
	altura := AlturaDesktop
	if vp == "mobile" {
		largura, altura, rotulo, extra, oculto = LarguraMobile, AlturaMobile, "Mobile", " mobile", " hidden"
	}
	corpo := "<div class=\"sem-print\">Print indisponível nesta rodada. Veja as pendências da folha.</div>"
	if uri != "" {
		titulo := tx(f.Rota.Titulo)
		corpo = fmt.Sprintf("<button type=\"button\" class=\"zoom\" aria-label=\"Ampliar o print %s de %s\"><img src=\"%s\" alt=\"Print %s %dpx de %s\" width=\"%d\" height=\"%d\"></button>",
			strings.ToLower(rotulo), titulo, uri, strings.ToLower(rotulo), largura, titulo, largura, altura)
	}
	return fmt.Sprintf("<figure class=\"print%s\" data-vp=\"%s\"%s>%s<figcaption>%s %dpx • capturado em Chrome headless</figcaption></figure>", extra, vp, oculto, corpo, rotulo, largura)
}

func painelHTML(d Dados, f Folha) string {
	return `<aside class="painel" aria-label="Painel de auditoria">
<h3>Auditoria desta folha</h3>
<div class="botoes"><button type="button" class="btn" data-acao="aprovada" aria-pressed="false">Aprovada</button>` +
		`<button type="button" class="btn" data-acao="iteracao" aria-pressed="false">Requer Iteração</button></div>
<label>Anotação do auditor<textarea rows="4" placeholder="Descreva o que precisa mudar nesta tela"></textarea></label>
<div class="botoes"><button type="button" class="btn" data-acao="incluir">Incluir Anotação no Prompt</button>` +
		`<button type="button" class="btn" data-acao="ver-prompt">Ver Prompt Final</button></div>
<p class="estado" data-estado>Sem decisão nesta rodada.</p>` + listaPendencias(d.Pendencias, f.Rota.Caminho) + "</aside>\n"
}

// PromptTecnico é o prompt só com as pendências medidas, antes de qualquer anotação do auditor.
// Sem pendência, devolve a mensagem de nenhuma iteração.
func PromptTecnico(d Dados) string {
	if len(d.Pendencias) == 0 {
		return MensagemSemIteracao
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Rodada %s do %s. Corrija os itens abaixo e gere o caderno de novo.\n\n", d.Rodada, d.Nome)
	for i, p := range d.Pendencias {
		rota := p.Rota
		if rota == "" {
			rota = "app"
		}
		fmt.Fprintf(&b, "%d. [%s] %s\n", i+1, rota, semTravessao(p.Texto))
	}
	b.WriteString("\nRegras: escreva o teste que falha antes de corrigir; rode os gates; use o separador • e nunca o travessão.\n")
	b.WriteString("Ao final, rode: " + ComandoDeRegeracao(d))
	return b.String()
}

func planoHTML(d Dados) string {
	vazio := len(d.Pendencias) == 0
	desligado, arvore := "", ""
	if vazio {
		desligado = " disabled"
		arvore = "<p>" + tx(MensagemSemIteracao) + "</p>"
	}
	return fmt.Sprintf(`<section class="folha" id="plano" data-titulo="Plano &amp; Prompt">
<div class="folha-topo"><h2>Plano &amp; Prompt</h2></div>
<div class="cartao"><h3>Plano da rodada</h3><div id="plano-arvore">%s</div></div>
<div class="cartao"><h3>Prompt pronto para a próxima iteração</h3>
<pre class="prompt" id="prompt-final" data-vazio="%t">%s</pre>
<div class="acoes"><button type="button" class="btn" id="btn-copiar"%s>Copiar Prompt</button><button type="button" class="btn" id="btn-limpar">Limpar rodada</button></div></div>
</section>
`, arvore, vazio, tx(PromptTecnico(d)), desligado)
}
