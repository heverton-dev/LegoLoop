package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/geminicreator"
)

func TestCmdGeminiCreatorDryRunDoisAlvos(t *testing.T) {
	dir := t.TempDir()
	bastao := filepath.Join(dir, "handoff.md")
	spec := filepath.Join(dir, "spec_05_studio_terminal.md")
	mestre := filepath.Join(dir, "spec_suite.md")
	conteudo := "# Bastão\n## 0.2 Prompt\n```\n- Nome visível: Studio Terminal\n- Slug: studio-terminal\n```\n"
	_ = os.WriteFile(bastao, []byte(conteudo), 0o600)
	_ = os.WriteFile(spec, []byte("# spec"), 0o600)
	_ = os.WriteFile(mestre, []byte("# mestre"), 0o600)

	for _, alvo := range []string{"chrome", "gemini-app"} {
		var out, errBuf bytes.Buffer
		saida := filepath.Join(dir, "out-"+alvo)
		code := cmdGeminiCreator(context.Background(), []string{
			"--alvo", alvo,
			"--bastao", bastao,
			"--spec", spec,
			"--mestre", mestre,
			"--saida", saida,
			"--dry-run",
			"--json",
		}, Deps{Stdout: &out, Stderr: &errBuf})
		if code != 0 {
			t.Fatalf("alvo %s: code=%d stderr=%s", alvo, code, errBuf.String())
		}
		var rec geminicreator.Recibo
		if err := json.Unmarshal(out.Bytes(), &rec); err != nil {
			t.Fatalf("alvo %s: json invalido: %v", alvo, err)
		}
		if string(rec.Alvo) != alvo || len(rec.Itens) != 1 || rec.Itens[0].Slug != "studio-terminal" {
			t.Fatalf("alvo %s: recibo inesperado %+v", alvo, rec)
		}
	}
}

func TestCmdGeminiCreatorSemFlags(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := cmdGeminiCreator(context.Background(), nil, Deps{Stdout: &out, Stderr: &errBuf})
	if code != 2 {
		t.Fatalf("esperava exit 2, obteve %d", code)
	}
}

func TestCmdGeminiCreatorComPromptsAfunilamentoV2(t *testing.T) {
	dir := t.TempDir()
	spec := filepath.Join(dir, "spec_01_app.md")
	mestre := filepath.Join(dir, "mestre.md")
	promptsJSON := filepath.Join(dir, "prompts.json")
	_ = os.WriteFile(spec, []byte("# App 01 (`studio-app`)"), 0o600)
	_ = os.WriteFile(mestre, []byte("# Mestre"), 0o600)
	_ = os.WriteFile(promptsJSON, []byte(`{
  "schema_version": "prompts_afunilamento.v2",
  "rodadas_padrao": 2,
  "prompts": [
    {
      "nome": "prompt 1",
      "rodadas": null,
      "prompts_por_rodada": ["Ideia", {"prompt": "Implemente", "iteracoes": 2}],
      "prompts_finais": ["Audite"]
    }
  ]
}`), 0o600)

	var out, errBuf bytes.Buffer
	code := cmdGeminiCreator(context.Background(), []string{
		"--alvo", "chrome",
		"--spec", spec,
		"--mestre", mestre,
		"--prompts-afunilamento", promptsJSON,
		"--saida", filepath.Join(dir, "out"),
		"--dry-run",
		"--json",
	}, Deps{Stdout: &out, Stderr: &errBuf})
	if code != 0 {
		t.Fatalf("esperava exit 0, obteve %d stderr=%s", code, errBuf.String())
	}

	invalido := filepath.Join(dir, "invalido.json")
	_ = os.WriteFile(invalido, []byte(`{"prompts":[{"nome":"vazio"}]}`), 0o600)
	var outErr, errErr bytes.Buffer
	codeErr := cmdGeminiCreator(context.Background(), []string{
		"--spec", spec,
		"--mestre", mestre,
		"--prompts-afunilamento", invalido,
		"--saida", filepath.Join(dir, "out2"),
		"--dry-run",
	}, Deps{Stdout: &outErr, Stderr: &errErr})
	if codeErr != 1 {
		t.Fatalf("esperava exit 1 para JSON invalido, obteve %d", codeErr)
	}
}

func TestCmdGeminiCreatorPerfilDesconhecidoFalhaAntesDoNavegador(t *testing.T) {
	casa := t.TempDir()
	t.Setenv("HOME", casa)
	t.Setenv("USERPROFILE", casa)
	dir := t.TempDir()
	spec := filepath.Join(dir, "spec_01_app.md")
	mestre := filepath.Join(dir, "mestre.md")
	_ = os.WriteFile(spec, []byte("# spec"), 0o600)
	_ = os.WriteFile(mestre, []byte("# mestre"), 0o600)
	var out, errBuf bytes.Buffer
	code := cmdGeminiCreator(context.Background(), []string{"--spec", spec, "--mestre", mestre, "--saida", filepath.Join(dir, "out"), "--perfil", "nao-existe"}, Deps{Stdout: &out, Stderr: &errBuf})
	if code != 1 || !strings.Contains(errBuf.String(), "chat-perfil mapear") {
		t.Fatalf("perfil desconhecido deve sair com 1 citando chat-perfil mapear: code=%d err=%s", code, errBuf.String())
	}
}

func TestUsoGeminiCreatorCitaOPerfil(t *testing.T) {
	if !strings.Contains(usoGeminiCreator, "--perfil ID") {
		t.Fatal("o uso deve documentar --perfil")
	}
}

func TestCmdGeminiCreatorImprimeAvisoDeRodadasNoGeminiApp(t *testing.T) {
	dir := t.TempDir()
	spec, mestre := filepath.Join(dir, "spec_01_app.md"), filepath.Join(dir, "mestre.md")
	_ = os.WriteFile(spec, []byte("# spec"), 0o600)
	_ = os.WriteFile(mestre, []byte("# mestre"), 0o600)
	casos := []struct {
		rodadas string
		avisa   bool
	}{{"2", true}, {"0", false}}
	for _, c := range casos {
		var out, errBuf bytes.Buffer
		code := cmdGeminiCreator(context.Background(), []string{"--alvo", "gemini-app", "--spec", spec, "--mestre", mestre, "--saida", filepath.Join(dir, "out"+c.rodadas), "--rodadas", c.rodadas, "--dry-run"}, Deps{Stdout: &out, Stderr: &errBuf})
		if code != 0 {
			t.Fatalf("rodadas %s: o aviso não muda o exit: %d %s", c.rodadas, code, errBuf.String())
		}
		if tem := strings.Contains(errBuf.String(), "rodadas ignoradas no alvo gemini-app"); tem != c.avisa {
			t.Fatalf("rodadas %s: aviso=%v, stderr=%q", c.rodadas, tem, errBuf.String())
		}
	}
}
