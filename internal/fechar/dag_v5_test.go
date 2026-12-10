package fechar_test

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/caminhos"
	"github.com/heverton-dev/LegoLoop/internal/fechar"
	"github.com/heverton-dev/LegoLoop/internal/processo"
)

const slugV5 = "teste"

// processoV5 devolve um processo válido com 3 etapas em cadeia (E01, E02, E03).
func processoV5() processo.Processo {
	p := processo.Processo{Nome: "legoloop-" + slugV5, Versao: "1.0.0", Natureza: "software",
		Objetivo: "Construir com TDD.", CriadoEm: time.Date(2026, 11, 4, 0, 0, 0, 0, time.UTC)}
	var ant []string
	for _, id := range []string{"E01", "E02", "E03"} {
		p.Etapas = append(p.Etapas, processo.Etapa{ID: id, Titulo: "Etapa " + id, Tipo: "construir", Peca: "aidd-tdd", Depende: ant,
			Produz: processo.Artefato{Caminho: "out/" + id + ".md", Tipo: "markdown"}, Gate: "file_exists('out/" + id + ".md')"})
		ant = []string{id}
	}
	return p
}

// semearProcessoV5 grava a skill, o manual, o livro e o DAG legado do processo e devolve a projeção.
func semearProcessoV5(t *testing.T, repo string) *processo.Projecoes {
	t.Helper()
	pr, err := processo.ProjetarV5(processoV5(), time.Date(2026, 11, 4, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	semearDocs(t, repo, slugV5)
	canon := "legoloop-" + slugV5
	escrever(t, filepath.Join(repo, "skills", canon, "SKILL.md"),
		"---\nname: "+canon+"\ndescription: Skill de teste\n---\n# "+canon+"\nNós do DAG citados: E01, E02, E03, e01.\n"+
			strings.Repeat("Passo operacional com resultado verificável.\n", 12))
	escrever(t, filepath.Join(repo, dirDialetoAntigo, canon, caminhos.ArquivoDAG), string(pr.DAG))
	return pr
}

func gravarDAGV5(t *testing.T, repo string, conteudo []byte) {
	t.Helper()
	escrever(t, filepath.Join(repo, "docs", "dags", "2026-11-04_DAG_"+strings.ToUpper(slugV5)+".v5.json"), string(conteudo))
}

func TestFecharDAGV5Cobertura(t *testing.T) {
	t.Run("todo no legado coberto passa", func(t *testing.T) {
		repo := t.TempDir()
		gravarDAGV5(t, repo, semearProcessoV5(t, repo).DAGV5)
		if res := fecharSlug(t, repo, slugV5); !res.Sucesso {
			t.Fatalf("v5 com todos os legacy_id deve fechar: %s", resumoFechar(res, repo))
		}
	})
	t.Run("no legado sem legacy_id reprova", func(t *testing.T) {
		repo := t.TempDir()
		pr := semearProcessoV5(t, repo)
		cortado := strings.Replace(string(pr.DAGV5), `"legacy_id": "E02"`, `"legacy_id": "OUTRO"`, 1)
		if cortado == string(pr.DAGV5) {
			t.Fatalf("o DAG v5 de teste deve trazer legacy_id E02:\n%s", pr.DAGV5)
		}
		gravarDAGV5(t, repo, []byte(cortado))
		exigirEtapaComErro(t, fecharSlug(t, repo, slugV5), 4, "E02")
	})
}

func TestFecharDAGV5(t *testing.T) {
	t.Run("v5 valido passa", func(t *testing.T) {
		repo := t.TempDir()
		gravarDAGV5(t, repo, semearProcessoV5(t, repo).DAGV5)
		if res := fecharSlug(t, repo, slugV5); !res.Sucesso {
			t.Fatalf("DAG v5 válido deve fechar: %s", resumoFechar(res, repo))
		}
	})
	t.Run("v5 invalido reprova na etapa 4", func(t *testing.T) {
		repo := t.TempDir()
		semearProcessoV5(t, repo)
		gravarDAGV5(t, repo, []byte(`{"dag_id":"x"}`))
		exigirEtapaComErro(t, fecharSlug(t, repo, slugV5), 4, fechar.ErrDAGV5Invalido.Error())
	})
	t.Run("sem v5 nada muda", func(t *testing.T) {
		repo := t.TempDir()
		semearProcessoV5(t, repo)
		if res := fecharSlug(t, repo, slugV5); !res.Sucesso {
			t.Fatalf("sem DAG v5 o fechamento segue como antes: %s", resumoFechar(res, repo))
		}
	})
}
