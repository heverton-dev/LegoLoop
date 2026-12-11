package trava

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestSoltarSoRemoveATravaDoDono prova que o dono de uma trava roubada não apaga a trava do novo dono.
func TestSoltarSoRemoveATravaDoDono(t *testing.T) {
	trava := filepath.Join(t.TempDir(), "M.json.lock")
	dono, err := tomar(trava)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tomar(trava); !errors.Is(err, errOcupada) {
		t.Fatalf("segunda tomada devia dar errOcupada, deu %v", err)
	}
	if err := soltar(trava, "outro-dono"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(trava); err != nil {
		t.Fatalf("quem não é dono não pode apagar a trava: %v", err)
	}
	if err := soltar(trava, dono); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(trava); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("o dono devia soltar a trava, stat deu %v", err)
	}
	if err := soltar(trava, dono); err != nil {
		t.Fatalf("soltar trava que sumiu não é erro: %v", err)
	}
}

// TestRoubarSeVelhaIgnoraTravaNova prova que a trava recente fica no lugar.
func TestRoubarSeVelhaIgnoraTravaNova(t *testing.T) {
	trava := filepath.Join(t.TempDir(), "M.json.lock")
	if _, err := tomar(trava); err != nil {
		t.Fatal(err)
	}
	if err := roubarSeVelha(trava); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(trava); err != nil {
		t.Fatalf("trava recente não pode ser roubada: %v", err)
	}
}

// TestComComTravaVelhaNaoPerdeSoma prova a exclusão mútua: 24 gravadores somam 1 num contador em arquivo,
// partindo de uma trava de agente morto. Se a exclusão falhar, a soma fica abaixo de 24.
func TestComComTravaVelhaNaoPerdeSoma(t *testing.T) {
	const gravadores = 24
	for rodada := 0; rodada < 8; rodada++ {
		dir := filepath.Join(t.TempDir(), "o")
		trava := filepath.Join(dir, "C.lock")
		contador := filepath.Join(dir, "C.txt")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(trava, []byte("agente morto"), 0o600); err != nil {
			t.Fatal(err)
		}
		velha := time.Now().Add(-time.Minute)
		if err := os.Chtimes(trava, velha, velha); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(contador, []byte("0"), 0o600); err != nil {
			t.Fatal(err)
		}
		var wg sync.WaitGroup
		inicio := make(chan struct{})
		for i := 0; i < gravadores; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-inicio
				if err := Com(trava, func() error { return somarUm(contador) }); err != nil {
					t.Errorf("gravador: %v", err)
				}
			}()
		}
		close(inicio)
		wg.Wait()
		raw, err := os.ReadFile(contador)
		if err != nil || strings.TrimSpace(string(raw)) != strconv.Itoa(gravadores) {
			t.Fatalf("rodada %d: contador %q, esperado %d (erro %v)", rodada, raw, gravadores, err)
		}
	}
}

func somarUm(contador string) error {
	raw, err := os.ReadFile(contador)
	if err != nil {
		return err
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil {
		return err
	}
	time.Sleep(time.Millisecond)
	return os.WriteFile(contador, []byte(strconv.Itoa(n+1)), 0o600)
}
