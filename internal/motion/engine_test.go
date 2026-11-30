package motion

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type stubAuditor struct {
	scores []float64
	calls  int
}

func (s *stubAuditor) Audit(_ context.Context, _ string, round int) (AuditResult, error) {
	s.calls++
	idx := round - 1
	if idx >= len(s.scores) {
		idx = len(s.scores) - 1
	}
	sc := s.scores[idx]
	var findings []string
	if sc < MinVisualScore {
		findings = []string{"contraste insuficiente no titulo"}
	}
	return AuditResult{Score: sc, Findings: findings, Approved: sc >= MinVisualScore}, nil
}

func TestWriteAndValidateAudioSpec(t *testing.T) {
	dir := t.TempDir()
	okWAV := filepath.Join(dir, "ok.wav")
	if err := SynthesizeToneWAV(okWAV, 440, 0.25, 0.3); err != nil {
		t.Fatalf("SynthesizeToneWAV erro: %v", err)
	}
	if err := ValidateAudioSpec(okWAV); err != nil {
		t.Fatalf("ValidateAudioSpec falhou para WAV 48kHz valido: %v", err)
	}

	badRateWAV := filepath.Join(dir, "bad_rate.wav")
	samples := make([]int16, 4410)
	if err := WritePCM16WAV(badRateWAV, 44100, samples); err != nil {
		t.Fatalf("WritePCM16WAV erro: %v", err)
	}
	if err := ValidateAudioSpec(badRateWAV); !errors.Is(err, ErrInvalidAudioSpec) {
		t.Fatalf("esperado ErrInvalidAudioSpec para 44100Hz, obteve %v", err)
	}

	corrupt := filepath.Join(dir, "corrupt.wav")
	if err := os.WriteFile(corrupt, []byte("not-a-wav"), 0o600); err != nil {
		t.Fatalf("erro criando arquivo corrompido: %v", err)
	}
	if err := ValidateAudioSpec(corrupt); !errors.Is(err, ErrInvalidAudioSpec) {
		t.Fatalf("esperado ErrInvalidAudioSpec para arquivo corrompido, obteve %v", err)
	}
}

func TestCalcReadingDurationAndValidate(t *testing.T) {
	shortDur := CalcReadingDuration("Oi")
	if shortDur < 0.8 {
		t.Fatalf("duracao minima deve ser >= 0.8s, obteve %.2f", shortDur)
	}
	longText := "Esta frase possui dez palavras exatas para testar leitura fluida"
	longDur := CalcReadingDuration(longText)
	if longDur < 10*0.3 {
		t.Fatalf("duracao deve ser >= 0.3s/palavra (3.0s), obteve %.2f", longDur)
	}
	badScenes := []Scene{{ID: "c1", Text: "Uma frase longa demais para meio segundo", WordCount: 7, DurationSec: 0.5}}
	if err := ValidateReadingTime(badScenes); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("esperado ErrInvalidInput para cena curta demais, obteve %v", err)
	}
}

func TestEngineProcessApprovedFirstRound(t *testing.T) {
	in := makeMotionTestInput(t)
	aud := &stubAuditor{scores: []float64{9.2}}
	eng, _ := newTestEngine(aud)

	out, err := eng.Process(context.Background(), in)
	if err != nil {
		t.Fatalf("Process erro inesperado: %v", err)
	}
	if out.VisualScore < 8.0 || out.AuditRounds != 1 {
		t.Fatalf("score=%.2f rounds=%d, esperado >=8.0 e 1", out.VisualScore, out.AuditRounds)
	}
	assertMotionArtifacts(t, in.OutputDir, out)
}

func TestEngineProcessSurgicalFixSecondRound(t *testing.T) {
	in := makeMotionTestInput(t)
	aud := &stubAuditor{scores: []float64{6.5, 8.7}}
	eng, _ := newTestEngine(aud)

	out, err := eng.Process(context.Background(), in)
	if err != nil {
		t.Fatalf("Process erro inesperado na recuperacao: %v", err)
	}
	if out.AuditRounds != 2 || out.VisualScore != 8.7 || aud.calls != 2 {
		t.Fatalf("esperado 2 rodadas e score 8.7, obteve rounds=%d score=%.2f calls=%d", out.AuditRounds, out.VisualScore, aud.calls)
	}
	fixFile := filepath.Join(in.OutputDir, "remotion", "surgical-fix-round-1.json")
	if _, err := os.Stat(fixFile); err != nil {
		t.Fatalf("registro de correcao cirurgica ausente: %v", err)
	}
}

