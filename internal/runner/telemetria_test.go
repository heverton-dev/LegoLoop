package runner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFalhaDeTelemetriaEhRelatada(t *testing.T) {
	t.Run("destino eh diretorio existente", func(t *testing.T) {
		workdir := t.TempDir()
		badPath := filepath.Join(workdir, "telemetria_bloqueada")
		if err := os.MkdirAll(badPath, 0o755); err != nil {
			t.Fatalf("criar diretorio bloqueio: %v", err)
		}

		d := diamond(t, 5)
		rep, err := Run(context.Background(), d, Options{
			Workdir:          workdir,
			Executor:         &fakeExec{},
			FlightRecordPath: badPath,
		})
		if err != nil {
			t.Fatalf("Run retornou erro inesperado: %v", err)
		}
		if !rep.OK {
			t.Fatalf("esperava execucao OK mesmo com aviso de telemetria, obteve: %+v", rep)
		}
		if len(rep.Warnings) == 0 {
			t.Fatalf("esperava falha de telemetria relatada em Report.Warnings, obteve vazio")
		}
		junto := strings.Join(rep.Warnings, "; ")
		if !strings.Contains(junto, "telemetria") && !strings.Contains(junto, "flight_record") {
			t.Fatalf("aviso nao menciona telemetria/flight_record: %q", junto)
		}
	})

	t.Run("diretorio pai eh arquivo", func(t *testing.T) {
		workdir := t.TempDir()
		blocker := filepath.Join(workdir, "arquivo_bloqueio")
		if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
			t.Fatalf("criar arquivo bloqueio: %v", err)
		}
		badPath := filepath.Join(blocker, "flight_record.json")

		d := diamond(t, 5)
		rep, err := Run(context.Background(), d, Options{
			Workdir:          workdir,
			Executor:         &fakeExec{},
			FlightRecordPath: badPath,
		})
		if err != nil {
			t.Fatalf("Run retornou erro inesperado: %v", err)
		}
		if len(rep.Warnings) == 0 {
			t.Fatalf("esperava falha de mkdir da telemetria relatada em Report.Warnings, obteve vazio")
		}
		junto := strings.Join(rep.Warnings, "; ")
		if !strings.Contains(junto, "telemetria") {
			t.Fatalf("aviso nao menciona telemetria: %q", junto)
		}
	})
}

func TestEventoTelemetria4Gatilhos(t *testing.T) {
	gatilhos := []string{GatilhoExecutorError, GatilhoHTTP429, GatilhoTimeout, GatilhoGateRepeated}
	for _, g := range gatilhos {
		ev, err := NovoEventoTelemetria("N1", "omp", "9router", "code-pro", g, false, "nota-1")
		if err != nil {
			t.Fatalf("gatilho %q deveria ser valido: %v", g, err)
		}
		if ev.NodeID != "N1" || ev.Harness != "omp" || ev.Via != "9router" || ev.Model != "code-pro" || ev.Gatilho != g {
			t.Fatalf("evento inesperado: %+v", ev)
		}
		if ev.Timestamp == "" || len(ev.Notes) != 1 {
			t.Fatalf("timestamp ou notes ausentes: %+v", ev)
		}
	}
	if _, err := NovoEventoTelemetria("N1", "omp", "9router", "code-pro", "desconhecido", false); err == nil {
		t.Fatal("esperava erro para gatilho desconhecido")
	}
}

func TestClassificarGatilho(t *testing.T) {
	casos := []struct {
		nome         string
		err          error
		status       Status
		gateRepetido bool
		esperado     string
	}{
		{"gate repetido", errors.New("falhou"), StatusGateFailed, true, GatilhoGateRepeated},
		{"timeout", context.DeadlineExceeded, StatusTimeout, false, GatilhoTimeout},
		{"http 429", errors.New("status 429 rate limit exceeded"), StatusError, false, GatilhoHTTP429},
		{"executor error", errors.New("exit status 1"), StatusError, false, GatilhoExecutorError},
		{"status error sem err", nil, StatusError, false, GatilhoExecutorError},
		{"sucesso", nil, StatusPassed, false, ""},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if got := ClassificarGatilho(c.err, c.status, c.gateRepetido); got != c.esperado {
				t.Fatalf("esperava %q, obteve %q", c.esperado, got)
			}
		})
	}
}

func TestGravarELerEventosTelemetria(t *testing.T) {
	dir := t.TempDir()
	arq := filepath.Join(dir, "eventos.jsonl")
	ev1, err := NovoEventoTelemetria("N1", "claude", "oficial", "sonnet", GatilhoHTTP429, false, "429")
	if err != nil {
		t.Fatal(err)
	}
	ev2, err := NovoEventoTelemetria("N1", "omp", "9router", "code-pro", "", true, "ok")
	if err != nil {
		t.Fatal(err)
	}
	if err := GravarEventoTelemetria(arq, ev1); err != nil {
		t.Fatal(err)
	}
	if err := GravarEventoTelemetria(arq, ev2); err != nil {
		t.Fatal(err)
	}
	lidos, err := LerEventosTelemetria(arq)
	if err != nil {
		t.Fatal(err)
	}
	if len(lidos) != 2 || lidos[0].Gatilho != GatilhoHTTP429 || !lidos[1].Sucesso {
		t.Fatalf("eventos lidos inesperados: %+v", lidos)
	}
	if err := GravarEventoTelemetria(dir+"/../fora.jsonl", ev1); err == nil {
		t.Fatal("esperava rejeicao de path com traversal")
	}
	if err := GravarEventoTelemetria(" ", ev1); err == nil {
		t.Fatal("esperava rejeicao de path vazio")
	}
	if _, err := LerEventosTelemetria(dir + "/../fora.jsonl"); err == nil {
		t.Fatal("esperava rejeicao de leitura com traversal")
	}
	if _, err := LerEventosTelemetria(filepath.Join(dir, "nao_existe.jsonl")); err == nil {
		t.Fatal("esperava erro para arquivo inexistente")
	}
	invalido := filepath.Join(dir, "invalido.jsonl")
	if err := os.WriteFile(invalido, []byte("\n{invalido\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LerEventosTelemetria(invalido); err == nil {
		t.Fatal("esperava erro ao decodificar JSONL invalido")
	}
}
