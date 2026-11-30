// Package videofeature implementa o motor deterministico audio-first para
// videos verticais nativos 9:16 (1080x1920) de 15 a 30 segundos em 3 atos.
package videofeature

import (
	"errors"
	"strings"
)

var (
	ErrSpecInvalida     = errors.New("videofeature: especificacao invalida")
	ErrAtosInvalidos    = errors.New("videofeature: exigidos exatamente 3 atos (hook, demo, cta)")
	ErrDuracaoForaFaixa = errors.New("videofeature: duracao total deve ficar entre 15s e 30s")
	ErrSafeZoneViolada  = errors.New("videofeature: coordenadas violam safe zone 9:16")
	ErrViewportInvalida = errors.New("videofeature: captura exige viewport mobile 390x844")
	ErrProbeInvalido    = errors.New("videofeature: saida MP4 reprovada no ffprobe")
)

const (
	CanvasWidth  = 1080
	CanvasHeight = 1920
	TargetFPS    = 30
	MinTotalSec  = 15.0
	MaxTotalSec  = 30.0
	MobileWidth  = 390
	MobileHeight = 844
	SafeTopPx    = 140
	SafeBottomPx = 220
	SafeRightPx  = 110
	SafeLeftPx   = 48
)

type ActKind string

const (
	ActHook ActKind = "hook"
	ActDemo ActKind = "demo"
	ActCTA  ActKind = "cta"
)

type TapStep struct {
	Label            string  `json:"label"`
	XPct             float64 `json:"x_pct"`
	YPct             float64 `json:"y_pct"`
	BeforeScreenPath string  `json:"before_screen_path"`
	AfterScreenPath  string  `json:"after_screen_path"`
}

type ActSpec struct {
	Kind      ActKind   `json:"kind"`
	Headline  string    `json:"headline"`
	Accent    string    `json:"accent"`
	Subline   string    `json:"subline,omitempty"`
	Narration string    `json:"narration"`
	Steps     []TapStep `json:"steps,omitempty"`
}

type FeatureSpec struct {
	AppSlug     string    `json:"app_slug"`
	FeatureSlug string    `json:"feature_slug"`
	BrandPath   string    `json:"brand_path"`
	AppURL      string    `json:"app_url"`
	OutputDir   string    `json:"output_dir"`
	Voice       string    `json:"voice,omitempty"`
	Acts        []ActSpec `json:"acts"`
}

func (s FeatureSpec) Validate() error {
	if strings.TrimSpace(s.AppSlug) == "" || strings.TrimSpace(s.FeatureSlug) == "" {
		return ErrSpecInvalida
	}
	if strings.TrimSpace(s.OutputDir) == "" {
		return ErrSpecInvalida
	}
	if len(s.Acts) != 3 {
		return ErrAtosInvalidos
	}
	if s.Acts[0].Kind != ActHook || s.Acts[1].Kind != ActDemo || s.Acts[2].Kind != ActCTA {
		return ErrAtosInvalidos
	}
	return validateActsContent(s.Acts)
}

func validateActsContent(acts []ActSpec) error {
	for _, a := range acts {
		if strings.TrimSpace(a.Headline) == "" || strings.TrimSpace(a.Narration) == "" {
			return ErrSpecInvalida
		}
	}
	if len(acts[1].Steps) == 0 {
		return ErrSpecInvalida
	}
	for _, st := range acts[1].Steps {
		if err := validateTapStep(st); err != nil {
			return err
		}
	}
	return nil
}

func validateTapStep(st TapStep) error {
	if strings.TrimSpace(st.Label) == "" || strings.TrimSpace(st.BeforeScreenPath) == "" {
		return ErrSpecInvalida
	}
	if st.XPct < 0 || st.XPct > 100 || st.YPct < 0 || st.YPct > 100 {
		return ErrSpecInvalida
	}
	return nil
}
