package videofeature

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/jail"
)

type fakeMediaRunner struct {
	durations []float64
	probe     ProbeInfo
	probeErr  error
	rendered  bool
	muxed     bool
}

func (f *fakeMediaRunner) SynthesizeVoice(_ context.Context, _ string, _ string, outWAV string) (float64, error) {
	if err := writeMonoWAV16(outWAV, 48000, make([]float64, 4800)); err != nil {
		return 0, err
	}
	if len(f.durations) == 0 {
		return 5.0, nil
	}
	d := f.durations[0]
	f.durations = f.durations[1:]
	return d, nil
}

func (f *fakeMediaRunner) RenderRemotion(_ context.Context, _ string, outMP4 string) error {
	f.rendered = true
	return os.WriteFile(outMP4, []byte("raw-mp4"), 0o644)
}

func (f *fakeMediaRunner) MuxWithDucking(_ context.Context, _ MuxInputs, finalMP4 string) error {
	f.muxed = true
	return os.WriteFile(finalMP4, []byte("final-mp4"), 0o644)
}

func (f *fakeMediaRunner) ProbeVideo(_ context.Context, _ string) (ProbeInfo, error) {
	if f.probeErr != nil {
		return ProbeInfo{}, f.probeErr
	}
	return f.probe, nil
}

