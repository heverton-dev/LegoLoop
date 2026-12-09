package commit

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Instalacao reconstrói o legoloop e troca o binário do PATH pelo novo. Campos nulos usam o real.
// Fora do projeto (sem cmd/legoloop na raiz), não faz nada.
type Instalacao struct {
	Raiz      string
	Construir func(ctx context.Context, raiz, saida string) error
	Procurar  func(nome string) (string, error)
}

func nomeBinario() string { return NomeBinarioDe(runtime.GOOS) }

// NomeBinarioDe devolve o nome do executável no sistema operacional informado.
func NomeBinarioDe(goos string) string {
	if goos == "windows" {
		return "legoloop.exe"
	}
	return "legoloop"
}

func construirComGo(ctx context.Context, raiz, saida string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "build", "-o", saida, "./cmd/legoloop")
	cmd.Dir = raiz
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Executar reconstrói bin/legoloop e troca o binário achado no PATH. O antigo vira <nome>.old.
// Falha de build não toca no binário do PATH.
func (i *Instalacao) Executar(ctx context.Context, stdout io.Writer) error {
	if info, err := os.Stat(filepath.Join(i.Raiz, "cmd", "legoloop")); err != nil || !info.IsDir() {
		return nil
	}
	construir, procurar := i.Construir, i.Procurar
	if construir == nil {
		construir = construirComGo
	}
	if procurar == nil {
		procurar = exec.LookPath
	}
	saida := filepath.Join(i.Raiz, "bin", nomeBinario())
	if err := construirETrocar(ctx, construir, i.Raiz, saida); err != nil {
		return fmt.Errorf("rebuild falhou: %w", err)
	}
	fmt.Fprintf(stdout, "Binário reconstruído: %s\n", saida)
	destino, err := procurar("legoloop")
	if err != nil {
		fmt.Fprintln(stdout, "legoloop não está no PATH: só o bin/ foi atualizado.")
		return nil
	}
	if mesmoArquivo(destino, saida) {
		fmt.Fprintf(stdout, "O PATH aponta para %s: nada a copiar.\n", saida)
		return nil
	}
	anterior, err := trocarBinario(destino, saida)
	if err != nil {
		return fmt.Errorf("instalar em %s: %w", destino, err)
	}
	fmt.Fprintf(stdout, "Binário do PATH atualizado: %s (anterior em %s). Agora reinicie o Studio e o servidor MCP, que seguem com o binário velho na memória.\n", destino, filepath.Base(anterior))
	return nil
}

// construirETrocar compila para <saida>.build e troca saida por renomeação: o bin/legoloop.exe pode estar em
// uso por outro processo, e o go build não sobrescreve executável em uso. O temporário nunca fica.
func construirETrocar(ctx context.Context, construir func(context.Context, string, string) error, raiz, saida string) (err error) {
	if err := os.MkdirAll(filepath.Dir(saida), 0o755); err != nil {
		return err
	}
	tmp := saida + ".build"
	defer func() { err = errors.Join(err, removerSeExiste(tmp)) }()
	if err := construir(ctx, raiz, tmp); err != nil {
		return err
	}
	_, err = trocarBinario(saida, tmp)
	return err
}

func mesmoArquivo(a, b string) bool {
	ia, errA := os.Stat(a)
	ib, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(ia, ib)
}

// trocarBinario copia novo para um temporário ao lado do destino, renomeia o destino para .old
// (o Windows aceita renomear executável em uso) e promove o temporário. Se o .old anterior não puder
// ser apagado (executável ainda em uso), o antigo vai para <nome>.old.<nanossegundos>. Devolve onde ficou.
func trocarBinario(destino, novo string) (string, error) {
	tmp := destino + ".novo"
	if err := copiarArquivo(novo, tmp); err != nil {
		return "", errors.Join(err, removerSeExiste(tmp))
	}
	old := destino + ".old"
	if err := removerSeExiste(old); err != nil {
		old = fmt.Sprintf("%s.old.%d", destino, time.Now().UnixNano())
	}
	if err := os.Rename(destino, old); err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", errors.Join(err, removerSeExiste(tmp))
	}
	if err := os.Rename(tmp, destino); err != nil {
		return "", errors.Join(err, os.Rename(old, destino))
	}
	limparOldsAntigos(destino, old)
	return old, nil
}

// limparOldsAntigos remove backups .old.* de execuções anteriores que não estejam mais em uso.
func limparOldsAntigos(destino, manter string) {
	encontrados, err := filepath.Glob(destino + ".old.*")
	if err != nil {
		return
	}
	for _, arq := range encontrados {
		if arq == manter {
			continue
		}
		_ = removerSeExiste(arq)
	}
}

func removerSeExiste(cam string) error {
	if err := os.Remove(cam); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func copiarArquivo(origem, destino string) (err error) {
	in, err := os.Open(origem)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, in.Close()) }()
	out, err := os.OpenFile(destino, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, errCopia := io.Copy(out, in); errCopia != nil {
		return errors.Join(errCopia, out.Close())
	}
	return out.Close()
}
