package motion

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	// MinVisualScore define a nota mínima (8/10) para aprovação visual.
	MinVisualScore = 8.0
	// MaxAuditRounds define o teto rígido de 2 rodadas de auditoria visual.
	MaxAuditRounds = 2
	// MinSecPerWord define o piso de tempo de leitura por palavra (0.3s).
	MinSecPerWord = 0.3
	// MinSceneSeconds define a duração mínima absoluta de uma cena (0.8s).
	MinSceneSeconds = 0.8
)

// Scene descreve uma cena sincronizada com tempo de leitura verificado.
type Scene struct {
	ID          string  `json:"id"`
	Index       int     `json:"index"`
	Text        string  `json:"text"`
	WordCount   int     `json:"word_count"`
	DurationSec float64 `json:"duration_sec"`
	StartSec    float64 `json:"start_sec"`
	EndSec      float64 `json:"end_sec"`
}

// Bloco agrupa cenas contíguas sob um arquetipo de HUD da biblioteca global.
type Bloco struct {
	Arquetipo   string         `json:"arquetipo"`
	Componente  string         `json:"componente"`
	StartSec    float64        `json:"start_sec"`
	DurationSec float64        `json:"duration_sec"`
	Textos      []string       `json:"textos"`
	Props       map[string]any `json:"props"`
}

// ScenePlan consolida o roteiro segmentado, marca aplicada e duração total.
type ScenePlan struct {
	SourcePath    string      `json:"source_path"`
	Brand         BrandConfig `json:"brand"`
	StyleNotes    []string    `json:"style_notes,omitempty"`
	Arquetipos    []string    `json:"arquetipos,omitempty"`
	TotalDuration float64     `json:"total_duration_sec"`
	Scenes        []Scene     `json:"scenes"`
	Blocos        []Bloco     `json:"blocos,omitempty"`
}

// VideoRenderer produz o arquivo de vídeo final a partir do bundle Remotion já gravado.
type VideoRenderer interface {
	RenderVideo(ctx context.Context, plan ScenePlan, outDir, bundleDir, musicPath, videoPath string) error
}

// Engine orquestra análise de marca, plano de cenas, WAV 48kHz, bundle Remotion e auditoria visual.
type Engine struct {
	Auditor   VisualAuditor
	Renderer  VideoRenderer
	MaxRounds int
}

// NewEngine cria o motor com auditor injetável (ou determinístico padrão) e teto de 2 rodadas.
func NewEngine(auditor VisualAuditor) *Engine {
	if auditor == nil {
		auditor = DefaultVisualAuditor{}
	}
	return &Engine{Auditor: auditor, MaxRounds: MaxAuditRounds}
}

// CalcReadingDuration calcula a duração segura de leitura (>= 0.3s/palavra e >= 0.8s).
func CalcReadingDuration(text string) float64 {
	words := len(strings.Fields(text))
	dur := float64(words) * 0.35
	if dur < MinSceneSeconds {
		dur = MinSceneSeconds
	}
	return math.Round(dur*100) / 100
}

// ValidateReadingTime garante que todas as cenas respeitam >= 0.3s/palavra e >= 0.8s.
func ValidateReadingTime(scenes []Scene) error {
	if len(scenes) == 0 {
		return ErrInvalidInput
	}
	for _, sc := range scenes {
		minByWords := float64(sc.WordCount) * MinSecPerWord
		if sc.DurationSec < MinSceneSeconds || sc.DurationSec+1e-9 < minByWords {
			return fmt.Errorf("%w: cena %s abaixo do tempo mínimo de leitura", ErrInvalidInput, sc.ID)
		}
	}
	return nil
}

// BuildScenePlan segmenta o roteiro em cenas com tempos de leitura válidos.
func BuildScenePlan(scriptText string, app BrandApplication) ScenePlan {
	lines := splitScriptLines(scriptText, app.Brand.Channel)
	scenes := make([]Scene, 0, len(lines))
	cursor := 0.0
	for i, text := range lines {
		dur := CalcReadingDuration(text)
		sc := Scene{
			ID:          fmt.Sprintf("scene-%02d", i+1),
			Index:       i + 1,
			Text:        text,
			WordCount:   len(strings.Fields(text)),
			DurationSec: dur,
			StartSec:    math.Round(cursor*100) / 100,
			EndSec:      math.Round((cursor+dur)*100) / 100,
		}
		cursor += dur
		scenes = append(scenes, sc)
	}
	return ScenePlan{
		SourcePath:    app.SourcePath,
		Brand:         app.Brand,
		StyleNotes:    app.StyleNotes,
		Arquetipos:    app.Arquetipos,
		TotalDuration: math.Round(cursor*100) / 100,
		Scenes:        scenes,
		Blocos:        montarBlocos(scenes, app.Arquetipos),
	}
}

