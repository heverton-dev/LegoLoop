package studiodiscovery

import (
	"errors"
	"math"
	"testing"
)

func TestRanquearFormulaEDeduplicacao(t *testing.T) {
	candidatos := []Candidato{
		{Nome: "Studio BI", Adocao: 100, Paywall: 100, Dor: 100, Gratuidade: 100},
		{Nome: "Studio FPA", Adocao: 95, Paywall: 90, Dor: 90, Gratuidade: 90},
		{Nome: "Studio Close", Adocao: 80, Paywall: 90, Dor: 85, Gratuidade: 80},
		{Nome: "Studio Audit", Adocao: 90, Paywall: 80, Dor: 85, Gratuidade: 80},
		{Nome: "Studio Extrato", Adocao: 70, Paywall: 70, Dor: 70, Gratuidade: 70},
	}
	existentes := []string{"studio-bi", "Studio Extrato"}

	res, err := Ranquear(candidatos, existentes, 2)
	if err != nil {
		t.Fatalf("erro inesperado em Ranquear: %v", err)
	}
	if len(res) != 2 {
		t.Fatalf("esperava 2 itens, obteve %d", len(res))
	}
	if res[0].Nome != "Studio FPA" || res[0].Score != 91.5 || res[0].Ordem != 1 {
		t.Fatalf("primeiro lugar inesperado: %+v", res[0])
	}
	if res[1].Nome != "Studio Audit" || res[1].Score != 84.0 || res[1].Ordem != 2 {
		t.Fatalf("desempate por Adocao falhou: %+v", res[1])
	}
}

func TestRanquearValidacaoLimites(t *testing.T) {
	_, err := Ranquear([]Candidato{{Nome: "Studio FPA", Adocao: 105}}, nil, 5)
	if !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava ErrEntradaInvalida, obteve %v", err)
	}
	_, err = Ranquear([]Candidato{{Nome: "", Adocao: 50}}, nil, 5)
	if !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava ErrEntradaInvalida para nome vazio, obteve %v", err)
	}
}

func TestNormalizarIdentidadeTaxonomia(t *testing.T) {
	id, err := NormalizarIdentidade("Studio FPA", "Financas")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if id.Nome != "Studio FPA" || id.Slug != "studio-fpa" || id.Cookie != "studio_fpa_session" ||
		id.Pacote != "studio-fpa.zip" || id.Subdominio != "fpa" || id.Categoria != "Financas" {
		t.Fatalf("identidade inesperada: %+v", id)
	}

	id2, err := NormalizarIdentidade("close", "Financas")
	if err != nil {
		t.Fatalf("erro inesperado para palavra simples: %v", err)
	}
	if id2.Nome != "Studio Close" || id2.Slug != "studio-close" {
		t.Fatalf("normalizacao inesperada: %+v", id2)
	}

	if _, err := NormalizarIdentidade("Studio Conta Pagar", "Financas"); !errors.Is(err, ErrTaxonomiaInvalida) {
		t.Fatalf("esperava ErrTaxonomiaInvalida para duas palavras, obteve %v", err)
	}
	if _, err := NormalizarIdentidade("Studio FPA", "Financas Corporativas"); !errors.Is(err, ErrTaxonomiaInvalida) {
		t.Fatalf("esperava ErrTaxonomiaInvalida para categoria com espaco, obteve %v", err)
	}
}

func TestCalcularContrasteW3C(t *testing.T) {
	raz, err := CalcularContraste("#FFFFFF", "#000000")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if math.Abs(raz-21.0) > 0.01 {
		t.Fatalf("contraste branco/preto esperado 21.0, obteve %.4f", raz)
	}

	if _, err := CalcularContraste("invalido", "#000000"); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava ErrEntradaInvalida para hex invalido, obteve %v", err)
	}
}

