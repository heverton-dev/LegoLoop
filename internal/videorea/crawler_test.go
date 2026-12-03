package videorea_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/videorea"
)

func TestDetectPlatform(t *testing.T) {
	cases := []struct {
		url      string
		expected videorea.Platform
	}{
		{"https://www.youtube.com/watch?v=FJZkfjM8WhI", videorea.PlatformYouTube},
		{"https://youtu.be/FJZkfjM8WhI", videorea.PlatformYouTube},
		{"https://www.instagram.com/reel/C7xY9Z1A2bC/", videorea.PlatformInstagram},
		{"https://www.tiktok.com/@user/video/71234567890", videorea.PlatformTikTok},
		{"https://www.linkedin.com/posts/dev_ai-activity-123", videorea.PlatformLinkedIn},
		{"https://example.com/aula/video.mp4", videorea.PlatformWeb},
		{"file://C:/videos/tutorial.mp4", videorea.PlatformLocal},
		{"local://scratch/test.mp4", videorea.PlatformLocal},
		{`C:\videos\aula.mp4`, videorea.PlatformLocal},
		{"./demo.mp4", videorea.PlatformLocal},
	}

	for _, c := range cases {
		p, err := videorea.DetectPlatform(c.url)
		if err != nil {
			t.Errorf("DetectPlatform(%q) retornou erro inesperado: %v", c.url, err)
		}
		if p != c.expected {
			t.Errorf("DetectPlatform(%q) = %q; esperava %q", c.url, p, c.expected)
		}
	}
}

func TestInvalidURLHandling(t *testing.T) {
	invalids := []string{
		"",
		"   ",
		"ftp://malformed-url.com",
		"https://",
		"://sem-esquema",
		"apenas-texto-sem-extensao",
	}

	for _, u := range invalids {
		_, err := videorea.DetectPlatform(u)
		if err != videorea.ErrInvalidURL {
			t.Errorf("DetectPlatform(%q) deveria falhar com ErrInvalidURL; obteve %v", u, err)
		}
	}
}

type fakeRunner struct {
	args []string
	out  string
	err  error
}

func (f *fakeRunner) Run(_ context.Context, name string, args ...string) ([]byte, error) {
	f.args = append([]string{name}, args...)
	if f.err != nil {
		return nil, f.err
	}
	for i, a := range args {
		if a == "-o" && i+1 < len(args) {
			dest := filepath.Dir(args[i+1])
			_ = os.WriteFile(filepath.Join(dest, "audio.aac"), []byte("aac"), 0o644)
		}
	}
	return []byte(f.out), nil
}

func TestDownloadMediaAndMetadata(t *testing.T) {
	dest := t.TempDir()
	fr := &fakeRunner{out: `{"title":"T","description":"D","duration":61.5,"extractor_key":"Youtube"}`}
	in, err := videorea.DownloadWithRunner(context.Background(), fr, "https://youtu.be/abc", dest)
	if err != nil {
		t.Fatal(err)
	}
	if in.Title != "T" || in.Description != "D" || in.Duration != 61.5 || in.URL != "https://youtu.be/abc" {
		t.Errorf("metadados: %+v", in)
	}
	if in.Platform != videorea.PlatformYouTube || in.AudioPath != filepath.Join(dest, "audio.aac") {
		t.Errorf("plataforma/áudio: %+v", in)
	}
	joined := strings.Join(fr.args, " ")
	for _, flag := range []string{"yt-dlp", "--dump-json", "--no-playlist", "--extract-audio", "--audio-format aac", "--audio-quality 0"} {
		if !strings.Contains(joined, flag) {
			t.Errorf("flag ausente %q em %s", flag, joined)
		}
	}
}

