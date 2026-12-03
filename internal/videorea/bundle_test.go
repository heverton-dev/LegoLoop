package videorea_test

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/heverton-dev/LegoLoop/internal/brain"
	"github.com/heverton-dev/LegoLoop/internal/caminhos"
	"github.com/heverton-dev/LegoLoop/internal/interview"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/videorea"
)

func TestTargetBundlePaths(t *testing.T) {
	baseDir := filepath.Join("docs", "videorea")
	slug := "legoloop-video-tutorial-3d"

	bundle, err := videorea.NewTargetBundle(baseDir, slug)
	if err != nil {
		t.Fatal(err)
	}
	if bundle.Slug != slug {
		t.Fatalf("esperava slug %q, obteve %q", slug, bundle.Slug)
	}

	expectedBase := filepath.Join(baseDir, slug)
	if bundle.BaseDir != expectedBase {
		t.Errorf("BaseDir esperado %q, obteve %q", expectedBase, bundle.BaseDir)
	}
	if bundle.ScratchDir != filepath.Join(expectedBase, "scratch") {
		t.Errorf("ScratchDir incorreto: %s", bundle.ScratchDir)
	}
	if bundle.GovernanceDir != filepath.Join(expectedBase, "governance") {
		t.Errorf("GovernanceDir incorreto: %s", bundle.GovernanceDir)
	}
	if bundle.BookDir != filepath.Join(expectedBase, "book") {
		t.Errorf("BookDir incorreto: %s", bundle.BookDir)
	}
	if filepath.Dir(bundle.ProcessoDir()) != expectedBase {
		t.Errorf("ProcessoDir incorreto: %s", bundle.ProcessoDir())
	}
	if bundle.OriginalMatrixPath != filepath.Join(expectedBase, "original_matrix.json") {
		t.Errorf("OriginalMatrixPath incorreto: %s", bundle.OriginalMatrixPath)
	}
	if bundle.SkillDir != filepath.Join(expectedBase, "skill") {
		t.Errorf("SkillDir incorreto: %s", bundle.SkillDir)
	}
}

func TestTargetBundleMaterializeAndProject(t *testing.T) {
	tempRoot := t.TempDir()
	baseDir := filepath.Join(tempRoot, "docs", "videorea")
	slug := "legoloop-video-auto-cut"

	report := &videorea.CurationReport{
		SuggestedName: slug,
		OriginalCost:  "R$ 250,00/mes",
		SovereignCost: "R$ 0,00/mes",
		Replacements: map[string]string{
			"Premiere": "FFmpeg + Remotion",
		},
		Approved: true,
	}

	bundle, err := videorea.MaterializeAndProject(report, baseDir, tempRoot)
	if err != nil {
		t.Fatalf("MaterializeAndProject falhou: %v", err)
	}

	// 1. Verificar diretórios internos do bundle
	dirsToCheck := []string{
		bundle.ScratchDir,
		bundle.GovernanceDir,
		bundle.BookDir,
		bundle.ProcessoDir(),
		bundle.SkillDir,
	}
	for _, d := range dirsToCheck {
		if fi, err := os.Stat(d); os.IsNotExist(err) || !fi.IsDir() {
			t.Errorf("diretório do bundle não foi criado: %s", d)
		}
	}

	// 2. Verificar arquivos essenciais no bundle
	filesToCheck := []string{
		filepath.Join(bundle.BookDir, "livro.json"),
		filepath.Join(bundle.BookDir, "partes", "00-frontmatter.md"),
		filepath.Join(bundle.BookDir, "partes", "01-fundacao.md"),
		caminhos.CaminhoDAG(bundle.ProcessoDir()),
		filepath.Join(bundle.ProcessoDir(), "fixture_3s.mp4"),
		filepath.Join(bundle.SkillDir, "SKILL.md"),
		bundle.OriginalMatrixPath,
	}
	for _, f := range filesToCheck {
		if _, err := os.Stat(f); os.IsNotExist(err) {
			t.Errorf("arquivo essencial do bundle não existe: %s", f)
		}
	}

	// 3. Verificar Projeção Canônica na raiz do LegoLoop
	canonicalDAG := filepath.Join(tempRoot, caminhos.DirProcessos, slug, caminhos.ArquivoDAG)
	if _, err := os.Stat(canonicalDAG); os.IsNotExist(err) {
		t.Errorf("projeção canônica do DAG não encontrada: %s", canonicalDAG)
	}

	canonicalSkill := filepath.Join(tempRoot, "skills", slug, "SKILL.md")
	if _, err := os.Stat(canonicalSkill); os.IsNotExist(err) {
		t.Errorf("projeção canônica da Skill não encontrada: %s", canonicalSkill)
	}

	canonicalBook := filepath.Join(tempRoot, "docs", "books", slug, "livro.json")
	if _, err := os.Stat(canonicalBook); os.IsNotExist(err) {
		t.Errorf("projeção canônica do Livro não encontrada: %s", canonicalBook)
	}
}

