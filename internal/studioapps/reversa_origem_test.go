package studioapps

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

type craftFalsoOnda struct{}

func (craftFalsoOnda) Disponivel() bool { return true }
func (craftFalsoOnda) Executar(_ context.Context, _ ...string) ([]byte, error) {
	return []byte(`{"triage":"ok"}`), nil
}

func TestIniciarEPrepararOndaViaOrigemReversa(t *testing.T) {
	destModo := t.TempDir()
	destSaida := t.TempDir()
	alvoDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(alvoDir, "main.js"), []byte("export default 1"), 0o644); err != nil {
		t.Fatal(err)
	}
	mestre := filepath.Join(t.TempDir(), "spec_v8.md")
	if err := os.WriteFile(mestre, []byte("# spec v8\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	resInit, err := Iniciar(context.Background(), Config{
		Origem:            string(OrigemReversa),
		AlvoReversa:       alvoDir,
		TipoAlvoReversa:   "electron",
		BaseLegalReversa:  "software_proprio",
		QuebrarVendorLock: true,
		Modo:              string(ModoHarness),
		Via:               ViaCLI,
		Dest:              destModo,
		Mestre:            mestre,
	}, Deps{})
	if err != nil {
		t.Fatalf("Iniciar reversa falhou: %v", err)
	}
	if resInit.Escolha == nil || resInit.Escolha.Origem != OrigemReversa || !resInit.Escolha.QuebrarVendorLock {
		t.Fatalf("escolha inesperada: %+v", resInit.Escolha)
	}

	resOnda, err := PrepararOnda(ConfigPrepararOnda{
		DirModo:       destModo,
		DirSaida:      destSaida,
		NomeApp:       "studio-reverso",
		ExecutorCraft: craftFalsoOnda{},
	})
	if err != nil {
		t.Fatalf("PrepararOnda reversa falhou: %v", err)
	}
	if resOnda.UsarDiscovery || resOnda.Reversa == nil {
		t.Fatalf("esperava resultado de reversa, obteve %+v", resOnda)
	}
	if resOnda.Reversa.ArquivosLidos != 1 || !resOnda.Reversa.CraftUtilizado {
		t.Fatalf("extracao inesperada: %+v", resOnda.Reversa)
	}
}
