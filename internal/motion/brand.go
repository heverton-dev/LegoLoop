package motion

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var hexColorPattern = regexp.MustCompile(`#[0-9A-Fa-f]{6}\b|#[0-9A-Fa-f]{3}\b`)

// DefaultBrand retorna uma configuração padrão segura quando BRAND.md é omitido.
func DefaultBrand() BrandConfig {
	return BrandConfig{
		Channel: "LegoLoop",
		Format:  "1920x1080",
		FPS:     30,
		Colors:  []string{"#0F172A", "#38BDF8", "#F8FAFC"},
		Font:    "Inter",
		Energy:  "media",
		Sound:   "ambiente limpo",
	}
}

// ParseBrand lê e extrai as diretrizes de identidade visual de um arquivo BRAND.md.
func ParseBrand(path string) (BrandConfig, error) {
	if err := validateSafePath(path); err != nil || strings.TrimSpace(path) == "" {
		return BrandConfig{}, fmt.Errorf("%w: caminho de BRAND.md inválido", ErrInvalidInput)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return BrandConfig{}, fmt.Errorf("motion: falha ao ler BRAND.md: %w", err)
	}
	return parseBrandContent(string(raw)), nil
}

func parseBrandContent(content string) BrandConfig {
	cfg := BrandConfig{FPS: 30, Format: "1920x1080"}
	inNeverDo := false
	for _, rawLine := range strings.Split(content, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			inNeverDo = isNeverDoHeading(line)
			continue
		}
		if inNeverDo {
			if item := trimBullet(line); item != "" {
				cfg.NeverDo = append(cfg.NeverDo, item)
			}
			continue
		}
		applyBrandLine(&cfg, line)
	}
	return cfg
}

func isNeverDoHeading(line string) bool {
	lower := strings.ToLower(line)
	return strings.Contains(lower, "nunca") || strings.Contains(lower, "never")
}

func trimBullet(line string) string {
	trimmed := strings.TrimLeft(line, "-*• \t")
	return strings.TrimSpace(trimmed)
}

func applyBrandLine(cfg *BrandConfig, line string) {
	cleaned := strings.ReplaceAll(trimBullet(line), "**", "")
	key, val, ok := strings.Cut(cleaned, ":")
	if !ok {
		return
	}
	k := strings.ToLower(strings.TrimSpace(key))
	v := strings.TrimSpace(val)
	if v == "" {
		return
	}
	assignBrandField(cfg, k, v)
}

func assignBrandField(cfg *BrandConfig, key, val string) {
	switch {
	case strings.Contains(key, "canal") || strings.Contains(key, "channel"):
		cfg.Channel = val
	case strings.Contains(key, "formato") || strings.Contains(key, "format"):
		cfg.Format = val
	case key == "fps":
		if n, err := strconv.Atoi(strings.Fields(val)[0]); err == nil && n > 0 {
			cfg.FPS = n
		}
	case strings.Contains(key, "cor") || strings.Contains(key, "color") || strings.Contains(key, "paleta"):
		cfg.Colors = extractHexColors(val)
	case strings.Contains(key, "fonte") || strings.Contains(key, "font") || strings.Contains(key, "tipografia"):
		cfg.Font = val
	case strings.Contains(key, "energia") || strings.Contains(key, "energy"):
		cfg.Energy = val
	case strings.Contains(key, "som") || strings.Contains(key, "sound") || strings.Contains(key, "audio"):
		cfg.Sound = val
	case strings.Contains(key, "nunca") || strings.Contains(key, "never"):
		cfg.NeverDo = append(cfg.NeverDo, val)
	}
}

func extractHexColors(val string) []string {
	matches := hexColorPattern.FindAllString(val, -1)
	colors := make([]string, 0, len(matches))
	for _, c := range matches {
		colors = append(colors, strings.ToUpper(c))
	}
	return colors
}

// ParseStyleFile lê diretrizes opcionais de um arquivo de estilo.
func ParseStyleFile(path string) ([]string, error) {
	if strings.TrimSpace(path) == "" {
		return nil, nil
	}
	if err := validateSafePath(path); err != nil {
		return nil, fmt.Errorf("%w: caminho de estilo inválido", ErrInvalidInput)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("motion: falha ao ler arquivo de estilo: %w", err)
	}
	var notes []string
	for _, line := range strings.Split(string(raw), "\n") {
		item := trimBullet(strings.TrimSpace(line))
		if item != "" && !strings.HasPrefix(item, "#") {
			notes = append(notes, item)
		}
	}
	return notes, nil
}

// ParseAndApplyBrand valida a fonte, carrega BRAND.md e o guia de estilo.
func ParseAndApplyBrand(sourcePath, brandPath, stylePath string) (BrandApplication, error) {
	if err := validateSource(sourcePath); err != nil {
		return BrandApplication{}, err
	}
	brand := DefaultBrand()
	if strings.TrimSpace(brandPath) != "" {
		parsed, err := ParseBrand(brandPath)
		if err != nil {
			return BrandApplication{}, err
		}
		brand = parsed
	}
	estilo, err := ParseStyleDecode(stylePath)
	if err != nil {
		return BrandApplication{}, err
	}
	return BrandApplication{
		SourcePath: sourcePath,
		Brand:      brand,
		StyleNotes: estilo.Notas,
		Arquetipos: estilo.IDs(),
		Typography: brand.Font,
		Palette:    brand.Colors,
	}, nil
}

func validateSource(sourcePath string) error {
	trimmed := strings.TrimSpace(sourcePath)
	if trimmed == "" {
		return ErrInvalidInput
	}
	if strings.HasPrefix(trimmed, "http://") || strings.HasPrefix(trimmed, "https://") {
		return nil
	}
	if err := validateSafePath(trimmed); err != nil {
		return err
	}
	if _, err := os.Stat(trimmed); err != nil {
		return fmt.Errorf("%w: fonte não encontrada: %v", ErrInvalidInput, err)
	}
	return nil
}
