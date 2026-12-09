package studiocaderno

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func caminhos(rotas []Rota) []string {
	var out []string
	for _, r := range rotas {
		out = append(out, r.Caminho)
	}
	return out
}

// AC-REA-005: uma folha por rota real. Raiz, páginas .html e rotas de hash; âncora de página e widget não contam.
func TestDescobrirRotasReais(t *testing.T) {
	rotas, err := DescobrirRotas(appDeTeste(t))
	if err != nil {
		t.Fatal(err)
	}
	quer := []string{"/", "/ajuda.html", "/sobre.html", "/#/vendas", "/#/relatorios", "/#/config"}
	if !slices.Equal(caminhos(rotas), quer) {
		t.Fatalf("rotas: %v", caminhos(rotas))
	}
	if rotas[0].Titulo != "Início" || rotas[1].Titulo != "Ajuda" || !strings.HasPrefix(rotas[2].Titulo, "Sobre") || rotas[4].Titulo != "Relatorios" {
		t.Fatalf("títulos: %+v", rotas)
	}
}

func TestDescobrirRotasSemWeb(t *testing.T) {
	if _, err := DescobrirRotas(t.TempDir()); !errors.Is(err, ErrSemWeb) {
		t.Fatalf("sem web/: %v", err)
	}
}

func TestRotasIgnoramNodeModulesEMinificados(t *testing.T) {
	dir := t.TempDir()
	escrever(t, dir, "web/index.html", "<a href=\"#/real\">r</a>")
	escrever(t, dir, "web/node_modules/x/index.html", "<a href=\"#/nunca\">")
	escrever(t, dir, "web/vendor.min.js", "x='<a href=\"#/minificado\">'")
	rotas, err := DescobrirRotas(dir)
	if err != nil || !slices.Equal(caminhos(rotas), []string{"/", "/#/real"}) {
		t.Fatalf("rotas: %v err=%v", caminhos(rotas), err)
	}
}

func TestDescobrirRotasSPAHistory(t *testing.T) {
	dir := t.TempDir()
	escrever(t, dir, "web/index.html", "<a data-route=\"/dashboard\">d</a>")
	escrever(t, dir, "web/app.js", `function navigate(p){history.pushState({},"",p)} if(path==="/login"){} navigate("/relatorios"); api("/api/v1/x");`)
	rotas, err := DescobrirRotas(dir)
	if err != nil {
		t.Fatal(err)
	}
	quer := []string{"/", "/login", "/relatorios", "/dashboard"}
	if !slices.Equal(caminhos(rotas), quer) {
		t.Fatalf("rotas SPA: %v, quer %v", caminhos(rotas), quer)
	}
}

func TestHumanizar(t *testing.T) {
	for entrada, quer := range map[string]string{"nova-despesa": "Nova despesa", "a_b/c": "A b c", "": "Tela", "  ": "Tela"} {
		if got := humanizar(entrada); got != quer {
			t.Fatalf("humanizar(%q)=%q, quer %q", entrada, got, quer)
		}
	}
	if got := tituloDaPagina(arquivoWeb{rel: "x/ajuda-geral.html", texto: "<title>  </title>"}); got != "Ajuda geral" {
		t.Fatalf("título vazio deve cair no nome: %q", got)
	}
}

// Contraste: mede de verdade, resolve var() e ignora o bloco @media print.
func TestMedirContrasteAAAIgnorandoPrint(t *testing.T) {
	c, err := MedirContraste(appDeTeste(t))
	if err != nil {
		t.Fatal(err)
	}
	if c.Pares != 12 || c.Nivel != "AAA" || c.Razao < 7 || c.Razao > 8 {
		t.Fatalf("contraste: %+v", c)
	}
}

func TestMedirContrasteReprovaTokenFraco(t *testing.T) {
	dir := appDeTeste(t)
	escrever(t, dir, "web/tokens/tokens.css", strings.Replace(tokensDeTeste, "--kf-text-secondary: #4B5563;", "--kf-text-secondary: #9CA3AF;", 1))
	c, err := MedirContraste(dir)
	if err != nil || c.Nivel != "reprovado" || c.Razao >= 4.5 {
		t.Fatalf("contraste: %+v err=%v", c, err)
	}
	escrever(t, dir, "web/tokens/tokens.css", strings.Replace(tokensDeTeste, "--kf-text-secondary: #4B5563;", "--kf-text-secondary: #6B7280;", 1))
	if c, _ = MedirContraste(dir); c.Nivel != "AA" {
		t.Fatalf("#6B7280 sobre claro deve ser AA: %+v", c)
	}
}

