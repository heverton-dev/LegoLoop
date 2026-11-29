package graduacao

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/jail"
	"github.com/heverton-dev/LegoLoop/internal/processo"
)

const (
	VersaoSchema     = "graduacao.v1"
	NGraduacao       = 7
	ModoHumano       = "humano"
	ModoMecanico     = "mecanico"
	CategoriaComum   = "comum"
	CategoriaInstala = "instalacao_dependencias"
	CategoriaPublica = "publicacao_externa"

	ArquivoGraduacao = "graduacao.json"
	ArquivoLock      = "graduacao.lock"
	SufixoBackup     = ".legoloop-bak"
	SufixoTmp        = ".legoloop-tmp"

	EventoExecucao = "execucao"
	EventoGraduou  = "graduou"
	EventoReverteu = "reverteu"
	EventoRecusou  = "recusou"

	OrigemAutomatico = "automatico"
	OrigemCLI        = "cli"
	OrigemAgente     = "agente"
	OrigemStudio     = "studio"

	MotivoExecucao      = "execucao"
	MotivoFalhaMecanica = "falha_mecanica"
	MotivoContratoMudou = "contrato_mudou"
	MotivoPedido        = "pedido"
	MotivoDiscordancia  = "discordancia"
	MotivoCorrecao      = "correcao_humana"
	MotivoNAtingido     = "n_atingido"
	MotivoImune         = "imune"

	timeoutLock = 10 * time.Second
)

var (
	ErrGraduacaoInvalida   = errors.New("graduacao: dados inválidos")
	ErrGateImune           = errors.New("graduacao: este Stop-Gate nunca gradua")
	ErrGraduacaoCorrompida = errors.New("graduacao: graduacao.json corrompido")
	ErrLockOcupado         = errors.New("graduacao: lock ocupado")
)

// Execucao é o resultado de uma execução de Stop-Gate, medido pelo motor.
type Execucao struct {
	GateID         string
	Categoria      string
	AprovadoHumano bool
	Corrigiu       bool
	SombraConcorda bool
	FalhaMecanica  bool
	ContratoHash   string
}

// Recibo é uma linha imutável do registro.
type Recibo struct {
	Seq          int       `json:"seq"`
	Em           time.Time `json:"em"`
	GateID       string    `json:"gate_id"`
	Evento       string    `json:"evento"`
	Origem       string    `json:"origem"`
	Motivo       string    `json:"motivo"`
	Consecutivas int       `json:"consecutivas_apos"`
}

// Estado é derivado dos recibos de um Stop-Gate.
type Estado struct {
	GateID       string `json:"gate_id"`
	Categoria    string `json:"categoria,omitempty"`
	Modo         string `json:"modo"`
	Consecutivas int    `json:"consecutivas"`
	Aprovadas    int    `json:"aprovadas"`
	Execucoes    int    `json:"execucoes"`
	ContratoHash string `json:"contrato_hash"`
}

// Registro consolida o estado e os recibos em modo só de acréscimo de um Processo.
type Registro struct {
	Schema   string            `json:"schema_version"`
	Processo string            `json:"processo"`
	Gates    map[string]Estado `json:"gates"`
	Recibos  []Recibo          `json:"recibos"`
}

// Validate verifica invariantes estruturais e numéricas do Registro.
func (r Registro) Validate() error {
	if r.Schema != VersaoSchema || strings.TrimSpace(r.Processo) == "" {
		return ErrGraduacaoInvalida
	}
	for id, e := range r.Gates {
		if strings.TrimSpace(id) == "" || e.Execucoes < e.Aprovadas || e.Consecutivas < 0 || e.Aprovadas < 0 || e.Execucoes < 0 {
			return ErrGraduacaoInvalida
		}
	}
	for i, rec := range r.Recibos {
		if rec.Seq != i+1 || strings.TrimSpace(rec.GateID) == "" || strings.TrimSpace(rec.Evento) == "" {
			return ErrGraduacaoInvalida
		}
	}
	return nil
}

