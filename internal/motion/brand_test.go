package motion

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestMotionInputValidate(t *testing.T) {
	cases := []struct {
		name    string
		input   MotionInput
		wantErr error
	}{
		{
			name:    "valido completo",
			input:   MotionInput{SourcePath: "video.mp4", BrandPath: "BRAND.md", OutputDir: "out"},
			wantErr: nil,
		},
		{
			name:    "source vazio retorna ErrInvalidInput",
			input:   MotionInput{SourcePath: "   ", OutputDir: "out"},
			wantErr: ErrInvalidInput,
		},
		{
			name:    "output vazio retorna ErrInvalidInput",
			input:   MotionInput{SourcePath: "video.mp4", OutputDir: ""},
			wantErr: ErrInvalidInput,
		},
		{
			name:    "path traversal em source rejeitado",
			input:   MotionInput{SourcePath: "../segredo.mp4", OutputDir: "out"},
			wantErr: ErrInvalidInput,
		},
		{
			name:    "path traversal em output rejeitado",
			input:   MotionInput{SourcePath: "video.mp4", OutputDir: "out/../../tmp"},
			wantErr: ErrInvalidInput,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.input.Validate()
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Validate() erro = %v, esperado %v", err, tc.wantErr)
			}
		})
	}
}

func TestParseBrand(t *testing.T) {
	dir := t.TempDir()
	brandFile := filepath.Join(dir, "BRAND.md")
	content := `# BRAND.md
- **Canal**: LegoLoop Studio
- **Formato**: 1920x1080
- **FPS**: 60
- **Cores**: #0F172A, #38BDF8, #F8FAFC
- **Fonte**: Inter
- **Energia**: alta
- **Som**: synthwave minimalista

## Nunca Fazer
- Usar fontes cursivas
- Saturar fundo com neon puro
`
	if err := os.WriteFile(brandFile, []byte(content), 0o600); err != nil {
		t.Fatalf("erro escrevendo BRAND.md: %v", err)
	}

	cfg, err := ParseBrand(brandFile)
	if err != nil {
		t.Fatalf("ParseBrand erro inesperado: %v", err)
	}
	if cfg.Channel != "LegoLoop Studio" {
		t.Errorf("Channel = %q, esperado %q", cfg.Channel, "LegoLoop Studio")
	}
	if cfg.Format != "1920x1080" || cfg.FPS != 60 {
		t.Errorf("Format/FPS = %q/%d, esperado 1920x1080/60", cfg.Format, cfg.FPS)
	}
	if len(cfg.Colors) != 3 || cfg.Colors[0] != "#0F172A" || cfg.Colors[1] != "#38BDF8" {
		t.Errorf("Colors = %v, esperado 3 cores hex", cfg.Colors)
	}
	if cfg.Font != "Inter" || cfg.Energy != "alta" || cfg.Sound != "synthwave minimalista" {
		t.Errorf("campos incorretos: font=%q energy=%q sound=%q", cfg.Font, cfg.Energy, cfg.Sound)
	}
	if len(cfg.NeverDo) != 2 {
		t.Errorf("NeverDo = %v, esperado 2 regras", cfg.NeverDo)
	}
}

func TestParseAndApplyBrand(t *testing.T) {
	dir := t.TempDir()
	sampleMP4 := filepath.Join(dir, "sample.mp4")
	if err := os.WriteFile(sampleMP4, []byte("ftypisom"), 0o600); err != nil {
		t.Fatalf("erro criando sample.mp4: %v", err)
	}
	brandFile := filepath.Join(dir, "BRAND.md")
	brandMD := "Canal: Marca Teste\nFormato: 1080x1920\nFPS: 30\nCores: #112233 #AABBCC\nFonte: Space Grotesk\nEnergia: media\nSom: lo-fi\n"
	if err := os.WriteFile(brandFile, []byte(brandMD), 0o600); err != nil {
		t.Fatalf("erro criando BRAND.md: %v", err)
	}
	styleFile := filepath.Join(dir, "style.md")
	if err := os.WriteFile(styleFile, []byte("- Cortes rapidos\n- Tipografia cinetica\n"), 0o600); err != nil {
		t.Fatalf("erro criando style.md: %v", err)
	}

	app, err := ParseAndApplyBrand(sampleMP4, brandFile, styleFile)
	if err != nil {
		t.Fatalf("ParseAndApplyBrand erro inesperado: %v", err)
	}
	if app.Typography != "Space Grotesk" {
		t.Errorf("Typography = %q, esperado Space Grotesk", app.Typography)
	}
	if len(app.Palette) != 2 || app.Palette[0] != "#112233" {
		t.Errorf("Palette = %v, esperado [#112233 #AABBCC]", app.Palette)
	}
	if len(app.StyleNotes) != 2 {
		t.Errorf("StyleNotes = %v, esperado 2 notas", app.StyleNotes)
	}
}