func TestMedirContrasteSemTokensEComErro(t *testing.T) {
	dir := t.TempDir()
	escrever(t, dir, "web/app.css", "body{color:red}")
	if c, err := MedirContraste(dir); err != nil || c.Nivel != "sem medição" || c.Pares != 0 {
		t.Fatalf("sem tokens: %+v %v", c, err)
	}
	if _, err := MedirContraste(t.TempDir()); err == nil {
		t.Fatal("sem web/ deve falhar")
	}
	if _, err := CorDaMarca(t.TempDir()); err == nil {
		t.Fatal("CorDaMarca sem web/ deve falhar")
	}
}

func TestCorDaMarca(t *testing.T) {
	cor, err := CorDaMarca(appDeTeste(t))
	if err != nil || cor != "#CBD5E1" {
		t.Fatalf("cor: %q %v", cor, err)
	}
	dir := t.TempDir()
	escrever(t, dir, "web/a.css", ":root { --kf-app-brand: rgba(1,2,3,.5); }")
	if cor, _ = CorDaMarca(dir); cor != corMarcaPadrao {
		t.Fatalf("cor inválida deve cair no padrão: %q", cor)
	}
	escrever(t, dir, "web/a.css", ":root { --kf-app-brand: #0af; }")
	if cor, _ = CorDaMarca(dir); cor != "#0AF" {
		t.Fatalf("cor curta: %q", cor)
	}
}

func TestFuncoesDeCor(t *testing.T) {
	for _, ruim := range []string{"", "red", "#GGGGGG", "#12345678", "#12", "rgb(1,2,3)"} {
		if _, ok := lerHex(ruim); ok {
			t.Fatalf("%q não é hex válido", ruim)
		}
	}
	if c, ok := lerHex(" #fff "); !ok || c.r != 255 || c.b != 255 {
		t.Fatalf("#fff: %+v %v", c, ok)
	}
	branco, preto := cor{255, 255, 255}, cor{0, 0, 0}
	if r := razao(preto, branco); r < 20.9 || r > 21.1 || razao(branco, preto) != r {
		t.Fatalf("preto sobre branco deve ser 21:1: %v", r)
	}
	if canalLinear(0.5) <= 0 || canalLinear(255) < 0.99 {
		t.Fatal("canal linear fora do esperado")
	}
	mapa := map[string]string{"--a": "var(--b)", "--b": "var(--a)", "--c": "var(--d, #fff)", "--d": "#000"}
	if _, ok := resolverCor(mapa, "--a", 0); ok {
		t.Fatal("var circular não pode resolver")
	}
	if _, ok := resolverCor(mapa, "--x", 0); ok {
		t.Fatal("var ausente não resolve")
	}
	if c, ok := resolverCor(mapa, "--c", 0); !ok || c.r != 0 {
		t.Fatalf("var com fallback: %+v %v", c, ok)
	}
	if hexFinal(mapa, "--c") != "#000" || hexFinal(mapa, "--a") == "" {
		t.Fatalf("hexFinal deve seguir var() até o literal e parar no ciclo: %q %q", hexFinal(mapa, "--c"), hexFinal(mapa, "--a"))
	}
}

func TestBlocosDePrint(t *testing.T) {
	if got := semBlocosDePrint("a{} @media print { x { y:z } } b{}"); strings.Contains(got, "media") || !strings.Contains(got, "b{}") {
		t.Fatalf("bloco de print: %q", got)
	}
	if got := semBlocosDePrint("a{} @media print"); got != "a{} " {
		t.Fatalf("sem chave: %q", got)
	}
	if got := semBlocosDePrint("a{} @media print { x {"); got != "a{} " {
		t.Fatalf("chave aberta: %q", got)
	}
}

func TestNivelEClasses(t *testing.T) {
	for r, quer := range map[float64]string{7: "AAA", 6.99: "AA", 4.5: "AA", 4.49: "reprovado"} {
		if got := nivelWCAG(r); got != quer {
			t.Fatalf("nivelWCAG(%v)=%s", r, got)
		}
	}
	if classeNivel("AAA") != "ok" || classeNivel("AA") != "warn" || classeNivel(nivelSemMedicao) != "warn" || classeNivel("reprovado") != "crit" {
		t.Fatal("classes de nível")
	}
	if classeStatus("aprovado") != "ok" || classeStatus("reprovado") != "crit" || classeStatus(statusSemProva) != "warn" {
		t.Fatal("classes de status")
	}
}

