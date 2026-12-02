package upstream_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/upstream"
)

func escrever(t *testing.T, base, rel, texto string) string {
	t.Helper()
	p := filepath.Join(base, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(texto), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

const specComIntencao = "# SPEC\n\n> **Referência da Intenção:** [docs/intents/2026-11-21_INTENT_X.md](../intents/2026-11-21_INTENT_X.md)  \n"

func TestVerificarSpecRecusaSpecSemReferenciaDeIntencao(t *testing.T) {
	base := t.TempDir()
	spec := escrever(t, base, "docs/specs/2026-11-21_SPEC_X.md", "# SPEC sem referência\n")
	if err := upstream.VerificarSpec(base, spec); !errors.Is(err, upstream.ErrSemIntencao) {
		t.Fatalf("err = %v, quer ErrSemIntencao", err)
	}
}

func TestVerificarSpecRecusaIntencaoAusente(t *testing.T) {
	base := t.TempDir()
	spec := escrever(t, base, "docs/specs/2026-11-21_SPEC_X.md", specComIntencao)
	if err := upstream.VerificarSpec(base, spec); !errors.Is(err, upstream.ErrIntencaoAusente) {
		t.Fatalf("err = %v, quer ErrIntencaoAusente", err)
	}
}

func TestVerificarSpecRecusaIntencaoNaoAprovada(t *testing.T) {
	base := t.TempDir()
	spec := escrever(t, base, "docs/specs/2026-11-21_SPEC_X.md", specComIntencao)
	escrever(t, base, "docs/intents/2026-11-21_INTENT_X.md", "---\nid: INTENT-x\nstatus: UNDER_REVIEW\n---\n# INTENT\n")
	if err := upstream.VerificarSpec(base, spec); !errors.Is(err, upstream.ErrIntencaoNaoAprovada) {
		t.Fatalf("err = %v, quer ErrIntencaoNaoAprovada", err)
	}
}

func TestVerificarSpecAceitaIntencaoAprovadaComQuebraDeLinhaWindows(t *testing.T) {
	base := t.TempDir()
	spec := escrever(t, base, "docs/specs/2026-11-21_SPEC_X.md", specComIntencao)
	escrever(t, base, "docs/intents/2026-11-21_INTENT_X.md", "---\r\nid: INTENT-x\r\nstatus: approved\r\n---\r\n# INTENT\r\n")
	if err := upstream.VerificarSpec(base, spec); err != nil {
		t.Fatalf("INTENT aprovada deveria passar: %v", err)
	}
}

func TestIntencaoAprovadaLeSoOCabecalho(t *testing.T) {
	base := t.TempDir()
	p := escrever(t, base, "i.md", "---\nid: I\nstatus: DRAFT\n---\n\nstatus: APPROVED no corpo não vale\n")
	if err := upstream.IntencaoAprovada(p); !errors.Is(err, upstream.ErrIntencaoNaoAprovada) {
		t.Fatalf("o corpo não pode aprovar a INTENT: %v", err)
	}
}

func TestRecusaReconheceAsTresRecusasEIgnoraOutrosErros(t *testing.T) {
	for _, err := range []error{upstream.ErrSemIntencao, upstream.ErrIntencaoAusente, upstream.ErrIntencaoNaoAprovada} {
		if !upstream.Recusa(fmt.Errorf("envolvido: %w", err)) {
			t.Errorf("Recusa(%v) deveria ser verdadeiro", err)
		}
	}
	if upstream.Recusa(errors.New("falha de rede")) || upstream.Recusa(nil) {
		t.Error("erro comum e nil não são recusa da trava")
	}
}

func TestVerificarSpecPropagaErroDeLeituraDaSpec(t *testing.T) {
	base := t.TempDir()
	err := upstream.VerificarSpec(base, filepath.Join(base, "inexistente.md"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("err = %v, quer os.ErrNotExist", err)
	}
	if upstream.Recusa(err) {
		t.Fatalf("erro de leitura não pode ser tratado como recusa: %v", err)
	}
}

func TestStatusDoDocumento_FrontMatterIncompleto(t *testing.T) {
	if s := upstream.StatusDoDocumento([]byte("sem cabecalho")); s != "" {
		t.Fatalf("esperava vazio, obteve %q", s)
	}
	if s := upstream.StatusDoDocumento([]byte("---\nid: X\nsem fechamento")); s != "" {
		t.Fatalf("esperava vazio sem fechamento, obteve %q", s)
	}
	if s := upstream.StatusDoDocumento([]byte("---\nid: X\n---\n")); s != "" {
		t.Fatalf("esperava vazio sem campo status, obteve %q", s)
	}
}

func TestVerificarSpecOuExpressa_LiberaMicroENaoBurlaUpstreamParaComum(t *testing.T) {
	base := t.TempDir()
	if err := upstream.VerificarSpecOuExpressa(base, "", "micro", []string{"a.go", "b.go"}); err != nil {
		t.Fatalf("via expressa micro com 2 alvos deveria passar: %v", err)
	}
	errComum := upstream.VerificarSpecOuExpressa(base, "", "padrao", []string{"a.go"})
	if !errors.Is(errComum, upstream.ErrViaExpressaNegada) || !errors.Is(errComum, upstream.ErrSemIntencao) {
		t.Fatalf("demanda comum sem SPEC não pode burlar upstream_ok: %v", errComum)
	}
	errQuatro := upstream.VerificarSpecOuExpressa(base, "", "micro", []string{"1.go", "2.go", "3.go", "4.go"})
	if !errors.Is(errQuatro, upstream.ErrViaExpressaNegada) || !upstream.Recusa(errQuatro) {
		t.Fatalf("4 alvos deveria retornar ErrViaExpressaNegada e Recusa=true: %v", errQuatro)
	}
	spec := escrever(t, base, "docs/specs/2026-12-02_SPEC_X.md", specComIntencao)
	escrever(t, base, "docs/intents/2026-11-21_INTENT_X.md", "---\nid: INTENT-x\nstatus: APPROVED\n---\n# INTENT\n")
	if err := upstream.VerificarSpecOuExpressa(base, spec, "padrao", []string{"a.go"}); err != nil {
		t.Fatalf("demanda comum com INTENT aprovada deveria passar: %v", err)
	}
	errInval := upstream.VerificarSpecOuExpressa(base, filepath.Join(base, "docs/specs/2026-12-02_SPEC_NAO_EXISTE.md"), "padrao", []string{"a.go"})
	if !errors.Is(errInval, os.ErrNotExist) {
		t.Fatalf("esperava os.ErrNotExist, obteve %v", errInval)
	}
	if err := upstream.ValidarViaExpressa("", "nano", []string{"internal/upstream/upstream.go"}); err != nil {
		t.Fatalf("raiz vazia deveria usar diretório atual: %v", err)
	}
	if err := upstream.ValidarViaExpressa(base, "micro", []string{"../fora.go"}); !errors.Is(err, upstream.ErrViaExpressaNegada) {
		t.Fatalf("escape de jaula deveria retornar ErrViaExpressaNegada: %v", err)
	}
}
