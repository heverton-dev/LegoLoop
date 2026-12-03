package videorea

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Runner executa um subprocesso e devolve a saída padrão. Os testes injetam um Runner falso.
type Runner interface {
	Run(ctx context.Context, name string, args ...string) ([]byte, error)
}

// ExecRunner executa o binário real via os/exec.
type ExecRunner struct{}

// Run executa o comando e devolve stdout; o stderr compõe o erro.
func (ExecRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%s: %w: %s", name, err, bytes.TrimSpace(stderr.Bytes()))
	}
	return out, nil
}

type ytdlpInfo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
}

// DownloadMediaAndMetadata baixa o áudio e os metadados do vídeo com o yt-dlp real.
func DownloadMediaAndMetadata(ctx context.Context, rawURL, destDir string) (*VideoInput, error) {
	return DownloadWithRunner(ctx, ExecRunner{}, rawURL, destDir)
}

// DownloadWithRunner é DownloadMediaAndMetadata com o Runner injetado.
func DownloadWithRunner(ctx context.Context, r Runner, rawURL, destDir string) (*VideoInput, error) {
	platform, err := DetectPlatform(rawURL)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return nil, err
	}
	out, err := r.Run(ctx, "yt-dlp", ytdlpArgs(rawURL, destDir)...)
	if err != nil && isSSLCertError(err) {
		out, err = r.Run(ctx, "yt-dlp", ytdlpNoCertifiArgs(rawURL, destDir)...)
	}
	if err != nil {
		return nil, fmt.Errorf("videorea: yt-dlp falhou: %w", err)
	}
	var info ytdlpInfo
	if err := json.Unmarshal(out, &info); err != nil {
		return nil, fmt.Errorf("videorea: saída do yt-dlp não é JSON: %w", err)
	}
	audio, err := findDownloadedAudio(destDir)
	if err != nil {
		return nil, fmt.Errorf("videorea: yt-dlp não gerou o áudio: %w", err)
	}
	return &VideoInput{URL: rawURL, Title: info.Title, Description: info.Description,
		Duration: info.Duration, AudioPath: audio, Platform: platform}, nil
}

func isSSLCertError(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "CERTIFICATE_VERIFY_FAILED") || strings.Contains(msg, "CertificateVerifyError")
}

func findDownloadedAudio(destDir string) (string, error) {
	candidates := []string{"audio.aac", "audio.m4a", "audio.mp3", "audio.opus", "audio.wav", "audio.webm"}
	for _, name := range candidates {
		p := filepath.Join(destDir, name)
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p, nil
		}
	}
	return "", os.ErrNotExist
}

func ytdlpArgs(rawURL, destDir string) []string {
	return []string{"--dump-json", "--no-simulate", "--no-playlist", "--extract-audio",
		"--audio-format", "aac", "--audio-quality", "0",
		"-o", filepath.Join(destDir, "audio.%(ext)s"), rawURL}
}

func ytdlpNoCertifiArgs(rawURL, destDir string) []string {
	return append([]string{"--compat-options", "no-certifi"}, ytdlpArgs(rawURL, destDir)...)
}

const fasterWhisperScript = `import sys
from faster_whisper import WhisperModel
for size in ("small", "base"):
    try:
        m = WhisperModel(size, device="cpu", compute_type="int8", local_files_only=True)
        segs, _ = m.transcribe(sys.argv[1], vad_filter=True)
        print(" ".join(s.text.strip() for s in segs if s.text.strip()))
        sys.exit(0)
    except Exception:
        continue
sys.exit(1)`

// TranscribeAudioWithRunner transcreve áudio local usando faster-whisper sem rede.
func TranscribeAudioWithRunner(ctx context.Context, r Runner, audioPath string) (string, error) {
	if strings.TrimSpace(audioPath) == "" {
		return "", nil
	}
	if _, err := os.Stat(audioPath); err != nil {
		return "", err
	}
	out, err := r.Run(ctx, "python", "-c", fasterWhisperScript, audioPath)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// IngestLocalMedia prepara VideoInput para arquivo local e extrai áudio com ffmpeg se necessário.
func IngestLocalMedia(ctx context.Context, rawURL, destDir string) *VideoInput {
	clean := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(rawURL), "file://"), "local://")
	in := &VideoInput{URL: rawURL, RawVideo: clean, Title: filepath.Base(clean), Platform: PlatformLocal}
	if _, err := os.Stat(clean); err != nil {
		return in
	}
	ext := strings.ToLower(filepath.Ext(clean))
	if ext == ".m4a" || ext == ".mp3" || ext == ".wav" || ext == ".aac" {
		in.AudioPath = clean
		return in
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return in
	}
	audioOut := filepath.Join(destDir, "audio.m4a")
	if bin, err := exec.LookPath("ffmpeg"); err == nil {
		if exec.CommandContext(ctx, bin, "-y", "-i", clean, "-vn", "-c:a", "aac", audioOut).Run() == nil {
			in.AudioPath = audioOut
		}
	}
	return in
}