func TestEngineProcessMaxRoundsExceeded(t *testing.T) {
	in := makeMotionTestInput(t)
	aud := &stubAuditor{scores: []float64{5.5, 6.8}}
	eng, _ := newTestEngine(aud)

	_, err := eng.Process(context.Background(), in)
	if !errors.Is(err, ErrMaxRoundsExceeded) {
		t.Fatalf("esperado ErrMaxRoundsExceeded, obteve %v", err)
	}
	if aud.calls != 2 {
		t.Fatalf("auditor deveria rodar exatamente 2 vezes, rodou %d", aud.calls)
	}
}

type fakeVideoRenderer struct {
	calls  []string
	err    error
	output []byte
}

func (f *fakeVideoRenderer) RenderVideo(_ context.Context, _ ScenePlan, _, _, _, videoPath string) error {
	f.calls = append(f.calls, videoPath)
	if f.err != nil {
		return f.err
	}
	return os.WriteFile(videoPath, f.output, 0o644)
}

// newTestEngine monta o motor com auditor e renderizador falsos para manter o teste hermético.
func newTestEngine(aud VisualAuditor) (*Engine, *fakeVideoRenderer) {
	fake := &fakeVideoRenderer{output: []byte("\x00\x00\x00\x18ftypisomisomiso2")}
	eng := NewEngine(aud)
	eng.Renderer = fake
	return eng, fake
}

func TestCompositionCentralizaCadaCena(t *testing.T) {
	plan := ScenePlan{
		Brand:  BrandConfig{Colors: []string{"#0F172A", "#F8FAFC"}, Font: "Montserrat", Format: "1920x1080", FPS: 30},
		Scenes: []Scene{{ID: "scene-01", Text: "abc", DurationSec: 1, StartSec: 0}},
	}
	got := renderCompositionTSX(plan, 0)
	if !strings.Contains(got, `justifyContent: "center"`) {
		t.Fatalf("composicao sem centrar cena verticalmente")
	}
	if strings.Count(got, `justifyContent: "center"`) < 2 {
		t.Fatalf("cena precisa de wrapper AbsoluteFill centrado: %s", got)
	}
}

func TestCompositionCarregaFonteDaMarca(t *testing.T) {
	plan := ScenePlan{
		Brand:  BrandConfig{Colors: []string{"#0F172A", "#F8FAFC"}, Font: "Montserrat", Format: "1920x1080", FPS: 30},
		Scenes: []Scene{{ID: "scene-01", Text: "abc", DurationSec: 1, StartSec: 0}},
	}
	got := renderCompositionTSX(plan, 0)
	for _, trecho := range []string{"document.fonts", "delayRender", "continueRender", "Montserrat", "sans-serif"} {
		if !strings.Contains(got, trecho) {
			t.Errorf("composicao sem %q na carga de fonte", trecho)
		}
	}
}

func TestCompositionImportaFonteComNomeLimpo(t *testing.T) {
	plan := ScenePlan{
		Brand:      BrandConfig{Colors: []string{"#0F172A", "#F8FAFC"}, Font: "Montserrat", Format: "1920x1080", FPS: 30},
		Blocos:     []Bloco{{Arquetipo: "C_feature_glass_panel", Textos: []string{"abc"}, DurationSec: 1}},
		Arquetipos: []string{"C_feature_glass_panel"},
	}
	got := renderCompositionTSX(plan, 0)
	if !strings.Contains(got, `const FONT_FAMILY = "Montserrat";`) {
		t.Fatalf("composicao sem FONT_FAMILY limpo: %s", got)
	}
	if !strings.Contains(got, "FONT_FAMILY.replace") {
		t.Fatalf("import da fonte nao usa FONT_FAMILY: %s", got)
	}
	for _, sujo := range []string{`family=\"`, `64px \"`} {
		if strings.Contains(got, sujo) {
			t.Errorf("trecho %q vazou aspas para o nome da fonte", sujo)
		}
	}
}

func TestRenderRootTSXRegistraRoot(t *testing.T) {
	plan := ScenePlan{Brand: BrandConfig{Format: "1920x1080", FPS: 30}, TotalDuration: 1}
	got := renderRootTSX(plan)
	if !strings.Contains(got, "registerRoot(") {
		t.Fatalf("Root.tsx gerado sem registerRoot: %s", got)
	}
	if !strings.Contains(got, "RemotionRoot") {
		t.Fatalf("Root.tsx gerado sem RemotionRoot: %s", got)
	}
}