func TestMaterializeAndProject_GravaMatrizOriginalCompleta(t *testing.T) {
	tempRoot := t.TempDir()
	baseDir := filepath.Join(tempRoot, "docs", "videorea")
	slug := "legoloop-minimax-h3-local"

	report := &videorea.CurationReport{
		SuggestedName: slug,
		VideoTitle:    "Adeus IAs pagas: Nova IA gera videos em PC fraco",
		OriginalCost:  "R$ 0,00/mes",
		SovereignCost: "R$ 0,00/mes",
		OriginalMatrix: &videorea.OriginalMatrix{
			VideoTitle:       "Adeus IAs pagas: Nova IA gera videos em PC fraco",
			TotalMonthlyCost: "R$ 0,00/mes",
			Tools: []videorea.OriginalTool{
				{Name: "ComfyUI", IsFree: true, CostTier: "R$ 0,00 (Gratuito/Aberto)"},
				{Name: "MiniMax H3", IsFree: true, CostTier: "R$ 0,00 (Gratuito/Aberto)"},
				{Name: "FLUX", IsFree: true, CostTier: "R$ 0,00 (Gratuito/Aberto)"},
			},
			OriginalSteps: []string{"Execucao local via ComfyUI Portable"},
		},
		Approved: true,
	}

	bundle, err := videorea.MaterializeAndProject(report, baseDir, tempRoot)
	if err != nil {
		t.Fatalf("MaterializeAndProject falhou: %v", err)
	}

	data, err := os.ReadFile(bundle.OriginalMatrixPath)
	if err != nil {
		t.Fatalf("lendo original_matrix.json: %v", err)
	}
	var matrix videorea.OriginalMatrix
	if err := json.Unmarshal(data, &matrix); err != nil {
		t.Fatalf("parse original_matrix.json: %v", err)
	}
	if len(matrix.Tools) != 3 {
		t.Errorf("esperava 3 ferramentas gravadas, obteve %d (%s)", len(matrix.Tools), data)
	}
	if matrix.VideoTitle != report.VideoTitle {
		t.Errorf("video_title do arquivo esperado %q, obteve %q", report.VideoTitle, matrix.VideoTitle)
	}
}

