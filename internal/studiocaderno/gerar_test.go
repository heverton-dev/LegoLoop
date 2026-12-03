package studiocaderno

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// AC-REA-005: o caderno nasce com capa, uma folha por rota, painel de auditoria e a aba Plano & Prompt.
func TestGerarCadernoCompleto(t *testing.T) {
	dest := appDeTeste(t)
	var urls []string
	res, err := Gerar(context.Background(), Config{Dest: dest, Slug: "teste", Onda: "onda-x"}, depsDeTeste(t, &urls, nil))
	if err != nil {
		t.Fatal(err)
	}
	if res.Arquivo != ArquivoCaderno || res.Rodada != "r1" || res.Folhas != 6 || res.Prints != 12 || res.Pendencias != 0 || res.Status != StatusSemIteracao {
		t.Fatalf("resultado: %+v", res)
	}
	if len(res.SHA256) != 64 || res.Gerado != "2026-12-03T10:00:00Z" {
		t.Fatalf("recibo: %+v", res)
	}
	// o caderno diz qual pacote ele certifica: o mesmo zip que as três auditorias leram e o deploy vai publicar
	if res.ZipNome != "studio-teste.zip" || res.ZipSHA256 != somaDoZipDeTeste {
		t.Fatalf("pacote do recibo: %q %q", res.ZipNome, res.ZipSHA256)
	}
	raw, err := os.ReadFile(filepath.Join(dest, "docs", "caderno-auditoria.html"))
	if err != nil {
		t.Fatal(err)
	}
	h := string(raw)
	contem(t, h, "<title>Caderno de Auditoria • Studio Teste</title>", "Folha 1 de 8", "Passo a Passo para Inicialização Local",
		"./studio-teste", ".\\studio-teste.exe", "PORT=8080 DATA_DIR=./data ADMIN_USER=admin", "Desktop 1280px", "Mobile 390px",
		"Plano &amp; Prompt", "Copiar Prompt", "const ROUND_ID = 'r1';", MensagemSemIteracao, `id="btn-copiar" disabled`,
		"legoloop studio-caderno gerar --slug teste --onda onda-x", "Pacote auditado", "studio-teste.zip • de090c621a8c")
	if n := strings.Count(h, `<section class="folha rota"`); n != 6 {
		t.Fatalf("uma folha por rota: %d", n)
	}
	if n := strings.Count(h, `<img src="data:image/png;base64,`); n != 12 {
		t.Fatalf("dois prints por rota: %d", n)
	}
	if falhas := Validar(raw); len(falhas) != 0 {
		t.Fatalf("o caderno gerado deve passar no contrato: %v", falhas)
	}
	base := urls[0][:strings.LastIndex(urls[0], "/")]
	if !strings.Contains(strings.Join(urls, " "), base+"/#/relatorios") || !strings.Contains(strings.Join(urls, " "), base+"/sobre.html") {
		t.Fatalf("cada rota real vira uma captura: %v", urls)
	}
}

func TestGerarProximaRodadaLimpaOPrompt(t *testing.T) {
	dest := appDeTeste(t)
	cadernoGerado(t, dest)
	h := cadernoGerado(t, dest)
	contem(t, h, "const ROUND_ID = 'r2';")
	var urls []string
	res, err := Gerar(context.Background(), Config{Dest: dest, Slug: "teste", Rodada: "r9"}, depsDeTeste(t, &urls, nil))
	if err != nil || res.Rodada != "r9" {
		t.Fatalf("rodada pedida: %+v %v", res, err)
	}
}

// Sem evidência o caderno não diz que está tudo aprovado: o bloco do prompt lista a pendência e o botão fica ativo.
func TestGerarComPendenciasHabilitaOPrompt(t *testing.T) {
	dest := appDeTeste(t)
	if err := os.Remove(filepath.Join(dest, "gate.json")); err != nil {
		t.Fatal(err)
	}
	h := cadernoGerado(t, dest)
	contem(t, h, `data-vazio="false"`, "studio-gate sem evidência", "go test sem aprovação", "Rodada r1 do Studio Teste")
	if strings.Contains(h, `id="btn-copiar" disabled`) || strings.Contains(h, "<p>"+MensagemSemIteracao) {
		t.Fatal("com pendência o botão fica habilitado e a mensagem de nenhuma iteração não aparece")
	}
}

