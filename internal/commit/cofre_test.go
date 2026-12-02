package commit_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/commit"
)

// cofreComSkills monta um repositório com 3 skills e um Cofre com a primeira igual e a segunda velha.
func cofreComSkills(t *testing.T) (raiz, cofre string) {
	t.Helper()
	raiz, cofre = t.TempDir(), t.TempDir()
	for nome, corpo := range map[string]string{"igual": "mesmo", "velha": "nova", "nunca-no-cofre": "inedita"} {
		gravar(t, filepath.Join(raiz, "skills", nome, "SKILL.md"), corpo)
	}
	gravar(t, filepath.Join(cofre, "skills", "igual", "SKILL.md"), "mesmo")
	gravar(t, filepath.Join(cofre, "skills", "velha", "SKILL.md"), "antiga")
	gravar(t, filepath.Join(cofre, "skills", "so-no-cofre", "SKILL.md"), "intocada")
	return raiz, cofre
}

// O repositório é a fonte: skill diferente vai ao Cofre, a antiga vira .bak e as outras ficam como estão.
func TestSincronizarCofreCopiaSoOQueDifere(t *testing.T) {
	raiz, cofre := cofreComSkills(t)
	var out bytes.Buffer
	n, err := commit.SincronizarCofre(raiz, cofre, false, &out)
	if err != nil || n != 2 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	velha := filepath.Join(cofre, "skills", "velha", "SKILL.md")
	if ler(t, velha) != "nova" || ler(t, velha+".bak") != "antiga" {
		t.Fatalf("velha=%q bak=%q", ler(t, velha), ler(t, velha+".bak"))
	}
	if ler(t, filepath.Join(cofre, "skills", "nunca-no-cofre", "SKILL.md")) != "inedita" {
		t.Fatal("skill ausente no Cofre deve ser criada")
	}
	if _, err := os.Stat(filepath.Join(cofre, "skills", "igual", "SKILL.md.bak")); err == nil {
		t.Fatal("skill igual não muda nem ganha .bak")
	}
	if ler(t, filepath.Join(cofre, "skills", "so-no-cofre", "SKILL.md")) != "intocada" {
		t.Fatal("skill que só existe no Cofre não é tocada")
	}
	if !strings.Contains(out.String(), "2 skill") {
		t.Fatalf("deve relatar a quantidade: %q", out.String())
	}
	if n, err := commit.SincronizarCofre(raiz, cofre, false, &out); err != nil || n != 0 {
		t.Fatalf("segunda rodada não muda nada: n=%d err=%v", n, err)
	}
}

func TestSincronizarCofreDryRunSoConta(t *testing.T) {
	raiz, cofre := cofreComSkills(t)
	var out bytes.Buffer
	n, err := commit.SincronizarCofre(raiz, cofre, true, &out)
	if err != nil || n != 2 || ler(t, filepath.Join(cofre, "skills", "velha", "SKILL.md")) != "antiga" {
		t.Fatalf("dry-run não grava: n=%d err=%v", n, err)
	}
	if !strings.Contains(out.String(), "dry-run") {
		t.Fatalf("%q", out.String())
	}
}

func TestSincronizarCofreSemSkillsOuSemCofreNaoFazNada(t *testing.T) {
	raiz, cofre := cofreComSkills(t)
	if n, err := commit.SincronizarCofre(t.TempDir(), cofre, false, &bytes.Buffer{}); err != nil || n != 0 {
		t.Fatalf("repo sem skills: n=%d err=%v", n, err)
	}
	ausente := filepath.Join(t.TempDir(), "nao-existe")
	if n, err := commit.SincronizarCofre(raiz, ausente, false, &bytes.Buffer{}); err != nil || n != 0 {
		t.Fatalf("Cofre ausente não é criado: n=%d err=%v", n, err)
	}
	if _, err := os.Stat(ausente); err == nil {
		t.Fatal("não pode criar a raiz do Cofre")
	}
}

