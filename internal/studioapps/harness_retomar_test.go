package studioapps

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/studioarchitect"
)

func itemDe(t *testing.T, r ReciboHarness, slug string) ItemHarness {
	t.Helper()
	for _, it := range r.Itens {
		if it.Slug == slug {
			return it
		}
	}
	t.Fatalf("item %s ausente", slug)
	return ItemHarness{}
}

// Retomada: o app já aprovado, com o zip intacto, não volta ao architect (não gasta token de novo).
func TestExecutarOndaRetomaSemRefazerOsAppsAprovados(t *testing.T) {
	cfg := ondaDeTeste(t, "alfa", "beta", "gama")
	var r1 registroOnda
	if _, err := ExecutarOnda(context.Background(), cfg, depsOnda(&r1, "beta")); err == nil {
		t.Fatal("o beta deve reprovar na 1ª rodada")
	}
	var r2 registroOnda
	rec, err := ExecutarOnda(context.Background(), cfg, depsOnda(&r2, ""))
	if err != nil || rec.Status != "aprovado" {
		t.Fatalf("2ª rodada: %+v %v", rec, err)
	}
	if !slices.Equal(r2.fabricados, []string{"beta", "gama"}) {
		t.Fatalf("só beta e gama voltam ao architect: %v", r2.fabricados)
	}
	alfa := itemDe(t, rec, "studio-alfa")
	if alfa.Status != "aprovado" || !alfa.Retomado || alfa.SHA256 == "" || itemDe(t, rec, "studio-beta").Retomado {
		t.Fatalf("alfa deve vir retomado, beta não: %+v", rec.Itens)
	}
}

func TestExecutarOndaRefazDeNovoQuandoOZipSumiuOuMudou(t *testing.T) {
	cfg := ondaDeTeste(t, "alfa", "beta")
	var r1 registroOnda
	rec, err := ExecutarOnda(context.Background(), cfg, depsOnda(&r1, ""))
	if err != nil {
		t.Fatal(err)
	}
	zipAlfa := filepath.FromSlash(itemDe(t, rec, "studio-alfa").Zip)
	zipBeta := filepath.FromSlash(itemDe(t, rec, "studio-beta").Zip)
	if err := os.Remove(zipAlfa); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(zipBeta, []byte("zip adulterado"), 0o600); err != nil {
		t.Fatal(err)
	}
	var r2 registroOnda
	if _, err := ExecutarOnda(context.Background(), cfg, depsOnda(&r2, "")); err != nil || !slices.Equal(r2.fabricados, []string{"alfa", "beta"}) {
		t.Fatalf("zip ausente ou alterado refaz o app: %v %v", r2.fabricados, err)
	}
}

func TestExecutarOndaRefazerIgnoraARetomada(t *testing.T) {
	cfg := ondaDeTeste(t, "alfa", "beta")
	var r1 registroOnda
	if _, err := ExecutarOnda(context.Background(), cfg, depsOnda(&r1, "")); err != nil {
		t.Fatal(err)
	}
	cfg.Refazer = true
	var r2 registroOnda
	if _, err := ExecutarOnda(context.Background(), cfg, depsOnda(&r2, "")); err != nil || len(r2.fabricados) != 2 {
		t.Fatalf("--refazer roda tudo: %v %v", r2.fabricados, err)
	}
}

func TestExecutarOndaComReciboAnteriorIlegivelComecaDoZero(t *testing.T) {
	cfg := ondaDeTeste(t, "alfa")
	if err := os.WriteFile(filepath.Join(cfg.Dest, ArquivoHarnessReceipt), []byte("{corrompido"), 0o600); err != nil {
		t.Fatal(err)
	}
	var r registroOnda
	if _, err := ExecutarOnda(context.Background(), cfg, depsOnda(&r, "")); err != nil || len(r.fabricados) != 1 {
		t.Fatalf("recibo ilegível não impede a rodada: %v %v", r.fabricados, err)
	}
}

func TestExecutarOndaRetomadaMantemOReciboCompletoSemTokenGasto(t *testing.T) {
	cfg := ondaDeTeste(t, "alfa", "beta")
	var r1 registroOnda
	if _, err := ExecutarOnda(context.Background(), cfg, depsOnda(&r1, "")); err != nil {
		t.Fatal(err)
	}
	var r2 registroOnda
	rec, err := ExecutarOnda(context.Background(), cfg, depsOnda(&r2, ""))
	if err != nil || len(r2.fabricados) != 0 || len(r2.classificados) != 0 {
		t.Fatalf("nada a refazer: fabricados=%v classificados=%d err=%v", r2.fabricados, len(r2.classificados), err)
	}
	for _, it := range rec.Itens {
		if !it.Retomado || !strings.HasSuffix(it.Zip, ".zip") {
			t.Fatalf("todos retomados: %+v", rec.Itens)
		}
	}
}

// O architect (Classificar) exige repositório git: o repo precisa existir na pasta do app antes dele rodar.
func TestExecutarOndaCriaORepoGitAntesDoClassificar(t *testing.T) {
	cfg := ondaDeTeste(t, "alfa")
	var r registroOnda
	deps := depsOnda(&r, "")
	classificar := deps.Classificar
	temRepo := false
	deps.Classificar = func(c studioarchitect.Config) (studioarchitect.Classificacao, error) {
		_, err := os.Stat(filepath.Join(c.Dest, ".git"))
		temRepo = err == nil
		return classificar(c)
	}
	if _, err := ExecutarOnda(context.Background(), cfg, deps); err != nil {
		t.Fatal(err)
	}
	if !temRepo {
		t.Fatal("o repositório git deve existir antes do Classificar")
	}
}

func TestExecutarOndaLimpaArtefatosParciaisDeAppReprovado(t *testing.T) {
	cfg := ondaDeTeste(t, "alfa")
	var r1 registroOnda
	if _, err := ExecutarOnda(context.Background(), cfg, depsOnda(&r1, "alfa")); err == nil {
		t.Fatal("esperava reprovação de alfa na primeira rodada")
	}
	dirAlfa := filepath.Join(cfg.Dest, "alfa")
	if err := os.WriteFile(filepath.Join(dirAlfa, "fundacao.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	var r2 registroOnda
	if _, err := ExecutarOnda(context.Background(), cfg, depsOnda(&r2, "")); err != nil {
		t.Fatalf("esperava sucesso na retomada: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dirAlfa, "fundacao.json")); !os.IsNotExist(err) {
		t.Fatalf("fundacao.json parcial deveria ter sido removido antes da nova tentativa: %v", err)
	}
}
