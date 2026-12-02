package triagem

import (
	"errors"
	"fmt"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/jail"
)

// ErrViaExpressaNegada sinaliza que o pedido não atende aos requisitos da via expressa.
var ErrViaExpressaNegada = errors.New("triagem: via expressa negada")

// PortoesExpressos declara a execução dos portões obrigatórios na via expressa.
type PortoesExpressos struct {
	GoTest    bool
	GoVet     bool
	Funclen   bool
	Gofmt     bool
	ZeroStubs bool
}

// PedidoExpresso reúne os dados de elegibilidade da via expressa.
type PedidoExpresso struct {
	Raiz     string
	Natureza string
	Alvos    []string
	Portoes  PortoesExpressos
}

// DecisaoExpressa registra a aprovação determinística da via expressa.
type DecisaoExpressa struct {
	Permitida           bool
	Natureza            string
	AlvosValidados      []string
	PortoesObrigatorios []string
}

// AvaliarViaExpressa valida natureza (micro/nano), 1..3 alvos na jaula e todos os portões.
func AvaliarViaExpressa(p PedidoExpresso) (DecisaoExpressa, error) {
	nat := strings.ToLower(strings.TrimSpace(p.Natureza))
	if nat != "micro" && nat != "nano" {
		return DecisaoExpressa{}, fmt.Errorf("%w: natureza %q exige micro ou nano", ErrViaExpressaNegada, p.Natureza)
	}
	alvos, err := validarAlvosExpressos(p.Raiz, p.Alvos)
	if err != nil {
		return DecisaoExpressa{}, err
	}
	portoes, err := validarPortoesExpressos(p.Portoes)
	if err != nil {
		return DecisaoExpressa{}, err
	}
	return DecisaoExpressa{
		Permitida:           true,
		Natureza:            nat,
		AlvosValidados:      alvos,
		PortoesObrigatorios: portoes,
	}, nil
}

func validarAlvosExpressos(raiz string, alvos []string) ([]string, error) {
	if len(alvos) < 1 || len(alvos) > 3 {
		return nil, fmt.Errorf("%w: exige entre 1 e 3 alvos (recebido %d)", ErrViaExpressaNegada, len(alvos))
	}
	if strings.TrimSpace(raiz) == "" {
		raiz = "."
	}
	validados := make([]string, 0, len(alvos))
	for _, alvo := range alvos {
		abs, err := jail.DentroDaRaiz(raiz, alvo)
		if err != nil {
			return nil, fmt.Errorf("%w: alvo inválido %q: %v", ErrViaExpressaNegada, alvo, err)
		}
		validados = append(validados, abs)
	}
	return validados, nil
}

func validarPortoesExpressos(p PortoesExpressos) ([]string, error) {
	checks := []struct {
		nome string
		ok   bool
	}{
		{"go test", p.GoTest},
		{"go vet", p.GoVet},
		{"funclen <= 35", p.Funclen},
		{"gofmt", p.Gofmt},
		{"zero stubs", p.ZeroStubs},
	}
	var faltantes, ativos []string
	for _, c := range checks {
		if !c.ok {
			faltantes = append(faltantes, c.nome)
			continue
		}
		ativos = append(ativos, c.nome)
	}
	if len(faltantes) > 0 {
		return nil, fmt.Errorf("%w: portões obrigatórios ausentes (%s)", ErrViaExpressaNegada, strings.Join(faltantes, ", "))
	}
	return ativos, nil
}
