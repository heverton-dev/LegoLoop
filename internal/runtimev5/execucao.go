package runtimev5

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"

	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
	"github.com/heverton-dev/LegoLoop/internal/trava"
)

// Estados de um nó na execução.
const (
	NoPendente  = "pendente"
	NoAberto    = "aberto"
	NoConcluido = "concluido"
	NoBloqueado = "bloqueado"
)

const (
	limiarFalhas    = 3
	janelaDisjuntor = 60 * time.Second
)

var (
	// ErrExecucaoAusente indica que o pedido veio antes de iniciar a execução.
	ErrExecucaoAusente = errors.New("runtimev5: execução não iniciada")
	// ErrRunInvalido indica run_id com caractere fora de letras, dígitos, ponto, hífen e sublinhado.
	ErrRunInvalido = errors.New("runtimev5: run_id inválido")
	// ErrNoDesconhecido indica nó que o DAG não tem.
	ErrNoDesconhecido = errors.New("runtimev5: nó desconhecido")
	// ErrDependenciaAberta indica dependência que ainda não foi concluída.
	ErrDependenciaAberta = errors.New("runtimev5: dependência não concluída")
	// ErrNoJaConcluido indica pedido de abrir um nó que já foi concluído.
	ErrNoJaConcluido = errors.New("runtimev5: nó já concluído")
	// ErrEstadoInvalido indica pedido que o estado atual do nó não permite.
	ErrEstadoInvalido = errors.New("runtimev5: estado do nó não permite a operação")
	// ErrChaveRepetida indica que a chave de idempotência do nó já foi registrada.
	ErrChaveRepetida = errors.New("runtimev5: chave de idempotência repetida")
)

var padraoRun = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// EstadoNo guarda o estado de um nó, quantas vezes ele abriu e o motivo do último bloqueio (vazio fora do bloqueio).
type EstadoNo struct {
	Estado     string `json:"estado"`
	Tentativas int    `json:"tentativas"`
	Motivo     string `json:"motivo,omitempty"`
}

// Execucao é o estado gravado de uma execução. As falhas seguidas alimentam o disjuntor entre processos.
type Execucao struct {
	RunID       string              `json:"run_id"`
	DagID       string              `json:"dag_id"`
	Versao      string              `json:"dag_version"`
	Nos         map[string]EstadoNo `json:"nos"`
	Artefatos   map[string]string   `json:"artefatos,omitempty"`
	Falhas      int                 `json:"falhas_seguidas"`
	UltimaFalha string              `json:"ultima_falha,omitempty"`
}

// Porteiro libera e conclui nós de um DAG v5 sem chamar agente. Cada pedido lê e grava o estado em arquivo.
type Porteiro struct {
	Dir    string
	Doc    v5.Document
	RunID  string
	Agora  func() time.Time
	Aud    *Auditoria
	Linter ExecutorLinter
}

func (p *Porteiro) pasta() string { return filepath.Join(p.Dir, ".legoloop") }

func (p *Porteiro) arquivoEstado() string {
	return filepath.Join(p.pasta(), "execucao-"+p.RunID+".json")
}

func (p *Porteiro) lerEstado() (Execucao, error) {
	raw, err := os.ReadFile(p.arquivoEstado())
	if errors.Is(err, os.ErrNotExist) {
		return Execucao{}, ErrExecucaoAusente
	}
	if err != nil {
		return Execucao{}, err
	}
	var e Execucao
	if err := json.Unmarshal(raw, &e); err != nil {
		return Execucao{}, fmt.Errorf("runtimev5: estado ilegível %s: %w", p.arquivoEstado(), err)
	}
	return e, nil
}

func (p *Porteiro) gravarEstado(e Execucao) error {
	raw, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return err
	}
	tmp := p.arquivoEstado() + ".tmp"
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p.arquivoEstado())
}

// comEstado lê, muda e grava o estado sob trava. O estado grava mesmo quando fn recusa, porque a recusa
// pode ter mudado o nó (bloqueio) ou as falhas seguidas.
func (p *Porteiro) comEstado(fn func(e *Execucao) error) error {
	return trava.Com(p.arquivoEstado()+".lock", func() error {
		e, err := p.lerEstado()
		if err != nil {
			return err
		}
		errFn := fn(&e)
		if errGravar := p.gravarEstado(e); errGravar != nil {
			return errors.Join(errFn, errGravar)
		}
		return errFn
	})
}

func (p *Porteiro) no(id string) (v5.Node, error) {
	for _, n := range p.Doc.Nodes {
		if n.ID == id {
			return n, nil
		}
	}
	return v5.Node{}, fmt.Errorf("%w: %s", ErrNoDesconhecido, id)
}

// Iniciar cria o estado com todos os nós pendentes. Se o estado já existe, ele fica como está: retomar não zera.
func (p *Porteiro) Iniciar() error {
	if !padraoRun.MatchString(p.RunID) {
		return fmt.Errorf("%w: %q", ErrRunInvalido, p.RunID)
	}
	if err := ConferirOndas(p.Doc); err != nil {
		return err
	}
	return trava.Com(p.arquivoEstado()+".lock", func() error {
		if _, err := p.lerEstado(); !errors.Is(err, ErrExecucaoAusente) {
			return err
		}
		e := Execucao{RunID: p.RunID, DagID: p.Doc.DagID, Versao: p.Doc.Version, Nos: map[string]EstadoNo{}}
		for _, n := range p.Doc.Nodes {
			e.Nos[n.ID] = EstadoNo{Estado: NoPendente}
		}
		e.Artefatos = artefatosDoDoc(p.Doc)
		return p.gravarEstado(e)
	})
}

// Status devolve o estado gravado.
func (p *Porteiro) Status() (Execucao, error) { return p.lerEstado() }

// Proximos lista os nós pendentes ou bloqueados com todas as dependências concluídas, por onda e depois por id.
func (p *Porteiro) Proximos() ([]string, error) {
	e, err := p.lerEstado()
	if err != nil {
		return nil, err
	}
	prontos := []v5.Node{}
	for _, n := range p.Doc.Nodes {
		if est := e.Nos[n.ID].Estado; (est == NoPendente || est == NoBloqueado) && faltaDependencia(e, n) == "" {
			prontos = append(prontos, n)
		}
	}
	sort.Slice(prontos, func(i, j int) bool {
		if prontos[i].Wave != prontos[j].Wave {
			return prontos[i].Wave < prontos[j].Wave
		}
		return prontos[i].ID < prontos[j].ID
	})
	ids := make([]string, 0, len(prontos))
	for _, n := range prontos {
		ids = append(ids, n.ID)
	}
	return ids, nil
}

// faltaDependencia devolve a primeira dependência não concluída do nó, ou vazio.
func faltaDependencia(e Execucao, n v5.Node) string {
	for _, d := range n.DependsOn {
		if e.Nos[d].Estado != NoConcluido {
			return d
		}
	}
	return ""
}
