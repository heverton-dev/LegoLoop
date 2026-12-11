// Package trava dá exclusão mútua entre processos por arquivo de trava (criação exclusiva).
package trava

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// idadeMaxima é a idade a partir da qual uma trava é de agente morto. Uma operação protegida leva
// milissegundos; passar disso quebra a exclusão mútua.
const idadeMaxima = 30 * time.Second

// errOcupada indica que outro agente tem a trava (ou o Windows ainda remove o arquivo dela).
var errOcupada = errors.New("trava: ocupada")

// Com roda fn com a trava no arquivo dado (criação exclusiva) e cria a pasta se faltar. Trava com mais de
// 30 s é de agente morto e é roubada. Espera até 10 s. Só o dono solta a trava, e o roubo passa por uma
// segunda trava (.roubo).
func Com(arquivo string, fn func() error) (err error) {
	if err := os.MkdirAll(filepath.Dir(arquivo), 0o755); err != nil {
		return err
	}
	prazo := time.Now().Add(10 * time.Second)
	for {
		dono, errTomar := tomar(arquivo)
		if errTomar == nil {
			defer func() { err = errors.Join(err, soltar(arquivo, dono)) }()
			return fn()
		}
		if !errors.Is(errTomar, errOcupada) {
			return errTomar
		}
		if errRoubo := roubarSeVelha(arquivo); errRoubo != nil {
			return errRoubo
		}
		if time.Now().After(prazo) {
			return fmt.Errorf("trava: ocupada: %s", arquivo)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// tomar cria o arquivo da trava com um código de dono. Trava existente, ou arquivo que o Windows ainda
// remove (acesso negado), devolve errOcupada.
func tomar(trava string) (string, error) {
	dono, err := novoDono()
	if err != nil {
		return "", err
	}
	f, err := os.OpenFile(trava, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, os.ErrExist) || errors.Is(err, os.ErrPermission) {
		return "", errOcupada
	}
	if err != nil {
		return "", err
	}
	_, errGravar := f.WriteString(dono)
	if errFechar := f.Close(); errors.Join(errGravar, errFechar) != nil {
		return "", errors.Join(errGravar, errFechar, os.Remove(trava))
	}
	return dono, nil
}

func novoDono() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return fmt.Sprintf("%d-%s", os.Getpid(), hex.EncodeToString(b)), nil
}

// soltar remove a trava só se ela ainda for do dono. Trava roubada por outro agente não é tocada.
func soltar(trava, dono string) error {
	raw, err := os.ReadFile(trava)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if string(raw) != dono {
		return nil
	}
	if err := os.Remove(trava); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func arquivoVelho(caminho string) bool {
	info, err := os.Stat(caminho)
	return err == nil && time.Since(info.ModTime()) > idadeMaxima
}

// roubarSeVelha remove a trava de um agente morto. Só quem tem a trava .roubo remove, e confere a idade de
// novo depois de a pegar: assim ninguém apaga a trava nova que outro agente criou logo após o roubo.
func roubarSeVelha(trava string) (err error) {
	if !arquivoVelho(trava) {
		return nil
	}
	roubo := trava + ".roubo"
	f, errAbrir := os.OpenFile(roubo, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(errAbrir, os.ErrExist) || errors.Is(errAbrir, os.ErrPermission) {
		return removerSeVelho(roubo)
	}
	if errAbrir != nil {
		return errAbrir
	}
	defer func() { err = errors.Join(err, removerArquivo(roubo)) }()
	if errFechar := f.Close(); errFechar != nil {
		return errFechar
	}
	return removerSeVelho(trava)
}

// removerSeVelho remove o arquivo se ele passou da idade máxima. Arquivo que sumiu ou que o Windows ainda
// segura (acesso negado) não é erro: o laço de Com tenta de novo.
func removerSeVelho(caminho string) error {
	if !arquivoVelho(caminho) {
		return nil
	}
	return removerArquivo(caminho)
}

func removerArquivo(caminho string) error {
	if err := os.Remove(caminho); err != nil && !errors.Is(err, os.ErrNotExist) && !errors.Is(err, os.ErrPermission) {
		return err
	}
	return nil
}
