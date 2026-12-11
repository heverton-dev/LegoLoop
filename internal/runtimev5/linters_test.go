package runtimev5

import (
	"bytes"
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
)

func noAgentico(linters ...string) v5.Node {
	return v5.Node{ID: "n01_e01", ExecutionType: execAgentico, ContextBudget: v5.Orcamento{LLMTokensBudget: 3000, MaxInputTokens: 10000}, Linters: linters}
}

// duplo devolve um executor que não abre processo e anota cada chamada.
func duplo(codigo int, err error, chamadas *[][]string, prazos *[]time.Duration) ExecutorLinter {
	return func(ctx context.Context, argv []string) (string, int, error) {
		*chamadas = append(*chamadas, argv)
		if d, ok := ctx.Deadline(); ok && prazos != nil {
			*prazos = append(*prazos, time.Until(d))
		}
		return "linha 1\nlinha 2", codigo, err
	}
}

func TestLintersAprova(t *testing.T) {
	var buf bytes.Buffer
	var chamadas [][]string
	var prazos []time.Duration
	err := ExecutarLinters(context.Background(), noAgentico("taxlinter", "funclen"), NovaAuditoria(&buf, "t"), duplo(0, nil, &chamadas, &prazos))
	if err != nil {
		t.Fatalf("esperava nil, veio %v", err)
	}
	if len(chamadas) != 2 || len(prazos) != 2 {
		t.Fatalf("esperava 2 chamadas com prazo, vieram %d e %d", len(chamadas), len(prazos))
	}
	l, _ := v5.LinterPorID("taxlinter")
	if strings.Join(chamadas[0], " ") != strings.Join(l.Comando, " ") {
		t.Errorf("comando %v, cadastro %v", chamadas[0], l.Comando)
	}
	if prazos[0] <= 0 || prazos[0] > time.Duration(l.LimiteSeg)*time.Second {
		t.Errorf("prazo %v fora do limite de %d s", prazos[0], l.LimiteSeg)
	}
	for _, quer := range []string{`"evento":"linter:taxlinter","node_id":"n01_e01"`, `"status":"iniciado"`, `"status":"aprovado"`} {
		if !strings.Contains(buf.String(), quer) {
			t.Errorf("auditoria sem %s: %s", quer, buf.String())
		}
	}
}

func TestLintersBloqueiaNoPrimeiroErro(t *testing.T) {
	var buf bytes.Buffer
	var chamadas [][]string
	err := ExecutarLinters(context.Background(), noAgentico("taxlinter", "funclen"), NovaAuditoria(&buf, "t"), duplo(1, nil, &chamadas, nil))
	if !errors.Is(err, ErrLinterReprovou) {
		t.Fatalf("esperava ErrLinterReprovou, veio %v", err)
	}
	if len(chamadas) != 1 {
		t.Errorf("o nó devia parar no 1º linter, rodou %d", len(chamadas))
	}
	if !strings.Contains(err.Error(), "código 1: linha 1") || strings.Contains(err.Error(), "linha 2") {
		t.Errorf("mensagem deve trazer só a 1ª linha: %v", err)
	}
	if !strings.Contains(buf.String(), `"status":"reprovado"`) {
		t.Errorf("auditoria sem reprovado: %s", buf.String())
	}
}

func TestLintersComandoAusenteOuTempoEsgotado(t *testing.T) {
	for _, causa := range []error{errors.New("executable file not found"), context.DeadlineExceeded} {
		var chamadas [][]string
		err := ExecutarLinters(context.Background(), noAgentico("taxlinter"), NovaAuditoria(&bytes.Buffer{}, "t"), duplo(-1, causa, &chamadas, nil))
		if !errors.Is(err, ErrLinterReprovou) {
			t.Errorf("causa %v: esperava ErrLinterReprovou, veio %v", causa, err)
		}
	}
}

