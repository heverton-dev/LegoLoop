package studioarchitect

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestExecutorGoRecusaComandoForaDaLista(t *testing.T) {
	_, err := ExecutorGo(context.Background(), t.TempDir(), "ls", "-la")
	if !errors.Is(err, ErrComandoNegado) {
		t.Fatalf("esperava ErrComandoNegado, obteve %v", err)
	}
}

func TestExecutorGoRodaGoVersion(t *testing.T) {
	s, err := ExecutorGo(context.Background(), t.TempDir(), "go", "version")
	if err != nil {
		t.Fatal(err)
	}
	if s.Codigo != 0 || !strings.Contains(s.Texto, "go version") {
		t.Fatalf("saída inesperada: %+v", s)
	}
}

func TestExecutorGoDevolveCodigoDeSaidaNaoZero(t *testing.T) {
	s, err := ExecutorGo(context.Background(), t.TempDir(), "go", "vet", "./...")
	if err != nil {
		t.Fatalf("exit não zero não é erro de execução: %v", err)
	}
	if s.Codigo == 0 || s.Texto == "" {
		t.Fatalf("esperava código != 0 com texto, obteve %+v", s)
	}
}

func TestExecutorGoRespeitaContextoCancelado(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := ExecutorGo(ctx, t.TempDir(), "go", "version")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("esperava context.Canceled, obteve %v", err)
	}
}

func TestExecutorGoRespeitaPrazoVencido(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Nanosecond)
	defer cancel()
	time.Sleep(time.Millisecond)
	_, err := ExecutorGo(ctx, t.TempDir(), "go", "version")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("esperava DeadlineExceeded, obteve %v", err)
	}
}

func TestExecutorGoComandoAusenteDevolveErro(t *testing.T) {
	s, err := ExecutorGo(context.Background(), t.TempDir(), "govulncheck", "-version")
	if err != nil {
		if !errors.Is(err, exec.ErrNotFound) {
			t.Fatalf("esperava exec.ErrNotFound, obteve %v", err)
		}
		return
	}
	if s.Codigo != 0 {
		t.Fatalf("govulncheck instalado deve sair com 0, obteve %+v", s)
	}
}

func TestCortarLimitaASaidaEmUTF8Valido(t *testing.T) {
	curto := cortar("ok")
	if curto != "ok" {
		t.Fatalf("texto curto não muda, obteve %q", curto)
	}
	longo := cortar(strings.Repeat("é", limiteSaida))
	if !utf8.ValidString(longo) || !strings.HasSuffix(longo, marcaCorte) || len(longo) > limiteSaida+len(marcaCorte) {
		t.Fatalf("corte inválido: %d bytes", len(longo))
	}
}

func TestDepsPadrao(t *testing.T) {
	var d Deps
	if d.exec() == nil {
		t.Fatal("executor padrão ausente")
	}
	if dt := time.Since(d.agora()); dt < 0 || dt > time.Minute {
		t.Fatalf("relógio padrão fora do esperado: %v", dt)
	}
	fixo := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	if got := (Deps{Agora: func() time.Time { return fixo }}).agora(); !got.Equal(fixo) {
		t.Fatalf("relógio injetado ignorado: %v", got)
	}
}
