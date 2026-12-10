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
	backup string // destino escolhido do original; vazio se o arquivo não existia
}

// RegravarV5 substitui o v5 e o ids.v5.json gerados antes. O original vai para <arquivo>.legoloop-bak
// ao lado dele (R6, D5). Arquivo igual não muda, então a segunda execução é idempotente.
// Backup existente com conteúdo diferente fica intacto e o original vai para .legoloop-bak.2, .3, ... (D3 do ciclo 4).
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
		t := troca{alvo: a, atual: atual, existe: existe}
		if existe {
			if t.backup, err = escolherBackup(a.caminho+sufixoBackupV5, atual); err != nil {
				return nil, err
			}
		}
		trocas = append(trocas, t)
	}
	return trocas, nil
}

// maxBackupsV5 limita a busca por um nome de backup livre.
const maxBackupsV5 = 1000

// escolherBackup devolve o primeiro nome livre entre base, base.2, base.3, ... ou o primeiro que já guarda
// o conteúdo atual. Nunca toca em backup existente com outro conteúdo (D3 do ciclo 4).
func escolherBackup(base string, atual []byte) (string, error) {
	for i := 1; i <= maxBackupsV5; i++ {
		candidato := base
		if i > 1 {
			candidato = fmt.Sprintf("%s.%d", base, i)
		}
		guardado, err := os.ReadFile(candidato)
		if errors.Is(err, os.ErrNotExist) || (err == nil && bytes.Equal(guardado, atual)) {
			return candidato, nil
		}
		if err != nil {
			return "", err
		}
	}
	return "", fmt.Errorf("%w: mais de %d backups em %s", ErrConflitoV5, maxBackupsV5, base)
}

// aplicarTrocas guarda todos os originais primeiro e só depois escreve os novos.
func aplicarTrocas(trocas []troca) error {
	for _, t := range trocas {
		if t.existe {
			if err := guardarBackup(t.alvo.caminho, t.backup); err != nil {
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

// guardarBackup move o arquivo para o backup escolhido. Backup já igual (conferido antes) fica como está.
func guardarBackup(caminho, backup string) error {
	if _, err := os.Stat(backup); err == nil {
		return nil
	}
	return os.Rename(caminho, backup)
}
