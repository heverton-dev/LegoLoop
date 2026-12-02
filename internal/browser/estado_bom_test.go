package browser

import (
	"os"
	"path/filepath"
	"testing"
)

// Achado: editores do Windows gravam BOM UTF-8; o estado deve carregar mesmo assim.
func TestCarregarEstadoAceitaBOMUTF8(t *testing.T) {
	home := t.TempDir()
	cam := CaminhoEstado(home)
	if err := os.MkdirAll(filepath.Dir(cam), 0o755); err != nil {
		t.Fatal(err)
	}
	conteudo := "\xef\xbb\xbf{\"schema_version\":\"" + SchemaEstadoNavegador + "\",\"porta\":9333}"
	if err := os.WriteFile(cam, []byte(conteudo), 0o600); err != nil {
		t.Fatal(err)
	}
	est, err := CarregarEstado(home)
	if err != nil || est.Porta != 9333 {
		t.Fatalf("estado com BOM: %+v %v", est, err)
	}
}
