package videofeature

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type MuxInputs struct {
	RawVideoPath  string
	NarrationPath string
	MusicPath     string
	SFXPath       string
}

type ProbeInfo struct {
	Width      int     `json:"width"`
	Height     int     `json:"height"`
	FPS        int     `json:"fps"`
	SampleRate int     `json:"sample_rate"`
	Duration   float64 `json:"duration"`
}

// MediaRunner isola as 4 ferramentas externas nas bordas (Edge-TTS, Remotion, FFmpeg, FFprobe).
type MediaRunner interface {
	SynthesizeVoice(ctx context.Context, voice, spokenText, outWAV string) (float64, error)
	RenderRemotion(ctx context.Context, propsPath, outMP4 string) error
	MuxWithDucking(ctx context.Context, in MuxInputs, finalMP4 string) error
	ProbeVideo(ctx context.Context, mp4Path string) (ProbeInfo, error)
}

type CmdFunc func(ctx context.Context, dir, name string, args ...string) ([]byte, error)

type SystemMediaRunner struct {
	RemotionDir string
	ExecCmd     CmdFunc
}

func defaultExecCmd(ctx context.Context, dir, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	return cmd.CombinedOutput()
}

func (r SystemMediaRunner) exec(ctx context.Context, dir, name string, args ...string) ([]byte, error) {
	if r.ExecCmd != nil {
		return r.ExecCmd(ctx, dir, name, args...)
	}
	return defaultExecCmd(ctx, dir, name, args...)
}

func (r SystemMediaRunner) SynthesizeVoice(ctx context.Context, voice, spokenText, outWAV string) (float64, error) {
	if strings.TrimSpace(voice) == "" {
		voice = "pt-BR-AntonioNeural"
	}
	mp3Path := strings.TrimSuffix(outWAV, filepath.Ext(outWAV)) + ".mp3"
	if out, err := r.exec(ctx, "", "edge-tts", "--voice", voice, "--rate=+6%", "--text", spokenText, "--write-media", mp3Path); err != nil {
		return 0, fmt.Errorf("edge-tts: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	trimFilter := "silenceremove=start_periods=1:start_threshold=-48dB,areverse,silenceremove=start_periods=1:start_threshold=-48dB,areverse"
	if out, err := r.exec(ctx, "", "ffmpeg", "-y", "-i", mp3Path, "-af", trimFilter, "-ar", "48000", "-ac", "1", "-c:a", "pcm_s16le", outWAV, "-loglevel", "error"); err != nil {
		return 0, fmt.Errorf("ffmpeg wav: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	if err := os.Remove(mp3Path); err != nil && !os.IsNotExist(err) {
		return 0, err
	}
	return r.probeDurationSec(ctx, outWAV)
}

func (r SystemMediaRunner) probeDurationSec(ctx context.Context, path string) (float64, error) {
	out, err := r.exec(ctx, "", "ffprobe", "-v", "error", "-show_entries", "format=duration", "-of", "default=nw=1:nk=1", path)
	if err != nil {
		return 0, err
	}
	return strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
}

func (r SystemMediaRunner) RenderRemotion(ctx context.Context, propsPath, outMP4 string) error {
	npxBin := "npx"
	if filepath.Separator == '\\' {
		npxBin = "npx.cmd"
	}
	out, err := r.exec(ctx, r.RemotionDir, npxBin, "remotion", "render", "src/index-feature.ts", "VideoFeature9x16", outMP4, "--props="+propsPath, "--crf=14", "--pixel-format=yuv420p")
	if err != nil {
		return fmt.Errorf("remotion render: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func (r SystemMediaRunner) MuxWithDucking(ctx context.Context, in MuxInputs, finalMP4 string) error {
	filter := "[1:a]asplit=2[voice][sc];[2:a][sc]sidechaincompress=threshold=0.03:ratio=4.5:attack=15:release=260:makeup=1[music_ducked];[voice]volume=1.18[v_out];[music_ducked]volume=0.30[m_out];[3:a]volume=0.52[s_out];[v_out][m_out][s_out]amix=inputs=3:duration=first:normalize=0,alimiter=limit=0.95[aout]"
	out, err := r.exec(ctx, "", "ffmpeg", "-y",
		"-i", in.RawVideoPath, "-i", in.NarrationPath, "-i", in.MusicPath, "-i", in.SFXPath,
		"-filter_complex", filter,
		"-map", "0:v:0", "-map", "[aout]",
		"-c:v", "copy", "-c:a", "aac", "-b:a", "192k", "-ar", "48000",
		"-movflags", "+faststart", "-shortest", finalMP4,
	)
	if err != nil {
		return fmt.Errorf("ffmpeg mux: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func (r SystemMediaRunner) ProbeVideo(ctx context.Context, mp4Path string) (ProbeInfo, error) {
	vOut, err := r.exec(ctx, "", "ffprobe", "-v", "error", "-select_streams", "v:0", "-show_entries", "stream=width,height,r_frame_rate", "-of", "default=nw=1:nk=1", mp4Path)
	if err != nil {
		return ProbeInfo{}, err
	}
	aOut, err := r.exec(ctx, "", "ffprobe", "-v", "error", "-select_streams", "a:0", "-show_entries", "stream=sample_rate", "-of", "default=nw=1:nk=1", mp4Path)
	if err != nil {
		return ProbeInfo{}, err
	}
	dur, err := r.probeDurationSec(ctx, mp4Path)
	if err != nil {
		return ProbeInfo{}, err
	}
	return parseProbeFields(string(vOut), string(aOut), dur)
}

func parseProbeFields(vRaw, aRaw string, dur float64) (ProbeInfo, error) {
	lines := strings.Fields(vRaw)
	if len(lines) < 3 {
		return ProbeInfo{}, ErrProbeInvalido
	}
	w, err := strconv.Atoi(lines[0])
	if err != nil {
		return ProbeInfo{}, ErrProbeInvalido
	}
	h, err := strconv.Atoi(lines[1])
	if err != nil {
		return ProbeInfo{}, ErrProbeInvalido
	}
	fpsParts := strings.Split(lines[2], "/")
	fps, err := strconv.Atoi(fpsParts[0])
	if err != nil {
		return ProbeInfo{}, ErrProbeInvalido
	}
	sr, err := strconv.Atoi(strings.TrimSpace(aRaw))
	if err != nil {
		return ProbeInfo{}, ErrProbeInvalido
	}
	return ProbeInfo{Width: w, Height: h, FPS: fps, SampleRate: sr, Duration: dur}, nil
}
