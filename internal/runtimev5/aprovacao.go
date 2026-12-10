package runtimev5

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
)

// ErrSemAprovacao indica nó hash_pinned sem aprovação, ou aprovado antes de ser alterado.
var ErrSemAprovacao = errors.New("runtimev5: nó hash_pinned sem aprovação válida")

const arquivoAprovacoes = "aprovacoes.json"

// hashDoNo devolve o sha256 do nó serializado. A serialização ordena as chaves dos mapas.
func hashDoNo(n v5.Node) (string, error) {
	b, err := json.Marshal(n)
	if err != nil {
		return "", fmt.Errorf("runtimev5: serializar nó %s: %w", n.ID, err)
	}
	soma := sha256.Sum256(b)
	return hex.EncodeToString(soma[:]), nil
}

// lerAprovacoes devolve o mapa id do nó para hash aprovado. Arquivo ausente vale mapa vazio.
func lerAprovacoes(dir string) (map[string]string, error) {
	b, err := os.ReadFile(filepath.Join(dir, arquivoAprovacoes))
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("runtimev5: ler aprovações: %w", err)
	}
	mapa := map[string]string{}
	if err := json.Unmarshal(b, &mapa); err != nil {
		return nil, fmt.Errorf("runtimev5: aprovações inválidas: %w", err)
	}
	return mapa, nil
}

// Aprovar grava em <dir>/aprovacoes.json o hash atual do nó e mantém as aprovações dos outros nós.
func Aprovar(dir string, n v5.Node) error {
	h, err := hashDoNo(n)
	if err != nil {
		return err
	}
	mapa, err := lerAprovacoes(dir)
	if err != nil {
		return err
	}
	mapa[n.ID] = h
	b, err := json.MarshalIndent(mapa, "", "  ")
	if err != nil {
		return fmt.Errorf("runtimev5: gravar aprovações: %w", err)
	}
	return os.WriteFile(filepath.Join(dir, arquivoAprovacoes), append(b, '\n'), 0o644)
}

// ConferirAprovacao exige aprovação com o hash atual quando o nó tem hash_pinned.
func ConferirAprovacao(dir string, n v5.Node) error {
	if !n.HashPinned {
		return nil
	}
	h, err := hashDoNo(n)
	if err != nil {
		return err
	}
	mapa, err := lerAprovacoes(dir)
	if err != nil {
		return err
	}
	if mapa[n.ID] != h {
		return fmt.Errorf("%w: %s", ErrSemAprovacao, n.ID)
	}
	return nil
}
