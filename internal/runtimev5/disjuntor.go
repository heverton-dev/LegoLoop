package runtimev5

import (
	"errors"
	"math/rand/v2"
	"sync"
	"time"
)

// ErrDisjuntorAberto indica que o disjuntor recusa chamadas até o fim da janela.
var ErrDisjuntorAberto = errors.New("runtimev5: disjuntor aberto")

const (
	esperaBase = 100 * time.Millisecond
	esperaTeto = 30 * time.Second
)

// Disjuntor corta chamadas depois de falhas seguidas. O relógio é injetado para o teste ser determinístico.
type Disjuntor struct {
	mu       sync.Mutex
	limiar   int
	janela   time.Duration
	agora    func() time.Time
	estado   string
	falhas   int
	abertoEm time.Time
}

// NovoDisjuntor cria o disjuntor fechado. O limiar conta falhas seguidas e a janela é a espera no estado aberto.
func NovoDisjuntor(limiar int, janela time.Duration, agora func() time.Time) *Disjuntor {
	return &Disjuntor{limiar: limiar, janela: janela, agora: agora, estado: "fechado"}
}

// Estado devolve fechado, aberto ou meio-aberto.
func (d *Disjuntor) Estado() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.estado
}

// Permitir diz se a chamada pode seguir. Passada a janela, o estado aberto vira meio-aberto e deixa uma sonda passar.
func (d *Disjuntor) Permitir() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.estado != "aberto" {
		return nil
	}
	if d.agora().Sub(d.abertoEm) < d.janela {
		return ErrDisjuntorAberto
	}
	d.estado = "meio-aberto"
	return nil
}

// Registrar anota o resultado da chamada. Sucesso fecha; falha no meio-aberto ou no limiar abre.
func (d *Disjuntor) Registrar(sucesso bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if sucesso {
		d.estado, d.falhas = "fechado", 0
		return
	}
	d.falhas++
	if d.estado == "meio-aberto" || d.falhas >= d.limiar {
		d.estado, d.abertoEm = "aberto", d.agora()
	}
}

// Espera devolve base*2^tentativa mais um jitter de até 50%, limitado pelo teto.
// A mesma tentativa e a mesma semente dão o mesmo valor.
func Espera(tentativa int, semente int64) time.Duration {
	tentativa = min(max(tentativa, 0), 20)
	exp := min(esperaBase<<tentativa, esperaTeto)
	gerador := rand.New(rand.NewPCG(uint64(semente), uint64(tentativa)))
	return exp + time.Duration(gerador.Int64N(int64(exp/2)))
}
