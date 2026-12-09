package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractGitHubTokens(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	content := "# comentario\r\n" +
		"OUTRA_CHAVE=123\r\n" +
		"GITHUB_EMPRESARIAL_ACCESS_TOKEN=\"tok_emp_secret\"\r\n" +
		"GITHUB_PESSOAL_ACCESS_TOKEN_01=tok_p1_secret\r\n" +
		"GITHUB_PESSOAL_ACCESS_TOKEN_02='tok_p2_secret'\r\n" +
		"GITHUB_VAZIO_ACCESS_TOKEN=\r\n"

	if err := os.WriteFile(envPath, []byte(content), 0o600); err != nil {
		t.Fatalf("erro ao gravar .env: %v", err)
	}

	tokens, err := extractGitHubTokens(envPath)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if len(tokens) != 3 {
		t.Fatalf("esperado 3 tokens, obtido %d", len(tokens))
	}
	if tokens[0].Name != "GITHUB_EMPRESARIAL_ACCESS_TOKEN" || tokens[0].Value != "tok_emp_secret" {
		t.Fatalf("token[0] inesperado: %+v", tokens[0])
	}
	if tokens[1].Name != "GITHUB_PESSOAL_ACCESS_TOKEN_01" || tokens[1].Value != "tok_p1_secret" {
		t.Fatalf("token[1] inesperado: %+v", tokens[1])
	}
	if tokens[2].Name != "GITHUB_PESSOAL_ACCESS_TOKEN_02" || tokens[2].Value != "tok_p2_secret" {
		t.Fatalf("token[2] inesperado: %+v", tokens[2])
	}
}

func TestSyncAllAccountsDryRunAndMasking(t *testing.T) {
	tokens := []tokenEntry{
		{Name: "GITHUB_EMPRESARIAL_ACCESS_TOKEN", Value: "ghp_super_secreto_1"},
		{Name: "GITHUB_PESSOAL_ACCESS_TOKEN_01", Value: "ghp_super_secreto_2"},
	}

	var calls []string
	runner := func(token string, args ...string) (string, error) {
		calls = append(calls, strings.Join(args, " "))
		if args[1] == "list" {
			if token == "ghp_super_secreto_1" {
				return "org/repo1\norg/repo2\n", nil
			}
			return "user/repo3\n", nil
		}
		return "", nil
	}

	var out bytes.Buffer
	err := syncAllAccounts(tokens, 200, true, &out, runner)
	if err != nil {
		t.Fatalf("erro inesperado no dry-run: %v", err)
	}
	text := out.String()
	if strings.Contains(text, "ghp_super_secreto") {
		t.Fatalf("segredo vazou na saida: %s", text)
	}
	if !strings.Contains(text, "org/repo1") || !strings.Contains(text, "user/repo3") {
		t.Fatalf("repos esperados ausentes na saida: %s", text)
	}
	if len(calls) != 2 {
		t.Fatalf("dry-run nao deve chamar gh repo sync; chamadas=%d", len(calls))
	}
}

func TestSyncAllAccountsPartialFailure(t *testing.T) {
	tokens := []tokenEntry{
		{Name: "GITHUB_PESSOAL_ACCESS_TOKEN_01", Value: "tok_1"},
	}
	runner := func(_ string, args ...string) (string, error) {
		if args[1] == "list" {
			return "u/ok\nu/fail\n", nil
		}
		if args[2] == "u/fail" {
			return "merge conflict", errors.New("exit 1")
		}
		return "", nil
	}

	var out bytes.Buffer
	err := syncAllAccounts(tokens, 200, false, &out, runner)
	if err == nil {
		t.Fatal("esperado erro quando um fork falha")
	}
	text := out.String()
	if !strings.Contains(text, "ok: u/ok") || !strings.Contains(text, "falhou: u/fail") {
		t.Fatalf("saida inesperada: %s", text)
	}
}