// montarBlocos reparte as cenas em blocos contíguos, um por arquetipo decodificado.
func montarBlocos(scenes []Scene, arquetipos []string) []Bloco {
	if len(arquetipos) == 0 || len(scenes) == 0 {
		return nil
	}
	n := len(arquetipos)
	blocos := make([]Bloco, 0, n)
	for i, arq := range arquetipos {
		ini, fim := i*len(scenes)/n, (i+1)*len(scenes)/n
		if fim <= ini {
			continue
		}
		bloco := Bloco{
			Arquetipo:  arq,
			Componente: nomeComponente(arq),
			StartSec:   scenes[ini].StartSec,
			Textos:     make([]string, 0, fim-ini),
		}
		for _, sc := range scenes[ini:fim] {
			bloco.Textos = append(bloco.Textos, sc.Text)
			bloco.DurationSec = sc.EndSec - bloco.StartSec
		}
		bloco.Props = propsDoBloco(arq, bloco.Textos)
		blocos = append(blocos, bloco)
	}
	return blocos
}

func splitScriptLines(scriptText, channel string) []string {
	var out []string
	for _, line := range strings.Split(scriptText, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) > 0 {
		return out
	}
	name := channel
	if strings.TrimSpace(name) == "" {
		name = "LegoLoop"
	}
	return []string{name + " apresenta", "Motion recriado com identidade da marca"}
}

// Process executa o Processo completo de ponta a ponta com auditoria visual limitada a 2 rodadas.
func (e *Engine) Process(ctx context.Context, input MotionInput) (MotionOutput, error) {
	if err := input.Validate(); err != nil {
		return MotionOutput{}, err
	}
	app, err := ParseAndApplyBrand(input.SourcePath, input.BrandPath, input.StylePath)
	if err != nil {
		return MotionOutput{}, err
	}
	libDir, err := ResolverLibraryDir(input.LibraryDir)
	if err != nil {
		return MotionOutput{}, err
	}
	plan := BuildScenePlan(input.ScriptText, app)
	if err := ValidateReadingTime(plan.Scenes); err != nil {
		return MotionOutput{}, err
	}
	return e.executeProcesso(ctx, input.OutputDir, plan, libDir)
}

func (e *Engine) executeProcesso(ctx context.Context, outDir string, plan ScenePlan, libDir string) (MotionOutput, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return MotionOutput{}, fmt.Errorf("motion: erro criando diretório de saída: %w", err)
	}
	planPath := filepath.Join(outDir, "scene-plan.json")
	if err := writeJSONFile(planPath, plan); err != nil {
		return MotionOutput{}, err
	}
	musicPath, sfxPath, stemsDir, err := GenerateAudioStems(outDir, plan.TotalDuration, plan.Scenes)
	if err != nil {
		return MotionOutput{}, err
	}
	bundleDir, err := generateRemotionBundle(outDir, plan, 0, libDir)
	if err != nil {
		return MotionOutput{}, err
	}
	score, rounds, err := e.runAuditCycle(ctx, bundleDir, libDir, plan)
	if err != nil {
		return MotionOutput{}, err
	}
	videoPath, err := e.renderVideo(ctx, plan, outDir, bundleDir, musicPath)
	if err != nil {
		return MotionOutput{}, err
	}
	if err := writeRenderManifest(outDir, plan, musicPath, sfxPath, score); err != nil {
		return MotionOutput{}, err
	}
	return MotionOutput{
		RenderedVideoPath: videoPath,
		AudioStemsPath:    stemsDir,
		MusicWAVPath:      musicPath,
		SFXWAVPath:        sfxPath,
		VisualScore:       score,
		AuditRounds:       rounds,
		ScenePlanPath:     planPath,
	}, nil
}

func (e *Engine) runAuditCycle(ctx context.Context, bundleDir, libDir string, plan ScenePlan) (float64, int, error) {
	auditor := e.Auditor
	if auditor == nil {
		auditor = DefaultVisualAuditor{}
	}
	maxRounds := e.MaxRounds
	if maxRounds <= 0 || maxRounds > MaxAuditRounds {
		maxRounds = MaxAuditRounds
	}
	for round := 1; round <= maxRounds; round++ {
		res, err := auditor.Audit(ctx, bundleDir, round)
		if err != nil {
			return 0, round, err
		}
		if res.Score >= MinVisualScore {
			return res.Score, round, nil
		}
		if round < maxRounds {
			if err := applySurgicalFix(bundleDir, libDir, plan, round, res.Findings); err != nil {
				return res.Score, round, err
			}
		}
	}
	return 0, maxRounds, ErrMaxRoundsExceeded
}