// CaminhoRegistro resolve processos/<slug>/graduacao.json com validação contra escape de raiz.
func CaminhoRegistro(raiz, slug string) (string, error) {
	if strings.TrimSpace(raiz) == "" {
		return "", fmt.Errorf("%w: raiz vazia", ErrGraduacaoInvalida)
	}
	if err := jail.ValidarNomeProcesso(slug); err != nil {
		return "", err
	}
	procDir := filepath.Join(raiz, "processos")
	return jail.DentroDaRaiz(procDir, filepath.Join(slug, ArquivoGraduacao))
}

func validarDirProcesso(dir string) (string, error) {
	if strings.TrimSpace(dir) == "" || strings.ContainsRune(dir, 0) {
		return "", fmt.Errorf("%w: diretório vazio", jail.ErrEscapeRaiz)
	}
	norm := filepath.ToSlash(dir)
	for _, seg := range strings.Split(norm, "/") {
		if seg == ".." {
			return "", fmt.Errorf("%w: travessia em %q", jail.ErrEscapeRaiz, dir)
		}
	}
	limpo := filepath.Clean(dir)
	if limpo == "." || limpo == ".." {
		return "", fmt.Errorf("%w: diretório inválido %q", jail.ErrEscapeRaiz, dir)
	}
	return limpo, nil
}

func novoRegistro(processoNome string) Registro {
	if strings.TrimSpace(processoNome) == "" {
		processoNome = "processo"
	}
	return Registro{
		Schema:   VersaoSchema,
		Processo: processoNome,
		Gates:    map[string]Estado{},
		Recibos:  []Recibo{},
	}
}

type readerFS interface {
	ReadFile(name string) ([]byte, error)
}

func fsEfetivo(fsys processo.FS) processo.FS {
	if fsys == nil {
		return processo.OSFS()
	}
	return fsys
}

func lerBytesFS(fsys processo.FS, caminho string) ([]byte, error) {
	if r, ok := fsys.(readerFS); ok {
		return r.ReadFile(caminho)
	}
	return os.ReadFile(caminho)
}

// CarregarRegistro lê graduacao.json sem criá-lo quando ausente (criação tardia).
func CarregarRegistro(fsys processo.FS, dir string) (Registro, bool, error) {
	limpo, err := validarDirProcesso(dir)
	if err != nil {
		return Registro{}, false, err
	}
	fs := fsEfetivo(fsys)
	caminho := filepath.Join(limpo, ArquivoGraduacao)
	dados, err := lerBytesFS(fs, caminho)
	if errors.Is(err, os.ErrNotExist) {
		return novoRegistro(filepath.Base(limpo)), false, nil
	}
	if err != nil {
		return Registro{}, false, err
	}
	reg, err := decodificarRegistro(dados)
	if err != nil {
		return Registro{}, false, preservarCorrompido(fs, caminho, dados)
	}
	return reg, true, nil
}

func decodificarRegistro(dados []byte) (Registro, error) {
	var reg Registro
	if err := json.Unmarshal(dados, &reg); err != nil {
		return Registro{}, err
	}
	if reg.Gates == nil {
		reg.Gates = map[string]Estado{}
	}
	if reg.Recibos == nil {
		reg.Recibos = []Recibo{}
	}
	if err := reg.Validate(); err != nil {
		return Registro{}, err
	}
	return reg, nil
}

func preservarCorrompido(fs processo.FS, caminho string, dados []byte) error {
	if err := fs.WriteFile(caminho+SufixoBackup, dados, 0o644); err != nil {
		return fmt.Errorf("%w: falha ao criar backup: %v", ErrGraduacaoCorrompida, err)
	}
	return ErrGraduacaoCorrompida
}

type lockArquivo struct {
	arquivo *os.File
	caminho string
}