func TestGerarGateReprovadoEContrasteFraco(t *testing.T) {
	dest := appDeTeste(t)
	escrever(t, dest, "gate.json", `{"checks":[{"id":"web-modais","status":"reprovado"}],"status":"reprovado"}`)
	escrever(t, dest, "web/tokens/tokens.css", strings.Replace(tokensDeTeste, "--kf-text-secondary: #4B5563;", "--kf-text-secondary: #9CA3AF;", 1))
	h := cadernoGerado(t, dest)
	contem(t, h, "studio-gate reprovado nos checks: web-modais", "contraste dos tokens abaixo de AAA", "reprovado")
}

func TestGerarSemTokensDeContraste(t *testing.T) {
	dest := appDeTeste(t)
	escrever(t, dest, "web/tokens/tokens.css", "body { color: red; }")
	h := cadernoGerado(t, dest)
	contem(t, h, "contraste sem medição", "sem medição")
}

// Print que falha vira pendência e aviso na folha. O caderno continua válido.
func TestGerarPrintQueFalhaViraPendencia(t *testing.T) {
	dest := appDeTeste(t)
	var urls []string
	falhar := func(url string, largura int) bool {
		return strings.HasSuffix(url, "/sobre.html") && largura == LarguraMobile
	}
	res, err := Gerar(context.Background(), Config{Dest: dest, Slug: "teste"}, depsDeTeste(t, &urls, falhar))
	if err != nil || res.Prints != 11 || res.Pendencias != 1 || res.Status != StatusComPendencias {
		t.Fatalf("resultado: %+v %v", res, err)
	}
	raw, err := os.ReadFile(filepath.Join(dest, "docs", "caderno-auditoria.html"))
	if err != nil {
		t.Fatal(err)
	}
	contem(t, string(raw), `class="sem-print"`, "print mobile não capturado: falha simulada", "Prints reais")
	if f := Validar(raw); len(f) != 0 {
		t.Fatalf("deve seguir válido: %v", f)
	}
}

