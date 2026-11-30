// Package motion implements the AI Motion Graphics flow:
// repo selection, HTML/WebGL generation, Playwright+FFmpeg rendering,
// and Librosa audio sync.
package motion

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
)

// ErrInvalidRequest signals input that does not satisfy the Request contract.
var ErrInvalidRequest = errors.New("motion: requisição inválida")

// ErrNoRepoSelected signals that no repo was selected for generation.
var ErrNoRepoSelected = errors.New("motion: nenhum repo selecionado")

// ErrRenderFailed signals a Playwright/FFmpeg rendering failure.
var ErrRenderFailed = errors.New("motion: falha na renderização")

// Scenario defines the motion graphic use case.
type Scenario string

const (
	ScenarioExplainer     Scenario = "explainer"
	ScenarioProductLaunch Scenario = "product_launch"
	ScenarioPixelArt      Scenario = "pixel_art"
)

// Request represents the operator's request.
type Request struct {
	Prompt     string   `json:"prompt"`
	Scenario   Scenario `json:"scenario"`
	Resolution string   `json:"resolution"`
	Duration   float64  `json:"duration"`
	AudioPath  string   `json:"audio_path,omitempty"`
}

// Validate checks the contract before any I/O.
func (r Request) Validate() error {
	if strings.TrimSpace(r.Prompt) == "" {
		return ErrInvalidRequest
	}
	if r.Duration <= 0 {
		return ErrInvalidRequest
	}
	if !isValidScenario(r.Scenario) {
		return ErrInvalidRequest
	}
	return nil
}

func isValidScenario(s Scenario) bool {
	switch s {
	case ScenarioExplainer, ScenarioProductLaunch, ScenarioPixelArt:
		return true
	}
	return false
}

// Erros sentinela do Processo de recriação de estilo em Remotion.
var (
	ErrInvalidInput      = errors.New("motion: entrada inválida ou vazia")
	ErrMaxRoundsExceeded = errors.New("motion: limite de 2 rodadas de auditoria visual excedido")
	ErrInvalidAudioSpec  = errors.New("motion: áudio WAV fora do padrão 48000Hz PCM 16-bit")
)

// MotionInput define os parâmetros de entrada para o motor de estilo motion.
type MotionInput struct {
	SourcePath string `json:"source_path"`
	BrandPath  string `json:"brand_path,omitempty"`
	ScriptText string `json:"script_text,omitempty"`
	StylePath  string `json:"style_path,omitempty"`
	LibraryDir string `json:"library_dir,omitempty"`
	OutputDir  string `json:"output_dir"`
}

// MotionOutput consolida os artefatos e métricas produzidos pelo motor.
type MotionOutput struct {
	RenderedVideoPath string  `json:"rendered_video_path"`
	AudioStemsPath    string  `json:"audio_stems_path"`
	MusicWAVPath      string  `json:"music_wav_path"`
	SFXWAVPath        string  `json:"sfx_wav_path"`
	VisualScore       float64 `json:"visual_score"`
	AuditRounds       int     `json:"audit_rounds"`
	ScenePlanPath     string  `json:"scene_plan_path"`
}

// BrandConfig representa as diretrizes estruturadas extraídas de BRAND.md.
type BrandConfig struct {
	Channel string   `json:"channel"`
	Format  string   `json:"format"`
	FPS     int      `json:"fps"`
	Colors  []string `json:"colors"`
	Font    string   `json:"font"`
	Energy  string   `json:"energy"`
	Sound   string   `json:"sound"`
	NeverDo []string `json:"never_do,omitempty"`
}

// BrandApplication combina a fonte validada com marca e diretrizes de estilo.
type BrandApplication struct {
	SourcePath string      `json:"source_path"`
	Brand      BrandConfig `json:"brand"`
	StyleNotes []string    `json:"style_notes,omitempty"`
	Arquetipos []string    `json:"arquetipos,omitempty"`
	Typography string      `json:"typography"`
	Palette    []string    `json:"palette"`
}

// AuditResult representa o veredito de uma rodada de auditoria visual.
type AuditResult struct {
	Score    float64  `json:"score"`
	Findings []string `json:"findings,omitempty"`
	Approved bool     `json:"approved"`
}

// VisualAuditor define a costura injetável de auditoria visual multimodal.
type VisualAuditor interface {
	Audit(ctx context.Context, bundleDir string, round int) (AuditResult, error)
}

// Validate verifica o contrato de MotionInput antes de qualquer E/S.
func (m MotionInput) Validate() error {
	if strings.TrimSpace(m.SourcePath) == "" || strings.TrimSpace(m.OutputDir) == "" {
		return ErrInvalidInput
	}
	paths := []string{m.SourcePath, m.BrandPath, m.StylePath, m.LibraryDir, m.OutputDir}
	for _, p := range paths {
		if strings.TrimSpace(p) == "" {
			continue
		}
		if strings.HasPrefix(p, "http://") || strings.HasPrefix(p, "https://") {
			continue
		}
		if err := validateSafePath(p); err != nil {
			return err
		}
	}
	return nil
}

func validateSafePath(p string) error {
	norm := filepath.ToSlash(strings.TrimSpace(p))
	for _, seg := range strings.Split(norm, "/") {
		if seg == ".." {
			return ErrInvalidInput
		}
	}
	return nil
}
