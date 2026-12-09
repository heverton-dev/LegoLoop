package studioarchitect

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const (
	// limiteSaida limita o texto guardado de cada comando.
	limiteSaida = 4096
	marcaCorte  = "…[cortado]"
)

// Saida é o resultado de um comando externo.
type Saida struct {
	Codigo int
	Texto  string
}

// Executor roda um comando em dir. O erro cobre só falha de execução, como comando
// ausente ou prazo vencido. Um exit diferente de zero vai em Saida.Codigo.
type Executor func(ctx context.Context, dir, nome string, args ...string) (Saida, error)

// Deps reúne as costuras de teste do motor. Campo nulo usa o padrão real.
type Deps struct {
	Exec   Executor
	Agora  func() time.Time
	Servir Servidor
}

func (d Deps) exec() Executor {
	if d.Exec != nil {
		return d.Exec
	}
	return ExecutorGo
}

func (d Deps) agora() time.Time {
	if d.Agora != nil {
		return d.Agora()
	}
	return time.Now()
}

// ExecutorGo é o Executor real. Aceita go, govulncheck e legoloop web-qa run, usa
// exec.CommandContext (AC-PROC-003), lê stdin do dispositivo nulo e junta stdout e stderr.
func ExecutorGo(ctx context.Context, dir, nome string, args ...string) (Saida, error) {
	if !comandoPermitido(nome, args) {
		return Saida{}, fmt.Errorf("%w: %q", ErrComandoNegado, nome)
	}
	cmd := exec.CommandContext(ctx, nome, args...)
	cmd.Dir = dir
	var buf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	err := cmd.Run()
	texto := buf.String()
	if !(nome == "go" && len(args) > 0 && args[0] == "list") {
		texto = cortar(texto)
	}
	s := Saida{Texto: texto}
	if ctx.Err() != nil {
		return s, ctx.Err()
	}
	var saiu *exec.ExitError
	if errors.As(err, &saiu) {
		s.Codigo = saiu.ExitCode()
		return s, nil
	}
	return s, err
}

// comandoPermitido restringe os executáveis externos ao conjunto auditado do gate.
func comandoPermitido(nome string, args []string) bool {
	if nome == "go" || nome == "govulncheck" {
		return true
	}
	return nome == "legoloop" && len(args) >= 2 && args[0] == "web-qa" && args[1] == "run"
}

// cortar limita o texto a limiteSaida bytes, em UTF-8 válido, e marca o corte.
func cortar(s string) string {
	if len(s) <= limiteSaida {
		return s
	}
	return strings.ToValidUTF8(s[:limiteSaida], "") + marcaCorte
}
