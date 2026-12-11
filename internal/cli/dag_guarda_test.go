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

// rodarGuardar roda `legoloop dag executar guardar --dir DIR` com o payload na entrada padrão.
func rodarGuardar(dir, payload string) (int, string) {
	var out, errb bytes.Buffer
	args := []string{"dag", "executar", "guardar", "--dir", dir}
	code := Run(context.Background(), args, Deps{Stdin: strings.NewReader(payload), Stdout: &out, Stderr: &errb})
	return code, errb.String()
}

// TestGuardarBloqueiaNoAbertoELiberaDepoisDeConcluir prova AC-2 com o DAG real do dossiê e o taxlinter real.
func TestGuardarBloqueiaNoAbertoELiberaDepoisDeConcluir(t *testing.T) {
	dag, raiz := dagDoDossie(t)
	dir := t.TempDir()
	code, erro := rodarGuardar(dir, "{}")
	if code != 0 {
		t.Fatalf("sem execução a guarda libera: código %d, %q", code, erro)
	}
	c, saida, e := rodarPorteiro(dag, dir, "iniciar")
	esperarCodigo(t, "iniciar", 0, c, saida, e)
	c, saida, e = rodarPorteiro(dag, dir, "abrir", "--no", noProsa)
	esperarCodigo(t, "abrir", 0, c, saida, e)
	code, erro = rodarGuardar(dir, "{}")
	if code != 2 || !strings.Contains(erro, "r1:"+noProsa) || !strings.Contains(erro, "concluir") {
		t.Fatalf("nó aberto devia bloquear com 2 e citar o nó: código %d, %q", code, erro)
	}
	c, saida, e = rodarPorteiro(dag, dir, "concluir", "--no", noProsa, "--raiz", raiz,
		"--var", "PROSA="+pastaFixturePorteiro+"limpo.json")
	esperarCodigo(t, "concluir", 0, c, saida, e)
	if code, erro = rodarGuardar(dir, "{}"); code != 0 {
		t.Fatalf("depois de concluir a guarda libera: código %d, %q", code, erro)
	}
}

// TestGuardarNuncaTravaASessao prova AC-3: payload com stop_hook_active, payload ilegível e uso errado.
func TestGuardarNuncaTravaASessao(t *testing.T) {
	dag, _ := dagDoDossie(t)
	dir := t.TempDir()
	c, saida, e := rodarPorteiro(dag, dir, "iniciar")
	esperarCodigo(t, "iniciar", 0, c, saida, e)
	c, saida, e = rodarPorteiro(dag, dir, "abrir", "--no", noProsa)
	esperarCodigo(t, "abrir", 0, c, saida, e)
	casos := map[string]struct {
		payload string
		code    int
	}{
		"já bloqueou uma vez": {`{"stop_hook_active": true}`, 0},
		"payload ilegível":    {"{ lixo", 2},
		"payload vazio":       {"", 2},
		"ainda não bloqueou":  {`{"stop_hook_active": false}`, 2},
	}
	for nome, c := range casos {
		if code, erro := rodarGuardar(dir, c.payload); code != c.code {
			t.Errorf("%s: código %d, esperado %d, %q", nome, code, c.code, erro)
		}
	}
	var out, errb bytes.Buffer
	args := []string{"dag", "executar", "guardar", "--dir", dir, "sobra"}
	if code := Run(context.Background(), args, Deps{Stdout: &out, Stderr: &errb}); code != 2 {
		t.Errorf("argumento sobrando devia dar 2, deu %d", code)
	}
	if code := Run(context.Background(), args[:5], Deps{Stdout: &out, Stderr: &errb}); code != 2 {
		t.Errorf("sem entrada padrão a guarda ainda bloqueia o nó aberto: código %d", code)
	}
}

// TestGanchoGuardarEstaNoSettingsLocal prova AC-4: o gancho Stop chama a guarda sem tirar o gancho da lei da prova.
// O arquivo é local e fica fora do git, então o teste pula quando ele não existe.
func TestGanchoGuardarEstaNoSettingsLocal(t *testing.T) {
	dados, err := os.ReadFile(filepath.Join(raizDoRepositorio(t), ".claude", "settings.local.json"))
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("settings.local.json não existe neste clone")
	}
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Hooks struct {
			Stop []struct {
				Hooks []struct {
					Comando string `json:"command"`
				} `json:"hooks"`
			} `json:"Stop"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(dados, &cfg); err != nil {
		t.Fatalf("settings.local.json não é JSON válido: %v", err)
	}
	var lei, guarda bool
	for _, grupo := range cfg.Hooks.Stop {
		for _, h := range grupo.Hooks {
			lei = lei || strings.Contains(h.Comando, "stept lint --hook")
			guarda = guarda || strings.Contains(h.Comando, "dag executar guardar --dir")
		}
	}
	if !lei || !guarda {
		t.Fatalf("o Stop precisa das duas guardas: lei da prova=%v, porteiro=%v", lei, guarda)
	}
}