func TestGerarFalhasDeAmbiente(t *testing.T) {
	dest := appDeTeste(t)
	var urls []string
	deps := depsDeTeste(t, &urls, nil)
	semPrint := depsDeTeste(t, &urls, func(string, int) bool { return true })
	if _, err := Gerar(context.Background(), Config{Dest: dest, Slug: "teste"}, semPrint); !errors.Is(err, ErrSemPrints) {
		t.Fatalf("nenhum print é erro: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dest, "docs", "caderno-auditoria.html")); err == nil {
		t.Fatal("sem print nada vai para o disco")
	}
	naoSobe := deps
	naoSobe.Servir = func(context.Context, string, string) (string, func(), error) {
		return "", nil, errors.New("build quebrou")
	}
	if _, err := Gerar(context.Background(), Config{Dest: dest, Slug: "teste"}, naoSobe); err == nil || !strings.Contains(err.Error(), "build quebrou") {
		t.Fatalf("app que não sobe: %v", err)
	}
	mudo := deps
	mudo.Servir = func(context.Context, string, string) (string, func(), error) {
		return "http://127.0.0.1:1", func() {}, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Gerar(ctx, Config{Dest: dest, Slug: "teste"}, mudo); err == nil {
		t.Fatal("app que não responde deve falhar")
	}
	if _, err := Gerar(context.Background(), Config{Dest: dest, Slug: "teste"}, Deps{}); err == nil {
		t.Fatal("Servir e Capturar são obrigatórios")
	}
	if _, err := Gerar(context.Background(), Config{Dest: dest, Slug: "../fora"}, deps); err == nil {
		t.Fatal("slug inválido deve falhar")
	}
}

func TestGerarPropagaErrosDeLeitura(t *testing.T) {
	casos := map[string]func(t *testing.T, dest string){
		"sem web":   func(t *testing.T, dest string) { _ = os.RemoveAll(filepath.Join(dest, "web")) },
		"manifesto": func(t *testing.T, dest string) { escrever(t, dest, "studio-app.json", "{ruim") },
		"gate":      func(t *testing.T, dest string) { escrever(t, dest, "gate.json", "{ruim") },
		"rodada": func(t *testing.T, dest string) {
			escrever(t, dest, ArquivoCaderno, "const ROUND_ID = 'r99999999999999999999';")
		},
	}
	for nome, quebrar := range casos {
		t.Run(nome, func(t *testing.T) {
			dest := appDeTeste(t)
			quebrar(t, dest)
			var urls []string
			if _, err := Gerar(context.Background(), Config{Dest: dest, Slug: "teste"}, depsDeTeste(t, &urls, nil)); err == nil {
				t.Fatal("deveria falhar")
			}
		})
	}
}

// A página some depois da descoberta das rotas: o peso da rota falha e a geração para.
func TestGerarFalhaQuandoAPaginaDaRotaSome(t *testing.T) {
	dest := appDeTeste(t)
	var urls []string
	deps := depsDeTeste(t, &urls, nil)
	deps.Servir = func(ctx context.Context, d, dados string) (string, func(), error) {
		if err := os.Remove(filepath.Join(d, "web", "ajuda.html")); err != nil {
			return "", nil, err
		}
		return servidorDeTeste()(ctx, d, dados)
	}
	if _, err := Gerar(context.Background(), Config{Dest: dest, Slug: "teste"}, deps); err == nil {
		t.Fatal("página ausente deve falhar")
	}
}

func TestGerarEscapaNomeComHTML(t *testing.T) {
	dest := appDeTeste(t)
	escrever(t, dest, "studio-app.json", `{"slug":"studio-teste","name":"Studio <b>Teste"}`)
	var urls []string
	// nome com HTML nunca vira marca: tudo é escapado e o caderno segue válido
	if _, err := Gerar(context.Background(), Config{Dest: dest, Slug: "teste"}, depsDeTeste(t, &urls, nil)); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(dest, "docs", "caderno-auditoria.html"))
	if strings.Contains(string(raw), "Studio <b>Teste") || !strings.Contains(string(raw), "Studio &lt;b&gt;Teste") {
		t.Fatal("o nome deve sair escapado")
	}
}

func TestGravarFalhaNaJaulaEDisco(t *testing.T) {
	deps := Deps{}
	if _, err := gravar(t.TempDir(), nil, Dados{}, deps); err != nil {
		t.Fatalf("gravar em pasta válida: %v", err)
	}
	dir := t.TempDir()
	escrever(t, dir, "docs", "arquivo no lugar da pasta")
	if _, err := gravar(dir, []byte("x"), Dados{}, deps); err == nil {
		t.Fatal("docs que é arquivo deve falhar")
	}
	dir = t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "docs", "caderno-auditoria.html"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := gravar(dir, []byte("x"), Dados{}, deps); err == nil {
		t.Fatal("destino que é pasta deve falhar")
	}
}

func TestValidarArquivo(t *testing.T) {
	dest := appDeTeste(t)
	if _, err := ValidarArquivo(dest); err == nil {
		t.Fatal("sem caderno deve falhar")
	}
	cadernoGerado(t, dest)
	if falhas, err := ValidarArquivo(dest); err != nil || len(falhas) != 0 {
		t.Fatalf("caderno válido: %v %v", falhas, err)
	}
	escrever(t, dest, ArquivoCaderno, "<html>vazio</html>")
	if falhas, err := ValidarArquivo(dest); err != nil || len(falhas) < 5 {
		t.Fatalf("caderno vazio quebra o contrato: %v %v", falhas, err)
	}
	if _, err := ValidarArquivo(string([]byte{0})); err == nil {
		t.Fatal("pasta inválida deve falhar")
	}
}

// AC-SEP-001: nem o nome do app, nem título de página, nem pendência carregam travessão para a tela.
func TestRenderizarTiraTravessaoEEscapaHTML(t *testing.T) {
	d := Dados{Slug: "teste", Binario: "studio-teste", Nome: "Studio A " + travessao + " B", Rodada: "r1", Data: "03/12/2026", Cor: "#CBD5E1", Logo: logoPadrao("#CBD5E1"),
		Gate:       Gate{Status: "aprovado", GoTest: "aprovado"},
		Folhas:     []Folha{{ID: "f1", Rota: Rota{Caminho: "/", Titulo: "Início " + meiaRisca + " <script>x</script>"}, Contraste: Contraste{Razao: 8.5, Nivel: "AAA", Pares: 2}, Desktop: "data:image/png;base64,AAAA"}},
		Pendencias: []Pendencia{{Rota: "/", Texto: "erro " + travessao + " grave"}}}
	raw, err := Renderizar(d)
	if err != nil {
		t.Fatal(err)
	}
	h := string(raw)
	if strings.ContainsAny(h, travessao+meiaRisca) {
		t.Fatal("o HTML não pode ter travessão")
	}
	contem(t, h, "Studio A • B", "Início • &lt;script&gt;x&lt;/script&gt;", "erro • grave", "8,50:1 • AAA")
	if strings.Contains(h, "<script>x</script>") {
		t.Fatal("título não escapado")
	}
	contem(t, h, `class="sem-print"`) // o mobile não tem print
}

func TestRenderizarSemFolhasNemPendencias(t *testing.T) {
	raw, err := Renderizar(Dados{Slug: "x", Binario: "studio-x", Nome: "Studio", Rodada: "r1", Cor: "#111827", Logo: logoPadrao("#111827")})
	if err != nil {
		t.Fatal(err)
	}
	contem(t, string(raw), `"folhas":[]`, `"pendencias":[]`, "Folha 1 de 2", "<b>Studio</b> <i></i>")
}

func TestPromptTecnicoEComando(t *testing.T) {
	d := Dados{Slug: "ponto", Onda: "onda-1", Nome: "Studio Ponto", Rodada: "r2",
		Pendencias: []Pendencia{{Texto: "gate reprovado"}, {Rota: "/#/x", Texto: "print sem foco"}}}
	quer := "Rodada r2 do Studio Ponto. Corrija os itens abaixo e gere o caderno de novo.\n\n1. [app] gate reprovado\n2. [/#/x] print sem foco\n\n" +
		"Regras: escreva o teste que falha antes de corrigir; rode os gates; use o separador • e nunca o travessão.\nAo final, rode: legoloop studio-caderno gerar --slug ponto --onda onda-1"
	if got := PromptTecnico(d); got != quer {
		t.Fatalf("prompt:\n%s", got)
	}
	if PromptTecnico(Dados{}) != MensagemSemIteracao {
		t.Fatal("sem pendência vale a mensagem")
	}
	if ComandoDeRegeracao(Dados{Slug: "x"}) != "legoloop studio-caderno gerar --slug x" {
		t.Fatal("comando sem onda")
	}
	if a, b := partirNome("Studio"); a != "Studio" || b != "" {
		t.Fatalf("nome de uma palavra: %q %q", a, b)
	}
	if a, b := partirNome("Studio Meu App"); a != "Studio" || b != "Meu App" {
		t.Fatalf("nome composto: %q %q", a, b)
	}
}

// O validador pega cada quebra do contrato. Cada caso troca um trecho do caderno válido e espera a falha certa.
func TestValidarPegaCadaQuebra(t *testing.T) {
	h := cadernoGerado(t, appDeTeste(t))
	casos := []struct{ nome, de, para, quer string }{
		{"travessao", "Resumo da rodada", "Resumo " + travessao + " da rodada", "AC-SEP-001"},
		{"meia-risca", "Resumo da rodada", "Resumo " + meiaRisca + " da rodada", "AC-SEP-001"},
		{"modal", "<script>const ROUND_ID", "<script>alert(1);const ROUND_ID", "AC-UI-001"},
		{"emoji", "Resumo da rodada", "Resumo \U0001F642 da rodada", "emoji"},
		{"dingbat", "Resumo da rodada", "Resumo ✅ da rodada", "emoji"},
		{"passo", "Passo a Passo para Inicialização Local", "Passo", "Passo a Passo"},
		{"pacote", "Pacote auditado", "Pacote", "Pacote auditado"},
		{"comando", "ADMIN_USER=", "USUARIO=", "ADMIN_USER="},
		{"grade", "grid-template-columns: 1fr 1fr", "grid-template-columns: 1fr 2fr", "grade"},
		{"gap", "gap: 20px; align-items: start", "gap: 12px; align-items: start", "grade"},
		{"favicon", `<link rel="icon"`, `<link rel="shortcut"`, "favicon"},
		{"titulo", "Caderno de Auditoria • ", "Caderno de Auditoria - ", "titulo"},
		{"rodada", "const ROUND_ID = 'r1';", "const ROUND_ID = 'x';", "rodada"},
		{"incluir", "Incluir Anotação no Prompt", "Incluir", "Incluir Anotação no Prompt"},
		{"ver prompt", "Ver Prompt Final", "Prompt", "Ver Prompt Final"},
		{"alternador", "Mobile 390px", "Mobile", "Mobile 390px"},
		{"metricas", `class="metricas"`, `class="outras"`, "metricas"},
		{"sticky", "position: sticky", "position: static", "fixo"},
		{"peso900", ".nome b { font-weight: 900;", ".nome b { font-weight: 700;", "peso 900"},
		{"peso300", "font-weight: 300;", "font-weight: 400;", "peso 300"},
		{"lightbox", `id="lightbox"`, `id="caixa"`, "lightbox"},
		{"esc", "'Escape'", "'Sair'", "Escape"},
		{"copiar", "execCommand('copy')", "execCommand('cut')", "execCommand"},
		{"dvh", "100dvh", "100vh", "100dvh"},
		{"prompt vazio sem trava", `id="btn-copiar" disabled`, `id="btn-copiar"`, "desabilitado"},
		{"prompt sem data-vazio", `id="prompt-final" data-vazio="true"`, `id="prompt-final"`, "data-vazio"},
		{"print ausente", `<img src="data:image/png;base64,`, `<img data-x="data:image/png;base64,`, "sem print"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if !strings.Contains(h, c.de) {
				t.Fatalf("o caso não acha o trecho %q", c.de)
			}
			falhas := strings.Join(Validar([]byte(strings.ReplaceAll(h, c.de, c.para))), " | ")
			if !strings.Contains(falhas, c.quer) {
				t.Fatalf("esperava falha com %q, veio: %s", c.quer, falhas)
			}
		})
	}
}

