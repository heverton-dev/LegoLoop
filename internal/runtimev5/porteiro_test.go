package runtimev5_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
	"github.com/heverton-dev/LegoLoop/internal/runtimev5"
)

var relogioBase = time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)

func noAgentico(id string, onda int, deps ...string) v5.Node {
	return v5.Node{ID: id, Wave: onda, DependsOn: deps, ExecutionType: "agentic_cluster", Linters: []string{"taxlinter"}}
}

func linterCodigo(codigo int) runtimev5.ExecutorLinter {
	return func(context.Context, []string) (string, int, error) { return "saida", codigo, nil }
}

func novoPorteiro(t *testing.T, nos []v5.Node, run runtimev5.ExecutorLinter) *runtimev5.Porteiro {
	t.Helper()
	return &runtimev5.Porteiro{
		Dir: t.TempDir(), RunID: "r1", Doc: v5.Document{DagID: "t", Version: "5.4.0", Nodes: nos},
		Agora: func() time.Time { return relogioBase }, Aud: runtimev5.NovaAuditoria(io.Discard, "t"), Linter: run,
	}
}

func cadeiaABC() []v5.Node {
	return []v5.Node{noAgentico("a", 0), noAgentico("b", 1, "a"), noAgentico("c", 2, "b")}
}

func proximos(t *testing.T, p *runtimev5.Porteiro) []string {
	t.Helper()
	ids, err := p.Proximos()
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

func abrirEConcluir(t *testing.T, p *runtimev5.Porteiro, id string) {
	t.Helper()
	if err := p.Abrir(id); err != nil {
		t.Fatalf("abrir %s: %v", id, err)
	}
	if err := p.Concluir(context.Background(), id); err != nil {
		t.Fatalf("concluir %s: %v", id, err)
	}
}

// TestPorteiroCadeiaCompleta prova AC-1: o estado persiste e os próximos nós seguem a cadeia.
func TestPorteiroCadeiaCompleta(t *testing.T) {
	p := novoPorteiro(t, cadeiaABC(), linterCodigo(0))
	if _, err := p.Proximos(); !errors.Is(err, runtimev5.ErrExecucaoAusente) {
		t.Fatalf("antes de iniciar esperava ErrExecucaoAusente, veio %v", err)
	}
	if err := p.Iniciar(); err != nil {
		t.Fatal(err)
	}
	for _, esperado := range []string{"a", "b", "c"} {
		if ids := proximos(t, p); len(ids) != 1 || ids[0] != esperado {
			t.Fatalf("próximos %v, esperado [%s]", ids, esperado)
		}
		abrirEConcluir(t, p, esperado)
	}
	if ids := proximos(t, p); len(ids) != 0 {
		t.Fatalf("depois de tudo concluído não sobra nó: %v", ids)
	}
	e, err := p.Status()
	if err != nil || e.Nos["c"].Estado != runtimev5.NoConcluido {
		t.Fatalf("estado final %+v, erro %v", e, err)
	}
}

// TestPorteiroIniciarNaoZeraEstado prova que retomar não apaga o que já foi feito.
func TestPorteiroIniciarNaoZeraEstado(t *testing.T) {
	p := novoPorteiro(t, cadeiaABC(), linterCodigo(0))
	if err := p.Iniciar(); err != nil {
		t.Fatal(err)
	}
	abrirEConcluir(t, p, "a")
	if err := p.Iniciar(); err != nil {
		t.Fatal(err)
	}
	if e, _ := p.Status(); e.Nos["a"].Estado != runtimev5.NoConcluido {
		t.Fatalf("iniciar de novo zerou o estado: %+v", e)
	}
}

// TestPorteiroRunInvalido prova que o run_id não escapa da pasta de estado.
func TestPorteiroRunInvalido(t *testing.T) {
	p := novoPorteiro(t, cadeiaABC(), linterCodigo(0))
	p.RunID = "../fora"
	if err := p.Iniciar(); !errors.Is(err, runtimev5.ErrRunInvalido) {
		t.Fatalf("esperava ErrRunInvalido, veio %v", err)
	}
}

// TestPorteiroAbrirRecusaDependenciaENoDesconhecido prova AC-2 para dependência e nó inexistente.
func TestPorteiroAbrirRecusaDependenciaENoDesconhecido(t *testing.T) {
	p := novoPorteiro(t, cadeiaABC(), linterCodigo(0))
	if err := p.Iniciar(); err != nil {
		t.Fatal(err)
	}
	if err := p.Abrir("b"); !errors.Is(err, runtimev5.ErrDependenciaAberta) {
		t.Fatalf("esperava ErrDependenciaAberta, veio %v", err)
	}
	if err := p.Abrir("zz"); !errors.Is(err, runtimev5.ErrNoDesconhecido) {
		t.Fatalf("esperava ErrNoDesconhecido, veio %v", err)
	}
}

// TestPorteiroEstadosInvalidos prova que só nó aberto conclui e que nó concluído não reabre.
func TestPorteiroEstadosInvalidos(t *testing.T) {
	p := novoPorteiro(t, cadeiaABC(), linterCodigo(0))
	if err := p.Iniciar(); err != nil {
		t.Fatal(err)
	}
	if err := p.Concluir(context.Background(), "a"); !errors.Is(err, runtimev5.ErrEstadoInvalido) {
		t.Fatalf("concluir sem abrir: esperava ErrEstadoInvalido, veio %v", err)
	}
	if err := p.Abrir("a"); err != nil {
		t.Fatal(err)
	}
	if err := p.Abrir("a"); !errors.Is(err, runtimev5.ErrEstadoInvalido) {
		t.Fatalf("abrir duas vezes: esperava ErrEstadoInvalido, veio %v", err)
	}
	if err := p.Concluir(context.Background(), "a"); err != nil {
		t.Fatal(err)
	}
	if err := p.Abrir("a"); !errors.Is(err, runtimev5.ErrNoJaConcluido) {
		t.Fatalf("esperava ErrNoJaConcluido, veio %v", err)
	}
}

// TestPorteiroLinterReprovadoBloqueia prova AC-3: linter reprovado bloqueia o nó e o seguinte não abre.
func TestPorteiroLinterReprovadoBloqueia(t *testing.T) {
	p := novoPorteiro(t, cadeiaABC(), linterCodigo(1))
	if err := p.Iniciar(); err != nil {
		t.Fatal(err)
	}
	if err := p.Abrir("a"); err != nil {
		t.Fatal(err)
	}
	if err := p.Concluir(context.Background(), "a"); !errors.Is(err, runtimev5.ErrLinterReprovou) {
		t.Fatalf("esperava ErrLinterReprovou, veio %v", err)
	}
	if e, _ := p.Status(); e.Nos["a"].Estado != runtimev5.NoBloqueado {
		t.Fatalf("nó a devia estar bloqueado: %+v", e)
	}
	if err := p.Abrir("b"); !errors.Is(err, runtimev5.ErrDependenciaAberta) {
		t.Fatalf("b não pode abrir com a bloqueado, veio %v", err)
	}
	if ids := proximos(t, p); len(ids) != 1 || ids[0] != "a" {
		t.Fatalf("o nó bloqueado volta à lista de próximos: %v", ids)
	}
}

// TestPorteiroDisjuntorAbreEFecha prova que falhas seguidas abrem o disjuntor entre pedidos e que a janela o fecha.
func TestPorteiroDisjuntorAbreEFecha(t *testing.T) {
	p := novoPorteiro(t, cadeiaABC(), linterCodigo(1))
	if err := p.Iniciar(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if err := p.Abrir("a"); err != nil {
			t.Fatalf("abrir %d: %v", i, err)
		}
		if err := p.Concluir(context.Background(), "a"); !errors.Is(err, runtimev5.ErrLinterReprovou) {
			t.Fatalf("concluir %d: %v", i, err)
		}
	}
	if err := p.Abrir("a"); !errors.Is(err, runtimev5.ErrDisjuntorAberto) {
		t.Fatalf("depois de 3 falhas esperava ErrDisjuntorAberto, veio %v", err)
	}
	p.Agora = func() time.Time { return relogioBase.Add(61 * time.Second) }
	if err := p.Abrir("a"); err != nil {
		t.Fatalf("passada a janela o nó devia abrir: %v", err)
	}
}

// TestPorteiroNoFixadoExigeAprovacao prova AC-2 para nó hash_pinned.
func TestPorteiroNoFixadoExigeAprovacao(t *testing.T) {
	fixado := noAgentico("a", 0)
	fixado.HashPinned = true
	p := novoPorteiro(t, []v5.Node{fixado}, linterCodigo(0))
	if err := p.Iniciar(); err != nil {
		t.Fatal(err)
	}
	if err := p.Abrir("a"); !errors.Is(err, runtimev5.ErrSemAprovacao) {
		t.Fatalf("esperava ErrSemAprovacao, veio %v", err)
	}
	if err := runtimev5.Aprovar(p.Dir, fixado); err != nil {
		t.Fatal(err)
	}
	abrirEConcluir(t, p, "a")
}

// TestPorteiroChaveRepetida prova que o mesmo nó da mesma execução não conclui duas vezes, nem com o estado apagado.
func TestPorteiroChaveRepetida(t *testing.T) {
	p := novoPorteiro(t, cadeiaABC(), linterCodigo(0))
	if err := p.Iniciar(); err != nil {
		t.Fatal(err)
	}
	abrirEConcluir(t, p, "a")
	if err := os.Remove(filepath.Join(p.Dir, ".legoloop", "execucao-r1.json")); err != nil {
		t.Fatal(err)
	}
	if err := p.Iniciar(); err != nil {
		t.Fatal(err)
	}
	if err := p.Abrir("a"); err != nil {
		t.Fatal(err)
	}
	if err := p.Concluir(context.Background(), "a"); !errors.Is(err, runtimev5.ErrChaveRepetida) {
		t.Fatalf("esperava ErrChaveRepetida, veio %v", err)
	}
}

// TestExecucaoParalela prova AC-4: 20 pedidos de abrir ao mesmo tempo não perdem nenhuma atualização.
func TestExecucaoParalela(t *testing.T) {
	var nos []v5.Node
	for i := 0; i < 20; i++ {
		nos = append(nos, noAgentico(fmt.Sprintf("n%02d", i), 0))
	}
	p := novoPorteiro(t, nos, linterCodigo(0))
	if err := p.Iniciar(); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for _, n := range nos {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := p.Abrir(n.ID); err != nil {
				t.Errorf("abrir %s: %v", n.ID, err)
			}
		}()
	}
	wg.Wait()
	e, err := p.Status()
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range nos {
		if e.Nos[n.ID].Estado != runtimev5.NoAberto {
			t.Fatalf("%s perdeu a atualização: %+v", n.ID, e.Nos[n.ID])
		}
	}
}

