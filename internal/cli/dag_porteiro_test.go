package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// O DAG real de legoloop-dossie-pdf tem 3 nós em cadeia: n01_prosa (agêntico, taxlinter), n02_gerar_pdf
// (determinístico) e n03_aprovacao (determinístico, fixado por hash).
const (
	noProsa     = "n01_prosa"
	noGerarPDF  = "n02_gerar_pdf"
	noAprovacao = "n03_aprovacao"
)

func dagDoDossie(t *testing.T) (dag, raiz string) {
	t.Helper()
	raiz = raizDoRepositorio(t)
	return filepath.Join(raiz, "processos", "legoloop-dossie-pdf", nomeDagAcervo), raiz
}

// rodarPorteiro roda `legoloop dag executar <ação> --dag D --run r1 --dir DIR [extras]`.
func rodarPorteiro(dag, dir, acao string, extras ...string) (int, string, string) {
	args := append([]string{"executar", acao, "--dag", dag, "--run", "r1", "--dir", dir}, extras...)
	return rodarDag(args...)
}

func esperarCodigo(t *testing.T, rotulo string, esperado int, code int, saida, erro string) {
	t.Helper()
	if code != esperado {
		t.Fatalf("%s: código %d, esperado %d, stdout %q, stderr %q", rotulo, code, esperado, saida, erro)
	}
}

func TestPorteiroUsoEErros(t *testing.T) {
	dag, _ := dagDoDossie(t)
	dir := t.TempDir()
	base := []string{"--dag", dag, "--run", "r1", "--dir", dir}
	casos := map[string]struct {
		args []string
		code int
	}{
		"sem ação":                {[]string{"executar"}, 2},
		"sem --dag":               {[]string{"executar", "status", "--run", "r1"}, 2},
		"sem --run":               {[]string{"executar", "status", "--dag", dag}, 2},
		"ação inválida":           {append([]string{"executar", "voar"}, base...), 2},
		"abrir sem --no":          {append([]string{"executar", "abrir"}, base...), 2},
		"status sem iniciar":      {append([]string{"executar", "status"}, base...), 1},
		"DAG ausente":             {[]string{"executar", "status", "--dag", dag + ".nao", "--run", "r1", "--dir", dir}, 1},
		"nó inexistente":          {append([]string{"executar", "iniciar"}, base...), 0},
		"abrir nó que não existe": {append([]string{"executar", "abrir", "--no", "zz"}, base...), 1},
	}
	for _, nome := range []string{"sem ação", "sem --dag", "sem --run", "ação inválida", "abrir sem --no", "status sem iniciar", "DAG ausente", "nó inexistente", "abrir nó que não existe"} {
		c := casos[nome]
		if code, _, _ := rodarDag(c.args...); code != c.code {
			t.Errorf("%s: código %d, esperava %d", nome, code, c.code)
		}
	}
}

