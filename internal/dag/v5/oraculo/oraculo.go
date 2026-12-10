// Package oraculo congela os 4 arquivos da DAG IR-First v5.3 e confere o hash de cada um.
// Os arquivos são cópias byte a byte; nenhum é editado.
package oraculo

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Esperado devolve um mapa novo com o nome de cada arquivo do oráculo e o sha256 aceito (bytes com LF).
// É função, e não variável global, para ninguém mudar o hash aceito em tempo de execução (regra da espinha).
func Esperado() map[string]string {
	return map[string]string{
		`validate_dag_ir_v5.3.py`:            `75bc64b9c641797b50fc56a0e787fedb75dab9cc67f4fee04509c7f65d63532f`,
		`dag-ir-v5.3.schema.json`:            `cdebd9c716b21cfbbe9f6b7da6a07b9abf509cda4308c4673d2fb88ac243ff5a`,
		`mandatory-rules.md`:                 `6c08737e574b507aa9eab81d1250659fff7eea3921b12fd28b88491917796144`,
		`pipeline.dag.ir.v5.3.template.json`: `fbdfc4df1c6861d8a98a4e2efa220bde593feb066ca52e58a37dad52b5fe11ab`,
	}
}

var (
	ErrArquivoAusente = errors.New(`oraculo: arquivo ausente`)
	ErrHashDivergente = errors.New(`oraculo: hash divergente`)
	ErrNomeInvalido   = errors.New(`oraculo: nome de arquivo invalido`)
)

// Soma devolve o sha256 hexadecimal dos bytes, com CRLF normalizado para LF.
func Soma(b []byte) string {
	b = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func nomeValido(nome string) bool {
	return nome != "" && filepath.Base(nome) == nome && nome != "." && nome != ".." && !filepath.IsAbs(nome)
}

func verificarUm(dir, nome, hash string) error {
	if !nomeValido(nome) {
		return fmt.Errorf("%w: %q", ErrNomeInvalido, nome)
	}
	b, err := os.ReadFile(filepath.Join(dir, nome))
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%w: %s", ErrArquivoAusente, nome)
	}
	if err != nil {
		return fmt.Errorf("oraculo: ler %s: %w", nome, err)
	}
	if Soma(b) != hash {
		return fmt.Errorf("%w: %s", ErrHashDivergente, nome)
	}
	return nil
}

// VerificarOraculo confere cada arquivo de esperado dentro de dir.
// Devolve ErrArquivoAusente, ErrHashDivergente ou ErrNomeInvalido, com o nome do arquivo na mensagem.
// Só lê; nunca cria arquivo.
func VerificarOraculo(dir string, esperado map[string]string) error {
	nomes := make([]string, 0, len(esperado))
	for n := range esperado {
		nomes = append(nomes, n)
	}
	sort.Strings(nomes)
	for _, n := range nomes {
		if err := verificarUm(dir, n, esperado[n]); err != nil {
			return err
		}
	}
	return nil
}
