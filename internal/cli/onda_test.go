package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// semArquivosNaRaiz confere que o diretório atual (a raiz do repositório de teste) não ganhou nada.
func semArquivosNaRaiz(t *testing.T, raiz string) {
	t.Helper()
	entradas, err := os.ReadDir(raiz)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entradas {
		if e.Name() != "projetos" {
			t.Fatalf("a raiz ganhou %q: tudo fica em projetos/studio-apps", e.Name())
		}
	}
}

// Pasta única: a raiz do repositório e qualquer pasta fora de projetos/studio-apps são recusadas.
func TestPastaUnicaDeArtefatosRecusaARaizEOutrasPastas(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	for _, alvo := range []string{".", "", "harness_out", "onda_despesas", "research", "saida/sub", "projetos", "projetos/outra", "projetos/studio-apps/../fora"} {
		if _, err := destinoNaJaula(alvo); err == nil {
			t.Fatalf("%q deve ser recusado", alvo)
		}
	}
	for _, alvo := range []string{"projetos/studio-apps", "projetos/studio-apps/onda-x/n00_confirmar_modo", t.TempDir()} {
		if _, err := destinoNaJaula(alvo); err != nil {
			t.Fatalf("%q deve valer: %v", alvo, err)
		}
	}
}

func TestDirDaOndaMontaOCaminhoPeloNo(t *testing.T) {
	if got := dirDaOnda("onda-despesas", "n02_studio_architect"); filepath.ToSlash(got) != "projetos/studio-apps/onda-despesas/n02_studio_architect" {
		t.Fatalf("dirDaOnda: %s", got)
	}
	for _, ruim := range []string{"", "../x", "a/b", "A", "-x", "x y"} {
		if ondaValida(ruim) {
			t.Fatalf("onda %q deve ser recusada", ruim)
		}
	}
}

// Sem --dest e sem --onda os comandos que gravam recusam, em vez de gravar na raiz.
func TestComandosQueGravamExigemOndaOuDestino(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	casos := [][]string{
		{"studio-apps", "iniciar", "--modo", "harness"},
		{"studio-apps", "confirmar", "--modo", "harness"},
		{"studio-apps", "fechar"},
		{"studio-apps", "harness", "--bastao", "b.md"},
		{"studio-audit", "uiux", "--slug", "agenda"},
		{"studio-architect", "classificar", "--slug", "agenda", "--porte", "micro"},
		{"studio-creator", "--spec", "s.md", "--mestre", "m.md", "--dry-run"},
	}
	for _, args := range casos {
		var out, errBuf bytes.Buffer
		code := Run(context.Background(), args, Deps{Stdout: &out, Stderr: &errBuf, Home: t.TempDir()})
		if code != 2 || !strings.Contains(errBuf.String(), "--onda") {
			t.Fatalf("%v: code=%d stderr=%q", args, code, errBuf.String())
		}
	}
	semArquivosNaRaiz(t, raiz)
}

// Com --onda, o MODO.json nasce em projetos/studio-apps/<onda>/n00_confirmar_modo e a raiz fica limpa.
func TestStudioAppsComOndaGravaNaPastaUnica(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	mestre := filepath.Join(t.TempDir(), "spec_v8.md")
	if err := os.WriteFile(mestre, []byte("# v8\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	code := Run(context.Background(), []string{"studio-apps", "iniciar", "--origem", "descoberta", "--modo", "harness", "--onda", "onda-x", "--mestre", mestre}, Deps{Stdout: &out, Stderr: &errBuf, Home: t.TempDir()})
	if code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(raiz, "projetos", "studio-apps", "onda-x", "n00_confirmar_modo", "MODO.json")); err != nil {
		t.Fatalf("MODO.json fora do lugar: %v", err)
	}
	semArquivosNaRaiz(t, raiz)
}
