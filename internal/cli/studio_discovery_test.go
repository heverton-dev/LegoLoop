package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/browser"
	"github.com/heverton-dev/LegoLoop/internal/studiodiscovery"
)

func TestStudioDiscoveryVerboRegistrado(t *testing.T) {
	if !slices.Contains(Verbos(), "studio-discovery") {
		t.Fatalf("esperava 'studio-discovery' em Verbos()")
	}
}

func TestStudioDiscoveryPlanejarJSON(t *testing.T) {
	var out, errBuf bytes.Buffer
	args := []string{
		"studio-discovery", "planejar",
		"--vertical", "Analistas Financeiros",
		"--ancora", "Studio BI",
		"--categoria", "Financas",
		"--paleta", "#000000,#111111",
		"--json",
	}
	code := Run(context.Background(), args, Deps{Stdout: &out, Stderr: &errBuf})
	if code != 0 {
		t.Fatalf("planejar json: code=%d err=%q", code, errBuf.String())
	}
	var plano studiodiscovery.PlanoOnda
	if err := json.Unmarshal(out.Bytes(), &plano); err != nil {
		t.Fatalf("json invalido: %v\nout=%s", err, out.String())
	}
	if plano.Categoria != "Financas" || plano.Alvo != studiodiscovery.AlvoLocal || len(plano.Etapas) != 5 {
		t.Fatalf("plano inesperado: %+v", plano)
	}
	if len(plano.PaletaBloqueada) != 2 {
		t.Fatalf("paleta bloqueada esperada 2, obtido %v", plano.PaletaBloqueada)
	}
}

