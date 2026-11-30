package videofeature

import "math"

const (
	interActGapSec = 0.25
	finalTailSec   = 0.65
)

type TimelineScene struct {
	ID             string    `json:"id"`
	Kind           ActKind   `json:"kind"`
	Component      string    `json:"component"`
	Headline       string    `json:"headline"`
	Accent         string    `json:"accent"`
	Subline        string    `json:"subline,omitempty"`
	Narration      string    `json:"narration"`
	SpokenText     string    `json:"spoken_text"`
	Steps          []TapStep `json:"steps,omitempty"`
	StartFrame     int       `json:"start_frame"`
	DurationFrames int       `json:"duration_frames"`
	StartSec       float64   `json:"start_sec"`
	DurationSec    float64   `json:"duration_sec"`
}

type Timeline struct {
	AppSlug     string          `json:"app_slug"`
	FeatureSlug string          `json:"feature_slug"`
	Width       int             `json:"width"`
	Height      int             `json:"height"`
	FPS         int             `json:"fps"`
	TotalFrames int             `json:"total_frames"`
	TotalSec    float64         `json:"total_sec"`
	Scenes      []TimelineScene `json:"scenes"`
}

func componentForAct(k ActKind) string {
	switch k {
	case ActHook:
		return "FeatureHookIntro"
	case ActDemo:
		return "FeatureMobileShowcase"
	default:
		return "FeatureOutroCta"
	}
}

// BuildTimeline converte os 3 atos e as duracoes reais de fala em quadros a 30 fps.
func BuildTimeline(spec FeatureSpec, speechSec []float64) (Timeline, error) {
	if err := spec.Validate(); err != nil {
		return Timeline{}, err
	}
	if len(speechSec) != 3 {
		return Timeline{}, ErrAtosInvalidos
	}
	scenes, totalFrames, err := buildScenes(spec.Acts, speechSec)
	if err != nil {
		return Timeline{}, err
	}
	totalSec := math.Round((float64(totalFrames)/float64(TargetFPS))*1000) / 1000
	if totalSec < MinTotalSec || totalSec > MaxTotalSec {
		return Timeline{}, ErrDuracaoForaFaixa
	}
	return Timeline{
		AppSlug:     spec.AppSlug,
		FeatureSlug: spec.FeatureSlug,
		Width:       CanvasWidth,
		Height:      CanvasHeight,
		FPS:         TargetFPS,
		TotalFrames: totalFrames,
		TotalSec:    totalSec,
		Scenes:      scenes,
	}, nil
}

func buildScenes(acts []ActSpec, speechSec []float64) ([]TimelineScene, int, error) {
	scenes := make([]TimelineScene, 0, len(acts))
	cursor := 0
	ids := []string{"a01_hook", "a02_demo", "a03_cta"}
	for i, act := range acts {
		if speechSec[i] <= 0 {
			return nil, 0, ErrDuracaoForaFaixa
		}
		pad := interActGapSec
		if i == len(acts)-1 {
			pad = finalTailSec
		}
		frames := int(math.Ceil((speechSec[i] + pad) * float64(TargetFPS)))
		scenes = append(scenes, TimelineScene{
			ID:             ids[i],
			Kind:           act.Kind,
			Component:      componentForAct(act.Kind),
			Headline:       act.Headline,
			Accent:         act.Accent,
			Subline:        act.Subline,
			Narration:      act.Narration,
			SpokenText:     NormalizePTBR(act.Narration),
			Steps:          act.Steps,
			StartFrame:     cursor,
			DurationFrames: frames,
			StartSec:       math.Round((float64(cursor)/float64(TargetFPS))*1000) / 1000,
			DurationSec:    math.Round((float64(frames)/float64(TargetFPS))*1000) / 1000,
		})
		cursor += frames
	}
	return scenes, cursor, nil
}