func TestRenderRemotionPackageJSONDeclaraDependencias(t *testing.T) {
	got := renderRemotionPackageJSON()
	for _, dep := range []string{`"remotion"`, `"@remotion/cli"`, `"react"`, `"react-dom"`} {
		if !strings.Contains(got, dep) {
			t.Errorf("package.json gerado sem dependencia %s", dep)
		}
	}
}

func TestEngineNaoGravaMP4Placeholder(t *testing.T) {
	in := makeMotionTestInput(t)
	fake := &fakeVideoRenderer{output: []byte("\x00\x00\x00\x18ftypisomisomiso2")}
	eng := NewEngine(&stubAuditor{scores: []float64{9.0}})
	eng.Renderer = fake

	out, err := eng.Process(context.Background(), in)
	if err != nil {
		t.Fatalf("Process erro inesperado: %v", err)
	}
	raw, err := os.ReadFile(out.RenderedVideoPath)
	if err != nil {
		t.Fatalf("output.mp4 ilegivel: %v", err)
	}
	if string(raw) == "ftypisomremotion-bundle" {
		t.Fatalf("output.mp4 ainda e o placeholder do motor")
	}
	if string(raw) != string(fake.output) {
		t.Fatalf("output.mp4 nao veio do renderizador real: %q", raw)
	}
	if len(fake.calls) != 1 {
		t.Fatalf("renderizador deveria rodar 1 vez, rodou %d", len(fake.calls))
	}
}

func TestEngineFalhaDeRenderNaoGravaPlaceholder(t *testing.T) {
	in := makeMotionTestInput(t)
	fake := &fakeVideoRenderer{err: fmt.Errorf("ffmpeg ausente")}
	eng := NewEngine(&stubAuditor{scores: []float64{9.0}})
	eng.Renderer = fake

	_, err := eng.Process(context.Background(), in)
	if !errors.Is(err, ErrRenderFailed) {
		t.Fatalf("esperado ErrRenderFailed, obteve %v", err)
	}
	videoPath := filepath.Join(in.OutputDir, "output.mp4")
	raw, rerr := os.ReadFile(videoPath)
	if rerr == nil && string(raw) == "ftypisomremotion-bundle" {
		t.Fatalf("falha de render gravou placeholder em output.mp4")
	}
}

func TestEngineProcessDefaultAuditor(t *testing.T) {
	in := makeMotionTestInput(t)
	eng, _ := newTestEngine(nil)

	out, err := eng.Process(context.Background(), in)
	if err != nil {
		t.Fatalf("Process com auditor padrao falhou: %v", err)
	}
	if out.VisualScore < 8.0 {
		t.Fatalf("score padrao abaixo de 8.0: %.2f", out.VisualScore)
	}
	assertMotionArtifacts(t, in.OutputDir, out)
}

func makeMotionTestInput(t *testing.T) MotionInput {
	t.Helper()
	dir := t.TempDir()
	src := filepath.Join(dir, "sample.mp4")
	if err := os.WriteFile(src, []byte("ftypisom"), 0o600); err != nil {
		t.Fatalf("erro criando sample.mp4: %v", err)
	}
	brand := filepath.Join(dir, "BRAND.md")
	brandMD := "- **Canal**: Canal Demo\n- **Formato**: 1920x1080\n- **FPS**: 30\n- **Cores**: #0F172A, #38BDF8\n- **Fonte**: Inter\n- **Energia**: alta\n- **Som**: pulso sintetico\n"
	if err := os.WriteFile(brand, []byte(brandMD), 0o600); err != nil {
		t.Fatalf("erro criando BRAND.md: %v", err)
	}
	return MotionInput{
		SourcePath: src,
		BrandPath:  brand,
		ScriptText: "Abertura de impacto com a marca\nTransicao rapida mostrando o produto",
		OutputDir:  filepath.Join(dir, "saida"),
	}
}

func assertMotionArtifacts(t *testing.T, outDir string, out MotionOutput) {
	t.Helper()
	for _, p := range []string{
		out.RenderedVideoPath,
		out.MusicWAVPath,
		out.SFXWAVPath,
		out.ScenePlanPath,
		filepath.Join(outDir, "remotion", "scene-config.json"),
		filepath.Join(outDir, "remotion", "src", "recreations", "SceneComposition.tsx"),
		filepath.Join(outDir, "remotion", "src", "Root.tsx"),
	} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("artefato ausente %s: %v", p, err)
		}
	}
	if err := ValidateAudioSpec(out.MusicWAVPath); err != nil {
		t.Errorf("MusicWAV invalido: %v", err)
	}
	if err := ValidateAudioSpec(out.SFXWAVPath); err != nil {
		t.Errorf("SFXWAV invalido: %v", err)
	}
}
