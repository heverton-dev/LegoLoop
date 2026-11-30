package videofeature

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/jail"
)

type FeatureReceipt struct {
	AppSlug      string  `json:"app_slug"`
	FeatureSlug  string  `json:"feature_slug"`
	FinalMP4Path string  `json:"final_mp4_path"`
	Width        int     `json:"width"`
	Height       int     `json:"height"`
	FPS          int     `json:"fps"`
	SampleRate   int     `json:"sample_rate"`
	DurationSec  float64 `json:"duration_sec"`
	TotalFrames  int     `json:"total_frames"`
}

type FeatureResult struct {
	FinalMP4Path string         `json:"final_mp4_path"`
	TimelinePath string         `json:"timeline_path"`
	PropsPath    string         `json:"props_path"`
	ReceiptPath  string         `json:"receipt_path"`
	Receipt      FeatureReceipt `json:"receipt"`
}

type Engine struct {
	RootDir   string
	PublicDir string
	Runner    MediaRunner
}

func NewEngine(rootDir, publicDir string, runner MediaRunner) *Engine {
	return &Engine{RootDir: rootDir, PublicDir: publicDir, Runner: runner}
}

func (p *Engine) Run(ctx context.Context, spec FeatureSpec) (FeatureResult, error) {
	if err := spec.Validate(); err != nil {
		return FeatureResult{}, err
	}
	outAbs, brandRaw, err := p.resolveAndValidatePaths(spec)
	if err != nil {
		return FeatureResult{}, err
	}
	tl, muxIn, err := p.prepareAudioAndTimeline(ctx, spec, outAbs)
	if err != nil {
		return FeatureResult{}, err
	}
	return p.renderMuxAndVerify(ctx, spec, outAbs, brandRaw, tl, muxIn)
}

func (p *Engine) resolveAndValidatePaths(spec FeatureSpec) (string, json.RawMessage, error) {
	outAbs, err := jail.CampoDeJSON(p.RootDir, spec.OutputDir)
	if err != nil {
		return "", nil, err
	}
	brandAbs, err := jail.CampoDeJSON(p.RootDir, spec.BrandPath)
	if err != nil {
		return "", nil, err
	}
	brandBytes, err := os.ReadFile(brandAbs)
	if err != nil {
		return "", nil, err
	}
	if err := p.validateStepScreens(spec.Acts[1].Steps); err != nil {
		return "", nil, err
	}
	if err := os.MkdirAll(filepath.Join(outAbs, "audio"), 0o755); err != nil {
		return "", nil, err
	}
	return outAbs, json.RawMessage(brandBytes), nil
}

func (p *Engine) validateStepScreens(steps []TapStep) error {
	for _, st := range steps {
		beforeAbs, err := jail.CampoDeJSON(p.PublicDir, st.BeforeScreenPath)
		if err != nil {
			return err
		}
		if err := ValidateMobilePNG(beforeAbs); err != nil {
			return err
		}
		if st.AfterScreenPath != "" {
			afterAbs, err := jail.CampoDeJSON(p.PublicDir, st.AfterScreenPath)
			if err != nil {
				return err
			}
			if err := ValidateMobilePNG(afterAbs); err != nil {
				return err
			}
		}
	}
	return nil
}

func (p *Engine) prepareAudioAndTimeline(ctx context.Context, spec FeatureSpec, outAbs string) (Timeline, MuxInputs, error) {
	audDir := filepath.Join(outAbs, "audio")
	durations := make([]float64, 3)
	clips := make([]string, 3)
	for i, act := range spec.Acts {
		clips[i] = filepath.Join(audDir, fmt.Sprintf("act_%02d.wav", i+1))
		dur, err := p.Runner.SynthesizeVoice(ctx, spec.Voice, NormalizePTBR(act.Narration), clips[i])
		if err != nil {
			return Timeline{}, MuxInputs{}, err
		}
		durations[i] = dur
	}
	tl, err := BuildTimeline(spec, durations)
	if err != nil {
		return Timeline{}, MuxInputs{}, err
	}
	muxIn := MuxInputs{
		RawVideoPath:  filepath.Join(outAbs, "video_motion_9x16_raw.mp4"),
		NarrationPath: filepath.Join(audDir, "narracao_48k.wav"),
		MusicPath:     filepath.Join(audDir, "music_48k.wav"),
		SFXPath:       filepath.Join(audDir, "sfx_48k.wav"),
	}
	return tl, muxIn, buildAudioTracks(tl, clips, muxIn.NarrationPath, muxIn.MusicPath, muxIn.SFXPath)
}

func (p *Engine) renderMuxAndVerify(ctx context.Context, spec FeatureSpec, outAbs string, brandRaw json.RawMessage, tl Timeline, muxIn MuxInputs) (FeatureResult, error) {
	tlPath := filepath.Join(outAbs, "timeline_sincronizada.json")
	if err := writeIndentedJSON(tlPath, tl); err != nil {
		return FeatureResult{}, err
	}
	propsPath := filepath.Join(outAbs, "remotion_props.json")
	label := strings.ToUpper(spec.FeatureSlug) + " · FUNCIONALIDADE EM FOCO"
	props := map[string]any{"brand": brandRaw, "featureLabel": label, "timeline": tl}
	if err := writeIndentedJSON(propsPath, props); err != nil {
		return FeatureResult{}, err
	}
	if err := p.Runner.RenderRemotion(ctx, propsPath, muxIn.RawVideoPath); err != nil {
		return FeatureResult{}, err
	}
	finalMP4 := filepath.Join(outAbs, fmt.Sprintf("feature-%s-%s.mp4", spec.AppSlug, spec.FeatureSlug))
	if err := p.Runner.MuxWithDucking(ctx, muxIn, finalMP4); err != nil {
		return FeatureResult{}, err
	}
	return p.verifyAndWriteReceipt(ctx, spec, outAbs, finalMP4, tlPath, propsPath, tl)
}

func (p *Engine) verifyAndWriteReceipt(ctx context.Context, spec FeatureSpec, outAbs, finalMP4, tlPath, propsPath string, tl Timeline) (FeatureResult, error) {
	info, err := p.Runner.ProbeVideo(ctx, finalMP4)
	if err != nil {
		return FeatureResult{}, err
	}
	if info.Width != CanvasWidth || info.Height != CanvasHeight || info.FPS != TargetFPS || info.SampleRate != sampleRate48k {
		return FeatureResult{}, ErrProbeInvalido
	}
	if info.Duration < MinTotalSec || info.Duration > MaxTotalSec {
		return FeatureResult{}, ErrDuracaoForaFaixa
	}
	rec := FeatureReceipt{
		AppSlug: spec.AppSlug, FeatureSlug: spec.FeatureSlug, FinalMP4Path: filepath.ToSlash(finalMP4),
		Width: info.Width, Height: info.Height, FPS: info.FPS, SampleRate: info.SampleRate,
		DurationSec: info.Duration, TotalFrames: tl.TotalFrames,
	}
	recPath := filepath.Join(outAbs, "FEATURE_RECEIPT.json")
	if err := writeIndentedJSON(recPath, rec); err != nil {
		return FeatureResult{}, err
	}
	return FeatureResult{FinalMP4Path: finalMP4, TimelinePath: tlPath, PropsPath: propsPath, ReceiptPath: recPath, Receipt: rec}, nil
}

func writeIndentedJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}
