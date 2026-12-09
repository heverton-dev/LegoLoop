package fabricar_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/fabricar"
	"github.com/heverton-dev/LegoLoop/internal/processo"
)

func etapasPlanas(n int) []processo.Etapa {
	var es []processo.Etapa
	for i := 1; i <= n; i++ {
		es = append(es, processo.Etapa{ID: fmt.Sprintf("e%02d", i), Peca: "alfa"})
	}
	return es
}

func etapasCompostas(refs ...string) []processo.Etapa {
	var es []processo.Etapa
	for i, r := range refs {
		es = append(es, processo.Etapa{ID: fmt.Sprintf("e%02d", i+1), Compoe: r + "@1.0.0"})
	}
	return es
}

// AC-E06.1: a palavra de nível que o usuário escreveu é a proposta.
func TestProporNivelPalavraDeclaradaVence(t *testing.T) {
	nivel, origem := fabricar.ProporNivel("quero um macroprocesso de vídeo", 2)
	if nivel != dag.NivelMacro || origem != "declarado" {
		t.Errorf("quero MACRO declarado, obtive %s %s", nivel, origem)
	}
}

func TestProporNivelVariosNiveisNoTextoIgnoraDeclaracao(t *testing.T) {
	texto := "classificar em nano, micro, macro, hiper e mega"
	nivel, origem := fabricar.ProporNivel(texto, 7)
	if nivel != dag.NivelMacro || origem != "etapas" {
		t.Errorf("texto ambíguo deve cair na faixa das etapas (MACRO): %s %s", nivel, origem)
	}
}

func TestProporNivelPelasEtapas(t *testing.T) {
	casos := []struct {
		etapas int
		want   dag.Nivel
	}{{2, dag.NivelNano}, {4, dag.NivelMicro}, {8, dag.NivelMacro}, {12, dag.NivelHiper}, {20, dag.NivelMega}}
	for _, c := range casos {
		if got, origem := fabricar.ProporNivel("extrair áudio", c.etapas); got != c.want || origem != "etapas" {
			t.Errorf("%d etapas: quero %s, obtive %s (%s)", c.etapas, c.want, got, origem)
		}
	}
}

// AC-E06.3: proposto diferente de calculado grava o calculado e avisa.
func TestDecidirNivelCalculoVenceProposta(t *testing.T) {
	p := processo.Processo{Nome: "legoloop-x", Etapas: etapasPlanas(2)}
	n := fabricar.DecidirNivel("quero um macroprocesso", p, nil)
	if n.Proposto != dag.NivelMacro || n.Calculado != dag.NivelNano || n.Valor != dag.NivelNano {
		t.Fatalf("proposto/calculado/valor = %s/%s/%s", n.Proposto, n.Calculado, n.Valor)
	}
	if !strings.Contains(n.Aviso, "MACRO") || !strings.Contains(n.Aviso, "NANO") {
		t.Errorf("o aviso deve citar os dois níveis: %q", n.Aviso)
	}
}

func TestDecidirNivelCoerenteNaoAvisa(t *testing.T) {
	p := processo.Processo{Nome: "legoloop-x", Etapas: etapasPlanas(2)}
	n := fabricar.DecidirNivel("extrair áudio", p, nil)
	if n.Proposto != dag.NivelNano || n.Valor != dag.NivelNano || n.Aviso != "" {
		t.Errorf("nível coerente: %+v", n)
	}
}

func TestDecidirNivelSemResolvedorValeAProposta(t *testing.T) {
	p := processo.Processo{Nome: "legoloop-x", Etapas: etapasCompostas("legoloop-a", "legoloop-b")}
	n := fabricar.DecidirNivel("extrair áudio", p, nil)
	if n.Calculado != "" || n.Valor != n.Proposto {
		t.Errorf("sem resolvedor vale a proposta: %+v", n)
	}
	if !strings.Contains(n.Aviso, "não calculou") {
		t.Errorf("o aviso deve dizer que não calculou: %q", n.Aviso)
	}
}

