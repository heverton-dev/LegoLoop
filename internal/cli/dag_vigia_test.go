package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	noIntencao       = "n01_subprocesso_1_alinhar_contexto"
	artefatoIntencao = "docs/intents/2026-12-11_INTENT_teste.md"
)

// rodarVigiar roda `legoloop dag executar vigiar --dir DIR` com o payload na entrada padrão.
func rodarVigiar(dir, payload string) (int, string) {
	var out, errb bytes.Buffer
	args := []string{"dag", "executar", "vigiar", "--dir", dir}
	code := Run(context.Background(), args, Deps{Stdin: strings.NewReader(payload), Stdout: &out, Stderr: &errb})
	return code, errb.String()
}

func payloadEscrita(arquivo string) string {
	b, _ := json.Marshal(map[string]any{"tool_name": "Write", "tool_input": map[string]string{"file_path": arquivo}})
	return string(b)
}

// TestVigiarBarraOArtefatoDoNoNaoAberto prova AC-2 com o DAG real legoloop-addy-osmani.
func TestVigiarBarraOArtefatoDoNoNaoAberto(t *testing.T) {
	raiz := raizDoRepositorio(t)
	dag := filepath.Join(raiz, "processos", "legoloop-addy-osmani", nomeDagAcervo)
	dir := t.TempDir()
	if code, erro := rodarVigiar(dir, payloadEscrita(artefatoIntencao)); code != 0 {
		t.Fatalf("sem execução a vigia libera: código %d, %q", code, erro)
	}
	c, saida, e := rodarPorteiro(dag, dir, "iniciar")
	esperarCodigo(t, "iniciar", 0, c, saida, e)
	code, erro := rodarVigiar(dir, payloadEscrita(artefatoIntencao))
	if code != 2 || !strings.Contains(erro, "r1:"+noIntencao+" (pendente)") || !strings.Contains(erro, "abrir") {
		t.Fatalf("nó pendente devia barrar com 2 e citar o nó: código %d, %q", code, erro)
	}
	if code, erro = rodarVigiar(dir, payloadEscrita("docs/outro.md")); code != 0 {
		t.Fatalf("arquivo alheio passa: código %d, %q", code, erro)
	}
	c, saida, e = rodarPorteiro(dag, dir, "abrir", "--no", noIntencao)
	esperarCodigo(t, "abrir", 0, c, saida, e)
	if code, erro = rodarVigiar(dir, payloadEscrita(artefatoIntencao)); code != 0 {
		t.Fatalf("nó aberto libera a escrita: código %d, %q", code, erro)
	}
}

// TestVigiarNuncaTravaASessao prova que payload ilegível, sem caminho, de caderno e uso errado não travam.
func TestVigiarNuncaTravaASessao(t *testing.T) {
	raiz := raizDoRepositorio(t)
	dag := filepath.Join(raiz, "processos", "legoloop-addy-osmani", nomeDagAcervo)
	dir := t.TempDir()
	c, saida, e := rodarPorteiro(dag, dir, "iniciar")
	esperarCodigo(t, "iniciar", 0, c, saida, e)
	casos := map[string]struct {
		payload string
		code    int
	}{
		"payload ilegível": {"{ lixo", 0},
		"payload vazio":    {"", 0},
		"sem caminho":      {`{"tool_name":"Bash","tool_input":{"command":"ls"}}`, 0},
		"caderno barrado":  {`{"tool_input":{"notebook_path":"` + artefatoIntencao + `"}}`, 2},
	}
	for nome, caso := range casos {
		if code, erro := rodarVigiar(dir, caso.payload); code != caso.code {
			t.Errorf("%s: código %d, esperado %d, %q", nome, code, caso.code, erro)
		}
	}
	var out, errb bytes.Buffer
	args := []string{"dag", "executar", "vigiar", "--dir", dir, "sobra"}
	if code := Run(context.Background(), args, Deps{Stdout: &out, Stderr: &errb}); code != 2 {
		t.Errorf("argumento sobrando devia dar 2, deu %d", code)
	}
}

// TestGanchoVigiarEstaNoSettingsLocal prova AC-3: o PreToolUse chama a vigia nas ferramentas de escrita.
// O arquivo é local e fica fora do git, então o teste pula quando ele não existe.
func TestGanchoVigiarEstaNoSettingsLocal(t *testing.T) {
	dados, err := os.ReadFile(filepath.Join(raizDoRepositorio(t), ".claude", "settings.local.json"))
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("settings.local.json não existe neste clone")
	}
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Hooks struct {
			Pre []struct {
				Matcher string `json:"matcher"`
				Hooks   []struct {
					Comando string `json:"command"`
				} `json:"hooks"`
			} `json:"PreToolUse"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(dados, &cfg); err != nil {
		t.Fatalf("settings.local.json não é JSON válido: %v", err)
	}
	achou := false
	for _, g := range cfg.Hooks.Pre {
		for _, h := range g.Hooks {
			achou = achou || (strings.Contains(h.Comando, "dag executar vigiar --dir") && g.Matcher == "Write|Edit|MultiEdit")
		}
	}
	if !achou {
		t.Fatal("o PreToolUse precisa chamar a vigia com matcher Write|Edit|MultiEdit")
	}
}
