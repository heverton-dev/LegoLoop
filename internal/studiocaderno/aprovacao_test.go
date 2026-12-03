package studiocaderno

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func relogioFixo() time.Time { return time.Date(2026, 12, 3, 15, 0, 0, 0, time.UTC) }

// recibosDeTeste devolve a pasta do app e a pasta de recibos, com o recibo do caderno r1 do zip de teste.
func recibosDeTeste(t *testing.T) (string, string) {
	t.Helper()
	dest, pasta := appDeTeste(t), t.TempDir()
	r := Recibo{Slug: "teste", Onda: "onda-x", Resultado: Resultado{Arquivo: ArquivoCaderno, Rodada: "r1", ZipNome: "studio-teste.zip", ZipSHA256: somaDoZipDeTeste, Status: StatusSemIteracao}}
	if err := GravarRecibo(pasta, r); err != nil {
		t.Fatal(err)
	}
	return dest, pasta
}

func TestGravarELerRecibo(t *testing.T) {
	pasta := filepath.Join(t.TempDir(), "a", "b")
	quer := Recibo{Slug: "x", Onda: "o", Resultado: Resultado{Rodada: "r3", ZipSHA256: "abc", ChecksDispensados: []string{"govulncheck"}}}
	if err := GravarRecibo(pasta, quer); err != nil {
		t.Fatal(err)
	}
	got, err := LerRecibo(pasta)
	if err != nil || got.Slug != "x" || got.Onda != "o" || got.Rodada != "r3" || got.ZipSHA256 != "abc" || len(got.ChecksDispensados) != 1 {
		t.Fatalf("ida e volta: %+v %v", got, err)
	}
	if _, err := LerRecibo(t.TempDir()); !errors.Is(err, ErrCadernoAusente) {
		t.Fatalf("sem recibo: %v", err)
	}
	escrever(t, pasta, ArquivoRecibo, "{ruim")
	if _, err := LerRecibo(pasta); err == nil || errors.Is(err, ErrCadernoAusente) {
		t.Fatalf("recibo ilegível é erro de leitura, não ausência: %v", err)
	}
	if err := os.Remove(filepath.Join(pasta, ArquivoRecibo)); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(pasta, ArquivoRecibo), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := LerRecibo(pasta); err == nil || errors.Is(err, ErrCadernoAusente) {
		t.Fatalf("recibo que é pasta: %v", err)
	}
	arquivoNoLugar := filepath.Join(t.TempDir(), "arquivo")
	escrever(t, filepath.Dir(arquivoNoLugar), "arquivo", "x")
	if err := GravarRecibo(arquivoNoLugar, quer); err == nil {
		t.Fatal("pasta de recibo que é arquivo deve falhar")
	}
}

// A aprovação amarra o sim do operador à rodada e ao SHA-256 do zip que o caderno certifica.
func TestAprovarGravaAprovacaoDaRodadaEDoPacote(t *testing.T) {
	dest, pasta := recibosDeTeste(t)
	ap, err := Aprovar(pasta, dest, "teste", "  operador ", relogioFixo)
	if err != nil {
		t.Fatal(err)
	}
	if ap.Slug != "teste" || ap.Rodada != "r1" || ap.ZipSHA256 != somaDoZipDeTeste || ap.AprovadoPor != "operador" || ap.AprovadoEm != "2026-12-03T15:00:00Z" {
		t.Fatalf("aprovação: %+v", ap)
	}
	raw, err := os.ReadFile(filepath.Join(pasta, ArquivoAprovacao))
	var lido Aprovacao
	if err != nil || json.Unmarshal(raw, &lido) != nil || lido != ap {
		t.Fatalf("arquivo: %s %v", raw, err)
	}
	if err := ExigirAprovacao(pasta, "teste", somaDoZipDeTeste); err != nil {
		t.Fatalf("o deploy aceita o caderno aprovado: %v", err)
	}
}

func TestAprovarRecusaCadernoQueNaoEstaPronto(t *testing.T) {
	casos := map[string]struct {
		preparar func(t *testing.T, dest, pasta string)
		por      string
		quer     error
	}{
		"sem aprovador": {func(*testing.T, string, string) {}, " ", ErrSemAprovador},
		"sem recibo":    {func(t *testing.T, _, pasta string) { _ = os.Remove(filepath.Join(pasta, ArquivoRecibo)) }, "operador", ErrCadernoAusente},
		"outro app": {func(t *testing.T, _, pasta string) {
			escrever(t, pasta, ArquivoRecibo, `{"slug":"outro","rodada":"r1","zip_sha256":"`+somaDoZipDeTeste+`"}`)
		}, "operador", ErrCadernoAusente},
		"com pendencias": {func(t *testing.T, _, pasta string) {
			escrever(t, pasta, ArquivoRecibo, `{"slug":"teste","rodada":"r1","pendencias":2,"zip_sha256":"`+somaDoZipDeTeste+`"}`)
		}, "operador", ErrCadernoComPendencias},
		"zip alterado": {func(t *testing.T, dest, _ string) { escrever(t, dest, "studio-teste.zip", "outro conteudo") }, "operador", ErrCadernoDesatualizado},
		"zip ausente":  {func(t *testing.T, dest, _ string) { _ = os.Remove(filepath.Join(dest, "studio-teste.zip")) }, "operador", ErrCadernoDesatualizado},
	}
	for nome, c := range casos {
		t.Run(nome, func(t *testing.T) {
			dest, pasta := recibosDeTeste(t)
			c.preparar(t, dest, pasta)
			_, err := Aprovar(pasta, dest, "teste", c.por, relogioFixo)
			if !errors.Is(err, c.quer) {
				t.Fatalf("esperava %v: %v", c.quer, err)
			}
			if _, errArq := os.Stat(filepath.Join(pasta, ArquivoAprovacao)); errArq == nil {
				t.Fatal("recusa não grava aprovação")
			}
		})
	}
}

