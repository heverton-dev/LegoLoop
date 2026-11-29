package graduacao

import "github.com/heverton-dev/LegoLoop/internal/processo"

// Historico soma as execuções aprovadas sem correção e totais de todos os Stop-Gates do Processo.
func Historico(fsys processo.FS, dir string) (aprovadas, total int, err error) {
	reg, existe, err := CarregarRegistro(fsys, dir)
	if err != nil || !existe {
		return 0, 0, err
	}
	for _, est := range reg.Gates {
		aprovadas += est.Aprovadas
		total += est.Execucoes
	}
	return aprovadas, total, nil
}