func TestLerGate(t *testing.T) {
	dir := t.TempDir()
	g, err := LerGate(dir)
	if err != nil || g.Status != statusSemProva || g.GoTest != statusSemProva {
		t.Fatalf("sem gate.json: %+v %v", g, err)
	}
	escrever(t, dir, "gate.json", gateAprovado)
	if g, err = LerGate(dir); err != nil || g.Status != "aprovado" || g.GoTest != "aprovado" || len(g.Falhas) != 0 {
		t.Fatalf("aprovado: %+v %v", g, err)
	}
	escrever(t, dir, "gate.json", `{"checks":[{"id":"go-test","status":"reprovado"},{"id":"stack","status":"aprovado"}],"status":"aprovado"}`)
	if g, _ = LerGate(dir); g.Status != "reprovado" || g.GoTest != "reprovado" || !slices.Equal(g.Falhas, []string{"go-test"}) {
		t.Fatalf("check reprovado manda mais que o status do topo: %+v", g)
	}
	escrever(t, dir, "gate.json", `{"checks":[]}`)
	if g, _ = LerGate(dir); g.Status != statusSemProva {
		t.Fatalf("sem status: %+v", g)
	}
	escrever(t, dir, "gate.json", "{ruim")
	if _, err = LerGate(dir); err == nil {
		t.Fatal("JSON inválido deve falhar")
	}
	if err := os.Remove(filepath.Join(dir, "gate.json")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "gate.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err = LerGate(dir); err == nil {
		t.Fatal("gate.json que é pasta deve falhar")
	}
}

func TestPesoKB(t *testing.T) {
	dir := t.TempDir()
	escrever(t, dir, "web/index.html", strings.Repeat("a", 1024)+`<link href="/a.css"><script src="b.js?v=1"></script><img src="https://x.com/i.png"><script src="//cdn/x.js"></script><script src="/a.css"></script><link href="/falta.css"><script src="/../fora.js"></script>`)
	escrever(t, dir, "web/a.css", strings.Repeat("c", 1024))
	escrever(t, dir, "web/b.js", strings.Repeat("j", 512))
	escrever(t, dir, "web/pasta.css/x", "d")
	escrever(t, dir, "web/p.html", strings.Repeat("p", 2048))
	peso, err := PesoKB(dir, Rota{Caminho: "/#/qualquer"})
	if err != nil || peso < 2.5 || peso > 2.8 {
		t.Fatalf("peso da raiz: %v %v", peso, err)
	}
	if peso, err = PesoKB(dir, Rota{Caminho: "/p.html"}); err != nil || peso != 2 {
		t.Fatalf("peso da página: %v %v", peso, err)
	}
	if _, err = PesoKB(dir, Rota{Caminho: "/nao.html"}); err == nil {
		t.Fatal("página ausente deve falhar")
	}
	if _, err = PesoKB(dir, Rota{Caminho: "/../x.html"}); err == nil {
		t.Fatal("fuga da jaula deve falhar")
	}
	if tamanhoLocal(filepath.Join(dir, "web"), "/pasta.css") != 0 {
		t.Fatal("pasta não pesa")
	}
}

