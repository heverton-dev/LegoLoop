package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/caminhos"
)

func noSkillJSON(id string) string {
	return fmt.Sprintf(`{"id":%q,"type":"skill","ref":"legoloop-x","routing":{"mode":"manual","model":"sonnet"},"output":{"artifact":"out/%s.md","gate":"file_exists('out/%s.md')"}}`, id, id, id)
}

func noSubJSON(id, ref string) string {
	return fmt.Sprintf(`{"id":%q,"type":"subprocesso","ref":%q,"routing":{"mode":"manual","model":"sonnet"},"output":{"artifact":"out/%s.md","gate":"file_exists('out/%s.md')"}}`, id, ref, id, id)
}

// gravarProcesso grava processos/<nome>/<arquivo> com o DAG dado e devolve o caminho.
func gravarProcesso(t *testing.T, raiz, nome, arquivo, nivel string, nos ...string) string {
	t.Helper()
	dir := filepath.Join(raiz, "processos", nome)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	extra := ""
	if nivel != "" {
		extra = fmt.Sprintf(`"nivel":%q,`, nivel)
	}
	doc := fmt.Sprintf(`{"name":%q,%s"nodes":[%s]}`, nome, extra, strings.Join(nos, ","))
	p := filepath.Join(dir, arquivo)
	if err := os.WriteFile(p, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// acervoMicro monta dois filhos NANO de 2 nós cada; o pai compoe os dois (4 etapas, faixa MICRO).
func acervoMicro(t *testing.T, nivelDeclarado string) string {
	t.Helper()
	raiz := t.TempDir()
	gravarProcesso(t, raiz, "legoloop-filho-a", caminhos.ArquivoDAG, "", noSkillJSON("a1"), noSkillJSON("a2"))
	gravarProcesso(t, raiz, "legoloop-filho-b", caminhos.ArquivoDAG, "", noSkillJSON("b1"), noSkillJSON("b2"))
	return gravarProcesso(t, raiz, "legoloop-pai", "pai.json", nivelDeclarado,
		noSubJSON("s1", "legoloop-filho-a"), noSubJSON("s2", "legoloop-filho-b"))
}

// AC-E03.3: nível coerente imprime `nivel: <NIVEL>` sem aviso e sai com 0.
func TestValidateImprimeNivelCalculadoSemAviso(t *testing.T) {
	p := acervoMicro(t, "MICRO")
	d, out, errb := deps(t)
	if code := run(t, d, "validate", p); code != 0 {
		t.Fatalf("code=%d err=%s", code, errb.String())
	}
	if !strings.Contains(out.String(), "nivel: MICRO") {
		t.Errorf("stdout sem `nivel: MICRO`:\n%s", out.String())
	}
	if strings.Contains(errb.String(), "aviso:") {
		t.Errorf("nível coerente não deve avisar: %s", errb.String())
	}
}

// AC-E03.1: nível declarado diferente do calculado vira aviso, com exit 0.
func TestValidateAvisaNivelDeclaradoDivergente(t *testing.T) {
	p := acervoMicro(t, "MACRO")
	d, out, errb := deps(t)
	if code := run(t, d, "validate", p); code != 0 {
		t.Fatalf("divergência não pode falhar: code=%d err=%s", code, errb.String())
	}
	if !strings.Contains(errb.String(), "aviso: nivel declarado MACRO, calculado MICRO") {
		t.Errorf("aviso de divergência ausente: %q", errb.String())
	}
	if !strings.Contains(out.String(), "nivel: MICRO") {
		t.Errorf("o nível impresso deve ser o calculado:\n%s", out.String())
	}
}

// AC-E03.2: contagem de etapas fora da faixa do nível calculado vira aviso, com exit 0.
func TestValidateAvisaEtapasForaDaFaixa(t *testing.T) {
	raiz := t.TempDir()
	var nos []string
	for i := 1; i <= 6; i++ {
		nos = append(nos, noSkillJSON(fmt.Sprintf("n%d", i)))
	}
	p := gravarProcesso(t, raiz, "legoloop-plano", "plano.json", "", nos...)
	d, out, errb := deps(t)
	if code := run(t, d, "validate", p); code != 0 {
		t.Fatalf("code=%d err=%s", code, errb.String())
	}
	if !strings.Contains(out.String(), "nivel: MACRO") {
		t.Errorf("plano de 6 etapas sem composição é MACRO pela faixa:\n%s", out.String())
	}
	if strings.Contains(errb.String(), "aviso:") {
		t.Errorf("plano plano coerente com a faixa não avisa: %q", errb.String())
	}
}

// Processo composto com poucas etapas folha: o nível vem da composição e a faixa só avisa.
func TestValidateComposicaoForaDaFaixaSoAvisa(t *testing.T) {
	raiz := t.TempDir()
	gravarProcesso(t, raiz, "legoloop-filho-a", caminhos.ArquivoDAG, "", noSkillJSON("a1"))
	gravarProcesso(t, raiz, "legoloop-filho-b", caminhos.ArquivoDAG, "", noSkillJSON("b1"))
	p := gravarProcesso(t, raiz, "legoloop-pai", "pai.json", "",
		noSubJSON("s1", "legoloop-filho-a"), noSubJSON("s2", "legoloop-filho-b"))
	d, out, errb := deps(t)
	if code := run(t, d, "validate", p); code != 0 {
		t.Fatalf("code=%d err=%s", code, errb.String())
	}
	if !strings.Contains(out.String(), "nivel: MICRO") {
		t.Errorf("dois nanos compostos são MICRO:\n%s", out.String())
	}
	if !strings.Contains(errb.String(), "aviso: 2 etapas pedem a faixa NANO") {
		t.Errorf("aviso de faixa ausente: %q", errb.String())
	}
}

// Legado com filho não encontrado nunca falha por causa do nível.
func TestValidateNivelNaoCalculadoNaoFalha(t *testing.T) {
	raiz := t.TempDir()
	p := gravarProcesso(t, raiz, "legoloop-orfao", "orfao.json", "", noSubJSON("s1", "legoloop-inexistente"))
	d, out, errb := deps(t)
	if code := run(t, d, "validate", p); code != 0 {
		t.Fatalf("filho ausente não pode falhar o validate: code=%d err=%s", code, errb.String())
	}
	if !strings.Contains(out.String(), "nós válidos") {
		t.Errorf("a validação estrutural deve seguir intacta:\n%s", out.String())
	}
	if !strings.Contains(errb.String(), "aviso: nivel não calculado") {
		t.Errorf("aviso de nível não calculado ausente: %q", errb.String())
	}
}
