package commit

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

// Opcoes encapsula as opções de execução do commit automático.
type Opcoes struct {
	Mensagem string
	DryRun   bool
	NoPush   bool
	Verbose  bool
	// NoInstalar pula o rebuild e a troca do binário do PATH.
	NoInstalar bool
	// NoCofre pula a sincronização das skills do repositório com o Cofre (~/.aidd/canonical).
	NoCofre bool
	// Cofre troca a pasta do Cofre (vazio = ~/.aidd/canonical; usado em testes).
	Cofre string
	// Instalacao troca o rebuild e a instalação reais (nil = real; usado em testes).
	Instalacao *Instalacao
	// NoGate pula o gate do publisher que roda antes do push.
	NoGate bool
	// Gate troca a auditoria real (nil = clean_publish_gate.py audit; usado em testes).
	Gate FuncaoGate
}

// errPush marca falha de push: o commit existe, então o rebuild ainda roda.
type errPush struct{ err error }

func (e errPush) Error() string { return e.err.Error() }

// Executar roda o ciclo determinístico: commit, push, rebuild e troca do binário do PATH.
// Sem alterações, o rebuild roda do mesmo jeito: o binário velho é o problema que ele resolve.
func Executar(ctx context.Context, stdout, stderr io.Writer, opt Opcoes) error {
	if err := checarRepoGit(ctx); err != nil {
		return err
	}
	errCommit := commitarEEnviar(ctx, stdout, opt)
	var falhaPush errPush
	var falhaGate errGate
	if errCommit != nil && !errors.As(errCommit, &falhaPush) && !errors.As(errCommit, &falhaGate) {
		return errCommit
	}
	errs := []error{errCommit}
	if opt.DryRun {
		if !opt.NoInstalar {
			fmt.Fprintln(stdout, "[dry-run] rebuild e instalação do binário previstos")
		}
	} else if !opt.NoInstalar {
		errs = append(errs, instalarBinario(ctx, stdout, opt))
	}
	if !opt.NoCofre {
		errs = append(errs, sincronizarCofreDoRepo(ctx, stdout, opt))
	}
	return errors.Join(errs...)
}

func instalarBinario(ctx context.Context, stdout io.Writer, opt Opcoes) error {
	inst := opt.Instalacao
	if inst == nil {
		raiz, err := raizDoRepo(ctx)
		if err != nil {
			return err
		}
		inst = &Instalacao{Raiz: raiz}
	}
	return inst.Executar(ctx, stdout)
}

func commitarEEnviar(ctx context.Context, stdout io.Writer, opt Opcoes) error {
	staged, err := listarMudancas(ctx, opt.DryRun)
	if err != nil {
		return err
	}
	if len(staged) == 0 {
		fmt.Fprintln(stdout, "Nenhuma alteração pendente para commit.")
		return nil
	}
	msg := opt.Mensagem
	if msg == "" {
		msg = gerarMensagemFallback(staged)
	}
	if opt.DryRun {
		fmt.Fprintf(stdout, "[dry-run] Commit previsto (%d arquivos): %s\n", len(staged), msg)
		return nil
	}
	if err := rodarCommit(ctx, msg); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Commit realizado com sucesso: %s\n", msg)
	if opt.NoPush {
		return nil
	}
	if !opt.NoGate {
		raiz, err := raizDoRepo(ctx)
		if err != nil {
			return errGate{err: err}
		}
		if err := rodarGate(ctx, stdout, raiz, opt.Gate); err != nil {
			return err
		}
	}
	if err := rodarPush(ctx, stdout); err != nil {
		return errPush{err: err}
	}
	return nil
}

// listarMudancas devolve o que entraria no commit. No dry-run, só lê o status e não toca no índice.
func listarMudancas(ctx context.Context, dryRun bool) ([]string, error) {
	if !dryRun {
		if err := prepararStage(ctx); err != nil {
			return nil, err
		}
		return obterArquivosStaged(ctx)
	}
	out, err := exec.CommandContext(ctx, "git", "status", "--porcelain").CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("falha ao ler o status: %s", strings.TrimSpace(string(out)))
	}
	var arquivos []string
	for _, l := range strings.Split(string(out), "\n") {
		if strings.TrimSpace(l) != "" {
			arquivos = append(arquivos, l)
		}
	}
	return arquivos, nil
}

func checarRepoGit(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--is-inside-work-tree")
	if out, err := cmd.CombinedOutput(); err != nil || strings.TrimSpace(string(out)) != "true" {
		return errors.New("diretório atual não é um repositório git válido")
	}
	return nil
}

func prepararStage(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, "git", "add", "-A")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("falha ao adicionar arquivos ao stage: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

func obterArquivosStaged(ctx context.Context) ([]string, error) {
	cmd := exec.CommandContext(ctx, "git", "diff", "--cached", "--name-status")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("falha ao verificar arquivos em stage: %s", strings.TrimSpace(string(out)))
	}
	linhas := strings.Split(strings.TrimSpace(string(out)), "\n")
	var arquivos []string
	for _, l := range linhas {
		if strings.TrimSpace(l) != "" {
			arquivos = append(arquivos, l)
		}
	}
	return arquivos, nil
}

func gerarMensagemFallback(staged []string) string {
	if len(staged) == 1 {
		partes := strings.Fields(staged[0])
		if len(partes) >= 2 {
			return fmt.Sprintf("chore: atualizar %s", partes[1])
		}
	}
	return fmt.Sprintf("chore: sincronizar %d arquivos do repositório", len(staged))
}

func rodarCommit(ctx context.Context, msg string) error {
	cmd := exec.CommandContext(ctx, "git", "commit", "-m", msg)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("falha no git commit: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

func rodarPush(ctx context.Context, stdout io.Writer) error {
	cmdBranch := exec.CommandContext(ctx, "git", "rev-parse", "--abbrev-ref", "HEAD")
	outBranch, err := cmdBranch.CombinedOutput()
	if err != nil {
		return fmt.Errorf("falha ao detectar branch atual: %s", strings.TrimSpace(string(outBranch)))
	}
	branch := strings.TrimSpace(string(outBranch))
	cmdPush := exec.CommandContext(ctx, "git", "push", "origin", branch)
	if outPush, err := cmdPush.CombinedOutput(); err != nil {
		cmdSetUpstream := exec.CommandContext(ctx, "git", "push", "--set-upstream", "origin", branch)
		if outUp, errUp := cmdSetUpstream.CombinedOutput(); errUp != nil {
			return fmt.Errorf("falha no git push: %s", strings.TrimSpace(string(outPush))+"\n"+strings.TrimSpace(string(outUp)))
		}
	}
	fmt.Fprintf(stdout, "Push concluído para origin/%s\n", branch)
	return nil
}