// TestPorteiroGravaOMotivoDoBloqueio prova AC-3: o bloqueio grava o motivo, o status o mostra e a reabertura o limpa.
func TestPorteiroGravaOMotivoDoBloqueio(t *testing.T) {
	codigo := 1
	run := func(context.Context, []string) (string, int, error) {
		return "linha um do erro\nlinha dois", codigo, nil
	}
	p := novoPorteiro(t, cadeiaABC(), run)
	if err := p.Iniciar(); err != nil {
		t.Fatal(err)
	}
	if err := p.Abrir("a"); err != nil {
		t.Fatal(err)
	}
	if err := p.Concluir(context.Background(), "a"); !errors.Is(err, runtimev5.ErrLinterReprovou) {
		t.Fatalf("esperava ErrLinterReprovou, veio %v", err)
	}
	e, err := p.Status()
	if err != nil {
		t.Fatal(err)
	}
	if m := e.Nos["a"].Motivo; !strings.Contains(m, "linha um do erro") || strings.Contains(m, "linha dois") {
		t.Fatalf("o motivo devia trazer só a primeira linha do erro: %q", m)
	}
	if err := p.Abrir("a"); err != nil {
		t.Fatal(err)
	}
	if e, _ := p.Status(); e.Nos["a"].Motivo != "" {
		t.Fatalf("reabrir devia limpar o motivo: %q", e.Nos["a"].Motivo)
	}
	codigo = 0
	if err := p.Concluir(context.Background(), "a"); err != nil {
		t.Fatal(err)
	}
	if e, _ := p.Status(); e.Nos["a"].Estado != runtimev5.NoConcluido || e.Nos["a"].Motivo != "" {
		t.Fatalf("nó concluído sem motivo: %+v", e.Nos["a"])
	}
}