func TestValidarPendenciaComBotaoDesligado(t *testing.T) {
	dest := appDeTeste(t)
	if err := os.Remove(filepath.Join(dest, "gate.json")); err != nil {
		t.Fatal(err)
	}
	h := cadernoGerado(t, dest)
	com := strings.Replace(h, `id="btn-copiar"`, `id="btn-copiar" disabled`, 1)
	if f := strings.Join(Validar([]byte(com)), "|"); !strings.Contains(f, "habilitado") {
		t.Fatalf("com pendência o botão não pode vir desligado: %s", f)
	}
	var sem []string
	for _, f := range Validar([]byte("<html></html>")) {
		sem = append(sem, f)
	}
	if !strings.Contains(strings.Join(sem, "|"), "nenhuma folha de rota") {
		t.Fatalf("sem folhas: %v", sem)
	}
}

// O JavaScript do caderno tem de ser sintaticamente válido: node --check, quando o Node existe.
func TestJavaScriptDoCadernoTemSintaxeValida(t *testing.T) {
	node, err := lookPathNode()
	if err != nil {
		t.Skip("node ausente")
	}
	if out, err := runNode(node, filepath.Join("assets", "caderno.js")); err != nil {
		t.Fatalf("node --check falhou: %v\n%s", err, out)
	}
}

