package graduacao

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestPedirGraduarNasTresVias_AC_E02_1(t *testing.T) {
	origens := []Origem{OrigemCLI, OrigemAgente, OrigemStudio}
	for _, orig := range origens {
		dir := filepath.Join(t.TempDir(), "proc-"+string(orig))
		est, err := Pedir(context.Background(), dir, "sg-comum", AcaoGraduar, orig)
		if err != nil {
			t.Fatalf("origem %s falhou: %v", orig, err)
		}
		if est.Modo != ModoMecanico || est.Consecutivas != 0 {
			t.Fatalf("origem %s estado inesperado: %+v", orig, est)
		}
		reg, existe, err := CarregarRegistro(nil, dir)
		if err != nil || !existe || len(reg.Recibos) != 1 {
			t.Fatalf("registro inesperado para origem %s: existe=%v len=%d err=%v", orig, existe, len(reg.Recibos), err)
		}
		ult := reg.Recibos[0]
		if ult.Evento != EventoGraduou || ult.Origem != string(orig) || ult.Motivo != MotivoPedido {
			t.Fatalf("recibo inesperado: %+v", ult)
		}
	}
}

func TestPedirReverterZeraContador_AC_E02_4(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "proc-rev-pedido")
	graduarAteSete(t, dir, "sg-01", "A")
	est, err := Pedir(context.Background(), dir, "sg-01", AcaoReverter, OrigemStudio)
	if err != nil {
		t.Fatalf("Pedir reverter falhou: %v", err)
	}
	if est.Modo != ModoHumano || est.Consecutivas != 0 {
		t.Fatalf("esperava modo=humano e consecutivas=0, obtive %+v", est)
	}
	reg, _, err := CarregarRegistro(nil, dir)
	if err != nil {
		t.Fatal(err)
	}
	ult := reg.Recibos[len(reg.Recibos)-1]
	if ult.Evento != EventoReverteu || ult.Origem != OrigemStudio || ult.Motivo != MotivoPedido || ult.Consecutivas != 0 {
		t.Fatalf("recibo reverter inesperado: %+v", ult)
	}
}

func TestCemExecucoesEPedirGateImune_AC_NF_1(t *testing.T) {
	for _, cat := range []string{CategoriaInstala, CategoriaPublica} {
		dir := filepath.Join(t.TempDir(), "proc-imune-"+cat)
		ex := execLimpa("sg-critico")
		ex.Categoria = cat
		for i := 0; i < 100; i++ {
			est, err := Avaliar(context.Background(), dir, ex)
			if err != nil {
				t.Fatalf("iteração %d falhou: %v", i+1, err)
			}
			if est.Modo != ModoHumano {
				t.Fatalf("gate %s graduou na %dª execução", cat, i+1)
			}
		}
		est, err := Pedir(context.Background(), dir, "sg-critico", AcaoGraduar, OrigemCLI)
		if !errors.Is(err, ErrGateImune) {
			t.Fatalf("esperava ErrGateImune para %s, obtive %v", cat, err)
		}
		if est.Modo != ModoHumano {
			t.Fatalf("gate imune %s virou %s após Pedir", cat, est.Modo)
		}
		reg, _, rerr := CarregarRegistro(nil, dir)
		if rerr != nil {
			t.Fatal(rerr)
		}
		ult := reg.Recibos[len(reg.Recibos)-1]
		if ult.Evento != EventoRecusou || ult.Motivo != MotivoImune || ult.Origem != OrigemCLI {
			t.Fatalf("recibo recusou inesperado: %+v", ult)
		}
	}
}

func TestPedirComCategoriaImuneDireto(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "proc-imune-direto")
	est, err := PedirComCategoria(context.Background(), dir, "sg-dep", CategoriaInstala, AcaoGraduar, OrigemAgente)
	if !errors.Is(err, ErrGateImune) || est.Modo != ModoHumano {
		t.Fatalf("esperava ErrGateImune e humano, obtive est=%+v err=%v", est, err)
	}
}

func TestPedirEntradasInvalidas(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "proc-ped-inv")
	casos := []struct {
		gateID string
		acao   Acao
		origem Origem
	}{
		{"", AcaoGraduar, OrigemCLI},
		{"sg-01", Acao("outra"), OrigemCLI},
		{"sg-01", AcaoGraduar, Origem("email")},
	}
	for _, tc := range casos {
		if _, err := Pedir(context.Background(), dir, tc.gateID, tc.acao, tc.origem); !errors.Is(err, ErrGraduacaoInvalida) {
			t.Fatalf("caso %+v deveria retornar ErrGraduacaoInvalida, obtive %v", tc, err)
		}
	}
}