func TestTargetBundle_DAGValidoEAntiStub(t *testing.T) {
	tempRoot := t.TempDir()
	baseDir := filepath.Join(tempRoot, "docs", "videorea")
	slug := "legoloop-video-antistub"

	report := &videorea.CurationReport{
		SuggestedName: slug,
		VideoTitle:    "Tutorial Motion Soberano",
		OriginalCost:  "R$ 300,00/mes",
		SovereignCost: "R$ 0,00/mes",
		Approved:      true,
	}

	bundle, err := videorea.MaterializeAndProject(report, baseDir, tempRoot)
	if err != nil {
		t.Fatalf("MaterializeAndProject falhou: %v", err)
	}

	// 1. DAG gerado deve ser válido segundo o parser oficial do LegoLoop
	dagPath := caminhos.CaminhoDAG(bundle.ProcessoDir())
	dagData, err := os.ReadFile(dagPath)
	if err != nil {
		t.Fatalf("lendo %s: %v", caminhos.ArquivoDAG, err)
	}
	parsedDAG, err := dag.Parse(dagData)
	if err != nil {
		t.Fatalf("DAG gerado é inválido segundo dag.Parse: %v", err)
	}
	if len(parsedDAG.Nodes) == 0 {
		t.Errorf("DAG não pode ter lista de nós vazia")
	}

	// 2. Governança não pode ter arquivos esqueléticos / stubs (< 200 bytes)
	// Os arquivos de governança usam o nome datado YYYY-MM-DD_TIPO_TEMA; alias sem data não existe.
	govFiles := map[string]string{"INTENT": ".md", "SPEC": ".md", "PLAN": ".md", "ROUTE": ".json"}
	for tipo, ext := range govFiles {
		achados, _ := filepath.Glob(filepath.Join(bundle.GovernanceDir, "????-??-??_"+tipo+"_*"+ext))
		if len(achados) != 1 {
			t.Errorf("esperava 1 arquivo datado de %s na governança, achou %d", tipo, len(achados))
			continue
		}
		if _, err := os.Stat(filepath.Join(bundle.GovernanceDir, tipo+ext)); err == nil {
			t.Errorf("alias sem data %s%s não pode existir", tipo, ext)
		}
		gf, p := filepath.Base(achados[0]), achados[0]
		info, err := os.Stat(p)
		if err != nil {
			t.Errorf("arquivo de governança %s não encontrado: %v", gf, err)
			continue
		}
		if info.Size() < 200 {
			content, _ := os.ReadFile(p)
			t.Errorf("arquivo %s é um stub esquelético (< 200 bytes, tam: %d):\n%s", gf, info.Size(), string(content))
		}
	}
}

func TestBundlePathJailSecurity(t *testing.T) {
	base := t.TempDir()
	invalid := []string{"../../escapes", "..", "a/../../b", "", "/abs", "a/b", `a\b`}
	for _, slug := range invalid {
		if _, err := videorea.SanitizeBundlePath(base, slug); err == nil {
			t.Errorf("slug %q deve ser rejeitado", slug)
		}
		if _, err := videorea.NewTargetBundle(base, slug); err == nil {
			t.Errorf("NewTargetBundle com slug %q deve falhar", slug)
		}
	}
	got, err := videorea.SanitizeBundlePath(base, "meu-video")
	if err != nil || got != filepath.Join(base, "meu-video") {
		t.Fatalf("slug válido: %q %v", got, err)
	}
	b, err := videorea.NewTargetBundle(base, "meu-video")
	if err != nil || b.ScratchDir != filepath.Join(base, "meu-video", "scratch") {
		t.Fatalf("bundle válido: %+v %v", b, err)
	}
}

func TestTargetBundle_PDFRealSemStubNulo(t *testing.T) {
	tempRoot := t.TempDir()
	baseDir := filepath.Join(tempRoot, "docs", "videorea")
	dossier := &videorea.ForensicsDossier{
		VideoURL:        "https://www.youtube.com/watch?v=omTkOkjWYyQ",
		Platform:        videorea.PlatformYouTube,
		Title:           "Workflow Real 100K",
		TranscribedText: "Step 1 is setting your direction. Step 2 is scripting for retention. Step 3 is thumbnail psychology.",
		ToolsIdentified: []string{"Higgsfield", "Claude"},
	}
	report, err := videorea.CurateAgainstMatrix(dossier)
	if err != nil {
		t.Fatal(err)
	}
	report.Approved = true
	bundle, err := videorea.MaterializeAndProject(report, baseDir, tempRoot)
	if err != nil {
		t.Fatal(err)
	}
	pdfPath := filepath.Join(bundle.BookDir, bundle.Slug+".pdf")
	if _, err := exec.LookPath("pandoc"); err == nil {
		if _, err := exec.LookPath("typst"); err == nil {
			data, err := os.ReadFile(pdfPath)
			if err != nil {
				t.Fatalf("esperava PDF compilado em %s: %v", pdfPath, err)
			}
			if !bytes.HasPrefix(data, []byte("%PDF-")) || !bytes.Contains(data, []byte("endobj")) {
				t.Errorf("PDF inválido ou stub (sem estrutura PDF real): %d bytes", len(data))
			}
			if bytes.Count(data, []byte{0}) > len(data)/4 {
				t.Errorf("PDF contém excesso de bytes nulos (stub detectado)")
			}
		}
	}
}