func TestDecidirNivelComposicaoPeloResolvedor(t *testing.T) {
	filho := []dag.Node{{ID: "a", Type: dag.TypeSkill}, {ID: "b", Type: dag.TypeSkill}}
	r := func(ref string) ([]dag.Node, error) {
		if ref == "legoloop-a" || ref == "legoloop-b" {
			return filho, nil
		}
		return nil, fmt.Errorf("ref %q ausente", ref)
	}
	p := processo.Processo{Nome: "legoloop-x", Etapas: etapasCompostas("legoloop-a", "legoloop-b")}
	n := fabricar.DecidirNivel("extrair áudio", p, r)
	if n.Calculado != dag.NivelMicro || n.Valor != dag.NivelMicro {
		t.Errorf("dois nanos compostos devem dar MICRO: %+v", n)
	}
}

// AC-E06.1: o resultado do fabricar traz nivel_proposto.
func TestFabricarResultadoTrazNivelProposto(t *testing.T) {
	r := newRig(t, goodPieces())
	res := r.run(t)
	if res.NivelPedido.Proposto != dag.NivelNano || res.NivelPedido.Calculado != dag.NivelNano {
		t.Fatalf("nivel = %+v", res.NivelPedido)
	}
	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	if m["nivel_proposto"] != "NANO" || m["nivel_calculado"] != "NANO" {
		t.Errorf("JSON sem nivel_proposto/nivel_calculado: %v", m)
	}
}

// AC-E06.3: o DAG e o .processo.json gravados trazem o nível calculado, nunca o proposto.
func TestFabricarGravaNivelCalculadoQuandoDivergem(t *testing.T) {
	r := newRig(t, goodPieces())
	r.req.Goal = "extrair áudio de vídeos num macroprocesso"
	res := r.run(t)
	if res.NivelPedido.Proposto != dag.NivelMacro || res.NivelPedido.Valor != dag.NivelNano {
		t.Fatalf("nivel = %+v", res.NivelPedido)
	}
	d, err := dag.Parse([]byte(read(t, res.Artifacts.DagPath)))
	if err != nil {
		t.Fatalf("dag.Parse: %v", err)
	}
	if d.Nivel != dag.NivelNano {
		t.Errorf("o DAG gravado deve trazer NANO (calculado), trouxe %q", d.Nivel)
	}
	p, err := processo.Ler(res.Artifacts.ProcessoPath)
	if err != nil {
		t.Fatalf("processo.Ler: %v", err)
	}
	if p.Nivel != dag.NivelNano {
		t.Errorf("o .processo.json deve trazer NANO, trouxe %q", p.Nivel)
	}
	achou := false
	for _, w := range res.Warnings {
		if strings.Contains(w, "MACRO") && strings.Contains(w, "NANO") {
			achou = true
		}
	}
	if !achou {
		t.Errorf("a divergência deve virar aviso do resultado: %v", res.Warnings)
	}
}

// AC-E06.2: o cartão do stop-gate mostra proposto e calculado lado a lado.
func TestCartaoMostraNivelPropostoECalculado(t *testing.T) {
	r := newRig(t, goodPieces())
	r.req.Goal = "extrair áudio de vídeos num macroprocesso"
	var plano fabricar.Plano
	r.deps.Aprovar = func(p fabricar.Plano, _ func([]string) fabricar.Plano) (bool, error) {
		plano = p
		return true, nil
	}
	r.run(t)
	if plano.Nivel.Proposto != dag.NivelMacro || plano.Nivel.Calculado != dag.NivelNano {
		t.Fatalf("o Plano deve carregar o nível: %+v", plano.Nivel)
	}
	passos := strings.Join(plano.Cartao().Passos, "\n")
	for _, want := range []string{"MACRO", "NANO"} {
		if !strings.Contains(passos, want) {
			t.Errorf("o cartão deve citar %s:\n%s", want, passos)
		}
	}
}

// O cartão do dry-run também traz o nível, para quem confere antes de gravar.
func TestDryRunTrazNivelNoResultado(t *testing.T) {
	r := newRig(t, goodPieces())
	r.req.DryRun = true
	res, err := fabricar.Fabricar(context.Background(), r.req, r.deps)
	if err != nil {
		t.Fatal(err)
	}
	if res.NivelPedido.Valor == "" {
		t.Errorf("o dry-run deve trazer o nível: %+v", res.NivelPedido)
	}
}
