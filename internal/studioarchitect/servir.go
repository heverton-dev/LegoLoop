package studioarchitect

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"time"
)

const (
	tentativasSonda = 50
	intervaloSonda  = 100 * time.Millisecond
)

// Servidor sobe o app de dest e devolve a URL base e a função que o encerra.
// Os testes trocam o Servidor por um httptest.Server.
type Servidor func(ctx context.Context, dest string) (string, func(), error)

func (d Deps) servir() Servidor {
	if d.Servir != nil {
		return d.Servir
	}
	return servirReal(d.exec())
}

// servirReal compila ./cmd/server de dest numa pasta temporária, roda o binário em
// porta livre de 127.0.0.1 e o mata em parar. Não usa shell (AC-PROC-002).
func servirReal(ex Executor) Servidor {
	return func(ctx context.Context, dest string) (string, func(), error) {
		tmp, err := os.MkdirTemp("", "studioarchitect-")
		if err != nil {
			return "", nil, err
		}
		bin := filepath.Join(tmp, nomeExe())
		if err := compilarServidor(ctx, ex, dest, bin); err != nil {
			return "", nil, errors.Join(err, os.RemoveAll(tmp))
		}
		url, parar, err := iniciarServidor(ctx, dest, tmp, bin)
		if err != nil {
			return "", nil, errors.Join(err, os.RemoveAll(tmp))
		}
		return url, parar, nil
	}
}

func nomeExe() string {
	nome := "server"
	if runtime.GOOS == "windows" {
		nome += ".exe"
	}
	return nome
}

// compilarServidor roda go build -o bin ./cmd/server em dest.
func compilarServidor(ctx context.Context, ex Executor, dest, bin string) error {
	s, err := ex(ctx, dest, "go", "build", "-o", bin, "./cmd/server")
	if err != nil {
		return fmt.Errorf("go build: %w", err)
	}
	if s.Codigo != 0 {
		return fmt.Errorf("go build falhou (exit %d): %s", s.Codigo, s.Texto)
	}
	return nil
}

// portaLivre pede uma porta livre ao sistema operacional.
func portaLivre() (string, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	defer l.Close()
	return strconv.Itoa(l.Addr().(*net.TCPAddr).Port), nil
}

// iniciarServidor roda bin em dest com PORT e DATA_DIR de teste. A função parar
// mata o processo, espera o fim e apaga tmp.
func iniciarServidor(ctx context.Context, dest, tmp, bin string) (string, func(), error) {
	porta, err := portaLivre()
	if err != nil {
		return "", nil, err
	}
	ctxP, cancel := context.WithCancel(ctx)
	cmd := exec.CommandContext(ctxP, bin)
	cmd.Dir = dest
	cmd.Env = append(os.Environ(), "PORT="+porta, "DATA_DIR="+tmp, "ADMIN_USER=gate", "ADMIN_PASS=gate-"+porta)
	cmd.Stdout, cmd.Stderr = io.Discard, io.Discard
	if err := cmd.Start(); err != nil {
		cancel()
		return "", nil, err
	}
	parar := func() {
		cancel()
		_ = cmd.Wait()
		_ = os.RemoveAll(tmp)
	}
	return "http://127.0.0.1:" + porta, parar, nil
}

// sondarRaiz faz GET base/ sem seguir redirecionamento e devolve o status.
// Tenta de novo enquanto o servidor não aceita conexão.
func sondarRaiz(ctx context.Context, base string, tentativas int, intervalo time.Duration) (int, error) {
	cli := &http.Client{
		Timeout:       3 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	var ultimo error
	for i := 0; i < tentativas; i++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/", nil)
		if err != nil {
			return 0, err
		}
		resp, err := cli.Do(req)
		if err == nil {
			_ = resp.Body.Close()
			return resp.StatusCode, nil
		}
		ultimo = err
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-time.After(intervalo):
		}
	}
	return 0, ultimo
}

// checarRaiz exige GET / com 200 e sem redirecionamento (AC-HTTP-001).
func checarRaiz(ctx context.Context, deps Deps, dest string) Check {
	const id = "http-raiz"
	ctx, cancel := context.WithTimeout(ctx, timeoutComando)
	defer cancel()
	url, parar, err := deps.servir()(ctx, dest)
	if err != nil {
		return checkErro(id, "o app não subiu: "+err.Error())
	}
	defer parar()
	codigo, err := sondarRaiz(ctx, url, tentativasSonda, intervaloSonda)
	switch {
	case err != nil:
		return checkErro(id, "GET / falhou: "+err.Error())
	case codigo != http.StatusOK:
		return checkErro(id, fmt.Sprintf("GET / devolveu %d (esperado 200)", codigo))
	}
	return checkOK(id)
}
