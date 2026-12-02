package cli

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func repoTemporarioComMudanca(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-b", "main"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
}

// O commit também reconstrói e troca o binário do PATH, salvo com --no-instalar.
func TestCommitDryRunMostraORebuildEAceitaNoInstalar(t *testing.T) {
	repoTemporarioComMudanca(t)
	var out, errBuf bytes.Buffer
	if code := cmdCommit(context.Background(), []string{"--dry-run"}, Deps{Stdout: &out, Stderr: &errBuf}); code != 0 || !strings.Contains(out.String(), "rebuild") {
		t.Fatalf("code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}
	out.Reset()
	if code := cmdCommit(context.Background(), []string{"--dry-run", "--no-instalar"}, Deps{Stdout: &out, Stderr: &errBuf}); code != 0 || strings.Contains(out.String(), "rebuild") {
		t.Fatalf("code=%d out=%q", code, out.String())
	}
}

func TestCommitFlagInvalidaSaiComDois(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := cmdCommit(context.Background(), []string{"--nao-existe"}, Deps{Stdout: &out, Stderr: &errBuf}); code != 2 {
		t.Fatalf("code=%d", code)
	}
}

func TestCommitForaDeRepositorioSaiComUm(t *testing.T) {
	t.Chdir(t.TempDir())
	var out, errBuf bytes.Buffer
	if code := cmdCommit(context.Background(), []string{"--dry-run"}, Deps{Stdout: &out, Stderr: &errBuf}); code != 1 || errBuf.Len() == 0 {
		t.Fatalf("code=%d", code)
	}
}

func TestCommitAceitaNoCofreEMostraNoDryRun(t *testing.T) {
	repoTemporarioComMudanca(t)
	var out, errBuf bytes.Buffer
	if code := cmdCommit(context.Background(), []string{"--dry-run", "--no-instalar", "--no-cofre"}, Deps{Stdout: &out, Stderr: &errBuf}); code != 0 {
		t.Fatalf("code=%d err=%q", code, errBuf.String())
	}
}
