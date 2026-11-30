package videofeature

import (
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func writeSolidPNG(t *testing.T, dir, name string, w, h int) string {
	t.Helper()
	p := filepath.Join(dir, name)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{R: 14, G: 165, B: 233, A: 255})
	f, err := os.Create(p)
	if err != nil {
		t.Fatalf("criar png: %v", err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return p
}

func TestBuildTimeline30FPSContiguousWithinRange(t *testing.T) {
	spec := validFeatureSpec()
	tl, err := BuildTimeline(spec, []float64{3.8, 12.4, 4.1})
	if err != nil {
		t.Fatalf("esperava timeline valida, obteve: %v", err)
	}
	if tl.FPS != TargetFPS || tl.Width != CanvasWidth || tl.Height != CanvasHeight {
		t.Fatalf("dimensoes inesperadas: %+v", tl)
	}
	if len(tl.Scenes) != 3 {
		t.Fatalf("esperava 3 cenas, obteve %d", len(tl.Scenes))
	}
	cursor := 0
	for i, sc := range tl.Scenes {
		if sc.StartFrame != cursor {
			t.Fatalf("cena %d fora de sequencia: start=%d cursor=%d", i, sc.StartFrame, cursor)
		}
		if sc.DurationFrames <= 0 {
			t.Fatalf("cena %d sem quadros", i)
		}
		cursor += sc.DurationFrames
	}
	if tl.TotalFrames != cursor {
		t.Fatalf("total_frames=%d difere da soma=%d", tl.TotalFrames, cursor)
	}
	if tl.TotalSec < MinTotalSec || tl.TotalSec > MaxTotalSec {
		t.Fatalf("total_sec=%.2f fora de [15,30]", tl.TotalSec)
	}
}

func TestBuildTimelineRejectsOutOfBoundsDuration(t *testing.T) {
	spec := validFeatureSpec()
	if _, err := BuildTimeline(spec, []float64{2.0, 4.0, 2.0}); !errors.Is(err, ErrDuracaoForaFaixa) {
		t.Fatalf("curto demais deveria falhar com ErrDuracaoForaFaixa, obteve: %v", err)
	}
	if _, err := BuildTimeline(spec, []float64{8.0, 18.0, 8.0}); !errors.Is(err, ErrDuracaoForaFaixa) {
		t.Fatalf("longo demais deveria falhar com ErrDuracaoForaFaixa, obteve: %v", err)
	}
	if _, err := BuildTimeline(spec, []float64{4.0, 10.0}); !errors.Is(err, ErrAtosInvalidos) {
		t.Fatalf("contagem divergente de duracoes deveria falhar com ErrAtosInvalidos, obteve: %v", err)
	}
}

func TestValidateMobilePNGAccepts390x844AndRejectsDesktop(t *testing.T) {
	tmp := t.TempDir()
	ok2x := writeSolidPNG(t, tmp, "mobile_2x.png", 780, 1688)
	ok1x := writeSolidPNG(t, tmp, "mobile_1x.png", 390, 844)
	badDesktop := writeSolidPNG(t, tmp, "desktop.png", 1920, 1080)

	if err := ValidateMobilePNG(ok2x); err != nil {
		t.Fatalf("esperava aceitar 780x1688, obteve: %v", err)
	}
	if err := ValidateMobilePNG(ok1x); err != nil {
		t.Fatalf("esperava aceitar 390x844, obteve: %v", err)
	}
	if err := ValidateMobilePNG(badDesktop); !errors.Is(err, ErrViewportInvalida) {
		t.Fatalf("esperava rejeitar 1920x1080 com ErrViewportInvalida, obteve: %v", err)
	}
	if err := ValidateMobilePNG(filepath.Join(tmp, "inexistente.png")); err == nil {
		t.Fatalf("arquivo inexistente deveria retornar erro")
	}
}
