package progresso

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNovoDeTicketsEValidar(t *testing.T) {
	entradas := []EntradaTicket{
		{ID: "TICK-01.1", EpicID: "E01", Title: "Primeiro", ValidationCmd: "go test ./...", TargetFiles: []string{"a.go"}, SpecCriteria: []string{"AC-1"}},
		{ID: "TICK-01.2", EpicID: "E01", Title: "Segundo", ValidationCmd: "go vet ./...", TargetFiles: []string{"b.go"}, SpecCriteria: []string{"AC-2"}},
	}
	p := NovoDeTickets("I04", "docs/plans/PLAN.md", entradas, "2026-11-22T11:00:00Z")
	if err := p.Validar(); err != nil {
		t.Fatalf("progresso valido recusado: %v", err)
	}
	if p.Resumo.Total != 2 || p.Resumo.Pendentes != 2 || p.Resumo.Aprovados != 0 {
		t.Fatalf("resumo incorreto: %+v", p.Resumo)
	}
	invalido := p
	invalido.Schema = "outro"
	if err := invalido.Validar(); err == nil {
		t.Fatal("esperado erro para schema invalido")
	}
}

func TestIniciarEValidarPromoveApenasComExitZero(t *testing.T) {
	p := NovoDeTickets("I04", "PLAN.md", []EntradaTicket{
		{ID: "TICK-01.1", EpicID: "E01", Title: "Teste", ValidationCmd: "go test ./a"},
		{ID: "TICK-01.2", EpicID: "E01", Title: "Falha", ValidationCmd: "go test ./b"},
	}, "2026-11-22T11:00:00Z")

	if err := Iniciar(&p, "TICK-01.1", "worker-1", "iniciando TDD", "2026-11-22T11:01:00Z"); err != nil {
		t.Fatalf("Iniciar falhou: %v", err)
	}
	if p.Tickets[0].Estado != EstadoEmAndamento || p.Resumo.EmAndamento != 1 {
		t.Fatalf("estado esperado IN_PROGRESS, obtido %+v", p.Tickets[0])
	}

	okExec := func(_ context.Context, _, _ string) (int, string, error) {
		return 0, "ok legoloop/a 0.1s", nil
	}
	passou, err := ValidarTicket(context.Background(), &p, "TICK-01.1", ".", "2026-11-22T11:02:00Z", okExec)
	if err != nil || !passou {
		t.Fatalf("esperado PASSED, obtido passou=%v err=%v", passou, err)
	}
	if p.Tickets[0].Estado != EstadoAprovado || p.Tickets[0].ExitCode != 0 || p.Resumo.Aprovados != 1 {
		t.Fatalf("ticket nao promovido para PASSED: %+v", p.Tickets[0])
	}

	failExec := func(_ context.Context, _, _ string) (int, string, error) {
		return 2, "FAIL legoloop/b", nil
	}
	passou, err = ValidarTicket(context.Background(), &p, "TICK-01.2", ".", "2026-11-22T11:03:00Z", failExec)
	if err != nil || passou {
		t.Fatalf("esperado FAILED, obtido passou=%v err=%v", passou, err)
	}
	if p.Tickets[1].Estado != EstadoReprovado || p.Tickets[1].ExitCode != 2 || p.Resumo.Reprovados != 1 {
		t.Fatalf("ticket deveria ficar FAILED: %+v", p.Tickets[1])
	}
}

