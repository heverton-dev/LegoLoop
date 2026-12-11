package runtimev5

import (
	"context"
	"errors"
	"fmt"
	"time"

	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
)

// Abrir libera o nó para o agente trabalhar. O nó só abre com todas as dependências concluídas, aprovação válida
// (nó hash_pinned) e disjuntor que permita. Toda recusa vai para a auditoria.
func (p *Porteiro) Abrir(id string) error {
	n, err := p.no(id)
	if err != nil {
		return err
	}
	return p.comEstado(func(e *Execucao) error {
		if err := p.conferirAbertura(*e, n); err != nil {
			return bloquear(p.Aud, id, "abrir", "recusado", err)
		}
		st := e.Nos[id]
		st.Estado, st.Tentativas, st.Motivo = NoAberto, st.Tentativas+1, ""
		e.Nos[id] = st
		return p.Aud.Registrar(id, "abrir", "aberto")
	})
}

func (p *Porteiro) conferirAbertura(e Execucao, n v5.Node) error {
	switch e.Nos[n.ID].Estado {
	case NoConcluido:
		return fmt.Errorf("%w: %s", ErrNoJaConcluido, n.ID)
	case NoAberto:
		return fmt.Errorf("%w: %s já está aberto", ErrEstadoInvalido, n.ID)
	}
	if falta := faltaDependencia(e, n); falta != "" {
		return fmt.Errorf("%w: %s precisa de %s", ErrDependenciaAberta, n.ID, falta)
	}
	if err := ConferirAprovacao(p.Dir, n); err != nil {
		return err
	}
	return p.disjuntorDe(e).Permitir()
}

// disjuntorDe refaz o disjuntor a partir das falhas gravadas. Cada pedido é um processo novo, e o estado
// do disjuntor vive no arquivo de estado.
func (p *Porteiro) disjuntorDe(e Execucao) *Disjuntor {
	relogio := p.Agora()
	if t, err := time.Parse(time.RFC3339Nano, e.UltimaFalha); err == nil {
		relogio = t
	}
	d := NovoDisjuntor(limiarFalhas, janelaDisjuntor, func() time.Time { return relogio })
	for i := 0; i < e.Falhas; i++ {
		d.Registrar(false)
	}
	relogio = p.Agora()
	return d
}

// Aprovar grava o hash atual do nó hash_pinned. A aprovação é decisão humana: o agente não a pede.
func (p *Porteiro) Aprovar(id string) error {
	n, err := p.no(id)
	if err != nil {
		return err
	}
	if err := Aprovar(p.Dir, n); err != nil {
		return err
	}
	return p.Aud.Registrar(id, "aprovar", "aprovado")
}

// Concluir roda os linters do nó aberto. Com todos aprovados, o nó vira concluido e a chave de idempotência
// fica gravada. Com linter reprovado, o nó vira bloqueado e o disjuntor conta a falha. Os linters rodam fora
// da trava, porque podem passar de 30 s.
func (p *Porteiro) Concluir(ctx context.Context, id string) error {
	n, err := p.no(id)
	if err != nil {
		return err
	}
	e, err := p.lerEstado()
	if err != nil {
		return err
	}
	if err := exigirAberto(e, id); err != nil {
		return bloquear(p.Aud, id, "concluir", "recusado", err)
	}
	errLinter := ExecutarLinters(ctx, n, p.Aud, p.Linter)
	return p.comEstado(func(e *Execucao) error {
		if err := exigirAberto(*e, id); err != nil {
			return bloquear(p.Aud, id, "concluir", "recusado", err)
		}
		if errLinter != nil {
			return p.bloquearNo(e, id, errLinter)
		}
		return p.fecharNo(e, n)
	})
}

func exigirAberto(e Execucao, id string) error {
	if e.Nos[id].Estado != NoAberto {
		return fmt.Errorf("%w: %s está %s", ErrEstadoInvalido, id, e.Nos[id].Estado)
	}
	return nil
}

// bloquearNo marca o nó como bloqueado e conta a falha para o disjuntor.
func (p *Porteiro) bloquearNo(e *Execucao, id string, causa error) error {
	st := e.Nos[id]
	st.Estado, st.Motivo = NoBloqueado, resumo(causa.Error())
	e.Nos[id] = st
	e.Falhas++
	e.UltimaFalha = p.Agora().UTC().Format(time.RFC3339Nano)
	return bloquear(p.Aud, id, "concluir", NoBloqueado, causa)
}

// fecharNo grava a chave de idempotência e marca o nó como concluido.
func (p *Porteiro) fecharNo(e *Execucao, n v5.Node) error {
	novo, err := p.registrarChave(n)
	if err != nil {
		return err
	}
	if !novo {
		return bloquear(p.Aud, n.ID, "concluir", "recusado", fmt.Errorf("%w: %s", ErrChaveRepetida, n.ID))
	}
	st := e.Nos[n.ID]
	st.Estado, st.Motivo = NoConcluido, ""
	e.Nos[n.ID], e.Falhas, e.UltimaFalha = st, 0, ""
	return p.Aud.Registrar(n.ID, "concluir", NoConcluido)
}

func (p *Porteiro) registrarChave(n v5.Node) (novo bool, err error) {
	h, err := hashDoNo(n)
	if err != nil {
		return false, err
	}
	arm, err := AbrirArmazem(p.Dir)
	if err != nil {
		return false, err
	}
	defer func() { err = errors.Join(err, arm.Fechar()) }()
	return arm.Registrar(Chave(p.RunID, n.ID, p.Doc.Version, h))
}
