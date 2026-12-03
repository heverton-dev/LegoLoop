package videorea

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var urlExtractRe = regexp.MustCompile(`https?://[^\s<>"'\)\]]+`)

// AssetFetcher baixa o conteúdo bruto de uma URL e retorna bytes, extensão sugerida e erro.
type AssetFetcher func(ctx context.Context, rawURL string) ([]byte, string, error)

// ExtractDescriptionLinks extrai e classifica links úteis da descrição ou texto do vídeo.
func ExtractDescriptionLinks(text string) []ExtractedLink {
	seen := map[string]bool{}
	var out []ExtractedLink
	for _, raw := range urlExtractRe.FindAllString(text, -1) {
		clean := strings.TrimRight(raw, ".,;:!?")
		if clean == "" || seen[clean] || isTrivialSocialLink(clean) {
			continue
		}
		seen[clean] = true
		out = append(out, ExtractedLink{URL: clean, Kind: classifyExtractedLink(clean)})
	}
	return out
}

func isTrivialSocialLink(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return true
	}
	host := strings.ToLower(u.Host)
	path := strings.ToLower(u.Path)
	if (strings.Contains(host, "youtube.com") || strings.Contains(host, "youtu.be")) &&
		(strings.HasPrefix(path, "/@") || strings.HasPrefix(path, "/watch") || strings.HasPrefix(path, "/channel")) {
		return true
	}
	return false
}

func classifyExtractedLink(rawURL string) string {
	lower := strings.ToLower(rawURL)
	if strings.Contains(lower, "github.com/") {
		return "github"
	}
	for _, ext := range []string{".txt", ".md", ".json", ".yaml", ".yml", ".zip", ".pdf", ".py", ".skill"} {
		if strings.HasSuffix(lower, ext) {
			return "free_asset"
		}
	}
	if strings.Contains(lower, "gist.github") || strings.Contains(lower, "notion") || strings.Contains(lower, "drive.google") {
		return "free_asset"
	}
	return "reference"
}

// CollectFreeAssets tenta baixar materiais gratuitos acessíveis para destDir sem falhar o Processo.
func CollectFreeAssets(ctx context.Context, links []ExtractedLink, destDir string, fetcher AssetFetcher) []ExtractedLink {
	if fetcher == nil {
		fetcher = defaultAssetFetcher
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return links
	}
	out := make([]ExtractedLink, len(links))
	for i, l := range links {
		out[i] = tryCollectOneAsset(ctx, l, destDir, i, fetcher)
	}
	return out
}

func tryCollectOneAsset(ctx context.Context, l ExtractedLink, destDir string, idx int, fetcher AssetFetcher) ExtractedLink {
	if l.Kind != "free_asset" && l.Kind != "github" {
		return l
	}
	data, ext, err := fetcher(ctx, l.URL)
	if err != nil || len(data) == 0 {
		if err != nil {
			l.Note = err.Error()
		}
		return l
	}
	name := safeAssetFilename(l.URL, idx, ext)
	dst := filepath.Join(destDir, name)
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		l.Note = err.Error()
		return l
	}
	l.Downloaded = true
	l.LocalPath = dst
	return l
}

func safeAssetFilename(rawURL string, idx int, ext string) string {
	u, err := url.Parse(rawURL)
	base := "asset"
	if err == nil && u.Path != "" {
		b := filepath.Base(u.Path)
		if clean := sanitizeToSlug(strings.TrimSuffix(b, filepath.Ext(b))); clean != "" {
			base = clean
		}
		if ext == "" {
			ext = filepath.Ext(b)
		}
	}
	if ext == "" || len(ext) > 8 {
		ext = ".txt"
	}
	return base + "_" + string(rune('a'+(idx%26))) + ext
}

func defaultAssetFetcher(ctx context.Context, rawURL string) ([]byte, string, error) {
	client := &http.Client{Timeout: 8 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", http.ErrHandlerTimeout
	}
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if strings.Contains(ct, "text/html") {
		return nil, "", os.ErrInvalid
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	return data, extFromContentType(ct, rawURL), err
}

func extFromContentType(ct, rawURL string) string {
	if ext := filepath.Ext(strings.Split(rawURL, "?")[0]); ext != "" && len(ext) <= 8 {
		return ext
	}
	switch {
	case strings.Contains(ct, "json"):
		return ".json"
	case strings.Contains(ct, "pdf"):
		return ".pdf"
	case strings.Contains(ct, "zip"):
		return ".zip"
	default:
		return ".txt"
	}
}
