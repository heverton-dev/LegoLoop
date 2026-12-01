package studiodiscovery

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type parCandidato struct {
	cor   string
	texto string
}

func paletaAAAPadrao() []parCandidato {
	return []parCandidato{
		{cor: "#38BDF8", texto: "#034E7B"},
		{cor: "#4ADE80", texto: "#14532D"},
		{cor: "#FACC15", texto: "#713F12"},
		{cor: "#FB923C", texto: "#7C2D12"},
		{cor: "#F9A8D4", texto: "#831843"},
		{cor: "#DDD6FE", texto: "#4C1D95"},
		{cor: "#2DD4BF", texto: "#134E4A"},
		{cor: "#A3E635", texto: "#365314"},
		{cor: "#93C5FD", texto: "#1E3A8A"},
		{cor: "#FCA5A5", texto: "#7F1D1D"},
		{cor: "#22D3EE", texto: "#164E63"},
		{cor: "#F0ABFC", texto: "#701A75"},
		{cor: "#FBBF24", texto: "#78350F"},
		{cor: "#34D399", texto: "#064E3B"},
		{cor: "#C4B5FD", texto: "#3B0764"},
		{cor: "#FDA4AF", texto: "#881337"},
		{cor: "#7DD3FC", texto: "#0C4A6E"},
		{cor: "#86EFAC", texto: "#052E16"},
		{cor: "#FDE047", texto: "#422006"},
		{cor: "#FDBA74", texto: "#431407"},
		{cor: "#FBCFE8", texto: "#500724"},
		{cor: "#E9D5FF", texto: "#2E1065"},
		{cor: "#5EEAD4", texto: "#042F2E"},
		{cor: "#BEF264", texto: "#1A2E05"},
	}
}

// CalcularContraste calcula a razao de contraste sRGB W3C entre dois hex #RRGGBB.
func CalcularContraste(hex1, hex2 string) (float64, error) {
	l1, err := luminanciaRelativa(hex1)
	if err != nil {
		return 0, err
	}
	l2, err := luminanciaRelativa(hex2)
	if err != nil {
		return 0, err
	}
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05), nil
}

// ValidarParCores exige unicidade contra bloqueadas e contraste >= 7.0 nos 4 fundos.
func ValidarParCores(corHex, brandTextHex string, bloqueadas []string) (ParCores, error) {
	cor, err := normalizarHex(corHex)
	if err != nil {
		return ParCores{}, err
	}
	texto, err := normalizarHex(brandTextHex)
	if err != nil {
		return ParCores{}, err
	}
	if err := validarSemColisao(cor, texto, bloqueadas); err != nil {
		return ParCores{}, err
	}
	darkMin, err := contrasteMinimo(cor, FundoDark1, FundoDark2)
	if err != nil {
		return ParCores{}, err
	}
	lightMin, err := contrasteMinimo(texto, FundoLight1, FundoLight2)
	if err != nil {
		return ParCores{}, err
	}
	if darkMin < ContrasteMinimoAAA || lightMin < ContrasteMinimoAAA {
		return ParCores{}, fmt.Errorf("%w: dark=%.2f light=%.2f", ErrContrasteInsuficiente, darkMin, lightMin)
	}
	return ParCores{
		CorHex: cor, BrandTextHex: texto,
		ContrasteDarkMin:  math.Round(darkMin*100) / 100,
		ContrasteLightMin: math.Round(lightMin*100) / 100,
	}, nil
}

// AlocarParCores seleciona o primeiro par AAA exclusivo nao presente em bloqueadas.
func AlocarParCores(bloqueadas []string) (ParCores, error) {
	for _, p := range paletaAAAPadrao() {
		par, err := ValidarParCores(p.cor, p.texto, bloqueadas)
		if err == nil {
			return par, nil
		}
	}
	return alocarParFallback(bloqueadas)
}

func alocarParFallback(bloqueadas []string) (ParCores, error) {
	for r := 220; r <= 255; r += 7 {
		for g := 180; g <= 255; g += 11 {
			cor := fmt.Sprintf("#%02X%02X%02X", r, g, 200)
			texto := fmt.Sprintf("#%02X%02X%02X", (r-220)/2, (g-180)/3, 45)
			if par, err := ValidarParCores(cor, texto, bloqueadas); err == nil {
				return par, nil
			}
		}
	}
	return ParCores{}, fmt.Errorf("%w: nenhum par AAA disponivel", ErrColisaoPaleta)
}

func validarSemColisao(cor, texto string, bloqueadas []string) error {
	if cor == texto {
		return fmt.Errorf("%w: cor principal e brand_text iguais (%s)", ErrColisaoPaleta, cor)
	}
	bloq := make(map[string]bool, len(bloqueadas))
	for _, b := range bloqueadas {
		if norm, err := normalizarHex(b); err == nil {
			bloq[norm] = true
		}
	}
	if bloq[cor] {
		return fmt.Errorf("%w: cor %s ja bloqueada", ErrColisaoPaleta, cor)
	}
	if bloq[texto] {
		return fmt.Errorf("%w: brand_text %s ja bloqueada", ErrColisaoPaleta, texto)
	}
	return nil
}

func contrasteMinimo(cor, fundoA, fundoB string) (float64, error) {
	c1, err := CalcularContraste(cor, fundoA)
	if err != nil {
		return 0, err
	}
	c2, err := CalcularContraste(cor, fundoB)
	if err != nil {
		return 0, err
	}
	return math.Min(c1, c2), nil
}

func luminanciaRelativa(hexCor string) (float64, error) {
	norm, err := normalizarHex(hexCor)
	if err != nil {
		return 0, err
	}
	r, err := strconv.ParseUint(norm[1:3], 16, 8)
	if err != nil {
		return 0, fmt.Errorf("%w: hex %q", ErrEntradaInvalida, hexCor)
	}
	g, err := strconv.ParseUint(norm[3:5], 16, 8)
	if err != nil {
		return 0, fmt.Errorf("%w: hex %q", ErrEntradaInvalida, hexCor)
	}
	b, err := strconv.ParseUint(norm[5:7], 16, 8)
	if err != nil {
		return 0, fmt.Errorf("%w: hex %q", ErrEntradaInvalida, hexCor)
	}
	return 0.2126*linearizarSRGB(float64(r)/255.0) +
		0.7152*linearizarSRGB(float64(g)/255.0) +
		0.0722*linearizarSRGB(float64(b)/255.0), nil
}

func linearizarSRGB(c float64) float64 {
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

func normalizarHex(hexCor string) (string, error) {
	s := strings.ToUpper(strings.TrimSpace(hexCor))
	if len(s) != 7 || s[0] != '#' {
		return "", fmt.Errorf("%w: hex %q deve seguir #RRGGBB", ErrEntradaInvalida, hexCor)
	}
	for i := 1; i < 7; i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'A' && c <= 'F')) {
			return "", fmt.Errorf("%w: hex %q invalido", ErrEntradaInvalida, hexCor)
		}
	}
	return s, nil
}
