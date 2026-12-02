package studioarchitect

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const relatorioReconciliacao = "../../docs/analises/2026-12-02_RECONCILIACAO_SPEC_V8.md"

// idsDoArquivo lista os IDs AC-* de um arquivo.
func idsDoArquivo(t *testing.T, caminho string) map[string]bool {
	t.Helper()
	raw, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, id := range regexp.MustCompile(`AC-[A-Z0-9]+(?:-[A-Z0-9]+)*`).FindAllString(string(raw), -1) {
		ids[id] = true
	}
	return ids
}

// idsDasReferencias lista os IDs AC-* de references/ e templates/ da skill (catálogo do zip).
func idsDasReferencias(t *testing.T) map[string]bool {
	t.Helper()
	ids := map[string]bool{}
	for _, pasta := range []string{"references", "templates"} {
		raiz := filepath.Join("..", "..", "skills", "legoloop-studio-architect", pasta)
		err := filepath.WalkDir(raiz, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			for id := range idsDoArquivo(t, p) {
				ids[id] = true
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return ids
}

// linhaDoID devolve a linha da tabela do relatório que começa com o ID.
func linhaDoID(relatorio, id string) string {
	for _, l := range strings.Split(relatorio, "\n") {
		if strings.HasPrefix(l, "| `"+id+"` |") {
			return l
		}
	}
	return ""
}

// Nenhum ID some sem linha no relatório (AC-E01.6), e cada linha traz um destino válido.
func TestReconciliacaoCobreCadaIDDosDoisCatalogos(t *testing.T) {
	raw, err := os.ReadFile(filepath.FromSlash(relatorioReconciliacao))
	if err != nil {
		t.Fatal(err)
	}
	relatorio := string(raw)
	ids := idsDasReferencias(t)
	for id := range idsDoArquivo(t, filepath.Join("..", "..", "docs", "references", "ref-legoloop-studio-apps", "spec_suite_studio_apps_v8.md")) {
		ids[id] = true
	}
	if len(ids) < 50 {
		t.Fatalf("catálogos pequenos demais (%d IDs): leitura quebrada", len(ids))
	}
	for id := range ids {
		l := linhaDoID(relatorio, id)
		if l == "" {
			t.Fatalf("%s some sem linha no relatório", id)
		}
		if !strings.Contains(l, "| mantido |") && !strings.Contains(l, "| renomeado |") && !strings.Contains(l, "| descartado |") {
			t.Fatalf("%s sem destino (mantido, renomeado ou descartado): %s", id, l)
		}
	}
}

func TestReconciliacaoDescarteTemMotivo(t *testing.T) {
	raw, err := os.ReadFile(filepath.FromSlash(relatorioReconciliacao))
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(string(raw), "\n") {
		cols := strings.Split(l, "|")
		if len(cols) >= 6 && strings.TrimSpace(cols[4]) == "descartado" && len(strings.TrimSpace(cols[5])) < 20 {
			t.Fatalf("descarte exige motivo: %s", l)
		}
	}
}
