package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/videofeature"
)

type stubFeatureRunner struct {
	durations []float64
	probe     videofeature.ProbeInfo
}

func (s *stubFeatureRunner) SynthesizeVoice(_ context.Context, _, _, outWAV string) (float64, error) {
	hdr := make([]byte, 44+960)
	copy(hdr[0:4], "RIFF")
	copy(hdr[8:12], "WAVE")
	copy(hdr[12:16], "fmt ")
	hdr[16] = 16
	hdr[20] = 1
	hdr[22] = 1
	copy(hdr[36:40], "data")
	if err := os.WriteFile(outWAV, hdr, 0o644); err != nil {
		return 0, err
	}
	if len(s.durations) == 0 {
		return 5.0, nil
	}
	d := s.durations[0]
	s.durations = s.durations[1:]
	return d, nil
}

func (s *stubFeatureRunner) RenderRemotion(_ context.Context, _, outMP4 string) error {
	return os.WriteFile(outMP4, []byte("raw"), 0o644)
}

func (s *stubFeatureRunner) MuxWithDucking(_ context.Context, _ videofeature.MuxInputs, finalMP4 string) error {
	return os.WriteFile(finalMP4, []byte("mp4"), 0o644)
}

func (s *stubFeatureRunner) ProbeVideo(_ context.Context, _ string) (videofeature.ProbeInfo, error) {
	return s.probe, nil
}

func writeTestMobilePNG(t *testing.T, p string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 780, 1688))
	img.Set(0, 0, color.RGBA{R: 16, G: 185, B: 129, A: 255})
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func TestVideoFeatureCLIHappyAndFailurePaths(t *testing.T) {
	root := t.TempDir()
	pubDir := filepath.Join(root, "public")
	writeTestMobilePNG(t, filepath.Join(pubDir, "screens", "b.png"))
	writeTestMobilePNG(t, filepath.Join(pubDir, "screens", "a.png"))

	brandPath := filepath.Join(root, "brands", "racha.json")
	if err := os.MkdirAll(filepath.Dir(brandPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(brandPath, []byte(`{"brandName":"Studio Racha","handle":"studio-racha.hevertonperes.org","tagline":"Rateio","badge":"FINANCAS","bg":"#080D1A","panel":"#0F172A","text":"#F8FAFC","muted":"#94A3B8","accent":"#0EA5E9","accent2":"#38BDF8","statusOk":"#10B981","font":"Inter"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	spec := videofeature.FeatureSpec{
		AppSlug:     "studio-racha",
		FeatureSlug: "pix",
		BrandPath:   "brands/racha.json",
		AppURL:      "https://studio-racha.hevertonperes.org",
		OutputDir:   "docs/video-feature/studio-racha/pix/scratch/out",
		Acts: []videofeature.ActSpec{
			{Kind: videofeature.ActHook, Headline: "Cobrar grupo", Accent: "sem atrito", Narration: "Quer acertar a conta?"},
			{Kind: videofeature.ActDemo, Headline: "Pix exato", Accent: "em 1 toque", Narration: "Toque em gerar Pix.", Steps: []videofeature.TapStep{{Label: "Gerar Pix", XPct: 50, YPct: 60, BeforeScreenPath: "screens/b.png", AfterScreenPath: "screens/a.png"}}},
			{Kind: videofeature.ActCTA, Headline: "Use gratis", Accent: "agora", Narration: "Acesse no navegador."},
		},
	}
	specFile := filepath.Join(root, "spec.json")
	rawSpec, _ := json.Marshal(spec)
	if err := os.WriteFile(specFile, rawSpec, 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errBuf bytes.Buffer
	deps := Deps{
		Stdout: &out,
		Stderr: &errBuf,
		VideoFeatureRunner: &stubFeatureRunner{
			durations: []float64{4.0, 11.5, 4.0},
			probe:     videofeature.ProbeInfo{Width: 1080, Height: 1920, FPS: 30, SampleRate: 48000, Duration: 20.667},
		},
	}

	code := Run(context.Background(), []string{"video-feature", "--spec", specFile, "--raiz", root, "--public", pubDir, "--json"}, deps)
	if code != 0 {
		t.Fatalf("esperava exit 0, obteve %d (stderr=%s)", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "feature-studio-racha-pix.mp4") {
		t.Fatalf("saida JSON inesperada: %s", out.String())
	}

	// Sem --spec deve retornar exit 2
	out.Reset()
	errBuf.Reset()
	if code := Run(context.Background(), []string{"video-feature"}, deps); code != 2 {
		t.Fatalf("sem --spec esperava exit 2, obteve %d", code)
	}
}
