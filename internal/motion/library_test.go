package motion

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func escreverArquivo(t *testing.T, caminho, conteudo string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(caminho), err)
	}
	if err := os.WriteFile(caminho, []byte(conteudo), 0o644); err != nil {
		t.Fatalf("write %s: %v", caminho, err)
	}
}

func fixtureBiblioteca(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "library")
	for _, nome := range []string{
		"theme.tsx", "CanvasBoardGridScene.tsx",
		"DepthChatBackdropScene.tsx", "BrandScoreCardScene.tsx",
	} {
		escreverArquivo(t, filepath.Join(dir, nome), "export const X = 1;\n")
	}
	return dir
}

func TestParseStyleDecodeExtraiArquetipos(t *testing.T) {
	dir := t.TempDir()
	caminho := filepath.Join(dir, "2026-11-30_STYLE_T.json")
	conteudo := `{"arquetipos_de_motion":[{"id":"A_lower_third_cards"},{"id":"B_social_proof_cloud"},{"id":"C_feature_glass_panel"}]}`
	escreverArquivo(t, caminho, conteudo)

	got, err := ParseStyleDecode(caminho)
	if err != nil {
		t.Fatalf("ParseStyleDecode: %v", err)
	}
	ids := got.IDs()
	want := []string{"A_lower_third_cards", "B_social_proof_cloud", "C_feature_glass_panel"}
	if len(ids) != len(want) {
		t.Fatalf("esperava %d arquetipos, obtive %v", len(want), ids)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("posicao %d: esperava %s, obtive %s", i, want[i], ids[i])
		}
	}
}

func TestParseStyleDecodeNotasViramFallback(t *testing.T) {
	dir := t.TempDir()
	caminho := filepath.Join(dir, "notas.md")
	escreverArquivo(t, caminho, "- ritmo rapido\n- entrada ease-out\n")

	got, err := ParseStyleDecode(caminho)
	if err != nil {
		t.Fatalf("ParseStyleDecode: %v", err)
	}
	if len(got.IDs()) != 0 {
		t.Fatalf("notas em markdown nao devem gerar arquetipos: %v", got.IDs())
	}
	if len(got.Notas) != 2 {
		t.Fatalf("esperava 2 notas, obtive %v", got.Notas)
	}
}

func TestBuildScenePlanMontaBlocosPorArquetipo(t *testing.T) {
	app := BrandApplication{
		Brand:      BrandConfig{Channel: "LegoLoop", FPS: 30},
		Arquetipos: []string{"A_lower_third_cards", "B_social_proof_cloud", "C_feature_glass_panel"},
	}
	script := "linha um com varias palavras aqui\nlinha dois tambem tem palavras\nlinha tres ainda mais palavras"
	plan := BuildScenePlan(script, app)

	if len(plan.Blocos) != 3 {
		t.Fatalf("esperava 3 blocos, obtive %d", len(plan.Blocos))
	}
	total := 0.0
	for i, b := range plan.Blocos {
		if b.Arquetipo != app.Arquetipos[i] {
			t.Errorf("bloco %d: arquetipo %s, esperava %s", i, b.Arquetipo, app.Arquetipos[i])
		}
		if len(b.Textos) == 0 {
			t.Errorf("bloco %d sem textos", i)
		}
		if b.StartSec > 0 && b.StartSec+1e-9 < total {
			t.Errorf("bloco %d inicia %.2f antes do fim acumulado %.2f", i, b.StartSec, total)
		}
		total = b.StartSec + b.DurationSec
	}
	if len(plan.Scenes) != 3 {
		t.Fatalf("cenas devem continuar em 3, obtive %d", len(plan.Scenes))
	}
}

func TestGenerateRemotionBundleCopiaPecasDaBiblioteca(t *testing.T) {
	lib := fixtureBiblioteca(t)
	out := t.TempDir()
	plan := ScenePlan{
		Brand:      BrandConfig{Channel: "LegoLoop", Colors: []string{"#0F172A", "#F8FAFC", "#F59E0B"}, Font: "Montserrat", Format: "1920x1080", FPS: 30},
		Arquetipos: []string{"A_lower_third_cards"},
		Blocos:     []Bloco{{Arquetipo: "A_lower_third_cards", Textos: []string{"titulo"}, DurationSec: 2, StartSec: 0}},
	}

	bundle, err := generateRemotionBundle(out, plan, 0, lib)
	if err != nil {
		t.Fatalf("generateRemotionBundle: %v", err)
	}
	for _, nome := range []string{"theme.tsx", "CanvasBoardGridScene.tsx"} {
		if _, err := os.Stat(filepath.Join(bundle, "src", "library", nome)); err != nil {
			t.Errorf("peca %s nao copiada: %v", nome, err)
		}
	}
	bruto, err := os.ReadFile(filepath.Join(bundle, "src", "recreations", "SceneComposition.tsx"))
	if err != nil {
		t.Fatalf("composicao ilegivel: %v", err)
	}
	tsx := string(bruto)
	for _, trecho := range []string{"../library/CanvasBoardGridScene", "CanvasBoardGridScene", "BrandTheme"} {
		if !strings.Contains(tsx, trecho) {
			t.Errorf("composicao sem %q", trecho)
		}
	}
	if !strings.Contains(tsx, "#F59E0B") {
		t.Errorf("composicao sem o acento da marca")
	}
}
