package videofeature

import (
	"image/png"
	"os"
)

// ValidateMobilePNG inspeciona o cabecalho de um PNG e exige viewport mobile 390x844 (1x ou 2x).
func ValidateMobilePNG(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	cfg, err := png.DecodeConfig(f)
	if err != nil {
		return ErrViewportInvalida
	}
	if (cfg.Width == MobileWidth && cfg.Height == MobileHeight) ||
		(cfg.Width == MobileWidth*2 && cfg.Height == MobileHeight*2) {
		return nil
	}
	return ErrViewportInvalida
}
