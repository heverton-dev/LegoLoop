package videorea

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// DetectPlatform identifica a plataforma de vídeo a partir da URL ou caminho local.
func DetectPlatform(rawURL string) (Platform, error) {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return "", ErrInvalidURL
	}
	if isLocalMediaInput(trimmed) {
		return PlatformLocal, nil
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Host == "" {
		return "", ErrInvalidURL
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", ErrInvalidURL
	}
	return matchHostToPlatform(strings.ToLower(parsed.Host))
}

func isLocalMediaInput(raw string) bool {
	if strings.HasPrefix(raw, "file://") || strings.HasPrefix(raw, "local://") {
		return true
	}
	if strings.Contains(raw, "://") {
		return false
	}
	if filepath.IsAbs(raw) || strings.HasPrefix(raw, "./") || strings.HasPrefix(raw, `.\`) || strings.HasPrefix(raw, "../") {
		return true
	}
	ext := strings.ToLower(filepath.Ext(raw))
	switch ext {
	case ".mp4", ".mkv", ".mov", ".webm", ".avi", ".m4a", ".mp3", ".wav", ".aac":
		return true
	}
	info, err := os.Stat(raw)
	return err == nil && !info.IsDir()
}

func matchHostToPlatform(host string) (Platform, error) {
	switch {
	case strings.Contains(host, "youtube.com") || strings.Contains(host, "youtu.be"):
		return PlatformYouTube, nil
	case strings.Contains(host, "instagram.com"):
		return PlatformInstagram, nil
	case strings.Contains(host, "tiktok.com"):
		return PlatformTikTok, nil
	case strings.Contains(host, "linkedin.com"):
		return PlatformLinkedIn, nil
	default:
		return PlatformWeb, nil
	}
}