func TestDownloadMediaAndMetadataFailures(t *testing.T) {
	ctx := context.Background()
	if _, err := videorea.DownloadWithRunner(ctx, &fakeRunner{err: errors.New("boom")}, "https://youtu.be/a", t.TempDir()); err == nil {
		t.Error("falha do yt-dlp deve propagar")
	}
	if _, err := videorea.DownloadWithRunner(ctx, &fakeRunner{out: "não é json"}, "https://youtu.be/a", t.TempDir()); err == nil {
		t.Error("saída inválida deve falhar")
	}
	if _, err := videorea.DownloadWithRunner(ctx, &fakeRunner{out: "{}"}, "ftp://x", t.TempDir()); err == nil {
		t.Error("URL inválida deve falhar")
	}
}

type sslRetryRunner struct {
	calls [][]string
}

func (r *sslRetryRunner) Run(_ context.Context, name string, args ...string) ([]byte, error) {
	r.calls = append(r.calls, append([]string{name}, args...))
	if len(r.calls) == 1 {
		return nil, errors.New("yt-dlp: exit status 1: [SSL: CERTIFICATE_VERIFY_FAILED] certificate verify failed")
	}
	for i, a := range args {
		if a == "-o" && i+1 < len(args) {
			dest := filepath.Dir(args[i+1])
			_ = os.WriteFile(filepath.Join(dest, "audio.m4a"), []byte("m4a"), 0o644)
		}
	}
	return []byte(`{"title":"Video SSL","description":"ComfyUI workflow","duration":120}`), nil
}

func TestDownloadWithRunner_RetryNoCertifiEM4a(t *testing.T) {
	dest := t.TempDir()
	sr := &sslRetryRunner{}
	in, err := videorea.DownloadWithRunner(context.Background(), sr, "https://youtu.be/abc", dest)
	if err != nil {
		t.Fatalf("esperava retry com no-certifi e detecção de audio.m4a, obteve erro: %v", err)
	}
	if len(sr.calls) != 2 {
		t.Fatalf("esperava 2 chamadas (1ª falha SSL + retry), obteve %d", len(sr.calls))
	}
	if !strings.Contains(strings.Join(sr.calls[1], " "), "--compat-options no-certifi") {
		t.Errorf("retry deveria incluir --compat-options no-certifi: %v", sr.calls[1])
	}
	if in.AudioPath != filepath.Join(dest, "audio.m4a") {
		t.Errorf("esperava AudioPath audio.m4a, obteve %q", in.AudioPath)
	}
}

func TestTranscribeAudioWithRunner(t *testing.T) {
	tmp := t.TempDir()
	audio := filepath.Join(tmp, "audio.m4a")
	if err := os.WriteFile(audio, []byte("fake"), 0o644); err != nil {
		t.Fatal(err)
	}
	fr := &fakeRunner{out: "Hoje vamos usar o ComfyUI e o WhisperX."}
	txt, err := videorea.TranscribeAudioWithRunner(context.Background(), fr, audio)
	if err != nil {
		t.Fatalf("TranscribeAudioWithRunner falhou: %v", err)
	}
	if !strings.Contains(txt, "ComfyUI") {
		t.Errorf("esperava transcrição retornada, obteve %q", txt)
	}
}

func TestCollectFreeAssets(t *testing.T) {
	desc := "Repo: https://github.com/obra/superpowers Guia gratis: https://exemplo.com/guia.txt Pago: https://youtube.com/@canal"
	links := videorea.ExtractDescriptionLinks(desc)
	if len(links) < 2 {
		t.Fatalf("esperava ao menos 2 links úteis extraídos, obteve %+v", links)
	}
	assetsDir := t.TempDir()
	fetcher := func(_ context.Context, rawURL string) ([]byte, string, error) {
		if strings.Contains(rawURL, "guia.txt") {
			return []byte("Prompt: use analogia simples"), ".txt", nil
		}
		return nil, "", errors.New("403 forbidden")
	}
	collected := videorea.CollectFreeAssets(context.Background(), links, assetsDir, fetcher)
	var gotDownloaded bool
	for _, c := range collected {
		if c.Downloaded && c.LocalPath != "" {
			if _, err := os.Stat(c.LocalPath); err == nil {
				gotDownloaded = true
			}
		}
	}
	if !gotDownloaded {
		t.Errorf("esperava ao menos 1 material gratuito baixado em %s: %+v", assetsDir, collected)
	}
}
