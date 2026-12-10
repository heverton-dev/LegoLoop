package runtimev5_test

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/runtimev5"
)

// TestArmazem prova que só uma chamada vence a corrida e que o banco reaberto continua recusando a chave.
func TestArmazem(t *testing.T) {
	dir := t.TempDir()
	a, err := runtimev5.AbrirArmazem(dir)
	if err != nil {
		t.Fatal(err)
	}
	if modo := a.ModoJournal(); modo != "wal" {
		t.Fatalf("journal_mode %q, esperado wal", modo)
	}
	chave := runtimev5.Chave("run1", "n1", "1.0.0", "abc")
	var novas atomic.Int32
	var fim sync.WaitGroup
	for range 20 {
		fim.Add(1)
		go func() {
			defer fim.Done()
			nova, err := a.Registrar(chave)
			if err != nil {
				t.Error(err)
				return
			}
			if nova {
				novas.Add(1)
			}
		}()
	}
	fim.Wait()
	if novas.Load() != 1 {
		t.Fatalf("%d chamadas receberam true, esperado 1", novas.Load())
	}
	if err := a.Fechar(); err != nil {
		t.Fatal(err)
	}
	b, err := runtimev5.AbrirArmazem(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()
	if nova, err := b.Registrar(chave); err != nil || nova {
		t.Errorf("banco reaberto: nova=%v err=%v, esperado false", nova, err)
	}
	if nova, err := b.Registrar(runtimev5.Chave("run1", "n2", "1.0.0", "abc")); err != nil || !nova {
		t.Errorf("chave diferente: nova=%v err=%v, esperado true", nova, err)
	}
}