func applySurgicalFix(bundleDir, libDir string, plan ScenePlan, round int, findings []string) error {
	record := map[string]any{
		"round":    round,
		"findings": findings,
		"action":   "contraste e espaçamento tipográfico reforçados",
	}
	fixPath := filepath.Join(bundleDir, fmt.Sprintf("surgical-fix-round-%d.json", round))
	if err := writeJSONFile(fixPath, record); err != nil {
		return err
	}
	_, err := generateRemotionBundle(filepath.Dir(bundleDir), plan, round, libDir)
	return err
}

func generateRemotionBundle(outDir string, plan ScenePlan, revision int, libDir string) (string, error) {
	bundleDir := filepath.Join(outDir, "remotion")
	recDir := filepath.Join(bundleDir, "src", "recreations")
	if err := os.MkdirAll(recDir, 0o755); err != nil {
		return "", err
	}
	if strings.TrimSpace(libDir) != "" && len(plan.Arquetipos) > 0 {
		if err := copiarPecasDaBiblioteca(libDir, bundleDir, plan.Arquetipos); err != nil {
			return "", err
		}
	}
	if err := writeJSONFile(filepath.Join(bundleDir, "scene-config.json"), plan); err != nil {
		return "", err
	}
	compPath := filepath.Join(recDir, "SceneComposition.tsx")
	if err := os.WriteFile(compPath, []byte(renderCompositionTSX(plan, revision)), 0o644); err != nil {
		return "", err
	}
	rootPath := filepath.Join(bundleDir, "src", "Root.tsx")
	if err := os.WriteFile(rootPath, []byte(renderRootTSX(plan)), 0o644); err != nil {
		return "", err
	}
	pkgPath := filepath.Join(bundleDir, "package.json")
	if err := os.WriteFile(pkgPath, []byte(renderRemotionPackageJSON()), 0o644); err != nil {
		return "", err
	}
	return bundleDir, nil
}

// renderVideo grava o vídeo final via renderizador real e reprova se nada foi gravado.
func (e *Engine) renderVideo(ctx context.Context, plan ScenePlan, outDir, bundleDir, musicPath string) (string, error) {
	videoPath := filepath.Join(outDir, "output.mp4")
	r := e.Renderer
	if r == nil {
		r = remotionRenderer{}
	}
	if err := r.RenderVideo(ctx, plan, outDir, bundleDir, musicPath, videoPath); err != nil {
		return "", fmt.Errorf("%w: %v", ErrRenderFailed, err)
	}
	if err := verifyNonEmptyFile(videoPath, "vídeo final"); err != nil {
		return "", fmt.Errorf("%w: %v", ErrRenderFailed, err)
	}
	return videoPath, nil
}

// compositionTSXTemplate é o modelo da composição Remotion: cada cena num wrapper centralizado
// e a fonte da marca carregada antes do primeiro quadro, para nunca cair no serifado padrão.
const compositionTSXTemplate = `import React from "react";
import {AbsoluteFill, Sequence, continueRender, delayRender, useVideoConfig} from "remotion";
import config from "../../scene-config.json";

const FONT_FAMILY = %q;
const FONT_STACK = %s;

export const SceneComposition: React.FC = () => {
  const {fps} = useVideoConfig();
  const [handle] = React.useState(() => delayRender("fonte-da-marca"));
  React.useEffect(() => {
    Promise.all([400, 600, 700, 800].map((p) => document.fonts.load(p + " 64px " + FONT_FAMILY))).finally(() => continueRender(handle));
  }, [handle]);
  return (
    <AbsoluteFill style={{backgroundColor: %q, color: %q, fontFamily: FONT_STACK, justifyContent: "center", alignItems: "center"}} data-revision="%d">
      <style>{"@import url('https://fonts.googleapis.com/css2?family=" + FONT_FAMILY.replace(/ /g, "+") + ":wght@400;600;700;800&display=swap');"}</style>
      {config.scenes.map((scene) => (
        <Sequence key={scene.id} from={Math.round(scene.start_sec * fps)} durationInFrames={Math.max(1, Math.round(scene.duration_sec * fps))}>
          <AbsoluteFill style={{justifyContent: "center", alignItems: "center"}}>
            <div style={{fontSize: 64, fontWeight: 800, textAlign: "center", maxWidth: "84%%", padding: 48}}>{scene.text}</div>
          </AbsoluteFill>
        </Sequence>
      ))}
    </AbsoluteFill>
  );
};
`

func renderCompositionTSX(plan ScenePlan, revision int) string {
	if len(plan.Blocos) > 0 {
		return renderCompositionBiblioteca(plan, revision)
	}
	bg, fg := brandColorsPair(plan.Brand.Colors)
	return fmt.Sprintf(compositionTSXTemplate,
		fontFamilyName(plan.Brand.Font), fontStack(plan.Brand.Font), bg, fg, revision)
}