func TestSalvarCarregarERenderizarMarkdown(t *testing.T) {
	dir := t.TempDir()
	arqJSON := filepath.Join(dir, "PROGRESSO.json")
	arqMD := filepath.Join(dir, "PROGRESSO.md")
	p := NovoDeTickets("I04", "PLAN.md", []EntradaTicket{
		{ID: "TICK-01.1", EpicID: "E01", Title: "Em curso", ValidationCmd: "go test ./..."},
	}, "2026-11-22T11:00:00Z")
	_ = Iniciar(&p, "TICK-01.1", "worker-a", "editando teste", "2026-11-22T11:05:00Z")

	if err := Salvar(arqJSON, arqMD, p); err != nil {
		t.Fatalf("Salvar falhou: %v", err)
	}
	carregado, err := Carregar(arqJSON)
	if err != nil {
		t.Fatalf("Carregar falhou: %v", err)
	}
	if carregado.Tickets[0].Responsavel != "worker-a" {
		t.Fatalf("responsavel perdido: %+v", carregado.Tickets[0])
	}
	mdBytes, err := os.ReadFile(arqMD)
	if err != nil {
		t.Fatalf("ler MD falhou: %v", err)
	}
	md := string(mdBytes)
	for _, trecho := range []string{"# Progresso Vivo: I04", "TICK-01.1", "worker-a", "editando teste"} {
		if !strings.Contains(md, trecho) {
			t.Fatalf("Markdown sem trecho %q:\n%s", trecho, md)
		}
	}
}

func TestTemplateProgressoJSONValida(t *testing.T) {
	caminho := filepath.Join("..", "..", "docs", "templates", "TEMPLATE_PROGRESSO.json")
	p, err := Carregar(caminho)
	if err != nil {
		t.Fatalf("template JSON invalido: %v", err)
	}
	if err := p.Validar(); err != nil {
		t.Fatalf("template nao passa em Validar: %v", err)
	}
}

func TestEstadoNoEReconciliarEstados(t *testing.T) {
	p := NovoDeTickets("EV", "PLAN.md", []EntradaTicket{
		{ID: "TICK-EV-01.1", EpicID: "E01", Title: "Um", ValidationCmd: "go test ./..."},
		{ID: "TICK-EV-01.2", EpicID: "E01", Title: "Dois", ValidationCmd: "go vet ./..."},
		{ID: "TICK-EV-01.3", EpicID: "E01", Title: "Tres", ValidationCmd: "go test ./..."},
	}, "2026-12-02T10:00:00Z")
	_ = Iniciar(&p, "TICK-EV-01.1", "worker-1", "rodando", "2026-12-02T10:01:00Z")
	p.Tickets[1].Estado = EstadoAprovado
	p.Tickets[1].ExitCode = 0
	p.Tickets[2].Estado = EstadoBloqueado
	p.RecalcularResumo()

	st, err := EstadoNo(p, "TICK-01.1")
	if err != nil || st != EstadoEmAndamento {
		t.Fatalf("esperado IN_PROGRESS para TICK-01.1, obtido %q err=%v", st, err)
	}
	if _, err := EstadoNo(p, "TICK-99.9"); err == nil {
		t.Fatal("esperado erro para ticket inexistente")
	}

	entrada := []NoEstado{
		{ID: "TICK-01.1", Status: EstadoPendente},
		{ID: "TICK-01.2", Status: EstadoPendente},
		{ID: "TICK-01.3", Status: EstadoPendente},
	}
	reconciliados, err := ReconciliarEstados(p, entrada)
	if err != nil {
		t.Fatalf("ReconciliarEstados falhou: %v", err)
	}
	esperados := []string{EstadoEmAndamento, EstadoAprovado, EstadoBloqueado}
	for i, want := range esperados {
		if reconciliados[i].Status != want {
			t.Fatalf("no %s: esperado %s, obtido %s", reconciliados[i].ID, want, reconciliados[i].Status)
		}
	}

	if _, err := ReconciliarEstados(p, []NoEstado{{ID: "TICK-99.9", Status: EstadoPendente}}); err == nil {
		t.Fatal("esperado erro ao reconciliar no inexistente")
	}
}