func TestTargetBundle_GovernancaESkillRicosComDadosDoDossie(t *testing.T) {
	tempRoot := t.TempDir()
	baseDir := filepath.Join(tempRoot, "docs", "videorea")
	dossier := &videorea.ForensicsDossier{
		VideoURL:        "https://www.youtube.com/watch?v=omTkOkjWYyQ",
		Platform:        videorea.PlatformYouTube,
		Title:           "Secret Workflow 90 Days",
		TranscribedText: "Step 1 is channel bubble. Step 2 is retention hook. Step 3 is AB testing thumbnails.",
		ToolsIdentified: []string{"Higgsfield", "Claude"},
		Concepts:        []string{"Channel Bubble"},
		Processes:       []string{"Retention Scripting"},
	}
	report, err := videorea.CurateAgainstMatrix(dossier)
	if err != nil {
		t.Fatal(err)
	}
	report.Approved = true
	bundle, err := videorea.MaterializeAndProject(report, baseDir, tempRoot)
	if err != nil {
		t.Fatal(err)
	}

	checks := []struct {
		glob string
		want []string
	}{
		{filepath.Join(bundle.GovernanceDir, "*_INTENT_*"), []string{"Secret Workflow 90 Days", "Higgsfield", "Channel Bubble"}},
		{filepath.Join(bundle.GovernanceDir, "*_SPEC_*"), []string{"Higgsfield", "Claude", "9Router Local"}},
		{filepath.Join(bundle.GovernanceDir, "*_PLAN_*"), []string{"Higgsfield", "Retention Scripting"}},
		{filepath.Join(bundle.SkillDir, "SKILL.md"), []string{"Secret Workflow 90 Days", "https://www.youtube.com/watch?v=omTkOkjWYyQ", "Higgsfield"}},
		{filepath.Join(bundle.BookDir, "partes", "02-matriz-original.md"), []string{"Higgsfield", "Claude"}},
	}
	for _, c := range checks {
		matches, _ := filepath.Glob(c.glob)
		if len(matches) == 0 {
			t.Fatalf("arquivo esperado não encontrado: %s", c.glob)
		}
		raw, err := os.ReadFile(matches[0])
		if err != nil {
			t.Fatal(err)
		}
		text := string(raw)
		for _, w := range c.want {
			if !strings.Contains(text, w) {
				t.Errorf("%s não contém dado real %q", filepath.Base(matches[0]), w)
			}
		}
	}
}

