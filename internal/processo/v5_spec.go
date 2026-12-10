package processo

import (
	"encoding/json"
	"fmt"
	"strings"
)

const (
	marcaSecao4V5   = "\n## 4. Contratos de Dados"
	tituloAnaliseV5 = "### 3.1 Análise de conformação do processo (DAG v5.3)"
)

// projetarSpecV5 devolve a SPEC de projetarSpec com a subseção 3.1, que traz o trecho process_conformation_analysis
// do DAG v5.3. O trecho sai da mesma função (analiseV5) que alimenta o DAG, então os dois são iguais.
// Processo com menos de 3 etapas não tem SPEC v5 (ErrV5Pequeno).
func projetarSpecV5(p Processo, ord []Etapa) (string, error) {
	if len(ord) < minimoEtapasV5 {
		return "", fmt.Errorf("%w: %w: %d etapas", ErrInvalido, ErrV5Pequeno, len(ord))
	}
	trecho, err := trechoAnaliseV5(p, ord)
	if err != nil {
		return "", err
	}
	spec := projetarSpec(p, ord)
	if strings.Count(spec, marcaSecao4V5) != 1 {
		return "", invalido("a SPEC projetada não tem um ponto único para a subseção 3.1")
	}
	sub := tituloAnaliseV5 + "\nO trecho abaixo é o process_conformation_analysis do DAG v5.3 deste processo.\n\n```json\n" + trecho + "\n```\n"
	return strings.Replace(spec, marcaSecao4V5, "\n"+sub+marcaSecao4V5, 1), nil
}

// trechoAnaliseV5 serializa o process_conformation_analysis (2 espaços, chaves em ordem alfabética, como no DAG).
func trechoAnaliseV5(p Processo, ord []Etapa) (string, error) {
	_, nOndas := ondasV5(ord)
	humano := false
	for _, e := range ord {
		humano = humano || ClassificarEtapa(e) == ExecHumano
	}
	b, err := json.MarshalIndent(analiseV5(p, len(ord), nOndas, humano), "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}