// TestPorteiroLinterRealLiberaEBloqueia prova AC-2 e AC-3 pelo comando: o taxlinter real libera e bloqueia.
func TestPorteiroLinterRealLiberaEBloqueia(t *testing.T) {
	dag, raiz := dagDoDossie(t)
	dir := t.TempDir()
	pasta := t.TempDir()
	ruim := filepath.Join(pasta, "ruim.md")
	limpo := filepath.Join(pasta, "limpo.md")
	if err := os.WriteFile(ruim, []byte("# Teste\n\nO fluxo grava o arquivo.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(limpo, []byte("# Teste\n\nO agente grava o arquivo.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	passo := func(rotulo string, esperado int, acao, no string, extras ...string) {
		t.Helper()
		code, saida, erro := rodarPorteiro(dag, dir, acao, append([]string{"--no", no}, extras...)...)
		esperarCodigo(t, rotulo, esperado, code, saida, erro)
	}
	code, saida, erro := rodarPorteiro(dag, dir, "iniciar")
	esperarCodigo(t, "iniciar", 0, code, saida, erro)
	passo("abrir n02 antes de n01", 1, "abrir", noGerarPDF)
	passo("abrir n01", 0, "abrir", noProsa)
	passo("concluir com termo proibido", 1, "concluir", noProsa, "--raiz", raiz, ruim)
	passo("abrir n02 com n01 bloqueado", 1, "abrir", noGerarPDF)
	passo("reabrir n01 bloqueado", 0, "abrir", noProsa)
	passo("concluir com texto limpo", 0, "concluir", noProsa, "--raiz", raiz, limpo)
	passo("abrir n02", 0, "abrir", noGerarPDF)
}

type estadoPorteiro struct {
	Nos map[string]struct {
		Estado string `json:"estado"`
	} `json:"nos"`
}

func estadoDoNo(t *testing.T, dag, dir, id string) string {
	t.Helper()
	code, saida, erro := rodarPorteiro(dag, dir, "status")
	esperarCodigo(t, "status", 0, code, saida, erro)
	var e estadoPorteiro
	if err := json.Unmarshal([]byte(saida), &e); err != nil {
		t.Fatalf("status não é JSON: %v: %q", err, saida)
	}
	return e.Nos[id].Estado
}

// TestPorteiroDagRealDoDossie prova AC-5: o DAG real de legoloop-dossie-pdf fecha pelo comando, com o nó fixado
// por hash só abrindo depois de aprovado.
func TestPorteiroDagRealDoDossie(t *testing.T) {
	dag, raiz := dagDoDossie(t)
	dir := t.TempDir()
	limpo := filepath.Join(t.TempDir(), "dossie.md")
	if err := os.WriteFile(limpo, []byte("# Dossiê\n\nO agente grava o arquivo.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, saida, erro := rodarPorteiro(dag, dir, "iniciar")
	esperarCodigo(t, "iniciar", 0, code, saida, erro)
	for _, id := range []string{noProsa, noGerarPDF} {
		code, saida, erro = rodarPorteiro(dag, dir, "abrir", "--no", id)
		esperarCodigo(t, "abrir "+id, 0, code, saida, erro)
		code, saida, erro = rodarPorteiro(dag, dir, "concluir", "--no", id, "--raiz", raiz, limpo)
		esperarCodigo(t, "concluir "+id, 0, code, saida, erro)
	}
	code, saida, erro = rodarPorteiro(dag, dir, "abrir", "--no", noAprovacao)
	esperarCodigo(t, "abrir n03 sem aprovação", 1, code, saida, erro)
	code, saida, erro = rodarPorteiro(dag, dir, "aprovar", "--no", noAprovacao)
	esperarCodigo(t, "aprovar n03", 0, code, saida, erro)
	code, saida, erro = rodarPorteiro(dag, dir, "abrir", "--no", noAprovacao)
	esperarCodigo(t, "abrir n03 aprovado", 0, code, saida, erro)
	code, saida, erro = rodarPorteiro(dag, dir, "concluir", "--no", noAprovacao, "--raiz", raiz)
	esperarCodigo(t, "concluir n03", 0, code, saida, erro)
	for _, id := range []string{noProsa, noGerarPDF, noAprovacao} {
		if est := estadoDoNo(t, dag, dir, id); est != "concluido" {
			t.Errorf("%s está %q, esperado concluido", id, est)
		}
	}
	code, saida, erro = rodarPorteiro(dag, dir, "proximos")
	esperarCodigo(t, "proximos", 0, code, saida, erro)
	if saida != "[]\n" {
		t.Errorf("com tudo concluído proximos devia ser [], veio %q", saida)
	}
}

const pastaFixturePorteiro = "internal/cli/testdata/porteiro/"

// TestPorteiroUsaOArtefatoDoNo prova AC-2: sem ARGS, o linter confere o artifact_path do nó com --var trocando ${PROSA}.
func TestPorteiroUsaOArtefatoDoNo(t *testing.T) {
	dag, raiz := dagDoDossie(t)
	dir := t.TempDir()
	concluir := func(rotulo string, esperado int, extras ...string) (string, string) {
		t.Helper()
		args := append([]string{"--no", noProsa, "--raiz", raiz}, extras...)
		code, saida, erro := rodarPorteiro(dag, dir, "concluir", args...)
		esperarCodigo(t, rotulo, esperado, code, saida, erro)
		return saida, erro
	}
	code, saida, erro := rodarPorteiro(dag, dir, "iniciar")
	esperarCodigo(t, "iniciar", 0, code, saida, erro)
	code, saida, erro = rodarPorteiro(dag, dir, "abrir", "--no", noProsa)
	esperarCodigo(t, "abrir", 0, code, saida, erro)
	_, erro = concluir("sem --var", 1)
	if !strings.Contains(erro, "PROSA") {
		t.Errorf("o erro devia citar PROSA: %q", erro)
	}
	concluir("caminho absoluto", 1, "--var", "PROSA=/etc/passwd")
	if est := estadoDoNo(t, dag, dir, noProsa); est != "aberto" {
		t.Fatalf("erro de uso não muda o nó: está %q, esperado aberto", est)
	}
	concluir("termo proibido", 1, "--var", "PROSA="+pastaFixturePorteiro+"ruim.json")
	if est := estadoDoNo(t, dag, dir, noProsa); est != "bloqueado" {
		t.Fatalf("termo proibido devia bloquear: está %q", est)
	}
	code, saida, erro = rodarPorteiro(dag, dir, "status")
	esperarCodigo(t, "status", 0, code, saida, erro)
	if !strings.Contains(saida, `"motivo"`) || !strings.Contains(saida, "fluxo") {
		t.Errorf("status devia mostrar o motivo do bloqueio: %q", saida)
	}
	code, saida, erro = rodarPorteiro(dag, dir, "abrir", "--no", noProsa)
	esperarCodigo(t, "reabrir", 0, code, saida, erro)
	saida, _ = concluir("texto limpo", 0, "--var", "PROSA="+pastaFixturePorteiro+"limpo.json")
	if !strings.Contains(saida, `"status":"aprovado"`) {
		t.Errorf("a auditoria devia trazer o linter aprovado: %q", saida)
	}
	if est := estadoDoNo(t, dag, dir, noProsa); est != "concluido" {
		t.Errorf("está %q, esperado concluido", est)
	}
}
