package runtimev5_test

import (
	"errors"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/runtimev5"
)

// relogio é um relógio injetado que só anda quando o teste manda.
type relogio struct{ t time.Time }

func (r *relogio) agora() time.Time { return r.t }

// TestDisjuntor prova o ciclo fechado, aberto, meio-aberto e fechado de novo.
func TestDisjuntor(t *testing.T) {
	r := &relogio{t: time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC)}
	d := runtimev5.NovoDisjuntor(3, 10*time.Second, r.agora)
	for i := range 3 {
		if err := d.Permitir(); err != nil {
			t.Fatalf("falha %d: disjuntor fechado recusou: %v", i+1, err)
		}
		d.Registrar(false)
	}
	if d.Estado() != "aberto" {
		t.Fatalf("estado %q após 3 falhas, esperado aberto", d.Estado())
	}
	if err := d.Permitir(); !errors.Is(err, runtimev5.ErrDisjuntorAberto) {
		t.Fatalf("aberto: esperava ErrDisjuntorAberto, veio %v", err)
	}
	r.t = r.t.Add(11 * time.Second)
	if err := d.Permitir(); err != nil {
		t.Fatalf("após a janela: esperava sonda, veio %v", err)
	}
	if d.Estado() != "meio-aberto" {
		t.Fatalf("estado %q após a janela, esperado meio-aberto", d.Estado())
	}
	d.Registrar(true)
	if d.Estado() != "fechado" {
		t.Errorf("estado %q após sucesso, esperado fechado", d.Estado())
	}
}

// TestDisjuntorSondaFalha prova que a falha no meio-aberto reabre o disjuntor.
func TestDisjuntorSondaFalha(t *testing.T) {
	r := &relogio{t: time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC)}
	d := runtimev5.NovoDisjuntor(1, 5*time.Second, r.agora)
	d.Registrar(false)
	r.t = r.t.Add(6 * time.Second)
	if err := d.Permitir(); err != nil {
		t.Fatal(err)
	}
	d.Registrar(false)
	if err := d.Permitir(); !errors.Is(err, runtimev5.ErrDisjuntorAberto) {
		t.Errorf("esperava ErrDisjuntorAberto após a sonda falhar, veio %v", err)
	}
}

// TestEspera prova que a espera cresce de forma exponencial e repete para a mesma semente.
func TestEspera(t *testing.T) {
	for tentativa := range 6 {
		a := runtimev5.Espera(tentativa, 42)
		if a != runtimev5.Espera(tentativa, 42) {
			t.Errorf("tentativa %d: a mesma semente deu valores diferentes", tentativa)
		}
		base := 100 * time.Millisecond << tentativa
		if a < base || a >= base+base/2 {
			t.Errorf("tentativa %d: espera %v fora de [%v, %v)", tentativa, a, base, base+base/2)
		}
	}
	diferente := false
	for s := int64(0); s < 20; s++ {
		if runtimev5.Espera(3, s) != runtimev5.Espera(3, 0) {
			diferente = true
		}
	}
	if !diferente {
		t.Error("o jitter não varia com a semente")
	}
	if runtimev5.Espera(40, 1) > 45*time.Second {
		t.Error("a espera passou do teto")
	}
}
