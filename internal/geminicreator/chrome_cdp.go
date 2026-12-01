package geminicreator

import (
	"context"

	"github.com/heverton-dev/LegoLoop/internal/browser"
)

// SessaoCDP reutiliza o contrato CDP canonico de internal/browser.
type SessaoCDP = browser.SessaoCDP

func conectarAlvoCDP(ctx context.Context, baseCDP, destinoURL string) (SessaoCDP, error) {
	return browser.ConectarAlvoCDP(ctx, baseCDP, destinoURL)
}
