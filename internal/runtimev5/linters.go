package runtimev5

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
)

var (
	// ErrLinterAusente indica nó agêntico sem linter declarado ou com id fora do cadastro. O nó fica bloqueado.
	ErrLinterAusente = errors.New("runtimev5: nó agêntico sem linter determinístico válido")
	// ErrLinterReprovou indica linter com código de saída diferente de zero, tempo esgotado ou comando ausente. O nó fica bloqueado.
	ErrLinterReprovou = errors.New("runtimev5: linter determinístico reprovou o nó")
)

// ExecutorLinter roda um comando e devolve a saída combinada e o código de saída.
// Erro não nulo significa que o comando não chegou a rodar (ausente) ou estourou o tempo do contexto.
type ExecutorLinter func(ctx context.Context, argv []string) (saida string, codigo int, err error)

// ExecutorReal roda o comando no sistema com exec.CommandContext. Sem stdin (equivale a /dev/null).
func ExecutorReal(ctx context.Context, argv []string) (string, int, error) {
	return rodarComando(ctx, "", argv)
}

// ExecutorEm devolve um executor real que roda o comando na pasta dir e acrescenta extras ao fim dos argumentos.
// Os extras são os argumentos do nó (arquivos que o linter confere). Pasta vazia usa a pasta atual.
func ExecutorEm(dir string, extras []string) ExecutorLinter {
	return func(ctx context.Context, argv []string) (string, int, error) {
		return rodarComando(ctx, dir, append(append([]string{}, argv...), extras...))
	}
}

func rodarComando(ctx context.Context, dir string, argv []string) (string, int, error) {
	if len(argv) == 0 {
		return "", -1, errors.New("comando vazio")
	}
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = dir
	saida, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return string(saida), -1, ctx.Err()
	}
	var sai *exec.ExitError
	if errors.As(err, &sai) {
		return string(saida), sai.ExitCode(), nil
	}
	if err != nil {
		return string(saida), -1, err
	}
	return string(saida), 0, nil
}

// ExecutarLinters roda, em ordem, todos os linters declarados pelo nó agêntico e bloqueia o nó no primeiro que falhar.
// Nó que não é agêntico não roda linter. Cada passo vai para a auditoria (iniciado, aprovado, reprovado).
func ExecutarLinters(ctx context.Context, n v5.Node, aud *Auditoria, run ExecutorLinter) error {
	if n.ExecutionType != execAgentico && n.ContextBudget.LLMTokensBudget == 0 {
		return nil
	}
	if len(n.Linters) == 0 {
		return bloquear(aud, n.ID, "linter", "ausente", fmt.Errorf("%w: %s", ErrLinterAusente, n.ID))
	}
	for _, id := range n.Linters {
		if err := rodarLinter(ctx, n.ID, id, aud, run); err != nil {
			return err
		}
	}
	return nil
}

func rodarLinter(ctx context.Context, noID, id string, aud *Auditoria, run ExecutorLinter) error {
	l, ok := v5.LinterPorID(id)
	if !ok {
		return bloquear(aud, noID, "linter:"+id, "ausente", fmt.Errorf("%w: %s: id %q fora do cadastro", ErrLinterAusente, noID, id))
	}
	if err := aud.Registrar(noID, "linter:"+id, "iniciado"); err != nil {
		return err
	}
	limite, cancela := context.WithTimeout(ctx, time.Duration(l.LimiteSeg)*time.Second)
	defer cancela()
	saida, codigo, err := run(limite, l.Comando)
	switch {
	case err != nil:
		return bloquear(aud, noID, "linter:"+id, "reprovado", fmt.Errorf("%w: %s: %s: %v", ErrLinterReprovou, noID, id, err))
	case codigo != 0:
		return bloquear(aud, noID, "linter:"+id, "reprovado", fmt.Errorf("%w: %s: %s: código %d: %s", ErrLinterReprovou, noID, id, codigo, resumo(saida)))
	}
	return aud.Registrar(noID, "linter:"+id, "aprovado")
}

// bloquear grava o motivo na auditoria e devolve a causa. Se a auditoria falhar, devolve as duas falhas juntas.
func bloquear(aud *Auditoria, noID, evento, status string, causa error) error {
	if err := aud.Registrar(noID, evento, status); err != nil {
		return errors.Join(causa, err)
	}
	return causa
}

// resumo mantém a primeira linha com conteúdo da saída, até 200 bytes, para a mensagem de erro.
// Linhas de título (começam com "===") não dizem o que falhou e são puladas.
func resumo(s string) string {
	linhas := strings.Split(strings.TrimSpace(s), "\n")
	linha := linhas[0]
	for _, l := range linhas {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "===") {
			linha = l
			break
		}
	}
	if len(linha) > 200 {
		linha = linha[:200]
	}
	return linha
}