func adquirirLock(dir string) (*lockArquivo, error) {
	caminho := filepath.Join(dir, ArquivoLock)
	prazo := time.Now().Add(timeoutLock)
	for {
		f, err := os.OpenFile(caminho, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			if _, werr := fmt.Fprintf(f, "%d", os.Getpid()); werr != nil {
				return nil, fecharFalhaLock(f, caminho, werr)
			}
			return &lockArquivo{arquivo: f, caminho: caminho}, nil
		}
		if !errors.Is(err, os.ErrExist) && !errors.Is(err, os.ErrPermission) {
			return nil, err
		}
		if time.Now().After(prazo) {
			return nil, fmt.Errorf("%w: %s", ErrLockOcupado, ArquivoLock)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func fecharFalhaLock(f *os.File, caminho string, cause error) error {
	cerr := f.Close()
	rerr := os.Remove(caminho)
	return errors.Join(cause, cerr, rerr)
}

func (l *lockArquivo) liberar() error {
	if l == nil || l.arquivo == nil {
		return nil
	}
	cerr := l.arquivo.Close()
	var rerr error
	for i := 0; i < 25; i++ {
		rerr = os.Remove(l.caminho)
		if rerr == nil || errors.Is(rerr, os.ErrNotExist) {
			rerr = nil
			break
		}
		time.Sleep(2 * time.Millisecond)
	}
	return errors.Join(cerr, rerr)
}

// GravarRecibo acrescenta um recibo e atualiza o estado do Stop-Gate de forma atômica sob lock.
func GravarRecibo(fsys processo.FS, dir, proc string, est Estado, rec Recibo) (Registro, error) {
	return transacionarRegistro(fsys, dir, func(reg *Registro) error {
		if strings.TrimSpace(proc) != "" {
			reg.Processo = proc
		}
		if strings.TrimSpace(est.GateID) == "" {
			return ErrGraduacaoInvalida
		}
		reg.Gates[est.GateID] = est
		anexarRecibo(reg, rec)
		return nil
	})
}

func anexarRecibo(reg *Registro, rec Recibo) {
	rec.Seq = len(reg.Recibos) + 1
	rec.Em = rec.Em.UTC().Round(0)
	reg.Recibos = append(reg.Recibos, rec)
}

func transacionarRegistro(fsys processo.FS, dir string, fn func(*Registro) error) (Registro, error) {
	limpo, err := validarDirProcesso(dir)
	if err != nil {
		return Registro{}, err
	}
	fs := fsEfetivo(fsys)
	if err := fs.MkdirAll(limpo, 0o755); err != nil {
		return Registro{}, err
	}
	lk, err := adquirirLock(limpo)
	if err != nil {
		return Registro{}, err
	}
	reg, err := executarTransacao(fs, limpo, fn)
	return reg, errors.Join(err, lk.liberar())
}

func executarTransacao(fs processo.FS, limpo string, fn func(*Registro) error) (Registro, error) {
	reg, _, err := CarregarRegistro(fs, limpo)
	if err != nil {
		return Registro{}, err
	}
	nAntes := len(reg.Recibos)
	if err := fn(&reg); err != nil {
		return Registro{}, err
	}
	if len(reg.Recibos) <= nAntes {
		return Registro{}, fmt.Errorf("%w: recibo não acrescentado", ErrGraduacaoInvalida)
	}
	if err := reg.Validate(); err != nil {
		return Registro{}, err
	}
	if err := persistirAtomico(fs, limpo, reg); err != nil {
		return Registro{}, err
	}
	return reg, nil
}

func persistirAtomico(fs processo.FS, dir string, reg Registro) error {
	dados, err := json.MarshalIndent(reg, "", "  ")
	if err != nil {
		return err
	}
	dados = append(dados, '\n')
	destino := filepath.Join(dir, ArquivoGraduacao)
	tmp := destino + SufixoTmp
	if err := fs.WriteFile(tmp, dados, 0o644); err != nil {
		return err
	}
	if err := fs.Rename(tmp, destino); err != nil {
		return errors.Join(err, fs.RemoveAll(tmp))
	}
	return nil
}