func TestAprovarPropagaErroDeLeituraEDeGravacao(t *testing.T) {
	dest, pasta := recibosDeTeste(t)
	if err := os.Remove(filepath.Join(dest, "studio-teste.zip")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dest, "studio-teste.zip"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Aprovar(pasta, dest, "teste", "operador", relogioFixo); err == nil || errors.Is(err, ErrCadernoDesatualizado) {
		t.Fatalf("zip ilegível é erro de leitura: %v", err)
	}
	dest, pasta = recibosDeTeste(t)
	if err := os.Mkdir(filepath.Join(pasta, ArquivoAprovacao), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Aprovar(pasta, dest, "teste", "operador", relogioFixo); err == nil {
		t.Fatal("aprovação que não dá para gravar deve falhar")
	}
}

// A trava do deploy: sem aprovação, com aprovação de outra rodada ou de outro pacote, o deploy não segue.
func TestExigirAprovacaoRecusaTudoQueNaoCasa(t *testing.T) {
	dest, pasta := recibosDeTeste(t)
	if err := ExigirAprovacao(pasta, "teste", somaDoZipDeTeste); !errors.Is(err, ErrCadernoSemAprovacao) || !strings.Contains(err.Error(), "studio-caderno aprovar") {
		t.Fatalf("sem aprovação deve ensinar o comando: %v", err)
	}
	if _, err := Aprovar(pasta, dest, "teste", "operador", relogioFixo); err != nil {
		t.Fatal(err)
	}
	if err := ExigirAprovacao(pasta, "teste", "0000"); !errors.Is(err, ErrCadernoDesatualizado) {
		t.Fatalf("o zip do deploy mudou depois do caderno: %v", err)
	}
	if err := ExigirAprovacao(pasta, "outro", somaDoZipDeTeste); !errors.Is(err, ErrCadernoAusente) {
		t.Fatalf("recibo de outro app: %v", err)
	}
	// caderno gerado de novo (r2) depois da aprovação de r1: a aprovação não vale para o caderno novo
	r := Recibo{Slug: "teste", Resultado: Resultado{Rodada: "r2", ZipSHA256: somaDoZipDeTeste}}
	if err := GravarRecibo(pasta, r); err != nil {
		t.Fatal(err)
	}
	if err := ExigirAprovacao(pasta, "teste", somaDoZipDeTeste); !errors.Is(err, ErrCadernoSemAprovacao) || !strings.Contains(err.Error(), "r1") {
		t.Fatalf("aprovação de outra rodada: %v", err)
	}
}

func TestExigirAprovacaoRecusaArquivosAdulterados(t *testing.T) {
	casos := map[string]string{
		"aprovador vazio": `{"slug":"teste","rodada":"r1","zip_sha256":"` + somaDoZipDeTeste + `","aprovado_por":" "}`,
		"outro slug":      `{"slug":"outro","rodada":"r1","zip_sha256":"` + somaDoZipDeTeste + `","aprovado_por":"operador"}`,
		"outro pacote":    `{"slug":"teste","rodada":"r1","zip_sha256":"0000","aprovado_por":"operador"}`,
		"json ruim":       `{ruim`,
	}
	for nome, conteudo := range casos {
		t.Run(nome, func(t *testing.T) {
			_, pasta := recibosDeTeste(t)
			escrever(t, pasta, ArquivoAprovacao, conteudo)
			if err := ExigirAprovacao(pasta, "teste", somaDoZipDeTeste); !errors.Is(err, ErrCadernoSemAprovacao) {
				t.Fatalf("esperava ErrCadernoSemAprovacao: %v", err)
			}
		})
	}
	_, pasta := recibosDeTeste(t)
	if err := os.Mkdir(filepath.Join(pasta, ArquivoAprovacao), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := ExigirAprovacao(pasta, "teste", somaDoZipDeTeste); err == nil || errors.Is(err, ErrCadernoSemAprovacao) {
		t.Fatalf("aprovação que é pasta é erro de leitura: %v", err)
	}
	if err := ExigirAprovacao(t.TempDir(), "teste", somaDoZipDeTeste); !errors.Is(err, ErrCadernoAusente) {
		t.Fatalf("sem recibo nenhum: %v", err)
	}
}