func TestStudioDiscoveryRanquearManifestoEAuditar(t *testing.T) {
	dir := t.TempDir()
	entradaPath := filepath.Join(dir, "candidatos.json")
	payloadEntrada := map[string]any{
		"existentes": []string{"Studio BI"},
		"candidatos": []studiodiscovery.Candidato{
			{Nome: "Studio BI", Adocao: 100, Paywall: 100, Dor: 100, Gratuidade: 100},
			{Nome: "FPA", Adocao: 95, Paywall: 90, Dor: 85, Gratuidade: 80},
			{Nome: "Close", Adocao: 85, Paywall: 80, Dor: 75, Gratuidade: 70},
		},
	}
	raw, err := json.Marshal(payloadEntrada)
	if err != nil {
		t.Fatalf("marshal entrada: %v", err)
	}
	if err := os.WriteFile(entradaPath, raw, 0o600); err != nil {
		t.Fatalf("gravar entrada: %v", err)
	}

	var out, errBuf bytes.Buffer
	ranqueadosPath := filepath.Join(dir, "ranqueados.json")
	code := Run(context.Background(), []string{
		"studio-discovery", "ranquear",
		"--entrada", entradaPath,
		"--saida", ranqueadosPath,
		"--json",
	}, Deps{Stdout: &out, Stderr: &errBuf})
	if code != 0 {
		t.Fatalf("ranquear: code=%d err=%q", code, errBuf.String())
	}
	var ranqueados []studiodiscovery.CandidatoRanqueado
	if err := json.Unmarshal(out.Bytes(), &ranqueados); err != nil {
		t.Fatalf("unmarshal ranqueados: %v", err)
	}
	if len(ranqueados) != 2 || ranqueados[0].Nome != "FPA" {
		t.Fatalf("ranking inesperado: %+v", ranqueados)
	}

	ondaDir := filepath.Join(dir, "onda")
	out.Reset()
	errBuf.Reset()
	code = Run(context.Background(), []string{
		"studio-discovery", "manifesto",
		"--entrada", ranqueadosPath,
		"--vertical", "Analistas Financeiros",
		"--ancora", "Studio BI",
		"--categoria", "Financas",
		"--saida", ondaDir,
		"--json",
	}, Deps{Stdout: &out, Stderr: &errBuf})
	if code != 0 {
		t.Fatalf("manifesto: code=%d err=%q", code, errBuf.String())
	}
	var manifest studiodiscovery.WaveManifest
	if err := json.Unmarshal(out.Bytes(), &manifest); err != nil {
		t.Fatalf("unmarshal manifest: %v", err)
	}
	if len(manifest.Apps) != 2 {
		t.Fatalf("esperava 2 apps no manifesto, obtido %d", len(manifest.Apps))
	}

	// Cria N+1 arquivos validos para auditoria aprovada (exit 0).
	for _, app := range manifest.Apps {
		conteudo := "# " + app.Nome + "\n" +
			"Slug: `" + app.Slug + "`\n" +
			"Cookie: `" + app.Cookie + "`\n" +
			"Pacote: `" + app.Pacote + "`\n" +
			"Cor: `" + app.CorHex + "` / `" + app.BrandTextHex + "`\n" +
			"```json\n" +
			`{"schema":"studio-app.v1","slug":"` + app.Slug + `","name":"` + app.Nome + `","version":"1.0.0","category":"Financas","tags":[],"api":{},"scopes":[],"operations":[],"schemas":{},"mcp":{},"codemode":{}}` +
			"\n```\n"
		if err := os.WriteFile(filepath.Join(ondaDir, app.ArquivoSpec), []byte(conteudo), 0o600); err != nil {
			t.Fatalf("gravar spec: %v", err)
		}
	}
	if err := os.WriteFile(filepath.Join(ondaDir, manifest.ArquivoHandoff), []byte("# Handoff\n"), 0o600); err != nil {
		t.Fatalf("gravar handoff: %v", err)
	}

	out.Reset()
	errBuf.Reset()
	code = Run(context.Background(), []string{
		"studio-discovery", "auditar",
		"--dir", ondaDir,
		"--json",
	}, Deps{Stdout: &out, Stderr: &errBuf})
	if code != 0 {
		t.Fatalf("auditar valido: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}

	// Mutacao: chave proibida "description" deve reprovar com exit code 1.
	specInvalida := filepath.Join(ondaDir, manifest.Apps[0].ArquivoSpec)
	invalido := "# " + manifest.Apps[0].Nome + "\n```json\n" +
		`{"schema":"studio-app.v1","slug":"` + manifest.Apps[0].Slug + `","name":"` + manifest.Apps[0].Nome + `","description":"proibida"}` +
		"\n```\n"
	if err := os.WriteFile(specInvalida, []byte(invalido), 0o600); err != nil {
		t.Fatalf("gravar spec invalida: %v", err)
	}
	out.Reset()
	errBuf.Reset()
	code = Run(context.Background(), []string{
		"studio-discovery", "auditar",
		"--dir", ondaDir,
		"--json",
	}, Deps{Stdout: &out, Stderr: &errBuf})
	if code != 1 {
		t.Fatalf("auditar invalido: esperava exit 1, obtido %d out=%q err=%q", code, out.String(), errBuf.String())
	}
	var recibo studiodiscovery.DiscoveryReceipt
	if err := json.Unmarshal(out.Bytes(), &recibo); err != nil {
		t.Fatalf("unmarshal recibo reprovado: %v", err)
	}
	if recibo.Aprovado || recibo.CodigoSaida != 1 || len(recibo.Violacoes) == 0 {
		t.Fatalf("recibo reprovado inesperado: %+v", recibo)
	}
}

func TestStudioDiscoveryExecutarChromeELocal(t *testing.T) {
	home := t.TempDir()
	prepararLocalStateTeste(t, home)

	var capturado browser.OpcoesVerificacao
	var out, errBuf bytes.Buffer
	deps := Deps{
		Home:   home,
		Stdout: &out,
		Stderr: &errBuf,
		BrowserAutomation: &BrowserAutomationDeps{
			VerificarSessao: func(_ context.Context, opts browser.OpcoesVerificacao) (browser.ReciboSessao, error) {
				capturado = opts
				return browser.ReciboSessao{
					SchemaVersion:   browser.SchemaReciboSessao,
					PerfilDiretorio: opts.PerfilDiretorio,
					PerfilNome:      opts.PerfilNome,
					Porta:           opts.Porta,
					URLVerificada:   opts.URLAlvo,
					Autenticado:     true,
					Status:          "pronto",
				}, nil
			},
		},
	}

	code := Run(context.Background(), []string{
		"studio-discovery", "executar", "--dir", t.TempDir(),
		"--vertical", "Juridico",
		"--ancora", "Studio Jus",
		"--categoria", "Juridico",
		"--alvo", "chrome",
		"--perfil", "Claudia",
		"--porta", "9333",
		"--json",
	}, deps)
	if code != 0 {
		t.Fatalf("executar chrome: code=%d err=%q", code, errBuf.String())
	}
	if capturado.Porta != 9333 || capturado.PerfilDiretorio != "Profile 4" {
		t.Fatalf("opcoes navegador inesperadas: %+v", capturado)
	}
	if !strings.Contains(out.String(), `"alvo": "chrome"`) {
		t.Fatalf("saida executar chrome inesperada: %s", out.String())
	}

	// Sessao bloqueada deve retornar exit 1 sem burlar login.
	out.Reset()
	errBuf.Reset()
	deps.BrowserAutomation.VerificarSessao = func(_ context.Context, opts browser.OpcoesVerificacao) (browser.ReciboSessao, error) {
		return browser.ReciboSessao{Porta: opts.Porta, Autenticado: false, Status: "login_necessario"}, browser.ErrSessaoBloqueada
	}
	code = Run(context.Background(), []string{
		"studio-discovery", "executar", "--dir", t.TempDir(),
		"--categoria", "Juridico",
		"--alvo", "chrome",
		"--json",
	}, deps)
	if code != 1 || !strings.Contains(errBuf.String(), "login humano") {
		t.Fatalf("esperava exit 1 para sessao bloqueada: code=%d err=%q", code, errBuf.String())
	}

	// Modo local nao chama navegador.
	out.Reset()
	errBuf.Reset()
	code = Run(context.Background(), []string{
		"studio-discovery", "executar", "--dir", t.TempDir(),
		"--categoria", "Saude",
		"--alvo", "local",
		"--json",
	}, deps)
	if code != 0 || !strings.Contains(out.String(), `"alvo": "local"`) {
		t.Fatalf("executar local: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}
}

func TestStudioDiscoveryUsoIncorretoERetornos(t *testing.T) {
	casos := [][]string{
		{"studio-discovery"},
		{"studio-discovery", "desconhecido"},
		{"studio-discovery", "planejar"},
		{"studio-discovery", "ranquear"},
		{"studio-discovery", "manifesto"},
		{"studio-discovery", "auditar"},
		{"studio-discovery", "executar"},
	}
	for _, args := range casos {
		var out, errBuf bytes.Buffer
		code := Run(context.Background(), args, Deps{Stdout: &out, Stderr: &errBuf})
		if code != 2 {
			t.Fatalf("args %v: esperava exit 2, obtido %d (err=%q)", args, code, errBuf.String())
		}
	}

	var out, errBuf bytes.Buffer
	code := Run(context.Background(), []string{"studio-discovery", "--help"}, Deps{Stdout: &out, Stderr: &errBuf})
	if code != 0 || !strings.Contains(out.String(), "studio-discovery") {
		t.Fatalf("--help: code=%d out=%q", code, out.String())
	}
}