func TestValidarParCoresEAlocacao(t *testing.T) {
	par, err := ValidarParCores("#38BDF8", "#034E7B", []string{"#FF0000"})
	if err != nil {
		t.Fatalf("par valido reprovado: %v", err)
	}
	if par.ContrasteDarkMin < 7.0 || par.ContrasteLightMin < 7.0 {
		t.Fatalf("contrastes abaixo de 7.0: %+v", par)
	}

	if _, err := ValidarParCores("#38BDF8", "#034E7B", []string{"#38bdf8"}); !errors.Is(err, ErrColisaoPaleta) {
		t.Fatalf("esperava ErrColisaoPaleta case-insensitive, obteve %v", err)
	}
	if _, err := ValidarParCores("#1F2937", "#034E7B", nil); !errors.Is(err, ErrContrasteInsuficiente) {
		t.Fatalf("esperava ErrContrasteInsuficiente para cor escura, obteve %v", err)
	}
	if _, err := ValidarParCores("#38BDF8", "#E5E7EB", nil); !errors.Is(err, ErrContrasteInsuficiente) {
		t.Fatalf("esperava ErrContrasteInsuficiente para brand_text claro, obteve %v", err)
	}

	bloqueadas := []string{"#38BDF8", "#034E7B"}
	alocado, err := AlocarParCores(bloqueadas)
	if err != nil {
		t.Fatalf("erro ao alocar par AAA: %v", err)
	}
	if alocado.CorHex == "#38BDF8" || alocado.BrandTextHex == "#034E7B" {
		t.Fatalf("alocador retornou cor bloqueada: %+v", alocado)
	}
	if alocado.ContrasteDarkMin < 7.0 || alocado.ContrasteLightMin < 7.0 {
		t.Fatalf("par alocado nao e AAA: %+v", alocado)
	}
}

func TestPaletaPadraoEFallback(t *testing.T) {
	pares := paletaAAAPadrao()
	bloqueadas := make([]string, 0, len(pares)*2)
	for _, p := range pares {
		par, err := ValidarParCores(p.cor, p.texto, nil)
		if err != nil {
			t.Fatalf("par padrao %s/%s invalido: %v", p.cor, p.texto, err)
		}
		bloqueadas = append(bloqueadas, par.CorHex, par.BrandTextHex)
	}
	fallback, err := AlocarParCores(bloqueadas)
	if err != nil {
		t.Fatalf("alocarParFallback falhou: %v", err)
	}
	if fallback.ContrasteDarkMin < 7.0 || fallback.ContrasteLightMin < 7.0 {
		t.Fatalf("par fallback fora de AAA: %+v", fallback)
	}
	if _, err := ValidarParCores("#38BDF8", "#38BDF8", nil); !errors.Is(err, ErrColisaoPaleta) {
		t.Fatalf("esperava ErrColisaoPaleta para cores iguais, obteve %v", err)
	}
	if _, err := ValidarParCores("#ZZZZZZ", "#034E7B", nil); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava ErrEntradaInvalida para hex nao hexadecimal, obteve %v", err)
	}
}

func TestRanquearDesempatesEDuplicataInterna(t *testing.T) {
	candidatos := []Candidato{
		{Nome: "Studio Beta", Adocao: 80, Paywall: 80, Dor: 80, Gratuidade: 80},
		{Nome: "Studio Alfa", Adocao: 80, Paywall: 80, Dor: 80, Gratuidade: 80},
		{Nome: "studio-alfa", Adocao: 70, Paywall: 70, Dor: 70, Gratuidade: 70},
		{Nome: "Studio Gama", Adocao: 80, Paywall: 90, Dor: 65, Gratuidade: 80},
	}
	res, err := Ranquear(candidatos, nil, 0)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if len(res) != 3 || res[0].Nome != "Studio Gama" || res[1].Nome != "Studio Alfa" || res[2].Nome != "Studio Beta" {
		t.Fatalf("ordem inesperada: %+v", res)
	}
	if _, err := NormalizarIdentidade("", "Financas"); !errors.Is(err, ErrTaxonomiaInvalida) {
		t.Fatalf("esperava ErrTaxonomiaInvalida para nome vazio, obteve %v", err)
	}
	if _, err := NormalizarIdentidade("Studio @@@", "Financas"); !errors.Is(err, ErrTaxonomiaInvalida) {
		t.Fatalf("esperava ErrTaxonomiaInvalida para caracteres invalidos, obteve %v", err)
	}
}
