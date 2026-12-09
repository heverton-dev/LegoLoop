package studioapps

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/browser"
)

// ConfirmarModo é o nó n00 de cada Processo: lê MODO.json em dest e confere schema, modo, coerência dos
// campos e SHA-256 da spec mestre. Com esperado vazio aceita qualquer modo válido. Qualquer defeito
// devolve ErrModoAusente. Caminho relativo da spec resolve pela raiz (vazio usa o diretório atual).
func ConfirmarModo(dest string, esperado Modo, raiz string) (Escolha, error) {
	raw, err := os.ReadFile(filepath.Join(dest, ArquivoModo))
	if err != nil {
		return Escolha{}, fmt.Errorf("%w: %v", ErrModoAusente, err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var e Escolha
	if err := dec.Decode(&e); err != nil {
		return Escolha{}, fmt.Errorf("%w: %v", ErrModoAusente, err)
	}
	if err := e.validar(esperado); err != nil {
		return Escolha{}, fmt.Errorf("%w: %v", ErrModoAusente, err)
	}
	if err := conferirRef(e.Mestre, raiz, "spec mestre"); err != nil {
		return Escolha{}, fmt.Errorf("%w: %v", ErrModoAusente, err)
	}
	if e.Origem == OrigemProcesso {
		if err := conferirRef(*e.SpecOrigem, raiz, "spec de origem"); err != nil {
			return Escolha{}, fmt.Errorf("%w: %v", ErrModoAusente, err)
		}
		if err := conferirRef(*e.DAGOrigem, raiz, "dag de origem"); err != nil {
			return Escolha{}, fmt.Errorf("%w: %v", ErrModoAusente, err)
		}
	}
	return e, nil
}

func (e Escolha) validar(esperado Modo) error {
	if e.SchemaVersion != SchemaModo {
		return fmt.Errorf("schema_version deve ser %s", SchemaModo)
	}
	if err := e.validarOrigem(); err != nil {
		return err
	}
	if e.Modo != ModoAutomacao && e.Modo != ModoHarness {
		return fmt.Errorf("modo %q desconhecido", e.Modo)
	}
	if esperado != "" && e.Modo != esperado {
		return fmt.Errorf("modo %s não serve a este Processo, que aceita só %s", e.Modo, esperado)
	}
	temConta := e.ChatID != "" || e.ContaDir != "" || e.ContaNome != ""
	switch {
	case e.Modo == ModoHarness && temConta:
		return fmt.Errorf("modo harness não traz chat nem conta")
	case e.Modo == ModoAutomacao && (e.ChatID == "" || e.ContaDir == ""):
		return fmt.Errorf("modo automacao exige chat_id e conta_diretorio")
	}
	return nil
}

func (e Escolha) validarOrigem() error {
	if e.Origem != "" && e.Origem != OrigemDescoberta && e.Origem != OrigemProcesso && e.Origem != OrigemReversa {
		return fmt.Errorf("origem %q desconhecida", e.Origem)
	}
	temProc := e.Processo != "" || e.SpecOrigem != nil || e.DAGOrigem != nil
	temRev := e.AlvoReversa != "" || e.TipoAlvoReversa != "" || e.BaseLegalReversa != "" || e.QuebrarVendorLock
	switch e.Origem {
	case OrigemProcesso:
		if e.Processo == "" || e.SpecOrigem == nil || e.DAGOrigem == nil {
			return fmt.Errorf("origem processo exige processo, spec_origem e dag_origem")
		}
		if temRev {
			return fmt.Errorf("origem processo não traz campos de engenharia reversa")
		}
		return nil
	case OrigemReversa:
		if e.AlvoReversa == "" || e.BaseLegalReversa == "" {
			return fmt.Errorf("origem reversa exige alvo_reversa e base_legal_reversa")
		}
		if temProc {
			return fmt.Errorf("origem reversa não traz processo, spec_origem nem dag_origem")
		}
		return nil
	default:
		if temProc || temRev {
			return fmt.Errorf("origem descoberta não traz campos de processo nem de reversa")
		}
		return nil
	}
}

func conferirRef(r Ref, raiz, rotulo string) error {
	caminho := filepath.FromSlash(r.Caminho)
	if !filepath.IsAbs(caminho) && raiz != "" {
		caminho = filepath.Join(raiz, caminho)
	}
	atual, err := refDoArquivo(caminho)
	if err != nil {
		return err
	}
	if atual.SHA256 != r.SHA256 {
		return fmt.Errorf("sha256 de %s não confere com o registrado em MODO.json", rotulo)
	}
	return nil
}

// RegistrarUso marca ultimo_uso_em no par da escolha, no fechamento do macroprocesso. O modo harness não usa conta.
func RegistrarUso(c *browser.Cardapio, e Escolha, agora time.Time) error {
	if e.Modo != ModoAutomacao {
		return nil
	}
	return c.RegistrarUso(e.ContaDir+"@"+e.ChatID, agora)
}
