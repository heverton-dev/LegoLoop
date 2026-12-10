package migrar

import (
	"bytes"
	"errors"
	"fmt"
	"os"
)

// troca descreve um arquivo v5 que a regravação muda.
type troca struct {
	alvo   arquivoAlvo
	atual  []byte
	existe bool
}

// RegravarV5 substitui o v5 e o ids.v5.json gerados antes. O original vai para <arquivo>.legoloop-bak
// ao lado dele (R6, D5). Arquivo igual não muda, então a segunda execução é idempotente.
// Backup existente com conteúdo diferente dá ErrConflitoV5 e nada é escrito.
func RegravarV5(dir, slug string) (RelatorioV5, error) {
	rel, alvos, err := prepararAlvos(dir, slug)
	if err != nil {
		return rel, err
	}
	trocas, err := planejarTrocas(alvos)
	if err != nil {
		return rel, err
	}
	return rel, aplicarTrocas(trocas)
}

// planejarTrocas lista os arquivos a escrever e confere todos os backups antes de mexer em qualquer um.
func planejarTrocas(alvos []arquivoAlvo) ([]troca, error) {
	var trocas []troca
	for _, a := range alvos {
		atual, err := os.ReadFile(a.caminho)
		existe := err == nil
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		if existe && bytes.Equal(atual, a.conteudo) {
			continue
		}
		if existe {
			if err := conferirBackup(a.caminho+sufixoBackupV5, atual); err != nil {
				return nil, err
			}
		}
		trocas = append(trocas, troca{alvo: a, atual: atual, existe: existe})
	}
	return trocas, nil
}

// conferirBackup aceita backup ausente ou igual ao arquivo atual. Backup diferente dá ErrConflitoV5.
func conferirBackup(caminho string, atual []byte) error {
	guardado, err := os.ReadFile(caminho)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !bytes.Equal(guardado, atual) {
		return fmt.Errorf("%w: backup %s", ErrConflitoV5, caminho)
	}
	return nil
}

// aplicarTrocas guarda todos os originais primeiro e só depois escreve os novos.
func aplicarTrocas(trocas []troca) error {
	for _, t := range trocas {
		if t.existe {
			if err := guardarBackup(t.alvo.caminho); err != nil {
				return err
			}
		}
	}
	for _, t := range trocas {
		if err := os.WriteFile(t.alvo.caminho, t.alvo.conteudo, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// guardarBackup move o arquivo para <arquivo>.legoloop-bak. Backup já igual (conferido antes) fica como está.
func guardarBackup(caminho string) error {
	backup := caminho + sufixoBackupV5
	if _, err := os.Stat(backup); err == nil {
		return nil
	}
	return os.Rename(caminho, backup)
}
