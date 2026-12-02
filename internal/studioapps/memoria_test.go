package studioapps

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func relogio() func() time.Time {
	t := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	return func() time.Time { t = t.Add(time.Second); return t }
}

// A memória nasce no primeiro comando e não é apagada por um segundo início.
func TestMemoriaNasceNoPrimeiroComandoEPersiste(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "onda-x")
	m, criada, err := IniciarMemoria(dir, "onda-x", relogio())
	if err != nil || !criada || m.Onda != "onda-x" || m.SchemaVersion != SchemaMemoria {
		t.Fatalf("m=%+v criada=%v err=%v", m, criada, err)
	}
	if err := MarcarPasso(dir, "onda-x", "studio-apps iniciar", PassoConcluido, "modo harness", relogio()); err != nil {
		t.Fatal(err)
	}
	m2, criada2, err := IniciarMemoria(dir, "onda-x", relogio())
	if err != nil || criada2 {
		t.Fatalf("segundo início retoma, não recria: criada=%v err=%v", criada2, err)
	}
	if p := m2.Passos["studio-apps iniciar"]; p.Status != PassoConcluido || p.Detalhe != "modo harness" {
		t.Fatalf("o passo some no segundo início: %+v", m2.Passos)
	}
}

func TestMarcarPassoContaTentativasEGuardaOFim(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "o")
	ag := relogio()
	for _, st := range []string{PassoIniciado, PassoFalhou, PassoIniciado, PassoConcluido} {
		if err := MarcarPasso(dir, "o", "studio-audit uiux:agenda", st, "", ag); err != nil {
			t.Fatal(err)
		}
	}
	m, err := LerMemoria(dir)
	if err != nil {
		t.Fatal(err)
	}
	p := m.Passos["studio-audit uiux:agenda"]
	if p.Status != PassoConcluido || p.Tentativas != 2 || p.Inicio == "" || p.Fim == "" {
		t.Fatalf("passo: %+v", p)
	}
}

// Vários agentes no mesmo projeto: nenhum passo se perde.
func TestMarcarPassoEmParaleloNaoPerdeNenhumPasso(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "o")
	var wg sync.WaitGroup
	ids := []string{"a", "b", "c", "d", "e", "f", "g", "h"}
	for _, id := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := MarcarPasso(dir, "o", id, PassoConcluido, "", time.Now); err != nil {
				t.Errorf("%s: %v", id, err)
			}
		}()
	}
	wg.Wait()
	m, err := LerMemoria(dir)
	if err != nil || len(m.Passos) != len(ids) {
		t.Fatalf("passos=%d err=%v", len(m.Passos), err)
	}
}

func TestMemoriaIlegivelEOnda(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(CaminhoMemoria(dir), []byte("{corrompido"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LerMemoria(dir); !errors.Is(err, ErrMemoriaInvalida) {
		t.Fatalf("memória corrompida não é sobrescrita em silêncio: %v", err)
	}
	if err := MarcarPasso(dir, "o", "x", PassoConcluido, "", relogio()); !errors.Is(err, ErrMemoriaInvalida) {
		t.Fatalf("marcar sobre memória corrompida recusa: %v", err)
	}
	if _, err := LerMemoria(t.TempDir()); !errors.Is(err, ErrMemoriaAusente) {
		t.Fatalf("sem memória: %v", err)
	}
}

// Encerrar apaga a memória e só ela: os artefatos ficam.
func TestEncerrarMemoriaApagaSoAMemoria(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "o")
	if _, _, err := IniciarMemoria(dir, "o", relogio()); err != nil {
		t.Fatal(err)
	}
	artefato := filepath.Join(dir, "n01_studio_discovery", "wave_manifest.json")
	if err := os.MkdirAll(filepath.Dir(artefato), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(artefato, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := EncerrarMemoria(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(CaminhoMemoria(dir)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a memória deve sumir: %v", err)
	}
	if _, err := os.Stat(artefato); err != nil {
		t.Fatalf("os artefatos ficam: %v", err)
	}
	if err := EncerrarMemoria(dir); !errors.Is(err, ErrMemoriaAusente) {
		t.Fatalf("encerrar duas vezes avisa: %v", err)
	}
}

func TestTravaVelhaEResolvidaESemPastaFalha(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "o")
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
	if err := MarcarPasso(dir, "o", "x", PassoConcluido, "", time.Now); err != nil {
		t.Fatalf("trava velha de agente morto não pode bloquear: %v", err)
	}
	arq := filepath.Join(t.TempDir(), "arquivo")
	if err := os.WriteFile(arq, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := IniciarMemoria(filepath.Join(arq, "sub"), "o", time.Now); err == nil {
		t.Fatal("pasta impossível deve falhar")
	}
}
