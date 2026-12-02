package studioapps

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// SchemaMemoria é a versão do arquivo de memória de execução da onda.
const SchemaMemoria = "studio_memoria.v1"

// ArquivoMemoria é o nome do arquivo na pasta da onda. Cada onda (projeto) tem a sua: vários agentes
// rodam o mesmo Processo em ondas diferentes sem se misturar.
const ArquivoMemoria = "MEMORIA.json"

// Status de um passo na memória.
const (
	PassoIniciado  = "iniciado"
	PassoConcluido = "concluido"
	PassoFalhou    = "falhou"
)

var (
	// ErrMemoriaAusente indica que a onda ainda não tem memória (ou já foi encerrada).
	ErrMemoriaAusente = errors.New("studioapps: memória da onda ausente")
	// ErrMemoriaInvalida indica arquivo de memória ilegível; ele não é sobrescrito em silêncio.
	ErrMemoriaInvalida = errors.New("studioapps: memória da onda inválida")
)

// Passo registra a última execução de um passo (comando) da onda.
type Passo struct {
	Status     string `json:"status"`
	Tentativas int    `json:"tentativas"`
	Inicio     string `json:"inicio,omitempty"`
	Fim        string `json:"fim,omitempty"`
	Detalhe    string `json:"detalhe,omitempty"`
}

// Memoria é a memória volátil da onda: nasce no primeiro comando e só é apagada ao encerrar a demanda.
type Memoria struct {
	SchemaVersion string           `json:"schema_version"`
	Onda          string           `json:"onda"`
	CriadaEm      string           `json:"criada_em"`
	AtualizadaEm  string           `json:"atualizada_em"`
	Passos        map[string]Passo `json:"passos"`
}

// CaminhoMemoria devolve <dirOnda>/MEMORIA.json.
func CaminhoMemoria(dirOnda string) string { return filepath.Join(dirOnda, ArquivoMemoria) }

// LerMemoria lê a memória da onda. Sem arquivo: ErrMemoriaAusente. Arquivo ilegível: ErrMemoriaInvalida.
func LerMemoria(dirOnda string) (Memoria, error) {
	raw, err := os.ReadFile(CaminhoMemoria(dirOnda))
	if errors.Is(err, os.ErrNotExist) {
		return Memoria{}, ErrMemoriaAusente
	}
	if err != nil {
		return Memoria{}, err
	}
	var m Memoria
	if err := json.Unmarshal(raw, &m); err != nil || m.SchemaVersion != SchemaMemoria {
		return Memoria{}, fmt.Errorf("%w: %s", ErrMemoriaInvalida, CaminhoMemoria(dirOnda))
	}
	if m.Passos == nil {
		m.Passos = map[string]Passo{}
	}
	return m, nil
}

// IniciarMemoria cria a memória no primeiro comando. Se já existe, devolve a existente (criada=false):
// retomar nunca zera o que já foi feito.
func IniciarMemoria(dirOnda, onda string, agora func() time.Time) (Memoria, bool, error) {
	var m Memoria
	criada := false
	err := comTrava(dirOnda, func() error {
		var errLer error
		m, errLer = LerMemoria(dirOnda)
		if errors.Is(errLer, ErrMemoriaAusente) {
			m, criada = novaMemoria(onda, agora), true
			return gravarMemoria(dirOnda, m)
		}
		return errLer
	})
	return m, criada, err
}

func novaMemoria(onda string, agora func() time.Time) Memoria {
	t := agora().UTC().Format(time.RFC3339)
	return Memoria{SchemaVersion: SchemaMemoria, Onda: onda, CriadaEm: t, AtualizadaEm: t, Passos: map[string]Passo{}}
}

// MarcarPasso registra o início, a conclusão ou a falha de um passo. Cria a memória se ainda não existe.
// Leitura, troca e gravação ficam sob trava: agentes em paralelo no mesmo projeto não perdem passos.
func MarcarPasso(dirOnda, onda, id, status, detalhe string, agora func() time.Time) error {
	return comTrava(dirOnda, func() error {
		m, err := LerMemoria(dirOnda)
		if errors.Is(err, ErrMemoriaAusente) {
			m, err = novaMemoria(onda, agora), nil
		}
		if err != nil {
			return err
		}
		t := agora().UTC().Format(time.RFC3339)
		p := m.Passos[id]
		p.Status, p.Detalhe = status, detalhe
		if status == PassoIniciado {
			p.Tentativas, p.Inicio, p.Fim = p.Tentativas+1, t, ""
		} else {
			p.Fim = t
		}
		m.Passos[id], m.AtualizadaEm = p, t
		return gravarMemoria(dirOnda, m)
	})
}

// EncerrarMemoria apaga só o arquivo de memória; os artefatos da onda ficam. Chame apenas quando o operador
// disser que a demanda terminou.
func EncerrarMemoria(dirOnda string) error {
	err := os.Remove(CaminhoMemoria(dirOnda))
	if errors.Is(err, os.ErrNotExist) {
		return ErrMemoriaAusente
	}
	return err
}

func gravarMemoria(dirOnda string, m Memoria) error {
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	cam := CaminhoMemoria(dirOnda)
	tmp := cam + ".tmp"
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, cam)
}

// comTrava roda fn com a trava <MEMORIA.json>.lock (criação exclusiva). Trava com mais de 30 s é de agente
// morto e é removida. Espera até 10 s.
func comTrava(dirOnda string, fn func() error) (err error) {
	if err := os.MkdirAll(dirOnda, 0o755); err != nil {
		return err
	}
	trava := CaminhoMemoria(dirOnda) + ".lock"
	prazo := time.Now().Add(10 * time.Second)
	for {
		f, errAbrir := os.OpenFile(trava, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if errAbrir == nil {
			defer func() { err = errors.Join(err, os.Remove(trava)) }()
			if errFechar := f.Close(); errFechar != nil {
				return errFechar
			}
			return fn()
		}
		if !errors.Is(errAbrir, os.ErrExist) {
			return errAbrir
		}
		if info, errInfo := os.Stat(trava); errInfo == nil && time.Since(info.ModTime()) > 30*time.Second {
			if errRem := os.Remove(trava); errRem != nil && !errors.Is(errRem, os.ErrNotExist) {
				return errRem
			}
			continue
		}
		if time.Now().After(prazo) {
			return fmt.Errorf("studioapps: trava da memória ocupada: %s", trava)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
