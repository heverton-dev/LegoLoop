package motion

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// StyleDecode representa o artefato ${DATA}_STYLE_${TEMA}.json: a decodificação
// estruturada do vídeo de referência, com a ordem dos arquetipos de HUD a reproduzir.
type StyleDecode struct {
	Arquetipos         []string `json:"arquetipos,omitempty"`
	ArquetiposDeMotion []struct {
		ID string `json:"id"`
	} `json:"arquetipos_de_motion,omitempty"`
	Notas []string `json:"-"`
}

// IDs devolve os arquetipos em ordem de decodificação.
func (s StyleDecode) IDs() []string {
	if len(s.Arquetipos) > 0 {
		return s.Arquetipos
	}
	out := make([]string, 0, len(s.ArquetiposDeMotion))
	for _, a := range s.ArquetiposDeMotion {
		if id := strings.TrimSpace(a.ID); id != "" {
			out = append(out, id)
		}
	}
	return out
}

// ParseStyleDecode lê o arquivo de estilo. JSON estruturado entrega arquetipos;
// lista em markdown cai para notas. Arquivo ausente ou vazio devolve decode vazio.
func ParseStyleDecode(path string) (StyleDecode, error) {
	if strings.TrimSpace(path) == "" {
		return StyleDecode{}, nil
	}
	if err := validateSafePath(path); err != nil {
		return StyleDecode{}, fmt.Errorf("%w: caminho de estilo inválido", ErrInvalidInput)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return StyleDecode{}, fmt.Errorf("motion: falha ao ler arquivo de estilo: %w", err)
	}
	var dec StyleDecode
	if json.Unmarshal(raw, &dec) == nil && len(dec.IDs()) > 0 {
		return dec, nil
	}
	notas, err := ParseStyleFile(path)
	if err != nil {
		return StyleDecode{}, err
	}
	dec.Notas = notas
	return dec, nil
}
