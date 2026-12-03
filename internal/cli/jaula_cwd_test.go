package cli

import (
	"os"
	"path/filepath"
	"testing"
)

// Os nos do architect rodam com a pasta do app como cwd e gravam em ".". Esse cwd ja esta dentro da pasta unica.
func TestJaulaAceitaODiretorioAtualDentroDaPastaDeArtefatos(t *testing.T) {
	base := t.TempDir()
	app := filepath.Join(base, "projetos", "studio-apps", "onda-x", "n02_studio_architect", "concur")
	if err := os.MkdirAll(app, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(app)
	for _, ok := range []string{".", "saida", filepath.Join("..", "outro-app"), app} {
		if _, err := destinoNaJaula(ok); err != nil {
			t.Fatalf("%q dentro da pasta de artefatos deve valer: %v", ok, err)
		}
	}
}

func TestJaulaDeDentroDaPastaDeArtefatosAindaRecusaAFuga(t *testing.T) {
	base := t.TempDir()
	app := filepath.Join(base, "projetos", "studio-apps", "onda-x", "n02", "concur")
	if err := os.MkdirAll(app, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(app)
	fuga := filepath.Join("..", "..", "..", "..", "fora")
	if _, err := destinoNaJaula(fuga); err == nil {
		t.Fatalf("%q sai de projetos/studio-apps e deve ser recusado", fuga)
	}
	if _, err := destinoNaJaula(filepath.Join("..", "..", "..", "..")); err == nil {
		t.Fatal("a propria raiz de artefatos sem subpasta deve continuar recusada pela regra antiga")
	}
}

// Os nos rodam num worktree temporario (legoloop-wt-*): la o "." e a propria pasta de trabalho do no.
func TestJaulaAceitaORelativoDentroDoWorktreeDoNo(t *testing.T) {
	wt, err := os.MkdirTemp("", "legoloop-wt-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(wt)
	sub := filepath.Join(wt, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(sub)
	for _, ok := range []string{".", "saida", filepath.Join("..", "irmao")} {
		if _, err := destinoNaJaula(ok); err != nil {
			t.Fatalf("%q dentro do worktree do no deve valer: %v", ok, err)
		}
	}
	if _, err := destinoNaJaula(filepath.Join("..", "..", "fora")); err == nil {
		t.Fatal("sair do worktree deve ser recusado")
	}
}
