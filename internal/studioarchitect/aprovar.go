package studioarchitect

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/jail"
)

// GravarAprovacao grava o aprovo do operador em dest/especificacao.json, por cima do que o modelo escreveu.
// O nó n02 usa modelo e nenhum humano responde nele: só o operador (por) aprova, e o modelo nunca vale como aprovo.
// Sem operador (por vazio) a função recusa e não toca no arquivo.
func GravarAprovacao(dest, por string, agora func() time.Time) error {
	por = strings.TrimSpace(por)
	if por == "" {
		return fmt.Errorf("%w: informe o operador que aprovou", ErrEspecSemAprovo)
	}
	alvo, err := jail.DentroDaRaiz(dest, arquivoEspecJSON)
	if err != nil {
		return err
	}
	raw, err := json.MarshalIndent(aprovacao{Aprovado: true, Data: agora().UTC().Format(time.RFC3339), AprovadoPor: por}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(alvo, append(raw, '\n'), 0o644); err != nil {
		return errors.Join(ErrEspecSemAprovo, err)
	}
	return nil
}
