package studioaudit

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func slugsHostis() []string {
	return []string{"../jaula-evil", "..\\jaula-evil", "a/b", "", "Agenda", filepath.Join(os.TempDir(), "jaula-abs")}
}

// AC-NF.2: slug com .. ou caminho absoluto é recusado por todas as auditorias, sem gravar nada.
func TestJaulaAuditoriasRecusamSlugHostil(t *testing.T) {
	sha := strings.Repeat("a", 64)
	for _, slug := range slugsHostis() {
		raiz := t.TempDir()
		dest, recibos := filepath.Join(raiz, "projeto"), filepath.Join(raiz, "recibos")
		if err := os.MkdirAll(dest, 0o755); err != nil {
			t.Fatal(err)
		}
		ctx := context.Background()
		_, e1 := RodarUIUX(ctx, ConfigUIUX{Dest: dest, DirRecibos: recibos, Slug: slug, SHA256Pacote: sha})
		_, e2 := RodarCiber(ctx, ConfigCiber{Dest: dest, DirRecibos: recibos, Slug: slug, SHA256Pacote: sha}, DepsCiber{})
		_, e3 := RodarEstresse(ctx, ConfigEstresse{Dest: dest, DirRecibos: recibos, Slug: slug, SHA256Pacote: sha, Tier: 1, Timeout: 20 * time.Second}, DepsEstresse{})
		for i, err := range []error{e1, e2, e3} {
			if !errors.Is(err, ErrReciboInvalido) {
				t.Fatalf("slug %q, auditoria %d: deve recusar com ErrReciboInvalido: %v", slug, i, err)
			}
		}
		if _, err := os.Stat(recibos); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("slug %q: não pode gravar recibo: %v", slug, err)
		}
	}
}

// AC-NF.2: o estresse não escreve fora da pasta de dados temporária, nem com slug traiçoeiro.
func TestJaulaEstresseNaoEscreveForaDaPastaDeDados(t *testing.T) {
	fora := filepath.Join(os.TempDir(), "jaula-evil_data.json")
	t.Cleanup(func() {
		if err := os.Remove(fora); err != nil && !errors.Is(err, os.ErrNotExist) {
			t.Errorf("limpar %s: %v", fora, err)
		}
	})
	cfg := ConfigEstresse{Dest: t.TempDir(), DirRecibos: t.TempDir(), Slug: "../jaula-evil", SHA256Pacote: strings.Repeat("a", 64), Tier: 1, Timeout: 20 * time.Second}
	if _, err := RodarEstresse(context.Background(), cfg, DepsEstresse{}); err == nil {
		t.Fatal("slug com .. deve falhar")
	}
	if _, err := os.Stat(fora); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("o estresse escreveu fora da pasta de dados: %v", err)
	}
}

// AC-NF.2: o arquivo de correções e o recibo ficam dentro da pasta pedida.
func TestJaulaCorrecoesERecibosFicamNaPastaPedida(t *testing.T) {
	raiz := t.TempDir()
	dir := filepath.Join(raiz, "auditoria")
	r := reciboCom(t, TipoUIUX, Check{ID: "axe", Status: StatusReprovado, Detalhe: "x"})
	cam, _, err := GerarCorrecoes(dir, "agenda", []Recibo{r})
	if err != nil || filepath.Dir(cam) != dir {
		t.Fatalf("correções fora da pasta: %s %v", cam, err)
	}
	for _, slug := range slugsHostis() {
		if _, _, err := GerarCorrecoes(dir, slug, []Recibo{r}); err == nil {
			t.Fatalf("slug %q deve ser recusado", slug)
		}
	}
}
