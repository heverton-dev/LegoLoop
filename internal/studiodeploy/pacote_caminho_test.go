package studiodeploy

import (
	"archive/zip"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestInspecionarZipRecusaCaminhoComPontoPonto(t *testing.T) {
	cam := filepath.Join(t.TempDir(), "mau.zip")
	f, err := os.Create(cam)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	ent, err := w.Create("../fora.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ent.Write([]byte("x")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := InspecionarEValidarZip(cam); !errors.Is(err, ErrPacoteInvalido) {
		t.Fatalf("caminho com ..: %v", err)
	}
}
