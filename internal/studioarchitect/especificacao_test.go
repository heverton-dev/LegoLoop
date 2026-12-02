package studioarchitect

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/jail"
)

const especOK = `# Especificação do app agenda

## 1. Árvore VSA
internal/agenda/handler.go

## 2. Entidades, erros de domínio e interfaces
Entidade Compromisso.

## 3. Persistência e migrações
Tier 1 JSON atômico.

## 4. Rotas HTTP e studio-app.json
GET /api/v1/ping
`

const matrizOK = `
## Matriz de Rastreabilidade
| Origem | Destino | Status | Motivo |
| :--- | :--- | :--- | :--- |
| Login | internal/auth | migrado | |
| Relatório PDF | - | adiado | depende do núcleo de impressão |
| Tema antigo | - | descartado | sem uso |
`

func gravarEspec(t *testing.T, conteudo string) string {
	t.Helper()
	dest := t.TempDir()
	if err := os.WriteFile(filepath.Join(dest, "especificacao.md"), []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
	return dest
}

func TestValidarEspecificacaoOK(t *testing.T) {
	if err := ValidarEspecificacao(gravarEspec(t, especOK), false); err != nil {
		t.Fatalf("especificação completa rejeitada: %v", err)
	}
}

func TestValidarEspecificacaoArquivoAusente(t *testing.T) {
	err := ValidarEspecificacao(t.TempDir(), false)
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("esperava os.ErrNotExist, obteve %v", err)
	}
}

func TestValidarEspecificacaoSecaoAusente(t *testing.T) {
	casos := map[string]string{
		"árvore":       "## 1. Árvore VSA\ninternal/agenda/handler.go\n\n",
		"entidades":    "## 2. Entidades, erros de domínio e interfaces\nEntidade Compromisso.\n\n",
		"persistência": "## 3. Persistência e migrações\nTier 1 JSON atômico.\n\n",
		"rotas":        "## 4. Rotas HTTP e studio-app.json\nGET /api/v1/ping\n",
	}
	for nome, trecho := range casos {
		err := ValidarEspecificacao(gravarEspec(t, strings.Replace(especOK, trecho, "", 1)), false)
		if !errors.Is(err, ErrEspecIncompleta) {
			t.Fatalf("%s: esperava ErrEspecIncompleta, obteve %v", nome, err)
		}
		if !strings.Contains(err.Error(), nome) {
			t.Fatalf("%s: a mensagem deve citar a seção, obteve %q", nome, err.Error())
		}
	}
}

func TestValidarEspecificacaoSecaoVazia(t *testing.T) {
	md := strings.Replace(especOK, "Entidade Compromisso.\n", "\n", 1)
	if err := ValidarEspecificacao(gravarEspec(t, md), false); !errors.Is(err, ErrEspecIncompleta) {
		t.Fatalf("seção vazia deve reprovar, obteve %v", err)
	}
}

func TestValidarEspecificacaoIgnoraCaixaEAcento(t *testing.T) {
	md := "## ARVORE VSA\nx\n## ENTIDADES\nx\n## persistencia e migracoes\nx\n## Rotas\nx\n"
	if err := ValidarEspecificacao(gravarEspec(t, md), false); err != nil {
		t.Fatalf("caixa e acento devem ser ignorados: %v", err)
	}
}

func TestValidarEspecificacaoSubsecaoContaComoCorpo(t *testing.T) {
	md := strings.Replace(especOK, "GET /api/v1/ping\n", "### Ping\nGET /api/v1/ping\n", 1)
	if err := ValidarEspecificacao(gravarEspec(t, md), false); err != nil {
		t.Fatalf("subseção deve contar como corpo: %v", err)
	}
}

func TestValidarEspecificacaoLegadoExigeMatriz(t *testing.T) {
	if err := ValidarEspecificacao(gravarEspec(t, especOK), true); !errors.Is(err, ErrMatrizInvalida) {
		t.Fatalf("legado sem matriz deve reprovar, obteve %v", err)
	}
	if err := ValidarEspecificacao(gravarEspec(t, especOK+matrizOK), true); err != nil {
		t.Fatalf("legado com matriz válida rejeitado: %v", err)
	}
	if err := ValidarEspecificacao(gravarEspec(t, especOK), false); err != nil {
		t.Fatalf("sem legado a matriz é opcional: %v", err)
	}
}

func TestValidarEspecificacaoMatrizInvalida(t *testing.T) {
	cab := "\n## Matriz de Rastreabilidade\n| Origem | Destino | Status | Motivo |\n| --- | --- | --- | --- |\n"
	linhas := []string{
		"",
		"| Login | internal/auth | feito | |\n",
		"| Relatório | - | adiado | |\n",
		"| Tema | - | descartado | |\n",
		"| Login | migrado |\n",
		"|  | internal/auth | migrado | |\n",
	}
	for _, l := range linhas {
		if err := ValidarEspecificacao(gravarEspec(t, especOK+cab+l), true); !errors.Is(err, ErrMatrizInvalida) {
			t.Fatalf("linha %q: esperava ErrMatrizInvalida, obteve %v", l, err)
		}
	}
}

func gravarAprovo(t *testing.T, conteudo string) string {
	t.Helper()
	dest := t.TempDir()
	if err := os.WriteFile(filepath.Join(dest, "especificacao.json"), []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
	return dest
}

func TestVerificarAprovacaoOK(t *testing.T) {
	dest := gravarAprovo(t, `{"aprovado": true, "data": "2026-12-02T10:00:00Z"}`)
	if err := VerificarAprovacao(dest); err != nil {
		t.Fatalf("aprovação válida rejeitada: %v", err)
	}
}

func TestVerificarAprovacaoReprova(t *testing.T) {
	casos := []string{
		`{"aprovado": false, "data": "2026-12-02T10:00:00Z"}`,
		`{"data": "2026-12-02T10:00:00Z"}`,
		`{"aprovado": true}`,
		`{"aprovado": true, "data": "ontem"}`,
		`{"aprovado": true, "data": "2026-12-02"}`,
		`nao é json`,
	}
	for _, c := range casos {
		if err := VerificarAprovacao(gravarAprovo(t, c)); !errors.Is(err, ErrEspecSemAprovo) {
			t.Fatalf("%q: esperava ErrEspecSemAprovo, obteve %v", c, err)
		}
	}
}

func TestVerificarAprovacaoArquivoAusente(t *testing.T) {
	err := VerificarAprovacao(t.TempDir())
	if !errors.Is(err, ErrEspecSemAprovo) || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("arquivo ausente: obteve %v", err)
	}
}

func TestLerDentroRecusaEscape(t *testing.T) {
	if _, err := lerDentro(t.TempDir(), "../fora.md"); !errors.Is(err, jail.ErrEscapeRaiz) {
		t.Fatalf("esperava ErrEscapeRaiz, obteve %v", err)
	}
}
