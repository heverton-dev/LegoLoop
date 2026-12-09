package dag

import (
	"errors"
	"fmt"
)

// Nivel classifica um Processo pela composição: NANO faz uma única coisa; MICRO junta nanos;
// MACRO junta micros; HIPER junta macros; MEGA junta hipers.
type Nivel string

const (
	NivelNano  Nivel = "NANO"
	NivelMicro Nivel = "MICRO"
	NivelMacro Nivel = "MACRO"
	NivelHiper Nivel = "HIPER"
	NivelMega  Nivel = "MEGA"
)

// ErrNivelInvalido indica um valor de nivel fora dos cinco níveis.
var ErrNivelInvalido = errors.New("dag: nivel desconhecido")

// Valido informa se o nível é um dos cinco valores.
func (n Nivel) Valido() bool {
	switch n {
	case NivelNano, NivelMicro, NivelMacro, NivelHiper, NivelMega:
		return true
	}
	return false
}

// validarNivel aceita o campo ausente (vazio) e recusa qualquer valor fora dos cinco níveis.
func (d *DAG) validarNivel() error {
	if d.Nivel == "" || d.Nivel.Valido() {
		return nil
	}
	return fmt.Errorf("%w: %q (use NANO, MICRO, MACRO, HIPER ou MEGA)", ErrNivelInvalido, d.Nivel)
}
