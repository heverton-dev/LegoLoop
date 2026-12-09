package dag

import (
	"errors"
	"fmt"
)

var (
	// ErrRefNaoResolvida indica nó subprocesso cujo processo filho o resolvedor não entregou.
	ErrRefNaoResolvida = errors.New("dag: subprocesso sem filho resolvido")
	// ErrCicloComposicao indica ciclo entre processos compostos por subprocesso.
	ErrCicloComposicao = errors.New("dag: ciclo na composição de subprocessos")
)

// Resolver devolve os nós do processo filho pelo nome em Ref. A função de cálculo não faz E/S:
// toda leitura de acervo entra por aqui.
type Resolver func(ref string) ([]Node, error)

// niveisPorOrdem mapeia a altura de composição (1 a 5) para o nível.
var niveisPorOrdem = [...]Nivel{"", NivelNano, NivelMicro, NivelMacro, NivelHiper, NivelMega}

// CalcularNivel calcula o nível (decisões D1 e D3 da SPEC): processo sem nó subprocesso recebe o nível
// da faixa de etapas; com subprocessos é 1 + o maior nível entre os filhos, limitado a MEGA.
func CalcularNivel(nodes []Node, r Resolver) (Nivel, error) {
	c := newComposicao(r)
	altura, err := c.altura(nodes)
	if err != nil {
		return "", err
	}
	return niveisPorOrdem[altura], nil
}

// ContarEtapas conta os nós folha, expandindo cada nó subprocesso nos nós do filho (decisão D2).
func ContarEtapas(nodes []Node, r Resolver) (int, error) {
	return newComposicao(r).folhas(nodes)
}

// FaixaPorEtapas devolve o nível esperado para a contagem de etapas (decisão D2):
// 1 a 3 NANO, 4 a 5 MICRO, 6 a 10 MACRO, 11 a 15 HIPER, 16 ou mais MEGA.
func FaixaPorEtapas(etapas int) Nivel {
	switch {
	case etapas <= 3:
		return NivelNano
	case etapas <= 5:
		return NivelMicro
	case etapas <= 10:
		return NivelMacro
	case etapas <= 15:
		return NivelHiper
	}
	return NivelMega
}

// composicao guarda o estado de uma única chamada: memória por ref e a pilha que detecta ciclo.
type composicao struct {
	r         Resolver
	alturas   map[string]int
	contagens map[string]int
	pilha     map[string]bool
}

func newComposicao(r Resolver) *composicao {
	return &composicao{r: r, alturas: map[string]int{}, contagens: map[string]int{}, pilha: map[string]bool{}}
}

func (c *composicao) altura(nodes []Node) (int, error) {
	maior, compoe := 0, false
	for _, n := range nodes {
		if n.Type != TypeSubprocesso {
			continue
		}
		compoe = true
		h, err := c.descer(n.Ref, c.alturas, c.altura)
		if err != nil {
			return 0, err
		}
		maior = max(maior, h)
	}
	if !compoe {
		return ordemDe(FaixaPorEtapas(len(nodes))), nil
	}
	return min(maior+1, len(niveisPorOrdem)-1), nil
}

// ordemDe devolve a altura (1 a 5) do nível.
func ordemDe(n Nivel) int {
	for i, v := range niveisPorOrdem {
		if v == n {
			return i
		}
	}
	return 1
}

func (c *composicao) folhas(nodes []Node) (int, error) {
	total := 0
	for _, n := range nodes {
		if n.Type != TypeSubprocesso {
			total++
			continue
		}
		f, err := c.descer(n.Ref, c.contagens, c.folhas)
		if err != nil {
			return 0, err
		}
		total += f
	}
	return total, nil
}

// descer resolve o filho de ref e aplica calc, com memória por ref e recusa de ciclo.
func (c *composicao) descer(ref string, memo map[string]int, calc func([]Node) (int, error)) (int, error) {
	if v, ok := memo[ref]; ok {
		return v, nil
	}
	if c.pilha[ref] {
		return 0, fmt.Errorf("%w: %q volta a si mesmo", ErrCicloComposicao, ref)
	}
	filhos, err := c.resolver(ref)
	if err != nil {
		return 0, err
	}
	c.pilha[ref] = true
	v, err := calc(filhos)
	delete(c.pilha, ref)
	if err != nil {
		return 0, err
	}
	memo[ref] = v
	return v, nil
}

func (c *composicao) resolver(ref string) ([]Node, error) {
	if c.r == nil {
		return nil, fmt.Errorf("%w: %q (resolvedor ausente)", ErrRefNaoResolvida, ref)
	}
	filhos, err := c.r(ref)
	if err != nil {
		return nil, fmt.Errorf("%w: %q: %w", ErrRefNaoResolvida, ref, err)
	}
	return filhos, nil
}
