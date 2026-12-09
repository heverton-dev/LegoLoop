package fabricar

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/processo"
	"github.com/heverton-dev/LegoLoop/internal/ste"
)

func init() {
	ste.Default.Register("fabricar.nivel_cartao", "O programa grava o nível %s no processo. A proposta foi %s. O cálculo deu %s.")
	ste.Default.Register("fabricar.nivel_diverge", "O nível proposto foi %s. O cálculo pela composição deu %s. O programa grava %s.")
	ste.Default.Register("fabricar.nivel_nao_calculado", "O programa não calculou o nível: %s. O programa grava o nível proposto %s.")
}

// Origens da proposta de nível.
const (
	OrigemNivelDeclarado = "declarado" // o usuário escreveu a palavra do nível
	OrigemNivelEtapas    = "etapas"    // a faixa da contagem de etapas
)

// NivelPedido reúne a proposta de nível, o cálculo pela composição e o valor que vale. O cálculo do validador
// vence a proposta (SPEC taxonomia, D1): a entrevista propõe e o grafo decide.
type NivelPedido struct {
	Proposto  dag.Nivel `json:"nivel_proposto,omitempty"`
	Origem    string    `json:"nivel_origem,omitempty"`
	Calculado dag.Nivel `json:"nivel_calculado,omitempty"`
	Valor     dag.Nivel `json:"nivel,omitempty"`
	Aviso     string    `json:"nivel_aviso,omitempty"`
}

// Passos são as linhas do cartão do stop-gate: o valor, a proposta e o cálculo lado a lado, e o aviso.
func (n NivelPedido) Passos() []string {
	if n.Valor == "" {
		return nil
	}
	calculado := string(n.Calculado)
	if calculado == "" {
		calculado = "nenhum"
	}
	out := []string{ste.Msg("fabricar.nivel_cartao", n.Valor, n.Proposto, calculado)}
	if n.Aviso != "" {
		out = append(out, n.Aviso)
	}
	return out
}

var reNivelDeclarado = regexp.MustCompile(`(?i)\b(nano|micro|macro|hiper|mega)(?:[\s-]*processo)?\b`)

// ProporNivel propõe o nível do pedido. A palavra de nível que o usuário escreveu vale, se for uma só; com
// zero ou várias palavras distintas, vale a faixa da contagem de etapas.
func ProporNivel(texto string, etapas int) (dag.Nivel, string) {
	vistos := map[dag.Nivel]bool{}
	var ultimo dag.Nivel
	for _, m := range reNivelDeclarado.FindAllStringSubmatch(texto, -1) {
		ultimo = dag.Nivel(strings.ToUpper(m[1]))
		vistos[ultimo] = true
	}
	if len(vistos) == 1 {
		return ultimo, OrigemNivelDeclarado
	}
	return dag.FaixaPorEtapas(etapas), OrigemNivelEtapas
}

// NosDoProcesso projeta as etapas do processo em nós: a etapa que compõe outro processo vira nó subprocesso.
func NosDoProcesso(p processo.Processo) []dag.Node {
	nos := make([]dag.Node, len(p.Etapas))
	for i, e := range p.Etapas {
		nos[i] = dag.Node{ID: e.ID, Type: dag.TypeSkill}
		if e.Compoe != "" {
			filho, _, _ := strings.Cut(e.Compoe, "@")
			nos[i].Type, nos[i].Ref = dag.TypeSubprocesso, filho
		}
	}
	return nos
}

// ResolvedorDoCofre lê o processo filho no cofre pelo nome. Nome com separador de caminho é recusado.
func ResolvedorDoCofre(vault string) dag.Resolver {
	return func(ref string) ([]dag.Node, error) {
		if ref == "" || strings.ContainsAny(ref, `/\`) {
			return nil, fmt.Errorf("ref %q fora do cofre", ref)
		}
		p, err := processo.Ler(processo.CaminhoNoCofreLeitura(vault, ref))
		if err != nil {
			return nil, err
		}
		return NosDoProcesso(p), nil
	}
}

// DecidirNivel propõe o nível pelo texto do pedido e calcula pela composição. O cálculo vence; sem cálculo
// (filho que o resolvedor não acha), vale a proposta e o aviso explica o motivo.
func DecidirNivel(texto string, p processo.Processo, r dag.Resolver) NivelPedido {
	n := NivelPedido{}
	n.Proposto, n.Origem = ProporNivel(texto, len(p.Etapas))
	calculado, err := dag.CalcularNivel(NosDoProcesso(p), r)
	if err != nil {
		n.Valor = n.Proposto
		n.Aviso = ste.Msg("fabricar.nivel_nao_calculado", cleanText(err.Error()), n.Proposto)
		return n
	}
	n.Calculado, n.Valor = calculado, calculado
	if calculado != n.Proposto {
		n.Aviso = ste.Msg("fabricar.nivel_diverge", n.Proposto, calculado, calculado)
	}
	return n
}

// resolvedorDeNivel é o resolvedor injetado em Deps ou, sem ele, o do cofre.
func (d Deps) resolvedorDeNivel() dag.Resolver {
	if d.NivelResolver != nil {
		return d.NivelResolver
	}
	return ResolvedorDoCofre(d.Roots.Vault)
}

// aplicarNivel decide o nível do processo e o grava no próprio processo, antes das projeções.
func aplicarNivel(p *processo.Processo, c *consulta) {
	c.nivel = DecidirNivel(c.nivelTexto, *p, c.nivelRes)
	p.Nivel = c.nivel.Valor
}