func TestAssetsNaoTemTravessaoNemModalNativo(t *testing.T) {
	for _, nome := range []string{"caderno.css", "caderno.js"} {
		raw, err := os.ReadFile(filepath.Join("assets", nome))
		if err != nil {
			t.Fatal(err)
		}
		if strings.ContainsAny(string(raw), travessao+meiaRisca) {
			t.Fatalf("%s tem travessão", nome)
		}
		if regexp.MustCompile(`\b(?:alert|confirm|prompt)\s*\(`).Match(raw) {
			t.Fatalf("%s usa modal nativo", nome)
		}
	}
}

// Sem o zip o caderno nao sabe o que certifica: o pacote ausente vira pendencia tecnica e o prompt fica ativo.
func TestGerarSemZipViraPendenciaTecnica(t *testing.T) {
	dest := appDeTeste(t)
	if err := os.Remove(filepath.Join(dest, "studio-teste.zip")); err != nil {
		t.Fatal(err)
	}
	h := cadernoGerado(t, dest)
	contem(t, h, "pacote studio-teste.zip ausente", `data-vazio="false"`, "Pacote auditado")
}

func TestSHA256DoPacote(t *testing.T) {
	dir := t.TempDir()
	if nome, soma, err := SHA256DoPacote(dir, "x"); err != nil || nome != "studio-x.zip" || soma != "" {
		t.Fatalf("sem zip: %q %q %v", nome, soma, err)
	}
	escrever(t, dir, "studio-x.zip", conteudoDoZipDeTeste)
	if _, soma, err := SHA256DoPacote(dir, "x"); err != nil || soma != somaDoZipDeTeste {
		t.Fatalf("com zip: %q %v", soma, err)
	}
	if err := os.Remove(filepath.Join(dir, "studio-x.zip")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "studio-x.zip"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, _, err := SHA256DoPacote(dir, "x"); err == nil {
		t.Fatal("zip que e pasta deve falhar")
	}
}

func TestGerarPropagaErroDoPacote(t *testing.T) {
	dest := appDeTeste(t)
	if err := os.Remove(filepath.Join(dest, "studio-teste.zip")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dest, "studio-teste.zip"), 0o755); err != nil {
		t.Fatal(err)
	}
	var urls []string
	if _, err := Gerar(context.Background(), Config{Dest: dest, Slug: "teste"}, depsDeTeste(t, &urls, nil)); err == nil {
		t.Fatal("zip ilegivel deve falhar")
	}
}

func TestGerarComCheckDispensadoNaoViraPendencia(t *testing.T) {
	dest := appDeTeste(t)
	escrever(t, dest, "gate.json", `{"checks":[{"id":"go-test-race","status":"aprovado"},{"id":"govulncheck","status":"dispensado"}],"status":"aprovado"}`)
	var urls []string
	res, err := Gerar(context.Background(), Config{Dest: dest, Slug: "teste"}, depsDeTeste(t, &urls, nil))
	if err != nil || res.Pendencias != 0 || res.Status != StatusSemIteracao || len(res.ChecksDispensados) != 1 || res.ChecksDispensados[0] != "govulncheck" {
		t.Fatalf("resultado: %+v %v", res, err)
	}
	raw, err := os.ReadFile(filepath.Join(dest, "docs", "caderno-auditoria.html"))
	if err != nil {
		t.Fatal(err)
	}
	contem(t, string(raw), "Checks dispensados", "govulncheck", MensagemSemIteracao)
}