func TestLerManifestoEIdentidade(t *testing.T) {
	dir := t.TempDir()
	bin, nome, err := lerManifesto(Config{Dest: dir, Slug: "ponto"})
	if err != nil || bin != "studio-ponto" || nome != "Studio Ponto" {
		t.Fatalf("sem manifesto: %s %s %v", bin, nome, err)
	}
	escrever(t, dir, "studio-app.json", `{"slug":"Estranho Aqui","name":"  "}`)
	if bin, nome, _ = lerManifesto(Config{Dest: dir, Slug: "ponto"}); bin != "studio-ponto" || nome != "Studio Ponto" {
		t.Fatalf("manifesto inválido cai no padrão: %s %s", bin, nome)
	}
	escrever(t, dir, "studio-app.json", "{ruim")
	if _, _, err = lerManifesto(Config{Dest: dir, Slug: "ponto"}); err == nil {
		t.Fatal("manifesto ilegível deve falhar")
	}
	if err = os.Remove(filepath.Join(dir, "studio-app.json")); err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir(filepath.Join(dir, "studio-app.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, _, err = lerManifesto(Config{Dest: dir, Slug: "ponto"}); err == nil {
		t.Fatal("manifesto que é pasta deve falhar")
	}
}

func TestProximaRodada(t *testing.T) {
	dir := t.TempDir()
	for pedida, quer := range map[string]string{"": "r1", "r7": "r7"} {
		if got, err := ProximaRodada(dir, pedida); err != nil || got != quer {
			t.Fatalf("rodada %q: %s %v", pedida, got, err)
		}
	}
	if _, err := ProximaRodada(dir, "x1"); err == nil {
		t.Fatal("rodada inválida deve falhar")
	}
	escrever(t, dir, ArquivoCaderno, "<script>const ROUND_ID = 'r3';</script>")
	if got, err := ProximaRodada(dir, ""); err != nil || got != "r4" {
		t.Fatalf("depois de r3 vem r4: %s %v", got, err)
	}
	escrever(t, dir, ArquivoCaderno, "sem rodada")
	if got, _ := ProximaRodada(dir, ""); got != "r1" {
		t.Fatalf("sem ROUND_ID recomeça em r1: %s", got)
	}
	escrever(t, dir, ArquivoCaderno, "const ROUND_ID = 'r99999999999999999999999';")
	if _, err := ProximaRodada(dir, ""); err == nil {
		t.Fatal("número gigante deve falhar")
	}
	if err := os.Remove(filepath.Join(dir, filepath.FromSlash(ArquivoCaderno))); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, filepath.FromSlash(ArquivoCaderno)), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := ProximaRodada(dir, ""); err == nil {
		t.Fatal("caderno que é pasta deve falhar")
	}
}

func TestLogo(t *testing.T) {
	dir := t.TempDir()
	if svg, err := LerLogo(dir, "#123456"); err != nil || !strings.Contains(svg, "#123456") {
		t.Fatalf("sem logo próprio usa o padrão na cor da marca: %v %v", svg, err)
	}
	escrever(t, dir, "web/favicon.svg", `<svg onload="x()"><script>1</script></svg>`)
	escrever(t, dir, "web/icon.svg", `<!-- c --><svg xmlns="http://www.w3.org/2000/svg"><path d="M0 0"/></svg>`)
	if svg, err := LerLogo(dir, "#123456"); err != nil || !strings.HasPrefix(svg, "<svg xmlns") || strings.Contains(svg, "123456") {
		t.Fatalf("favicon inseguro cai no icon.svg: %v %v", svg, err)
	}
	if err := os.Remove(filepath.Join(dir, "web", "favicon.svg")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "web", "favicon.svg"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := LerLogo(dir, "#123456"); err == nil {
		t.Fatal("favicon que é pasta deve falhar")
	}
}

func TestSvgSeguro(t *testing.T) {
	for _, ruim := range []string{"<div>", "<svg><foreignObject/></svg>", "<svg><![CDATA[x]]></svg>", "<svg href=\"javascript:x\"/>", "<svg>" + strings.Repeat("a", 70000) + "</svg>"} {
		if _, ok := svgSeguro(ruim); ok {
			t.Fatalf("svg inseguro aceito: %.40s", ruim)
		}
	}
	if svg, ok := svgSeguro("<svg viewBox=\"0 0 1 1\"></svg>"); !ok || !strings.Contains(svg, "xmlns=") {
		t.Fatalf("svg sem xmlns deve ganhar o atributo: %s", svg)
	}
}

// O gate do architect aceita check dispensado com motivo (por exemplo govulncheck sem acesso a base).
// O caderno nao trata isso como falha, mas registra o que foi dispensado.
func TestLerGateTrataDispensadoComoAprovadoERegistra(t *testing.T) {
	dir := t.TempDir()
	escrever(t, dir, "gate.json", `{"checks":[{"id":"go-test-race","status":"aprovado"},{"id":"govulncheck","status":"dispensado","detalhe":"sem acesso a base"}],"status":"aprovado"}`)
	g, err := LerGate(dir)
	if err != nil || g.Status != "aprovado" || g.GoTest != "aprovado" || len(g.Falhas) != 0 || !slices.Equal(g.Dispensados, []string{"govulncheck"}) {
		t.Fatalf("dispensado: %+v %v", g, err)
	}
	escrever(t, dir, "gate.json", `{"checks":[{"id":"go-test-race","status":"aprovado"},{"id":"stack","status":"pendente"}],"status":"aprovado"}`)
	if g, _ = LerGate(dir); g.Status != "reprovado" || !slices.Equal(g.Falhas, []string{"stack"}) || len(g.Dispensados) != 0 {
		t.Fatalf("status desconhecido segue sendo falha: %+v", g)
	}
}
