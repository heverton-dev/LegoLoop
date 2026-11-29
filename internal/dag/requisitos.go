package dag

import (
	"errors"
	"strings"
)

// ErrRequisitoInvalido indica requisito incompleto ou malformado no contrato do Processo.
var ErrRequisitoInvalido = errors.New("ErrRequisitoInvalido: requisito inválido")

// Requisito define uma dependência externa exigida pelo Processo no pré-voo.
type Requisito struct {
	Nome        string     `json:"nome"`
	Obrigatorio bool       `json:"obrigatorio"`
	Deteccao    Deteccao   `json:"deteccao"`
	Instalacao  Instalacao `json:"instalacao"`
}

// Deteccao especifica como o pré-voo averigua a presença da dependência.
type Deteccao struct {
	Tipo string `json:"tipo"`
	Alvo string `json:"alvo"`
}

// Instalacao mapeia comandos para os três sistemas operacionais suportados.
type Instalacao struct {
	Windows string `json:"windows"`
	Linux   string `json:"linux"`
	MacOS   string `json:"macos"`
}

// EntradaProcesso descreve um artefato de entrada exigido e sua proveniência.
type EntradaProcesso struct {
	Artefato     string `json:"artefato"`
	ProduzidoPor string `json:"produzido_por"`
	Comando      string `json:"comando"`
}

func (d *DAG) validarRequisitos() error {
	for _, req := range d.Requisitos {
		if err := validarRequisitoItem(req); err != nil {
			return err
		}
	}
	return nil
}

func validarRequisitoItem(r Requisito) error {
	if strings.TrimSpace(r.Nome) == "" {
		return ErrRequisitoInvalido
	}
	if strings.TrimSpace(r.Deteccao.Tipo) == "" || strings.TrimSpace(r.Deteccao.Alvo) == "" {
		return ErrRequisitoInvalido
	}
	if err := validarInstalacao(r.Instalacao); err != nil {
		return err
	}
	return nil
}

func validarInstalacao(i Instalacao) error {
	if strings.TrimSpace(i.Windows) == "" || strings.TrimSpace(i.Linux) == "" || strings.TrimSpace(i.MacOS) == "" {
		return ErrRequisitoInvalido
	}
	return nil
}
