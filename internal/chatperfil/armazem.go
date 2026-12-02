package chatperfil

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// Armazem guarda os perfis em dir, um arquivo <id>.json por perfil.
type Armazem struct {
	dir      string
	renomear func(antigo, novo string) error
	temp     func(dir, padrao string) (*os.File, error)
}

// NovoArmazem cria um armazém em dir. O diretório nasce no primeiro Salvar.
func NovoArmazem(dir string) *Armazem {
	return &Armazem{dir: dir, renomear: os.Rename, temp: os.CreateTemp}
}

// DirPadrao devolve ~/.legoloop/chats.
func DirPadrao() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".legoloop", "chats"), nil
}

func (a *Armazem) caminho(id string) (string, error) {
	if !IDValido(id) {
		return "", invalido("id %q fora de a-z, 0-9 e hifen", id)
	}
	return filepath.Join(a.dir, id+".json"), nil
}

// Salvar valida o perfil e o grava de forma atômica: arquivo temporário, Sync e Rename.
func (a *Armazem) Salvar(p Perfil) error {
	if err := Validar(p); err != nil {
		return err
	}
	alvo, err := a.caminho(p.ID)
	if err != nil {
		return err
	}
	raw, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(a.dir, 0o700); err != nil {
		return err
	}
	tmp, err := a.temp(a.dir, p.ID+"-*.tmp")
	if err != nil {
		return err
	}
	if err := escreverEFechar(tmp, raw); err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	if err := a.renomear(tmp.Name(), alvo); err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	return nil
}

// escreverEFechar grava raw, aplica 0600, sincroniza e fecha o arquivo.
func escreverEFechar(f *os.File, raw []byte) error {
	if _, err := f.Write(append(raw, '\n')); err != nil {
		return errors.Join(err, f.Close())
	}
	// Windows não aplica bits POSIX; lá a proteção vem do perfil do usuário.
	if err := f.Chmod(0o600); err != nil && runtime.GOOS != "windows" {
		return errors.Join(err, f.Close())
	}
	if err := f.Sync(); err != nil {
		return errors.Join(err, f.Close())
	}
	return f.Close()
}

// Carregar lê o perfil de id. O id do conteúdo precisa casar com o nome do arquivo.
func (a *Armazem) Carregar(id string) (Perfil, error) {
	caminho, err := a.caminho(id)
	if err != nil {
		return Perfil{}, err
	}
	raw, err := os.ReadFile(caminho)
	if errors.Is(err, os.ErrNotExist) {
		return Perfil{}, fmt.Errorf("%w: %s", ErrPerfilNaoEncontrado, id)
	}
	if err != nil {
		return Perfil{}, err
	}
	p, err := Decodificar(raw)
	if err != nil {
		return Perfil{}, fmt.Errorf("%s.json: %w", id, err)
	}
	if p.ID != id {
		return Perfil{}, invalido("%s.json traz o id %q", id, p.ID)
	}
	return p, nil
}

// Listar devolve os perfis ordenados por id. Diretório ausente dá lista vazia.
func (a *Armazem) Listar() ([]Perfil, error) {
	entradas, err := os.ReadDir(a.dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Perfil
	for _, e := range entradas {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		p, err := a.Carregar(strings.TrimSuffix(e.Name(), ".json"))
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// Remover apaga o perfil de id.
func (a *Armazem) Remover(id string) error {
	caminho, err := a.caminho(id)
	if err != nil {
		return err
	}
	if err := os.Remove(caminho); errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%w: %s", ErrPerfilNaoEncontrado, id)
	} else if err != nil {
		return err
	}
	return nil
}
