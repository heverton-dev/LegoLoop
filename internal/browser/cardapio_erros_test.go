package browser

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestGravarAtomicoFalhaNoRenameELimpaOTemporario(t *testing.T) {
	home := t.TempDir()
	cam := CaminhoCardapio(home)
	if err := os.MkdirAll(filepath.Join(cam, "filho"), 0o755); err != nil {
		t.Fatal(err)
	}
	c := Cardapio{SchemaVersion: SchemaCardapio}
	if err := c.Salvar(home); err == nil {
		t.Fatal("rename sobre pasta cheia deve falhar")
	}
	entradas, _ := os.ReadDir(filepath.Dir(cam))
	for _, e := range entradas {
		if e.Name() != "studio_cardapio.json" {
			t.Fatalf("temporário não removido: %s", e.Name())
		}
	}
}

func TestLimparArquivoTmpCombinaOsErros(t *testing.T) {
	causa := errors.New("causa")
	dir := t.TempDir()
	f, err := os.CreateTemp(dir, "x")
	if err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	if got := limparArquivoTmp(f, f.Name(), causa); !errors.Is(got, causa) {
		t.Fatalf("deve preservar a causa: %v", got)
	}
	cheia := filepath.Join(dir, "cheia")
	if err := os.MkdirAll(filepath.Join(cheia, "filho"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := limparArquivoTmp(nil, cheia, causa); !errors.Is(got, causa) || got.Error() == causa.Error() {
		t.Fatalf("falha ao remover deve ser citada: %v", got)
	}
	if got := limparArquivoTmp(nil, filepath.Join(dir, "nao-existe"), causa); got != causa {
		t.Fatalf("arquivo ausente não muda a causa: %v", got)
	}
}

func TestCardapioErrosDeLeituraEDeConta(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(CaminhoCardapio(home), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := CarregarCardapio(home); err == nil || errors.Is(err, ErrCardapioInvalido) {
		t.Fatalf("pasta no lugar do arquivo é erro de E/S: %v", err)
	}
	ruim := t.TempDir()
	if err := os.WriteFile(filepath.Join(ruim, "Local State"), []byte("{nao json"), 0o600); err != nil {
		t.Fatal(err)
	}
	c := Cardapio{SchemaVersion: SchemaCardapio}
	if _, err := c.Registrar(ruim, "x", "chatgpt", "", t0); err == nil || errors.Is(err, ErrPerfilNaoEncontrado) {
		t.Fatalf("Local State inválido: %v", err)
	}
}

func TestPerfisErrosDeArquivo(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "Local State"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := ListarPerfis(dir); err == nil {
		t.Fatal("Local State como pasta deve falhar")
	}
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Dir(CaminhoEstado(home)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(CaminhoEstado(home), []byte("{nao json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := CarregarEstado(home); err == nil {
		t.Fatal("estado inválido deve falhar")
	}
	if _, _, err := SelecionarPerfil(home, dir, "x"); err == nil {
		t.Fatal("selecionar com Local State ilegível deve falhar")
	}
	bom := localStateDeTeste(t)
	if _, _, err := SelecionarPerfil(t.TempDir(), bom, "Claudia"); err != nil {
		t.Fatalf("selecionar válido: %v", err)
	}
	arq := filepath.Join(t.TempDir(), "arquivo")
	_ = os.WriteFile(arq, []byte("x"), 0o600)
	if _, _, err := SelecionarPerfil(arq, bom, "Claudia"); err == nil {
		t.Fatal("salvar estado sob um arquivo deve falhar")
	}
}

func TestResolverHomeSemVariaveis(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	if got := resolverHome(""); got != "" {
		t.Skipf("o sistema resolve o home sem variáveis: %s", got)
	}
}
