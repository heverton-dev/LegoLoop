// Package vetores implementa representacao vetorial dupla (semantica L2 e assinatura numerica),
// clustering K-Means deterministico, busca hibrida (BM25 + Cosseno + Reputacao) e ciclo fechado
// de telemetria em SQLite WAL, conforme o contrato schemas/vetor_indice.v1.json.
package vetores

import (
	"encoding/binary"
	"hash/fnv"
	"math"
	"strings"
	"unicode"
)

// DimensaoPadrao define a largura padrao do vetor semantico L2-normalizado.
const DimensaoPadrao = 256

// NormalizarTexto remove acentos comuns e converte caracteres para minusculas alfanumericas.
func NormalizarTexto(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	lastSpace := true
	for _, r := range strings.ToLower(s) {
		r = dobrarAcento(r)
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastSpace = false
		} else if !lastSpace {
			b.WriteByte(' ')
			lastSpace = true
		}
	}
	return strings.TrimSpace(b.String())
}

func dobrarAcento(r rune) rune {
	switch r {
	case 'á', 'à', 'â', 'ã', 'ä', 'å':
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
	case 'ñ':
		return 'n'
	default:
		return r
	}
}

// Tokenizar divide texto normalizado em tokens unicos preservando ordem e aplicando corte leve de sufixo.
func Tokenizar(s string) []string {
	norm := NormalizarTexto(s)
	if norm == "" {
		return nil
	}
	brutos := strings.Fields(norm)
	out := make([]string, 0, len(brutos))
	for _, tok := range brutos {
		if len(tok) < 2 {
			continue
		}
		out = append(out, tok)
	}
	return out
}

func stemLeve(tok string) string {
	if len(tok) <= 4 {
		return tok
	}
	for _, suf := range []string{"acoes", "acao", "mente", "imento", "amento", "idades", "idade", "ando", "endo", "indo", "tions", "tion", "ings", "ing", "es", "s"} {
		if len(tok) > len(suf)+2 && strings.HasSuffix(tok, suf) {
			return tok[:len(tok)-len(suf)]
		}
	}
	return tok
}

// GerarVetorSemantico projeta texto em vetor denso deterministico L2-normalizado via feature hashing
// multi-escala (unigramas, bigramas, stems leves e char n-grams 3..5). Roda em CPU com O(|texto|).
func GerarVetorSemantico(texto string, dim int) []float32 {
	if dim <= 0 {
		dim = DimensaoPadrao
	}
	vec := make([]float32, dim)
	tokens := Tokenizar(texto)
	if len(tokens) == 0 {
		return vec
	}
	for i, tok := range tokens {
		acumularHash(vec, "w:"+tok, 2.2)
		st := stemLeve(tok)
		if st != tok {
			acumularHash(vec, "s:"+st, 1.5)
		}
		if i+1 < len(tokens) {
			acumularHash(vec, "b:"+tok+"_"+tokens[i+1], 1.3)
		}
		projetarCharNGrams(vec, tok)
	}
	return NormalizarVetor(vec)
}

func projetarCharNGrams(vec []float32, tok string) {
	padded := "<" + tok + ">"
	runes := []rune(padded)
	for _, n := range []int{3, 4, 5} {
		if len(runes) < n {
			continue
		}
		peso := 0.55 + float64(n-3)*0.15
		for i := 0; i <= len(runes)-n; i++ {
			ng := string(runes[i : i+n])
			acumularHash(vec, "c:"+ng, peso)
		}
	}
}

func acumularHash(vec []float32, feature string, peso float64) {
	h := fnv.New64a()
	_, _ = h.Write([]byte(feature))
	sum := h.Sum64()
	idx := int(sum % uint64(len(vec)))
	sign := 1.0
	if (sum>>63)&1 == 1 {
		sign = -1.0
	}
	vec[idx] += float32(sign * peso)
}

// NormalizarVetor aplica normalizacao L2 ao vetor; vetor nulo permanece zerado.
func NormalizarVetor(v []float32) []float32 {
	var normSq float64
	for _, x := range v {
		normSq += float64(x) * float64(x)
	}
	if normSq <= 1e-12 {
		return v
	}
	inv := float32(1.0 / math.Sqrt(normSq))
	out := make([]float32, len(v))
	for i, x := range v {
		out[i] = x * inv
	}
	return out
}

// Cosseno calcula similaridade cosseno entre dois vetores de mesmo tamanho; clampado em [-1, 1].
func Cosseno(a, b []float32) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		fa, fb := float64(a[i]), float64(b[i])
		dot += fa * fb
		na += fa * fa
		nb += fb * fb
	}
	if na <= 1e-12 || nb <= 1e-12 {
		return 0
	}
	cos := dot / (math.Sqrt(na) * math.Sqrt(nb))
	if cos > 1 {
		return 1
	}
	if cos < -1 {
		return -1
	}
	return cos
}

// CodificarFloat32 serializa slice float32 em little-endian compacto para BLOB SQLite.
func CodificarFloat32(v []float32) []byte {
	buf := make([]byte, len(v)*4)
	for i, f := range v {
		binary.LittleEndian.PutUint32(buf[i*4:], math.Float32bits(f))
	}
	return buf
}

// DecodificarFloat32 reconstroi slice float32 a partir de BLOB little-endian.
func DecodificarFloat32(b []byte) []float32 {
	if len(b)%4 != 0 {
		return nil
	}
	n := len(b) / 4
	out := make([]float32, n)
	for i := 0; i < n; i++ {
		bits := binary.LittleEndian.Uint32(b[i*4:])
		out[i] = math.Float32frombits(bits)
	}
	return out
}
