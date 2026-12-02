package studiodeploy

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestDepsSmokeReaisMontaODestinoDoEnv(t *testing.T) {
	dir := t.TempDir()
	env := filepath.Join(dir, ".env")
	if err := os.WriteFile(env, []byte("VPS_PESSOAL_HOST=vps.exemplo.com\nVPS_PESSOAL_USER=deploy\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	d, err := DepsSmokeReais(env, "PESSOAL", "")
	if err != nil || d.Destino != "deploy@vps.exemplo.com" || d.SSH.Executar == nil {
		t.Fatalf("deps=%+v err=%v", d, err)
	}
	semHost := filepath.Join(dir, "sem-host.env")
	if err := os.WriteFile(semHost, []byte("VPS_PESSOAL_USER=deploy\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := DepsSmokeReais(semHost, "PESSOAL", ""); !errors.Is(err, ErrConfigIncompleta) {
		t.Fatalf("sem host: %v", err)
	}
	if _, err := DepsSmokeReais(filepath.Join(dir, "falta.env"), "PESSOAL", ""); !errors.Is(err, ErrConfigIncompleta) {
		t.Fatalf("sem arquivo: %v", err)
	}
}
