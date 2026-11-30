package videofeature

// SafeBox representa os limites em pixels de uma Peca visual no quadro 1080x1920.
type SafeBox struct {
	Left   int `json:"left"`
	Top    int `json:"top"`
	Right  int `json:"right"`
	Bottom int `json:"bottom"`
}

// DefaultSafeZone9x16 devolve a area util segura padrao para Reels, TikTok e Shorts.
func DefaultSafeZone9x16() SafeBox {
	return SafeBox{
		Left:   SafeLeftPx,
		Top:    SafeTopPx,
		Right:  CanvasWidth - SafeRightPx,
		Bottom: CanvasHeight - SafeBottomPx,
	}
}

// ValidateSafeZone confere se a caixa respeita as margens seguras de redes sociais verticais.
func ValidateSafeZone(box SafeBox) error {
	if box.Left >= box.Right || box.Top >= box.Bottom {
		return ErrSafeZoneViolada
	}
	limit := DefaultSafeZone9x16()
	if box.Left < limit.Left || box.Top < limit.Top {
		return ErrSafeZoneViolada
	}
	if box.Right > limit.Right || box.Bottom > limit.Bottom {
		return ErrSafeZoneViolada
	}
	return nil
}
