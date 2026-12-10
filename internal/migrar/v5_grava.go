package migrar

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	// nomeDagV5 é o v5 proposto, gravado ao lado do DAG legado (D2).
	nomeDagV5 = "pipe" + "line.dag.v5.json"
	// nomeIDsV5 é a tabela legacy_id para id de cada Processo.
	nomeIDsV5 = "ids.v5.json"
	// sufixoBackupV5 marca o backup do v5 antigo ao lado dele quando --regravar o troca.
	// É o mesmo sufixo que internal/compor e internal/brain usam para guardar originais.
	sufixoBackupV5 = ".legoloop-bak"
)

var (
	// ErrConflitoV5 indica arquivo v5 existente com bytes diferentes. A gravação nunca sobrescreve (R2).
	ErrConflitoV5 = errors.New("migrar: arquivo v5 existente com conteúdo diferente")
	// ErrNaoAceitoV5 indica Processo reprovado no dry-run. Nada é gravado.
	ErrNaoAceitoV5 = errors.New("migrar: o Processo não foi aceito no dry-run")
)

type arquivoAlvo struct {
	caminho  string
	conteudo []byte
}

// GravarV5 grava o v5 e o ids.v5.json ao lado do DAG legado, só se o Processo for aceito (R1).
// Arquivo existente igual é aceito; diferente dá ErrConflitoV5 e nada é escrito (R2).
func GravarV5(dir, slug string) (RelatorioV5, error) {
	rel, alvos, err := prepararAlvos(dir, slug)
	if err != nil {
		return rel, err
	}
	return rel, gravarAlvos(alvos)
}

// prepararAlvos simula o Processo e devolve os dois arquivos a gravar. Reprovado dá ErrNaoAceitoV5.
func prepararAlvos(dir, slug string) (RelatorioV5, []arquivoAlvo, error) {
	rel, doc, err := SimularV5(dir, slug)
	if err != nil {
		return rel, nil, err
	}
	if !rel.Aceito {
		return rel, nil, fmt.Errorf("%w: %s", ErrNaoAceitoV5, rel.Motivo)
	}
	ids, err := json.MarshalIndent(rel.IDs, "", "  ")
	if err != nil {
		return rel, nil, err
	}
	pasta := filepath.Join(dir, slug)
	return rel, []arquivoAlvo{
		{filepath.Join(pasta, nomeDagV5), doc},
		{filepath.Join(pasta, nomeIDsV5), append(ids, '\n')},
	}, nil
}

// gravarAlvos confere todos os conflitos antes de escrever qualquer arquivo.
func gravarAlvos(alvos []arquivoAlvo) error {
	faltam := []arquivoAlvo{}
	for _, a := range alvos {
		existe, err := conferirExistente(a)
		if err != nil {
			return err
		}
		if !existe {
			faltam = append(faltam, a)
		}
	}
	for _, a := range faltam {
		if err := os.WriteFile(a.caminho, a.conteudo, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// conferirExistente devolve true se o arquivo já existe com os mesmos bytes e ErrConflitoV5 se difere.
func conferirExistente(a arquivoAlvo) (bool, error) {
	atual, err := os.ReadFile(a.caminho)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !bytes.Equal(atual, a.conteudo) {
		return false, fmt.Errorf("%w: %s", ErrConflitoV5, a.caminho)
	}
	return true, nil
}