func TestObservadorEstadoEReconciliar(t *testing.T) {
	arq := arquivoDeTeste(t, entradasDeTeste(2, "verifica"))
	o := NovoObservador(context.Background(), arq, ".", "runner")
	o.exec = execFixo(0)
	o.NoInicio("TICK-01.1")

	st, err := o.Estado("TICK-01.1")
	if err != nil || st != EstadoEmAndamento {
		t.Fatalf("esperado IN_PROGRESS, obtido %q err=%v", st, err)
	}
	o.NoFim("TICK-01.1", true, 0, "")
	recs, err := o.Reconciliar([]NoEstado{{ID: "TICK-01.1", Status: EstadoPendente}, {ID: "TICK-01.2", Status: EstadoPendente}})
	if err != nil {
		t.Fatalf("Observador.Reconciliar falhou: %v", err)
	}
	if recs[0].Status != EstadoAprovado || recs[1].Status != EstadoPendente {
		t.Fatalf("reconciliacao inesperada: %+v", recs)
	}
}

func TestCoberturaProgressoErrosECaminho(t *testing.T) {
	dir := t.TempDir()
	// CaminhoDoDAG
	if got, err := CaminhoDoDAG(dir, ""); err != nil || got != "" {
		t.Fatalf("esperado vazio sem erro, got=%q err=%v", got, err)
	}
	if _, err := CaminhoDoDAG(dir, "../fora.json"); err == nil {
		t.Fatal("esperado erro para escape da jaula")
	}
	okPath, err := CaminhoDoDAG(dir, "docs/progress/x/progresso.json")
	if err != nil || !strings.HasSuffix(okPath, "progresso.json") {
		t.Fatalf("CaminhoDoDAG falhou: %q err=%v", okPath, err)
	}

	// CarregarEntradasTickets
	tkArq := filepath.Join(dir, "tickets.json")
	_ = os.WriteFile(tkArq, []byte(`[{"id":"T1","title":"t","epic_id":"E1","initiative_id":"EV","validation_cmd":"go version"}]`), 0o644)
	if lista, err := CarregarEntradasTickets(tkArq); err != nil || len(lista) != 1 {
		t.Fatalf("CarregarEntradasTickets falhou: %v", err)
	}
	if _, err := CarregarEntradasTickets(filepath.Join(dir, "ausente.json")); err == nil {
		t.Fatal("esperado erro para tickets ausente")
	}
	badTk := filepath.Join(dir, "bad.json")
	_ = os.WriteFile(badTk, []byte(`{`), 0o644)
	if _, err := CarregarEntradasTickets(badTk); err == nil {
		t.Fatal("esperado erro para JSON invalido")
	}

	// NovoDeTickets com iniciativa vazia herda da entrada e Validar cobre erros
	p := NovoDeTickets("", "PLAN.md", []EntradaTicket{{ID: "T1", InitiativeID: "EV", ValidationCmd: "go version"}}, "2026-12-02T10:00:00Z")
	if p.Iniciativa != "EV" {
		t.Fatalf("esperado EV, obtido %q", p.Iniciativa)
	}
	pSemInic := p
	pSemInic.Iniciativa = ""
	if err := pSemInic.Validar(); err == nil {
		t.Fatal("esperado erro para iniciativa vazia")
	}
	pSemID := p
	pSemID.Tickets = []ItemTicket{{ID: "", Estado: EstadoPendente}}
	if err := pSemID.Validar(); err == nil {
		t.Fatal("esperado erro para ticket sem id")
	}
	pDup := p
	pDup.Tickets = []ItemTicket{{ID: "T1", Estado: EstadoPendente}, {ID: "T1", Estado: EstadoPendente}}
	if err := pDup.Validar(); err == nil {
		t.Fatal("esperado erro para ticket duplicado")
	}
	pEst := p
	pEst.Tickets = []ItemTicket{{ID: "T1", Estado: "DESCONHECIDO"}}
	if err := pEst.Validar(); err == nil {
		t.Fatal("esperado erro para estado invalido")
	}
	if _, err := EstadoNo(pEst, "T1"); err == nil {
		t.Fatal("esperado erro em EstadoNo para estado invalido")
	}

	// CaminhoEspelhoMD sem .json e Salvar sem MD
	if got := CaminhoEspelhoMD("prog.txt"); got != "prog.txt.md" {
		t.Fatalf("esperado prog.txt.md, obtido %q", got)
	}
	arqOut := filepath.Join(dir, "out.json")
	if err := Salvar(arqOut, "", p); err != nil {
		t.Fatalf("Salvar sem MD falhou: %v", err)
	}
	if err := Salvar(arqOut, "", pEst); err == nil {
		t.Fatal("Salvar devia falhar com progresso invalido")
	}
	if _, err := Carregar(filepath.Join(dir, "naoexiste.json")); err == nil {
		t.Fatal("Carregar devia falhar para ausente")
	}
	_ = os.WriteFile(badTk, []byte(`{`), 0o644)
	if _, err := Carregar(badTk); err == nil {
		t.Fatal("Carregar devia falhar para JSON invalido")
	}
}

