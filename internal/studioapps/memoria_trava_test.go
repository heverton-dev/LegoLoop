package studioapps

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// travaVelhaNaPasta deixa na pasta uma trava de agente morto (1 minuto de idade).
func travaVelhaNaPasta(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	trava := CaminhoMemoria(dir) + ".lock"
	if err := os.WriteFile(trava, []byte("agente morto"), 0o600); err != nil {
		t.Fatal(err)
	}
	velha := time.Now().Add(-time.Minute)
	if err := os.Chtimes(trava, velha, velha); err != nil {
		t.Fatal(err)
	}
	return trava
}

// TestTravaVelhaComVariosGravadoresNaoPerdePasso prova a corrida do roubo de trava velha: dois agentes viam a
// mesma trava velha, o primeiro a trocava pela sua e o segundo apagava a trava nova, e os dois gravavam juntos.
func TestTravaVelhaComVariosGravadoresNaoPerdePasso(t *testing.T) {
	const gravadores = 24
	for rodada := 0; rodada < 8; rodada++ {
		dir := filepath.Join(t.TempDir(), "o")
		travaVelhaNaPasta(t, dir)
		var wg sync.WaitGroup
		inicio := make(chan struct{})
		for i := 0; i < gravadores; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-inicio
				if err := MarcarPasso(dir, "o", fmt.Sprintf("p%02d", i), PassoConcluido, "", time.Now); err != nil {
					t.Errorf("p%02d: %v", i, err)
				}
			}()
		}
		close(inicio)
		wg.Wait()
		m, err := LerMemoria(dir)
		if err != nil || len(m.Passos) != gravadores {
			t.Fatalf("rodada %d: %d passos de %d (erro %v): houve perda por corrida", rodada, len(m.Passos), gravadores, err)
		}
	}
}
