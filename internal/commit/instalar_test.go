package commit_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/commit"
)

func gravar(t *testing.T, cam, conteudo string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(cam), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cam, []byte(conteudo), 0o755); err != nil {
		t.Fatal(err)
	}
}

func ler(t *testing.T, cam string) string {
	t.Helper()
	raw, err := os.ReadFile(cam)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// cenario monta um repositório com cmd/legoloop e um binário velho no PATH.
func cenario(t *testing.T) (*commit.Instalacao, string, string, *int) {
	t.Helper()
	raiz, pasta := t.TempDir(), t.TempDir()
	gravar(t, filepath.Join(raiz, "cmd", "legoloop", "main.go"), "package main")
	destino := filepath.Join(pasta, "legoloop.exe")
	gravar(t, destino, "velho")
	gravar(t, destino+".old", "muito velho")
	construiu := 0
	inst := &commit.Instalacao{
		Raiz: raiz,
		Construir: func(_ context.Context, _, saida string) error {
			construiu++
			gravar(t, saida, "novo")
			return nil
		},
		Procurar: func(string) (string, error) { return destino, nil },
	}
	return inst, raiz, destino, &construiu
}

// Rebuild e troca do binário do PATH: o antigo vira .old e o novo assume o lugar.
func TestInstalarSubstituiOBinarioDoPathGuardandoOAntigo(t *testing.T) {
	inst, raiz, destino, construiu := cenario(t)
	var out bytes.Buffer
	if err := inst.Executar(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	if *construiu != 1 || ler(t, destino) != "novo" || ler(t, destino+".old") != "velho" {
		t.Fatalf("construiu=%d destino=%q old=%q", *construiu, ler(t, destino), ler(t, destino+".old"))
	}
	if _, err := os.Stat(filepath.Join(raiz, "bin", "legoloop.exe")); err != nil {
		t.Fatalf("o bin/ do repositório também recebe o binário: %v", err)
	}
	if !strings.Contains(out.String(), "reinicie") {
		t.Fatalf("deve avisar que servidores em execução precisam reiniciar: %q", out.String())
	}
}

func TestInstalarSemCmdLegoloopNaoFazNada(t *testing.T) {
	inst, raiz, destino, construiu := cenario(t)
	if err := os.RemoveAll(filepath.Join(raiz, "cmd")); err != nil {
		t.Fatal(err)
	}
	if err := inst.Executar(context.Background(), &bytes.Buffer{}); err != nil || *construiu != 0 || ler(t, destino) != "velho" {
		t.Fatalf("fora do projeto não instala: err=%v construiu=%d", err, *construiu)
	}
}

func TestInstalarSemLegoloopNoPathSoConstroi(t *testing.T) {
	inst, raiz, _, construiu := cenario(t)
	inst.Procurar = func(string) (string, error) { return "", errors.New("não achei") }
	var out bytes.Buffer
	if err := inst.Executar(context.Background(), &out); err != nil || *construiu != 1 || !strings.Contains(out.String(), "PATH") {
		t.Fatalf("err=%v construiu=%d out=%q", err, *construiu, out.String())
	}
	if _, err := os.Stat(filepath.Join(raiz, "bin", "legoloop.exe")); err != nil {
		t.Fatal(err)
	}
}

func TestInstalarFalhaDeBuildNaoTocaOBinarioDoPath(t *testing.T) {
	inst, _, destino, _ := cenario(t)
	inst.Construir = func(context.Context, string, string) error { return errors.New("erro de compilação") }
	err := inst.Executar(context.Background(), &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "erro de compilação") || ler(t, destino) != "velho" || ler(t, destino+".old") != "muito velho" {
		t.Fatalf("build falho não muda nada: %v", err)
	}
}

func TestInstalarQuandoOPathApontaParaOProprioBinDoRepoNaoCopia(t *testing.T) {
	inst, raiz, _, _ := cenario(t)
	proprio := filepath.Join(raiz, "bin", "legoloop.exe")
	gravar(t, proprio, "antigo")
	inst.Procurar = func(string) (string, error) { return proprio, nil }
	if err := inst.Executar(context.Background(), &bytes.Buffer{}); err != nil || ler(t, proprio) != "novo" {
		t.Fatalf("err=%v conteúdo=%q", err, ler(t, proprio))
	}
	// o PATH já aponta para o bin/: não há segunda cópia, só o antigo do bin/ guardado em .old
	if ler(t, proprio+".old") != "antigo" {
		t.Fatal("o bin/ antigo deve ficar em .old")
	}
	achados, err := filepath.Glob(proprio + ".old.*")
	if err != nil || len(achados) != 0 {
		t.Fatalf("sem segunda troca: %v %v", achados, err)
	}
}

func TestInstalarFalhaAoGravarNoDestinoReportaEMantemOAntigo(t *testing.T) {
	inst, _, destino, _ := cenario(t)
	inst.Procurar = func(string) (string, error) { return filepath.Join(destino, "sub", "legoloop.exe"), nil }
	if err := inst.Executar(context.Background(), &bytes.Buffer{}); err == nil {
		t.Fatal("destino impossível deve falhar")
	}
	if ler(t, destino) != "velho" {
		t.Fatal("o binário antigo fica")
	}
}

func TestInstalarLimpaOldsOrfaosSemApagarOAtual(t *testing.T) {
	inst, _, destino, _ := cenario(t)
	orfao := destino + ".old.12345"
	gravar(t, orfao, "orfao")
	if err := inst.Executar(context.Background(), &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(orfao); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("backup antigo órfão deveria ser removido, err=%v", err)
	}
	if ler(t, destino+".old") != "velho" {
		t.Fatal("o backup da troca atual deve permanecer")
	}
}