func setupFeatureFixture(t *testing.T) (string, FeatureSpec) {
	t.Helper()
	root := t.TempDir()
	pubDir := filepath.Join(root, "public", "screens")
	if err := os.MkdirAll(pubDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeSolidPNG(t, pubDir, "racha-mobile-detalhe.png", 780, 1688)
	writeSolidPNG(t, pubDir, "racha-mobile-pix.png", 780, 1688)

	brandDir := filepath.Join(root, "brands")
	if err := os.MkdirAll(brandDir, 0o755); err != nil {
		t.Fatal(err)
	}
	brandJSON := `{"brandName":"Studio Racha","handle":"studio-racha.hevertonperes.org","tagline":"Divisao justa","badge":"FINANCAS","bg":"#080D1A","panel":"#0F172A","text":"#F8FAFC","muted":"#94A3B8","accent":"#0EA5E9","accent2":"#38BDF8","statusOk":"#10B981","font":"Inter, sans-serif"}`
	if err := os.WriteFile(filepath.Join(brandDir, "studio-racha.json"), []byte(brandJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	spec := validFeatureSpec()
	spec.BrandPath = "brands/studio-racha.json"
	spec.OutputDir = "out/studio-racha/pix"
	return root, spec
}

func TestEngineRunHappyPathWritesReceiptAndTimeline(t *testing.T) {
	root, spec := setupFeatureFixture(t)
	runner := &fakeMediaRunner{
		durations: []float64{3.6, 11.8, 3.9},
		probe:     ProbeInfo{Width: CanvasWidth, Height: CanvasHeight, FPS: TargetFPS, SampleRate: 48000, Duration: 20.467},
	}
	eng := NewEngine(root, filepath.Join(root, "public"), runner)
	res, err := eng.Run(context.Background(), spec)
	if err != nil {
		t.Fatalf("esperava sucesso no Processo, obteve: %v", err)
	}
	if !runner.rendered || !runner.muxed {
		t.Fatalf("esperava chamar render e mux")
	}
	for _, p := range []string{res.FinalMP4Path, res.TimelinePath, res.ReceiptPath, res.PropsPath} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("artefato ausente %s: %v", p, err)
		}
	}
	var receipt FeatureReceipt
	b, err := os.ReadFile(res.ReceiptPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &receipt); err != nil {
		t.Fatal(err)
	}
	if receipt.Width != 1080 || receipt.Height != 1920 || receipt.FPS != 30 {
		t.Fatalf("recibo invalido: %+v", receipt)
	}
}

func TestEngineRunBlocksPathJailEscape(t *testing.T) {
	root, spec := setupFeatureFixture(t)
	spec.OutputDir = "../../escape_fora"
	runner := &fakeMediaRunner{}
	eng := NewEngine(root, filepath.Join(root, "public"), runner)
	if _, err := eng.Run(context.Background(), spec); !errors.Is(err, jail.ErrEscapeRaiz) {
		t.Fatalf("esperava ErrEscapeRaiz, obteve: %v", err)
	}
	if runner.rendered {
		t.Fatalf("nao deveria renderizar quando Path Jail bloqueia")
	}
}

func TestEngineRunRejectsDesktopScreenshotAndBadProbe(t *testing.T) {
	root, spec := setupFeatureFixture(t)
	pubDir := filepath.Join(root, "public", "screens")
	writeSolidPNG(t, pubDir, "racha-mobile-detalhe.png", 1920, 1080)

	runner := &fakeMediaRunner{durations: []float64{4.0, 12.0, 4.0}}
	eng := NewEngine(root, filepath.Join(root, "public"), runner)
	if _, err := eng.Run(context.Background(), spec); !errors.Is(err, ErrViewportInvalida) {
		t.Fatalf("esperava ErrViewportInvalida para screenshot 16:9, obteve: %v", err)
	}

	writeSolidPNG(t, pubDir, "racha-mobile-detalhe.png", 780, 1688)
	badProbeRunner := &fakeMediaRunner{
		durations: []float64{4.0, 12.0, 4.0},
		probe:     ProbeInfo{Width: 1920, Height: 1080, FPS: 30, SampleRate: 48000, Duration: 21.0},
	}
	eng2 := NewEngine(root, filepath.Join(root, "public"), badProbeRunner)
	if _, err := eng2.Run(context.Background(), spec); !errors.Is(err, ErrProbeInvalido) {
		t.Fatalf("esperava ErrProbeInvalido, obteve: %v", err)
	}

	outOfRangeProbe := &fakeMediaRunner{
		durations: []float64{4.0, 12.0, 4.0},
		probe:     ProbeInfo{Width: 1080, Height: 1920, FPS: 30, SampleRate: 48000, Duration: 45.0},
	}
	eng3 := NewEngine(root, filepath.Join(root, "public"), outOfRangeProbe)
	if _, err := eng3.Run(context.Background(), spec); !errors.Is(err, ErrDuracaoForaFaixa) {
		t.Fatalf("esperava ErrDuracaoForaFaixa no probe, obteve: %v", err)
	}
}

func TestSystemMediaRunnerAndWAVEdgeCases(t *testing.T) {
	ctx := context.Background()
	tmp := t.TempDir()

	// Exercita defaultExecCmd com binario padrao do Go
	defRunner := SystemMediaRunner{}
	if out, err := defRunner.exec(ctx, "", "go", "version"); err != nil || !strings.Contains(string(out), "go version") {
		t.Fatalf("defaultExecCmd falhou: %v %s", err, string(out))
	}

	// Exercita todos os metodos de SystemMediaRunner via CmdFunc
	sys := SystemMediaRunner{
		RemotionDir: tmp,
		ExecCmd: func(_ context.Context, _ string, name string, args ...string) ([]byte, error) {
			joined := strings.Join(args, " ")
			if name == "ffprobe" && strings.Contains(joined, "stream=width") {
				return []byte("1080\n1920\n30/1\n"), nil
			}
			if name == "ffprobe" && strings.Contains(joined, "stream=sample_rate") {
				return []byte("48000\n"), nil
			}
			if name == "ffprobe" && strings.Contains(joined, "format=duration") {
				return []byte("4.25\n"), nil
			}
			return []byte("ok"), nil
		},
	}
	dur, err := sys.SynthesizeVoice(ctx, "", "ola mundo", filepath.Join(tmp, "v.wav"))
	if err != nil || dur != 4.25 {
		t.Fatalf("SynthesizeVoice inesperado: dur=%v err=%v", dur, err)
	}
	if err := sys.RenderRemotion(ctx, "props.json", "out.mp4"); err != nil {
		t.Fatalf("RenderRemotion falhou: %v", err)
	}
	if err := sys.MuxWithDucking(ctx, MuxInputs{}, "final.mp4"); err != nil {
		t.Fatalf("MuxWithDucking falhou: %v", err)
	}
	info, err := sys.ProbeVideo(ctx, "final.mp4")
	if err != nil || info.Width != 1080 || info.Height != 1920 || info.FPS != 30 {
		t.Fatalf("ProbeVideo inesperado: %+v err=%v", info, err)
	}

	// Casos de falha
	if _, err := parseProbeFields("curto", "48000", 20); !errors.Is(err, ErrProbeInvalido) {
		t.Fatalf("esperava ErrProbeInvalido, obteve %v", err)
	}
	badWAV := filepath.Join(tmp, "bad.wav")
	_ = os.WriteFile(badWAV, []byte("not-a-wav"), 0o644)
	if _, err := readMonoWAV16(badWAV); !errors.Is(err, errWAVInvalido) {
		t.Fatalf("esperava errWAVInvalido, obteve %v", err)
	}

	failSys := SystemMediaRunner{
		ExecCmd: func(_ context.Context, _ string, _ string, _ ...string) ([]byte, error) {
			return []byte("boom"), errors.New("falha externa")
		},
	}
	if _, err := failSys.SynthesizeVoice(ctx, "pt-BR-AntonioNeural", "oi", filepath.Join(tmp, "x.wav")); err == nil {
		t.Fatalf("esperava erro no SynthesizeVoice")
	}
	if err := failSys.RenderRemotion(ctx, "p.json", "o.mp4"); err == nil {
		t.Fatalf("esperava erro no RenderRemotion")
	}
	if err := failSys.MuxWithDucking(ctx, MuxInputs{}, "f.mp4"); err == nil {
		t.Fatalf("esperava erro no MuxWithDucking")
	}
	if _, err := failSys.ProbeVideo(ctx, "f.mp4"); err == nil {
		t.Fatalf("esperava erro no ProbeVideo")
	}

	// Erro na segunda chamada do SynthesizeVoice (ffmpeg) e segunda do ProbeVideo (audio stream)
	call := 0
	stepFail := SystemMediaRunner{
		ExecCmd: func(_ context.Context, _ string, _ string, _ ...string) ([]byte, error) {
			call++
			if call%2 == 0 {
				return []byte("step2"), errors.New("falha passo 2")
			}
			return []byte("ok"), nil
		},
	}
	if _, err := stepFail.SynthesizeVoice(ctx, "pt-BR-AntonioNeural", "oi", filepath.Join(tmp, "x2.wav")); err == nil {
		t.Fatalf("esperava erro no passo ffmpeg")
	}
	call = 0
	if _, err := stepFail.ProbeVideo(ctx, "f.mp4"); err == nil {
		t.Fatalf("esperava erro no passo audio probe")
	}

	// Erros de validacao, brand ausente e after_screen invalido
	root, spec := setupFeatureFixture(t)
	eng := NewEngine(root, filepath.Join(root, "public"), &fakeMediaRunner{})
	badSpec := spec
	badSpec.AppSlug = ""
	if _, err := eng.Run(ctx, badSpec); !errors.Is(err, ErrSpecInvalida) {
		t.Fatalf("esperava ErrSpecInvalida, obteve %v", err)
	}
	missingBrand := spec
	missingBrand.BrandPath = "brands/nao-existe.json"
	if _, err := eng.Run(ctx, missingBrand); err == nil {
		t.Fatalf("esperava erro para brand ausente")
	}
	badAfter := spec
	badAfter.Acts[1].Steps[0].AfterScreenPath = "../../escape.png"
	if _, err := eng.Run(ctx, badAfter); !errors.Is(err, jail.ErrEscapeRaiz) {
		t.Fatalf("esperava ErrEscapeRaiz em AfterScreenPath, obteve %v", err)
	}
	if _, err := BuildTimeline(spec, []float64{0, 10, 5}); !errors.Is(err, ErrDuracaoForaFaixa) {
		t.Fatalf("esperava ErrDuracaoForaFaixa para speech<=0, obteve %v", err)
	}
}
