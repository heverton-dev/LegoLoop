package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const dagExecutarTeste = `{"version":"5.4.0","nodes":[
 {"id":"n01","execution_type":"agentic_cluster","context_budget":{"llm_tokens_budget":3000},"deterministic_linters":["taxlinter"]},
 {"id":"n02","execution_type":"agentic_cluster","context_budget":{"llm_tokens_budget":3000}},
 {"id":"n03","execution_type":"deterministic","context_budget":{"llm_tokens_budget":0}}]}`

func gravarDagExecutar(t *testing.T) string {
	t.Helper()
	arq := filepath.Join(t.TempDir(), "teste.dag.json")
	if err := os.WriteFile(arq, []byte(dagExecutarTeste), 0o644); err != nil {
		t.Fatal(err)
	}
	return arq
}

func raizDoRepositorio(t *testing.T) string {
	t.Helper()
	raiz, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(raiz, "go.mod")); err != nil {
		t.Fatalf("go.mod não está em %s: %v", raiz, err)
	}
	return raiz
}

func TestDagExecutarUsoEErros(t *testing.T) {
	arq := gravarDagExecutar(t)
	casos := map[string]struct {
		args []string
		code int
	}{
		"sem --dag":      {[]string{"linters", "--executar", "--no", "n01"}, 2},
		"sem --no":       {[]string{"linters", "--executar", "--dag", arq}, 2},
		"nó inexistente": {[]string{"linters", "--executar", "--dag", arq, "--no", "zz"}, 1},
		"DAG ausente":    {[]string{"linters", "--executar", "--dag", arq + ".nao", "--no", "n01"}, 1},
	}
	for nome, c := range casos {
		if code, _, _ := rodarDag(c.args...); code != c.code {
			t.Errorf("%s: código %d, esperava %d", nome, code, c.code)
		}
	}
}

// TestDagExecutarBloqueiaNoSemLinter prova D2 sem processo externo: nó agêntico sem linter fica bloqueado.
func TestDagExecutarBloqueiaNoSemLinter(t *testing.T) {
	code, saida, erro := rodarDag("linters", "--executar", "--dag", gravarDagExecutar(t), "--no", "n02")
	if code != 1 || !strings.Contains(erro, "sem linter") || !strings.Contains(saida, `"status":"ausente"`) {
		t.Errorf("código %d, stderr %q, stdout %q", code, erro, saida)
	}
}

func TestTraceDoNoUsaAPastaDoProcesso(t *testing.T) {
	arq := filepath.Join("processos", "legoloop-exemplo", nomeDagAcervo)
	if got := traceDoNo(arq, "n01"); got != "legoloop-exemplo:n01" {
		t.Errorf("trace %q, esperava legoloop-exemplo:n01", got)
	}
}

func TestDagExecutarNoDeterministicoNaoRodaLinter(t *testing.T) {
	code, saida, erro := rodarDag("linters", "--executar", "--dag", gravarDagExecutar(t), "--no", "n03")
	if code != 0 || saida != "" || erro != "" {
		t.Errorf("código %d, stdout %q, stderr %q", code, saida, erro)
	}
}

// TestDagExecutarRodaOLinterReal liga o cadastro ao executor: o taxlinter aprova texto limpo e reprova termo proibido.
func TestDagExecutarRodaOLinterReal(t *testing.T) {
	raiz := raizDoRepositorio(t)
	dag := gravarDagExecutar(t)
	pasta := t.TempDir()
	limpo := filepath.Join(pasta, "limpo.md")
	ruim := filepath.Join(pasta, "ruim.md")
	if err := os.WriteFile(limpo, []byte("# Teste\n\nO agente grava o arquivo.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruim, []byte("# Teste\n\nO fluxo grava o arquivo.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, saida, erro := rodarDag("linters", "--executar", "--dag", dag, "--no", "n01", "--raiz", raiz, limpo)
	if code != 0 || !strings.Contains(saida, `"evento":"linter:taxlinter"`) || !strings.Contains(saida, `"status":"aprovado"`) {
		t.Fatalf("texto limpo: código %d, stdout %q, stderr %q", code, saida, erro)
	}
	code, saida, erro = rodarDag("linters", "--executar", "--dag", dag, "--no", "n01", "--raiz", raiz, ruim)
	if code != 1 || !strings.Contains(saida, `"status":"reprovado"`) || !strings.Contains(erro, "reprovou") {
		t.Errorf("termo proibido: código %d, stdout %q, stderr %q", code, saida, erro)
	}
}
