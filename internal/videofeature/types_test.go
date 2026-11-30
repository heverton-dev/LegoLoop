package videofeature

import (
	"errors"
	"strings"
	"testing"
)

func validFeatureSpec() FeatureSpec {
	return FeatureSpec{
		AppSlug:     "studio-racha",
		FeatureSlug: "pix",
		BrandPath:   "docs/motion-style/brands/studio-racha.json",
		AppURL:      "https://studio-racha.hevertonperes.org",
		OutputDir:   "docs/video-feature/studio-racha/pix/scratch/out",
		Acts: []ActSpec{
			{
				Kind:      ActHook,
				Headline:  "Cobrar o grupo",
				Accent:    "sem constrangimento",
				Narration: "Quer fechar a conta do grupo sem cobrar ninguem no privado?",
			},
			{
				Kind:      ActDemo,
				Headline:  "Gere o Pix",
				Accent:    "em um toque",
				Narration: "Toque em acertar contas, gere o codigo Pix exato e compartilhe o link publico.",
				Steps: []TapStep{
					{
						Label:            "Gerar QR Code Pix",
						XPct:             50,
						YPct:             62,
						BeforeScreenPath: "screens/racha-mobile-detalhe.png",
						AfterScreenPath:  "screens/racha-mobile-pix.png",
					},
				},
			},
			{
				Kind:      ActCTA,
				Headline:  "Teste agora gratis",
				Accent:    "sem cadastro",
				Narration: "Acesse studio racha ponto heverton peres ponto org e divida sem atrito.",
			},
		},
	}
}

func TestFeatureSpecValidateHappyPath(t *testing.T) {
	spec := validFeatureSpec()
	if err := spec.Validate(); err != nil {
		t.Fatalf("esperava spec valida, obteve erro: %v", err)
	}
}

func TestFeatureSpecValidateRejectsInvalidActsAndFields(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(*FeatureSpec)
		wantErr error
	}{
		{
			name:    "app_slug_vazio",
			mutate:  func(s *FeatureSpec) { s.AppSlug = "   " },
			wantErr: ErrSpecInvalida,
		},
		{
			name:    "feature_slug_vazio",
			mutate:  func(s *FeatureSpec) { s.FeatureSlug = "" },
			wantErr: ErrSpecInvalida,
		},
		{
			name:    "apenas_dois_atos",
			mutate:  func(s *FeatureSpec) { s.Acts = s.Acts[:2] },
			wantErr: ErrAtosInvalidos,
		},
		{
			name: "ordem_incorreta_dos_atos",
			mutate: func(s *FeatureSpec) {
				s.Acts[0].Kind = ActDemo
				s.Acts[1].Kind = ActHook
			},
			wantErr: ErrAtosInvalidos,
		},
		{
			name:    "demo_sem_steps",
			mutate:  func(s *FeatureSpec) { s.Acts[1].Steps = nil },
			wantErr: ErrSpecInvalida,
		},
		{
			name:    "narracao_vazia",
			mutate:  func(s *FeatureSpec) { s.Acts[2].Narration = "  " },
			wantErr: ErrSpecInvalida,
		},
		{
			name:    "tap_fora_de_0_100",
			mutate:  func(s *FeatureSpec) { s.Acts[1].Steps[0].XPct = 120 },
			wantErr: ErrSpecInvalida,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			spec := validFeatureSpec()
			tc.mutate(&spec)
			err := spec.Validate()
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("caso %s: esperava %v, obteve %v", tc.name, tc.wantErr, err)
			}
		})
	}
}

func TestNormalizePTBRReplacesProblematicAcronyms(t *testing.T) {
	in := "Gere QR Code Pix EMVCo e envie no WhatsApp via URL /r/token!"
	got := NormalizePTBR(in)
	if strings.Contains(got, "EMVCo") || strings.Contains(got, "/r/") || strings.Contains(got, "URL") {
		t.Fatalf("esperava substituicao fonetica limpa, obteve: %q", got)
	}
	if !strings.HasSuffix(got, "!") {
		t.Fatalf("esperava preservar pontuacao final, obteve: %q", got)
	}
	if NormalizePTBR("   ") != "" {
		t.Fatalf("texto em branco deve retornar vazio")
	}
}

func TestValidateSafeZoneReels9x16(t *testing.T) {
	okBox := SafeBox{Left: 64, Top: 160, Right: 940, Bottom: 1680}
	if err := ValidateSafeZone(okBox); err != nil {
		t.Fatalf("esperava box segura, obteve: %v", err)
	}

	badBoxes := []SafeBox{
		{Left: 20, Top: 160, Right: 900, Bottom: 1600},  // viola left < 48
		{Left: 64, Top: 90, Right: 900, Bottom: 1600},   // viola top < 140
		{Left: 64, Top: 160, Right: 1010, Bottom: 1600}, // viola right > 970
		{Left: 64, Top: 160, Right: 900, Bottom: 1750},  // viola bottom > 1700
		{Left: 500, Top: 800, Right: 400, Bottom: 1000}, // caixa invertida
	}
	for i, b := range badBoxes {
		if err := ValidateSafeZone(b); !errors.Is(err, ErrSafeZoneViolada) {
			t.Fatalf("caso %d (%+v): esperava ErrSafeZoneViolada, obteve %v", i, b, err)
		}
	}
}
