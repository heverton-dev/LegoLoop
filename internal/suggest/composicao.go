package suggest

import (
	"errors"
	"math"
	"strings"
	"unicode"

	"github.com/heverton-dev/LegoLoop/internal/combo"
)

var (
	ErrModoInvalido    = errors.New("suggest: modo deve ser 'geral' ou 'tema'")
	ErrTemaVazio       = errors.New("suggest: modo 'tema' exige tema não vazio")
	ErrEscolhaInvalida = errors.New("suggest: índice de sugestão fora do intervalo")
)

type ModoSugestao string

const (
	ModoGeral ModoSugestao = "geral"
	ModoTema  ModoSugestao = "tema"
)

type PedidoComposicao struct {
	Modo   ModoSugestao `json:"modo"`
	Tema   string       `json:"tema,omitempty"`
	Limite int          `json:"limite,omitempty"`
}

// Validate valida o pedido antes de qualquer leitura de inventário.
func (p PedidoComposicao) Validate() error {
	switch p.Modo {
	case ModoGeral:
		return nil
	case ModoTema:
		if strings.TrimSpace(p.Tema) == "" {
			return ErrTemaVazio
		}
		return nil
	default:
		return ErrModoInvalido
	}
}

type SugestaoComposicao struct {
	Indice          int      `json:"indice"`
	NomeSugerido    string   `json:"nome_sugerido"`
	Pecas           []string `json:"pecas"`
	ResumoParagrafo string   `json:"resumo_paragrafo"`
	ResultadoFinal  string   `json:"resultado_final"`
	Nota            float64  `json:"nota"`
	ComboEstimado   string   `json:"combo_estimado"`
	LatenciaEstS    float64  `json:"latencia_est_s"`
}

type ResultadoComposicao struct {
	Modo      ModoSugestao         `json:"modo"`
	Tema      string               `json:"tema,omitempty"`
	Sugestoes []SugestaoComposicao `json:"sugestoes"`
}

type EntradaNota struct {
	MediaReputacao float64
	AderenciaTema  float64
	TemGates       bool
	QtdPecas       int
}

// SanitizarNomeComposicao normaliza o texto para slug seguro com prefixo legoloop-.
func SanitizarNomeComposicao(bruto string) string {
	limpo := removerAcentos(strings.ToLower(strings.TrimSpace(bruto)))
	var b strings.Builder
	traco := false
	for _, r := range limpo {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			traco = false
			continue
		}
		if !traco && b.Len() > 0 {
			b.WriteByte('-')
			traco = true
		}
	}
	slug := strings.Trim(b.String(), "-")
	slug = strings.TrimPrefix(slug, "legoloop-")
	if slug == "" {
		slug = "composicao"
	}
	if len(slug) > 40 {
		slug = strings.TrimRight(slug[:40], "-")
	}
	return "legoloop-" + slug
}

func removerAcentos(s string) string {
	var b strings.Builder
	for _, r := range s {
		b.WriteRune(normalizarRune(r))
	}
	return b.String()
}

func normalizarRune(r rune) rune {
	switch unicode.ToLower(r) {
	case 'á', 'à', 'â', 'ã', 'ä':
		return 'a'
	case 'é', 'è', 'ê', 'ë':
		return 'e'
	case 'í', 'ì', 'î', 'ï':
		return 'i'
	case 'ó', 'ò', 'ô', 'õ', 'ö':
		return 'o'
	case 'ú', 'ù', 'û', 'ü':
		return 'u'
	case 'ç':
		return 'c'
	default:
		return r
	}
}

// CalcularNotaComposicao calcula nota determinística de 0.0 a 10.0.
func CalcularNotaComposicao(in EntradaNota) float64 {
	rep := limitar01(in.MediaReputacao)
	tema := limitar01(in.AderenciaTema)
	gate := 0.0
	if in.TemGates {
		gate = 1.0
	}
	sinergia := 0.0
	if in.QtdPecas >= 2 {
		sinergia = math.Min(1.0, float64(in.QtdPecas-1)/3.0)
	}
	bruta := (rep*4.0 + tema*3.5 + gate*1.5 + sinergia*1.0)
	return math.Round(bruta*10) / 10
}

func limitar01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// EstimarComboComposicao escolhe o combo compatível e estima latência total em segundos.
func EstimarComboComposicao(qtdPecas int, exigeImagem bool) (string, float64) {
	nome := "t-agente-128k"
	c, ok := combo.CatalogoCombos[nome]
	if !ok || len(c.Membros) == 0 {
		return nome, float64(max1(qtdPecas)) * 3.0
	}
	latBase := c.Membros[0].LatenciaMedia100k
	if exigeImagem {
		for _, m := range c.Membros {
			if m.SuportaImagem {
				latBase = m.LatenciaMedia100k
				break
			}
		}
	}
	total := math.Round(latBase*float64(max1(qtdPecas))*10) / 10
	return nome, total
}

func max1(n int) int {
	if n < 1 {
		return 1
	}
	return n
}