func TestValidarTicketErrosEExecutorPadrao(t *testing.T) {
	p := NovoDeTickets("EV", "PLAN.md", []EntradaTicket{
		{ID: "T1", ValidationCmd: "go version"},
		{ID: "T2", ValidationCmd: ""},
	}, "2026-12-02T10:00:00Z")

	if err := Iniciar(&p, "INEXISTENTE", "w", "n", "2026-12-02T10:00:00Z"); err == nil {
		t.Fatal("Iniciar devia falhar para inexistente")
	}
	if _, err := ValidarTicket(context.Background(), &p, "INEXISTENTE", ".", "2026-12-02T10:00:00Z", nil); err == nil {
		t.Fatal("ValidarTicket devia falhar para inexistente")
	}
	if _, err := ValidarTicket(context.Background(), &p, "T2", ".", "2026-12-02T10:00:00Z", nil); err == nil {
		t.Fatal("ValidarTicket devia falhar para comando vazio")
	}
	errExec := func(context.Context, string, string) (int, string, error) {
		return 1, "", errors.New("falha de execucao")
	}
	if ok, err := ValidarTicket(context.Background(), &p, "T1", ".", "2026-12-02T10:00:00Z", errExec); err == nil || ok {
		t.Fatalf("esperado erro de execucao, ok=%v err=%v", ok, err)
	}
	if ok, err := ValidarTicket(context.Background(), &p, "T1", ".", "2026-12-02T10:00:00Z", nil); err != nil || !ok {
		t.Fatalf("ExecutorPadrao com go version falhou: ok=%v err=%v", ok, err)
	}
	if code, _, _ := ExecutorPadrao(context.Background(), ".", "exit 2"); code == 0 {
		t.Fatal("esperado exit code != 0 para exit 2")
	}
	if got := resumirSaida(strings.Repeat("a", 250)); len(got) != 220 {
		t.Fatalf("esperado resumo truncado em 220, obtido %d", len(got))
	}

	// Verificar schema invalido e ticket duplicado
	pInv := p
	pInv.Schema = "invalido"
	pInv.Tickets = append(pInv.Tickets, pInv.Tickets[0])
	if a := Verificar(pInv, OpcoesVerificar{}); len(a) == 0 {
		t.Fatal("esperado achados para schema invalido e duplicado")
	}

	// Observador com erro de leitura em NoFim e erro em exec
	oAus := NovoObservador(context.Background(), filepath.Join(t.TempDir(), "ausente.json"), ".", "runner")
	oAus.NoFim("T1", true, 0, "")
	if len(oAus.Erros()) == 0 {
		t.Fatal("esperado erro registrado em NoFim com arquivo ausente")
	}
	if code, _ := (&Observador{ctx: context.Background(), dir: ".", exec: errExec}).executar("go version"); code != 1 {
		t.Fatalf("esperado code 1 em executar com erro, obtido %d", code)
	}
}
