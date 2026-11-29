package graduacao

import (
	"context"
	"path/filepath"
	"testing"
)

func graduarAteSete(t *testing.T, dir, gateID, hash string) Estado {
	t.Helper()
	var est Estado
	var err error
	for i := 0; i < NGraduacao; i++ {
		ex := execLimpa(gateID)
		ex.ContratoHash = hash
		est, err = Avaliar(context.Background(), dir, ex)
		if err != nil {
			t.Fatalf("graduação falhou na %dª execução: %v", i+1, err)
		}
	}
	if est.Modo != ModoMecanico {
		t.Fatalf("esperava modo mecânico após %d limpas, obtive %s", NGraduacao, est.Modo)
	}
	return est
}

func TestReversaoPorFalhaMecanica_AC_E02_2(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "proc-rev-falha")
	graduarAteSete(t, dir, "sg-01", "A")
	falha := Execucao{GateID: "sg-01", Categoria: CategoriaComum, FalhaMecanica: true, ContratoHash: "A"}
	est, err := Avaliar(context.Background(), dir, falha)
	if err != nil {
		t.Fatalf("Avaliar falha mecânica erro: %v", err)
	}
	if est.Modo != ModoHumano || est.Consecutivas != 0 || est.Aprovadas != 7 || est.Execucoes != 8 {
		t.Fatalf("estado pós-reversão inesperado: %+v", est)
	}
	reg, existe, err := CarregarRegistro(nil, dir)
	if err != nil || !existe {
		t.Fatalf("erro carregando registro: existe=%v err=%v", existe, err)
	}
	ult := reg.Recibos[len(reg.Recibos)-1]
	if ult.Evento != EventoReverteu || ult.Motivo != MotivoFalhaMecanica || ult.Origem != OrigemAutomatico {
		t.Fatalf("recibo de reversão inesperado: %+v", ult)
	}
}

func TestReversaoPorMudancaDeContrato_AC_E02_3(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "proc-rev-contrato")
	graduarAteSete(t, dir, "sg-01", "A")
	exB := execLimpa("sg-01")
	exB.ContratoHash = "B"
	est, err := Avaliar(context.Background(), dir, exB)
	if err != nil {
		t.Fatalf("Avaliar mudança contrato erro: %v", err)
	}
	if est.Modo != ModoHumano || est.Consecutivas != 0 || est.ContratoHash != "B" {
		t.Fatalf("estado pós-mudança de contrato inesperado: %+v", est)
	}
	reg, _, err := CarregarRegistro(nil, dir)
	if err != nil {
		t.Fatal(err)
	}
	ult := reg.Recibos[len(reg.Recibos)-1]
	if ult.Evento != EventoReverteu || ult.Motivo != MotivoContratoMudou || ult.Consecutivas != 0 {
		t.Fatalf("recibo contrato_mudou inesperado: %+v", ult)
	}
}

func TestContadorRecomecaDoZeroAposReversao_AC_E02_5(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "proc-recomeca")
	graduarAteSete(t, dir, "sg-01", "contrato-v1")
	if _, err := Avaliar(context.Background(), dir, Execucao{GateID: "sg-01", FalhaMecanica: true, ContratoHash: "contrato-v1"}); err != nil {
		t.Fatal(err)
	}
	est6 := rodarNLimpa(t, dir, "sg-01", 6)
	if est6.Modo != ModoHumano || est6.Consecutivas != 6 {
		t.Fatalf("AC-E02.5 violado: 6ª após reversão deve ficar humano/6, obtive %+v", est6)
	}
	est7, err := Avaliar(context.Background(), dir, execLimpa("sg-01"))
	if err != nil {
		t.Fatal(err)
	}
	if est7.Modo != ModoMecanico || est7.Consecutivas != 7 {
		t.Fatalf("7ª após reversão deveria graduar de novo, obtive %+v", est7)
	}
}

func TestDetectarMotivoReversao(t *testing.T) {
	m1, ok1 := detectarMotivoReversao(Estado{Modo: ModoMecanico, ContratoHash: "A"}, Execucao{FalhaMecanica: true, ContratoHash: "A"})
	if !ok1 || m1 != MotivoFalhaMecanica {
		t.Fatalf("esperava falha_mecanica, obtive ok=%v m=%q", ok1, m1)
	}
	m2, ok2 := detectarMotivoReversao(Estado{Modo: ModoMecanico, ContratoHash: "A"}, Execucao{ContratoHash: "B"})
	if !ok2 || m2 != MotivoContratoMudou {
		t.Fatalf("esperava contrato_mudou, obtive ok=%v m=%q", ok2, m2)
	}
	if _, ok3 := detectarMotivoReversao(Estado{Modo: ModoMecanico, ContratoHash: "A"}, Execucao{ContratoHash: "A"}); ok3 {
		t.Fatal("não deveria reverter sem falha nem mudança de contrato")
	}
}
