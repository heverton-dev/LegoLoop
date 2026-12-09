// Ferramenta portavel para sincronizar forks de todas as contas GitHub no .env.
package main

import (
	"bufio"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
)

type tokenEntry struct {
	Name  string
	Value string
}

type ghRunner func(token string, args ...string) (string, error)

func main() {
	envPath := flag.String("env", ".env", "caminho para o arquivo .env")
	limit := flag.Int("limit", 200, "limite de forks listados por conta")
	dryRun := flag.Bool("dry-run", false, "apenas lista forks sem sincronizar")
	flag.Parse()

	tokens, err := extractGitHubTokens(*envPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "erro ao ler %s: %v\n", *envPath, err)
		os.Exit(1)
	}
	if len(tokens) == 0 {
		fmt.Fprintf(os.Stderr, "nenhum token GITHUB_*_ACCESS_TOKEN* encontrado em %s\n", *envPath)
		os.Exit(1)
	}
	if err := syncAllAccounts(tokens, *limit, *dryRun, os.Stdout, execGH); err != nil {
		fmt.Fprintf(os.Stderr, "concluido com falhas: %v\n", err)
		os.Exit(1)
	}
}

func extractGitHubTokens(path string) ([]tokenEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var tokens []tokenEntry
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		entry, ok := parseTokenLine(sc.Text())
		if ok {
			tokens = append(tokens, entry)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	sort.Slice(tokens, func(i, j int) bool {
		return tokens[i].Name < tokens[j].Name
	})
	return tokens, nil
}

func parseTokenLine(raw string) (tokenEntry, bool) {
	line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
	if line == "" || strings.HasPrefix(line, "#") {
		return tokenEntry{}, false
	}
	idx := strings.IndexByte(line, '=')
	if idx <= 0 {
		return tokenEntry{}, false
	}
	key := strings.TrimSpace(line[:idx])
	if !strings.HasPrefix(key, "GITHUB_") || !strings.Contains(key, "_ACCESS_TOKEN") {
		return tokenEntry{}, false
	}
	val := unquoteEnvValue(strings.TrimSpace(line[idx+1:]))
	if val == "" {
		return tokenEntry{}, false
	}
	return tokenEntry{Name: key, Value: val}, true
}

func unquoteEnvValue(val string) string {
	if len(val) >= 2 {
		if (val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'') {
			return val[1 : len(val)-1]
		}
	}
	return val
}

func syncAllAccounts(tokens []tokenEntry, limit int, dryRun bool, out io.Writer, run ghRunner) error {
	var failures int
	for _, tok := range tokens {
		fmt.Fprintf(out, "=== %s ===\n", tok.Name)
		repos, err := listForks(tok.Value, limit, run)
		if err != nil {
			fmt.Fprintf(out, "falhou ao listar (%s): %v\n", tok.Name, err)
			failures++
			continue
		}
		failures += syncAccountRepos(tok, repos, dryRun, out, run)
	}
	if failures > 0 {
		return fmt.Errorf("%d operacao(oes) falharam", failures)
	}
	return nil
}

func listForks(token string, limit int, run ghRunner) ([]string, error) {
	out, err := run(token, "repo", "list", "--fork", "--limit", strconv.Itoa(limit), "--json", "nameWithOwner", "-q", ".[].nameWithOwner")
	if err != nil {
		return nil, err
	}
	var repos []string
	for _, line := range strings.Split(out, "\n") {
		repo := strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if repo != "" {
			repos = append(repos, repo)
		}
	}
	return repos, nil
}

func syncAccountRepos(tok tokenEntry, repos []string, dryRun bool, out io.Writer, run ghRunner) int {
	var failures int
	for _, repo := range repos {
		if dryRun {
			fmt.Fprintf(out, "dry-run: %s\n", repo)
			continue
		}
		if msg, err := run(tok.Value, "repo", "sync", repo); err != nil {
			fmt.Fprintf(out, "falhou: %s (%v %s)\n", repo, err, strings.TrimSpace(msg))
			failures++
			continue
		}
		fmt.Fprintf(out, "ok: %s\n", repo)
	}
	return failures
}

func execGH(token string, args ...string) (string, error) {
	cmd := exec.Command("gh", args...)
	cmd.Env = replaceEnv(os.Environ(), "GH_TOKEN", token)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	if err != nil && errors.Is(err, exec.ErrNotFound) {
		return "", fmt.Errorf("cli gh nao encontrada no PATH: %w", err)
	}
	return buf.String(), err
}

func replaceEnv(env []string, key, value string) []string {
	prefix := key + "="
	out := make([]string, 0, len(env)+1)
	for _, item := range env {
		if !strings.HasPrefix(item, prefix) {
			out = append(out, item)
		}
	}
	return append(out, prefix+value)
}