// fontFamilyName devolve só o nome da família da marca, sem aspas.
func fontFamilyName(font string) string {
	if familia := strings.TrimSpace(font); familia != "" {
		return familia
	}
	return "Inter"
}

// fontStack emite a pilha tipográfica como literal JS de string única.
func fontStack(font string) string {
	return fmt.Sprintf("%q", "'"+fontFamilyName(font)+"', 'Segoe UI', system-ui, sans-serif")
}

func renderRootTSX(plan ScenePlan) string {
	w, h := parseResolutionPair(plan.Brand.Format)
	fps := plan.Brand.FPS
	if fps <= 0 {
		fps = 30
	}
	frames := int(math.Ceil(plan.TotalDuration * float64(fps)))
	if frames < 1 {
		frames = fps
	}
	return fmt.Sprintf(`import React from "react";
import {Composition, registerRoot} from "remotion";
import {SceneComposition} from "./recreations/SceneComposition";

export const RemotionRoot: React.FC = () => (
  <Composition id="MotionStyle" component={SceneComposition} durationInFrames={%d} fps={%d} width={%d} height={%d} />
);

registerRoot(RemotionRoot);
`, frames, fps, w, h)
}

func renderRemotionPackageJSON() string {
	return `{
  "name": "legoloop-motion-style-bundle",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "@remotion/cli": "^4.0.0",
    "react": "^18.3.1",
    "react-dom": "^18.3.1",
    "remotion": "^4.0.0"
  },
  "scripts": {
    "build": "remotion render src/Root.tsx MotionStyle ../output.mp4"
  }
}
`
}

func brandColorsPair(colors []string) (string, string) {
	if len(colors) >= 2 {
		return colors[0], colors[1]
	}
	if len(colors) == 1 {
		return colors[0], "#F8FAFC"
	}
	return "#0F172A", "#F8FAFC"
}

func parseResolutionPair(format string) (int, int) {
	parts := strings.Split(strings.ToLower(strings.TrimSpace(format)), "x")
	if len(parts) != 2 {
		return 1920, 1080
	}
	w, errW := strconv.Atoi(strings.TrimSpace(parts[0]))
	h, errH := strconv.Atoi(strings.TrimSpace(parts[1]))
	if errW != nil || errH != nil || w <= 0 || h <= 0 {
		return 1920, 1080
	}
	return w, h
}

// writeRenderManifest grava o manifesto do render sem nunca fabricar bytes de vídeo.
func writeRenderManifest(outDir string, plan ScenePlan, musicPath, sfxPath string, score float64) error {
	manifest := map[string]any{
		"bundle":         filepath.ToSlash(filepath.Join(outDir, "remotion")),
		"music_wav":      filepath.ToSlash(musicPath),
		"sfx_wav":        filepath.ToSlash(sfxPath),
		"visual_score":   score,
		"total_duration": plan.TotalDuration,
		"fps":            plan.Brand.FPS,
	}
	return writeJSONFile(filepath.Join(outDir, "render-manifest.json"), manifest)
}

func writeJSONFile(path string, v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644)
}

// DefaultVisualAuditor verifica integridade estrutural do bundle Remotion e dos stems WAV 48kHz.
type DefaultVisualAuditor struct{}

// Audit avalia a composição Remotion e os arquivos de áudio em disco retornando nota de 0 a 10.
func (DefaultVisualAuditor) Audit(_ context.Context, bundleDir string, _ int) (AuditResult, error) {
	score := 0.0
	var findings []string
	checks := []struct {
		path   string
		points float64
		msg    string
	}{
		{filepath.Join(bundleDir, "scene-config.json"), 2.5, "scene-config.json ausente"},
		{filepath.Join(bundleDir, "src", "recreations", "SceneComposition.tsx"), 2.5, "SceneComposition.tsx ausente"},
		{filepath.Join(bundleDir, "src", "Root.tsx"), 2.0, "Root.tsx ausente"},
	}
	for _, c := range checks {
		if info, err := os.Stat(c.path); err == nil && info.Size() > 0 {
			score += c.points
		} else {
			findings = append(findings, c.msg)
		}
	}
	outDir := filepath.Dir(bundleDir)
	if ValidateAudioSpec(filepath.Join(outDir, "audio", "music.wav")) == nil {
		score += 1.5
	} else {
		findings = append(findings, "music.wav fora do padrão 48kHz")
	}
	if ValidateAudioSpec(filepath.Join(outDir, "audio", "sfx.wav")) == nil {
		score += 1.5
	} else {
		findings = append(findings, "sfx.wav fora do padrão 48kHz")
	}
	return AuditResult{Score: score, Findings: findings, Approved: score >= MinVisualScore}, nil
}