func TestSincronizarCofreIgnoraPastaSemSkillMdEFalhaAoGravar(t *testing.T) {
	raiz, cofre := cofreComSkills(t)
	if err := os.MkdirAll(filepath.Join(raiz, "skills", "sem-arquivo"), 0o755); err != nil {
		t.Fatal(err)
	}
	gravar(t, filepath.Join(raiz, "skills", "solta.txt"), "x")
	if _, err := commit.SincronizarCofre(raiz, cofre, true, &bytes.Buffer{}); err != nil {
		t.Fatalf("pasta sem SKILL.md é ignorada: %v", err)
	}
	gravar(t, filepath.Join(cofre, "skills", "nunca-no-cofre"), "arquivo no lugar da pasta")
	if _, err := commit.SincronizarCofre(raiz, cofre, false, &bytes.Buffer{}); err == nil {
		t.Fatal("destino impossível deve falhar")
	}
}

// O commit chama a sincronização; --no-cofre pula.
func TestExecutarSincronizaOCofreEAceitaNoCofre(t *testing.T) {
	repo, _ := repoComRemoto(t)
	_, cofre := cofreComSkills(t)
	gravar(t, filepath.Join(repo, "skills", "velha", "SKILL.md"), "nova")
	velha := filepath.Join(cofre, "skills", "velha", "SKILL.md")
	opt := commit.Opcoes{Mensagem: "s", NoPush: true, NoInstalar: true, NoCofre: true, Cofre: cofre}
	if err := commit.Executar(context.Background(), &bytes.Buffer{}, &bytes.Buffer{}, opt); err != nil || ler(t, velha) != "antiga" {
		t.Fatalf("--no-cofre não sincroniza: err=%v", err)
	}
	opt.NoCofre = false
	var out bytes.Buffer
	if err := commit.Executar(context.Background(), &out, &bytes.Buffer{}, opt); err != nil || ler(t, velha) != "nova" || !strings.Contains(out.String(), "Cofre") {
		t.Fatalf("deve sincronizar mesmo sem alterações: err=%v out=%s", err, out.String())
	}
	opt.DryRun = true
	gravar(t, velha, "antiga")
	out.Reset()
	if err := commit.Executar(context.Background(), &out, &bytes.Buffer{}, opt); err != nil || ler(t, velha) != "antiga" || !strings.Contains(out.String(), "dry-run") {
		t.Fatalf("dry-run não grava: err=%v out=%s", err, out.String())
	}
}

// Sem --cofre, o Cofre é ~/.aidd/canonical do usuário (aqui, um HOME temporário).
func TestExecutarUsaOCofrePadraoDoHome(t *testing.T) {
	repo, _ := repoComRemoto(t)
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	cofre := filepath.Join(home, ".aidd", "canonical")
	gravar(t, filepath.Join(cofre, "skills", "velha", "SKILL.md"), "antiga")
	gravar(t, filepath.Join(repo, "skills", "velha", "SKILL.md"), "nova")
	if err := commit.Executar(context.Background(), &bytes.Buffer{}, &bytes.Buffer{}, commit.Opcoes{Mensagem: "s", NoPush: true, NoInstalar: true}); err != nil {
		t.Fatal(err)
	}
	if ler(t, filepath.Join(cofre, "skills", "velha", "SKILL.md")) != "nova" {
		t.Fatal("o Cofre padrão deve receber a skill")
	}
}

func TestExecutarSemHomeFalhaNoCofre(t *testing.T) {
	repoComRemoto(t)
	t.Setenv("USERPROFILE", "")
	t.Setenv("HOME", "")
	if err := commit.Executar(context.Background(), &bytes.Buffer{}, &bytes.Buffer{}, commit.Opcoes{NoPush: true, NoInstalar: true}); err == nil {
		t.Fatal("sem HOME o Cofre padrão não existe")
	}
}

func TestSincronizarCofreFalhasDeLeituraEGravacao(t *testing.T) {
	casos := map[string]func(t *testing.T, destino string){
		"destino é pasta": func(t *testing.T, d string) { os.RemoveAll(d); os.MkdirAll(d, 0o755) },
		".bak ocupado":    func(t *testing.T, d string) { os.MkdirAll(d+".bak", 0o755) },
		".novo ocupado":   func(t *testing.T, d string) { os.MkdirAll(d+".novo", 0o755) },
	}
	for nome, prepara := range casos {
		raiz, cofre := cofreComSkills(t)
		prepara(t, filepath.Join(cofre, "skills", "velha", "SKILL.md"))
		if _, err := commit.SincronizarCofre(raiz, cofre, false, &bytes.Buffer{}); err == nil {
			t.Fatalf("%s: deve falhar", nome)
		}
	}
}
