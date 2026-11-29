package studio_test

import (
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/prevoo"
	"github.com/heverton-dev/LegoLoop/internal/studio"
)

func TestMontarCartaoStopGatePreVoo_TresBotoes(t *testing.T) {
	req := dag.Requisito{Nome: "rembg"}
	cartao := studio.MontarCartaoStopGatePreVoo(req)

	if cartao.Requisito != "rembg" {
		t.Fatalf("requisito esperado rembg, obteve %s", cartao.Requisito)
	}
	if len(cartao.Botoes) != 3 {
		t.Fatalf("esperado exatamente 3 botões, obteve %d", len(cartao.Botoes))
	}

	botoesEsperados := map[string]string{
		prevoo.OpcaoEuInstalo:   "prevoo_instalar_manual",
		prevoo.OpcaoAutoInstala: "prevoo_instalar_auto",
		prevoo.OpcaoCancelar:    "prevoo_cancelar",
	}

	for _, b := range cartao.Botoes {
		acaoEsperada, ok := botoesEsperados[b.Opcao]
		if !ok {
			t.Errorf("opção desconhecida no botão: %s", b.Opcao)
			continue
		}
		if b.Acao != acaoEsperada {
			t.Errorf("ação esperada %s para opção %s, obteve %s", acaoEsperada, b.Opcao, b.Acao)
		}
		val, err := studio.TratarAcaoPreVoo(b.Acao)
		if err != nil || val != b.Opcao {
			t.Errorf("TratarAcaoPreVoo(%s) = (%q, %v), esperado (%q, nil)", b.Acao, val, err, b.Opcao)
		}
	}
}