func TestLintersSemDeclaracaoOuForaDoCadastro(t *testing.T) {
	for nome, n := range map[string]v5.Node{"sem lista": noAgentico(), "id inventado": noAgentico("inventado")} {
		var chamadas [][]string
		err := ExecutarLinters(context.Background(), n, NovaAuditoria(&bytes.Buffer{}, "t"), duplo(0, nil, &chamadas, nil))
		if !errors.Is(err, ErrLinterAusente) {
			t.Errorf("%s: esperava ErrLinterAusente, veio %v", nome, err)
		}
		if len(chamadas) != 0 {
			t.Errorf("%s: nó bloqueado não pode rodar comando", nome)
		}
	}
}

func TestLintersCriterioDoNoAgentico(t *testing.T) {
	casos := map[string]struct {
		no    v5.Node
		querr bool
	}{
		"deterministico sem orcamento": {v5.Node{ID: "n02", ExecutionType: "deterministic"}, false},
		"deterministico com orcamento": {v5.Node{ID: "n02", ExecutionType: "deterministic", ContextBudget: v5.Orcamento{LLMTokensBudget: 1}}, true},
		"agentico sem orcamento":       {v5.Node{ID: "n02", ExecutionType: execAgentico}, true},
	}
	for nome, c := range casos {
		err := ExecutarLinters(context.Background(), c.no, NovaAuditoria(&bytes.Buffer{}, "t"), nil)
		if (err != nil) != c.querr {
			t.Errorf("%s: erro %v, esperava erro=%v", nome, err, c.querr)
		}
	}
}

func TestExecutorReal(t *testing.T) {
	if _, cod, err := ExecutorReal(context.Background(), nil); err == nil || cod != -1 {
		t.Errorf("comando vazio: código %d, erro %v", cod, err)
	}
	if _, cod, err := ExecutorReal(context.Background(), []string{"legoloop-comando-que-nao-existe"}); err == nil || cod != -1 {
		t.Errorf("comando ausente: código %d, erro %v", cod, err)
	}
	for quer, ambiente := range map[int]string{0: "0", 3: "3"} {
		t.Setenv("LEGOLOOP_AJUDANTE_SAIDA", ambiente)
		saida, cod, err := ExecutorReal(context.Background(), []string{os.Args[0], "-test.run=^TestAjudanteLinter$"})
		if err != nil || cod != quer || !strings.Contains(saida, "ajudante") {
			t.Errorf("ajudante %d: código %d, erro %v, saída %q", quer, cod, err, saida)
		}
	}
	ctx, cancela := context.WithCancel(context.Background())
	cancela()
	if _, cod, err := ExecutorReal(ctx, []string{os.Args[0], "-test.run=^TestAjudanteLinter$"}); err == nil || cod != -1 {
		t.Errorf("contexto cancelado: código %d, erro %v", cod, err)
	}
}

// TestAjudanteLinter é o processo filho do TestExecutorReal; fora dele não faz nada.
func TestAjudanteLinter(t *testing.T) {
	saida := os.Getenv("LEGOLOOP_AJUDANTE_SAIDA")
	if saida == "" {
		return
	}
	println("ajudante")
	if saida != "0" {
		os.Exit(3)
	}
}

func TestResumoCorta(t *testing.T) {
	if got := resumo(strings.Repeat("x", 300)); len(got) != 200 {
		t.Errorf("resumo devia cortar em 200 bytes, veio %d", len(got))
	}
}

// TestResumoPulaOTituloDoLinter prova que o resumo traz a violação e não o título da saída.
func TestResumoPulaOTituloDoLinter(t *testing.T) {
	saida := "=== VIOLACOES ===\narq.json:1:14: termo proibido \"fluxo\"\nexit status 1"
	if got, quer := resumo(saida), "arq.json:1:14: termo proibido \"fluxo\""; got != quer {
		t.Errorf("resumo = %q, esperado %q", got, quer)
	}
	if got := resumo("=== so titulo ==="); got != "=== so titulo ===" {
		t.Errorf("sem outra linha, o resumo mantém o título: %q", got)
	}
}
