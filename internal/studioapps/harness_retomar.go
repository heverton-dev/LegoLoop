package studioapps

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
)

// hashDoArquivo devolve o SHA-256 do arquivo em hexadecimal.
func hashDoArquivo(caminho string) (string, error) {
	raw, err := os.ReadFile(caminho)
	if err != nil {
		return "", err
	}
	soma := sha256.Sum256(raw)
	return hex.EncodeToString(soma[:]), nil
}

// aprovadosAnteriores lê o HARNESS_RECEIPT.json da rodada anterior e devolve, por slug, os apps aprovados
// cujo zip ainda existe com o mesmo SHA-256. Com Refazer, recibo ausente ou ilegível, devolve vazio:
// a rodada começa do zero.
func aprovadosAnteriores(cfg ConfigHarness) map[string]ItemHarness {
	out := map[string]ItemHarness{}
	if cfg.Refazer {
		return out
	}
	raw, err := os.ReadFile(filepath.Join(cfg.Dest, ArquivoHarnessReceipt))
	if err != nil {
		return out
	}
	var rec ReciboHarness
	if json.Unmarshal(raw, &rec) != nil {
		return out
	}
	for _, it := range rec.Itens {
		if it.Status != "aprovado" || it.SHA256 == "" {
			continue
		}
		if h, err := hashDoArquivo(filepath.FromSlash(it.Zip)); err == nil && h == it.SHA256 {
			out[it.Slug] = it
		}
	}
	return out
}