func TestTargetBundle_DAGDinamicoETriagemValida(t *testing.T) {
	tempRoot := t.TempDir()
	baseDir := filepath.Join(tempRoot, "docs", "videorea")
	dossier := &videorea.ForensicsDossier{
		VideoURL:        "https://www.youtube.com/watch?v=omTkOkjWYyQ",
		Platform:        videorea.PlatformYouTube,
		Title:           "YouTube Growth System",
		TranscribedText: "Step 1 definir nicho do canal. Step 2 roteiro de retencao. Step 3 testar thumbnail no YouTube Studio.",
		ToolsIdentified: []string{"Claude", "Photoshop", "YouTube Studio"},
		Processes:       []string{"Passo 1: definir nicho do canal", "Passo 2: roteiro de retencao", "Passo 3: testar thumbnail no YouTube Studio"},
	}
	report, err := videorea.CurateAgainstMatrix(dossier)
	if err != nil {
		t.Fatal(err)
	}
	report.Approved = true
	bundle, err := videorea.MaterializeAndProject(report, baseDir, tempRoot)
	if err != nil {
		t.Fatal(err)
	}
	dagBytes, err := os.ReadFile(caminhos.CaminhoDAG(bundle.ProcessoDir()))
	if err != nil {
		t.Fatal(err)
	}
	dagText := string(dagBytes)
	if strings.Contains(dagText, `"video-motion"`) {
		t.Errorf("DAG não pode usar legoloop video-motion hardcoded para vídeo de crescimento no YouTube:\n%s", dagText)
	}
	parsed, err := dag.Parse(dagBytes)
	if err != nil {
		t.Fatalf("DAG dinâmico inválido: %v", err)
	}
	if len(parsed.Nodes) < 3 {
		t.Errorf("esperava ao menos 3 nós dinâmicos no DAG, obteve %d", len(parsed.Nodes))
	}
	for _, aux := range []string{"triagem.json", "anticorpos.json"} {
		if _, err := os.Stat(filepath.Join(bundle.ProcessoDir(), aux)); err != nil {
			t.Errorf("arquivo obrigatório para legoloop validate ausente: %s (%v)", aux, err)
		}
	}
	if strings.Contains(dagText, "scratch/dossier.json") {
		t.Errorf("DAG não pode referenciar scratch/dossier.json inexistente")
	}
	if strings.Contains(dagText, "claude-3-5-sonnet") {
		t.Errorf("DAG não pode usar modelo legado inexistente claude-3-5-sonnet")
	}
	for _, n := range parsed.Nodes {
		if n.Type == dag.TypeSkill {
			if len(n.ContextIn) == 0 {
				t.Errorf("nó skill %s precisa de context_in encadeado", n.ID)
			}
			subSkill := filepath.Join(bundle.SkillDir, n.Ref, "SKILL.md")
			if _, err := os.Stat(subSkill); err != nil {
				t.Errorf("esperava sub-skill especializada do nó %s em %s: %v", n.ID, subSkill, err)
			}
		}
	}
}

func TestTargetBundle_SeparadorHorizontalNoBrainNaoQuebraPandoc(t *testing.T) {
	if _, err := exec.LookPath("pandoc"); err != nil {
		t.Skip("pandoc ausente")
	}
	if _, err := exec.LookPath("typst"); err != nil {
		t.Skip("typst ausente")
	}
	tempRoot := t.TempDir()
	baseDir := filepath.Join(tempRoot, "docs", "videorea")
	dossier := &videorea.ForensicsDossier{
		VideoURL:        "https://www.youtube.com/watch?v=abc",
		Platform:        videorea.PlatformYouTube,
		Title:           "Video com Separadores YAML",
		TranscribedText: "Step 1 definir nicho.\n---\n**Substituição:** usar ferramenta livre\n---\n",
		ToolsIdentified: []string{"Claude"},
		Processes:       []string{"Step 1 definir nicho"},
	}
	report, err := videorea.CurateAgainstMatrix(dossier)
	if err != nil {
		t.Fatal(err)
	}
	report.Approved = true
	b := &yamlBreakerBrain{}
	if _, err := videorea.MaterializeAndProjectWithBrain(t.Context(), report, baseDir, tempRoot, b); err != nil {
		t.Fatalf("separadores --- no corpo do brain quebraram a compilação PDF: %v", err)
	}
}

type yamlBreakerBrain struct{}

func (yamlBreakerBrain) Infer(_ context.Context, _ string) (string, error) {
	return "Resumo.\n\n---\n**Substituição zero-custo:**\n---\nFim.", nil
}
func (yamlBreakerBrain) Chat(_ context.Context, _ []interview.Message) (string, error) {
	return "", nil
}
func (yamlBreakerBrain) Name() string           { return "yaml-breaker" }
func (yamlBreakerBrain) Model() string          { return "yaml-breaker" }
func (yamlBreakerBrain) Timeout() time.Duration { return time.Second }
func (yamlBreakerBrain) Effort() brain.Effort   { return brain.EffortLow }
