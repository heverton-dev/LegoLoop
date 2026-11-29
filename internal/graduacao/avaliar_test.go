package graduacao

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func execLimpa(gateID string) Execucao {
	return Execucao{
		GateID:         gateID,
		Categoria:      CategoriaComum,
		AprovadoHumano: true,
		Corrigiu:       false,
		SombraConcorda: true,
		ContratoHash:   "contrato-v1",
	}
}

func rodarNLimpa(t *testing.T, dir, gateID string, n int) Estado {
	t.Helper()
	var est Estado
	var err error
	for i := 0; i < n; i++ {
		est, err = Avaliar(context.Background(), dir, execLimpa(gateID))
		if err != nil {
			t.Fatalf("execução %d falhou: %v", i+1, err)
		}
	}
	return est
}

func TestAvaliarContaLimpa_AC_E01_2(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "proc-e012")
	est := rodarNLimpa(t, dir, "sg-01", 3)
	if est.Modo != ModoHumano || est.Consecutivas != 3 || est.Aprovadas != 3 || est.Execucoes != 3 {
		t.Fatalf("estado inicial inesperado: %+v", est)
	}
	est, err := Avaliar(context.Background(), dir, execLimpa("sg-01"))
	if err != nil {
		t.Fatalf("4ª execução falhou: %v", err)
	}
	if est.Consecutivas != 4 || est.Aprovadas != 4 || est.Execucoes != 4 || est.Modo != ModoHumano {
		t.Fatalf("esperava consecutivas=4 aprovadas=4 execucoes=4 humano, obtive %+v", est)
	}
}

func TestAvaliarSeisNaoBastamESetimaGradua_AC_E01_3_E01_4(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "proc-e013")
	est6 := rodarNLimpa(t, dir, "sg-01", 6)
	if est6.Modo != ModoHumano || est6.Consecutivas != 6 {
		t.Fatalf("AC-E01.4 violado: 6ª execução deve ficar humano/6, obtive %+v", est6)
	}
	est7, err := Avaliar(context.Background(), dir, execLimpa("sg-01"))
	if err != nil {
		t.Fatalf("7ª execução falhou: %v", err)
	}
	if est7.Modo != ModoMecanico || est7.Consecutivas != 7 {
		t.Fatalf("AC-E01.3 violado: 7ª execução deve graduar, obtive %+v", est7)
	}
	reg, existe, err := CarregarRegistro(nil, dir)
	if err != nil || !existe || len(reg.Recibos) != 8 {
		t.Fatalf("esperava 8 recibos (7 execucao + 1 graduou), obtive existe=%v len=%d err=%v", existe, len(reg.Recibos), err)
	}
	ult := reg.Recibos[len(reg.Recibos)-1]
	if ult.Evento != EventoGraduou || ult.Origem != OrigemAutomatico || ult.Motivo != MotivoNAtingido {
		t.Fatalf("recibo graduou inesperado: %+v", ult)
	}
}

func TestAvaliarDiscordanciaZera_AC_E01_5(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "proc-e015")
	rodarNLimpa(t, dir, "sg-01", 6)
	ex := execLimpa("sg-01")
	ex.SombraConcorda = false
	est, err := Avaliar(context.Background(), dir, ex)
	if err != nil {
		t.Fatalf("Avaliar falhou: %v", err)
	}
	if est.Consecutivas != 0 || est.Modo != ModoHumano || est.Execucoes != 7 || est.Aprovadas != 7 {
		t.Fatalf("esperava consecutivas=0, modo=humano, execucoes=7, aprovadas=7, obtive %+v", est)
	}
}

func TestAvaliarCorrecaoHumanaZera_AC_E01_6(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "proc-e016")
	rodarNLimpa(t, dir, "sg-01", 4)
	ex := execLimpa("sg-01")
	ex.Corrigiu = true
	est, err := Avaliar(context.Background(), dir, ex)
	if err != nil {
		t.Fatalf("Avaliar falhou: %v", err)
	}
	if est.Consecutivas != 0 || est.Modo != ModoHumano || est.Execucoes != 5 || est.Aprovadas != 4 {
		t.Fatalf("esperava consecutivas=0, aprovadas=4, execucoes=5, obtive %+v", est)
	}
}

func TestAvaliarGateImuneNuncaGradua(t *testing.T) {
	for _, cat := range []string{CategoriaInstala, CategoriaPublica} {
		dir := filepath.Join(t.TempDir(), "proc-"+cat)
		ex := execLimpa("sg-critico")
		ex.Categoria = cat
		for i := 0; i < 10; i++ {
			est, err := Avaliar(context.Background(), dir, ex)
			if err != nil {
				t.Fatalf("categoria %s iteração %d falhou: %v", cat, i+1, err)
			}
			if est.Modo != ModoHumano {
				t.Fatalf("gate imune %s graduou na iteração %d", cat, i+1)
			}
		}
	}
}

func TestAvaliarEntradasInvalidas(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "proc-inv")
	if _, err := Avaliar(context.Background(), dir, Execucao{}); !errors.Is(err, ErrGraduacaoInvalida) {
		t.Fatalf("GateID vazio deveria dar ErrGraduacaoInvalida, obtive %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Avaliar(ctx, dir, execLimpa("sg-01")); !errors.Is(err, context.Canceled) {
		t.Fatalf("contexto cancelado deveria falhar, obtive %v", err)
	}
	invCat := execLimpa("sg-01")
	invCat.Categoria = "desconhecida"
	if _, err := Avaliar(context.Background(), dir, invCat); !errors.Is(err, ErrGraduacaoInvalida) {
		t.Fatalf("categoria desconhecida deveria dar ErrGraduacaoInvalida, obtive %v", err)
	}
}

func TestAvaliarReprovadoEMecanicoERelogio(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "proc-extra")
	fixo := time.Date(2026, 11, 28, 18, 0, 0, 0, time.UTC)
	ex := execLimpa("sg-01")
	ex.Categoria = ""
	ex.ContratoHash = ""
	ex.AprovadoHumano = false
	est, err := AvaliarComDeps(context.Background(), nil, dir, ex, func() time.Time { return fixo })
	if err != nil || est.Consecutivas != 0 || est.Aprovadas != 0 {
		t.Fatalf("reprovado inesperado: %+v err=%v", est, err)
	}
	ex2 := execLimpa("sg-01")
	est2, err := AvaliarComDeps(context.Background(), nil, dir, ex2, nil)
	if err != nil || est2.ContratoHash != "contrato-v1" || est2.Consecutivas != 1 {
		t.Fatalf("hash tardio inesperado: %+v err=%v", est2, err)
	}
	rodarNLimpa(t, dir, "sg-01", 6)
	est8, err := Avaliar(context.Background(), dir, execLimpa("sg-01"))
	if err != nil || est8.Modo != ModoMecanico || est8.Consecutivas != 8 || est8.Aprovadas != 8 {
		t.Fatalf("8ª execução em modo mecânico inesperada: %+v err=%v", est8, err)
	}
}
