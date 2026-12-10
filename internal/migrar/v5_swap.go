package migrar

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/heverton-dev/LegoLoop/internal/dag"
)

// pastaBackupV5 guarda o DAG legado dentro da pasta do Processo enquanto o v5 ocupa o nome dele (D7).
const pastaBackupV5 = ".legoloop-bak"

// ErrSwapV5 indica que o swap ou o reverter foi recusado. Nada foi movido.
var ErrSwapV5 = errors.New("migrar: swap v5 recusado")

// caminhosSwap reune os quatro caminhos que o swap e o reverter usam.
type caminhosSwap struct {
	legado, v5, pastaBak, backup string
}

func caminhosDoSwap(dir, slug string) caminhosSwap {
	pasta := filepath.Join(dir, slug)
	return caminhosSwap{
		legado:   filepath.Join(pasta, nomeDagProcesso),
		v5:       filepath.Join(pasta, nomeDagV5),
		pastaBak: filepath.Join(pasta, pastaBackupV5),
		backup:   filepath.Join(pasta, pastaBackupV5, nomeDagProcesso),
	}
}

// SwapV5 move o DAG legado para .legoloop-bak/ e renomeia o v5 para o nome do legado.
// Só age se Ler(v5) devolve o mesmo DAG que Parse(legado). ids.v5.json fica onde está.
func SwapV5(dir, slug string) error {
	c := caminhosDoSwap(dir, slug)
	if err := conferirSwap(c); err != nil {
		return err
	}
	if err := os.MkdirAll(c.pastaBak, 0o755); err != nil {
		return err
	}
	if err := os.Rename(c.legado, c.backup); err != nil {
		return err
	}
	if err := os.Rename(c.v5, c.legado); err != nil {
		return errors.Join(err, os.Rename(c.backup, c.legado))
	}
	return nil
}

// conferirSwap recusa o swap sem v5, com backup já feito ou com v5 que não reproduz o legado.
func conferirSwap(c caminhosSwap) error {
	if existe(c.backup) {
		return fmt.Errorf("%w: já existe backup em %s", ErrSwapV5, c.backup)
	}
	brutoV5, err := os.ReadFile(c.v5)
	if err != nil {
		return fmt.Errorf("%w: sem v5 em %s", ErrSwapV5, c.v5)
	}
	brutoLegado, err := os.ReadFile(c.legado)
	if err != nil {
		return fmt.Errorf("%w: sem DAG legado em %s", ErrSwapV5, c.legado)
	}
	legado, err := dag.Ler(brutoLegado)
	if err != nil {
		return fmt.Errorf("%w: o legado não lê por Ler: %v", ErrSwapV5, err)
	}
	lido, err := dag.Ler(brutoV5)
	if err != nil {
		return fmt.Errorf("%w: o v5 não lê por Ler: %v", ErrSwapV5, err)
	}
	if !mesmoDAG(legado, lido) {
		return fmt.Errorf("%w: Ler(v5) difere de Parse(legado); regrave o v5", ErrSwapV5)
	}
	return nil
}

func mesmoDAG(a, b *dag.DAG) bool {
	ja, errA := json.Marshal(a)
	jb, errB := json.Marshal(b)
	return errA == nil && errB == nil && string(ja) == string(jb)
}

func existe(caminho string) bool {
	_, err := os.Stat(caminho)
	return err == nil
}

// ReverterV5 desfaz o swap: o v5 volta ao nome .v5.json e o legado volta ao nome original.
// Os bytes movidos não mudam, então o hash do legado volta igual ao do baseline.
func ReverterV5(dir, slug string) error {
	c := caminhosDoSwap(dir, slug)
	if !existe(c.backup) {
		return fmt.Errorf("%w: sem backup em %s", ErrSwapV5, c.backup)
	}
	if existe(c.v5) {
		return fmt.Errorf("%w: já existe %s", ErrConflitoV5, c.v5)
	}
	if err := os.Rename(c.legado, c.v5); err != nil {
		return err
	}
	if err := os.Rename(c.backup, c.legado); err != nil {
		return errors.Join(err, os.Rename(c.v5, c.legado))
	}
	return removerSeVazia(c.pastaBak)
}

// removerSeVazia apaga a pasta só quando não sobrou arquivo nela.
func removerSeVazia(pasta string) error {
	entradas, err := os.ReadDir(pasta)
	if err != nil || len(entradas) > 0 {
		return err
	}
	return os.Remove(pasta)
}
