package migrar

import (
	"os"
	"path/filepath"
	"testing"
)

// montarPasta cria uma pasta de Processo no estado pedido e devolve a pasta.
// "legado": legado no caminho e v5 ao lado. "trocado": v5 no caminho e legado em .legoloop-bak/.
func montarPasta(t *testing.T, estado string) string {
	t.Helper()
	pasta := t.TempDir()
	escrever := func(rel, conteudo string) {
		caminho := filepath.Join(pasta, rel)
		if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(caminho, []byte(conteudo), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	switch estado {
	case "legado":
		escrever(nomeDagProcesso, "LEGADO")
		escrever(nomeDagV5, "V5")
	case "trocado":
		escrever(nomeDagProcesso, "V5")
		escrever(".legoloop-bak/"+nomeDagProcesso, "LEGADO")
	default:
		t.Fatalf("estado desconhecido: %s", estado)
	}
	return pasta
}

func conteudo(t *testing.T, caminho string) string {
	t.Helper()
	b, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// caminhoDoLegado devolve o arquivo que guarda o DAG legado da pasta: o caminho do legado ou, depois
// do swap, o backup em .legoloop-bak/.
func caminhoDoLegado(pasta string) string {
	bak := filepath.Join(pasta, ".legoloop-bak", nomeDagProcesso)
	if _, err := os.Stat(bak); err == nil {
		return bak
	}
	return filepath.Join(pasta, nomeDagProcesso)
}

// temV5 diz se a pasta tem v5: ao lado do legado ou, depois do swap, no caminho do legado.
func temV5(pasta string) bool {
	if _, err := os.Stat(filepath.Join(pasta, nomeDagV5)); err == nil {
		return true
	}
	_, err := os.Stat(filepath.Join(pasta, ".legoloop-bak", nomeDagProcesso))
	return err == nil
}

// caminhoDoV5 devolve o arquivo que guarda o v5 da pasta: o nome do v5 ou, depois do swap, o caminho do legado.
func caminhoDoV5(pasta string) string {
	ao := filepath.Join(pasta, nomeDagV5)
	if _, err := os.Stat(ao); err == nil {
		return ao
	}
	return filepath.Join(pasta, nomeDagProcesso)
}

func TestPilotoEstadosDoisEstados(t *testing.T) {
	for _, estado := range []string{"legado", "trocado"} {
		pasta := montarPasta(t, estado)
		if got := conteudo(t, caminhoDoLegado(pasta)); got != "LEGADO" {
			t.Errorf("%s: legado = %q", estado, got)
		}
		if got := conteudo(t, caminhoDoV5(pasta)); got != "V5" {
			t.Errorf("%s: v5 = %q", estado, got)
		}
		if !temV5(pasta) {
			t.Errorf("%s: temV5 deveria ser verdadeiro", estado)
		}
	}
}

func TestPilotoEstadosSemV5(t *testing.T) {
	pasta := t.TempDir()
	if err := os.WriteFile(filepath.Join(pasta, nomeDagProcesso), []byte("LEGADO"), 0o644); err != nil {
		t.Fatal(err)
	}
	if temV5(pasta) {
		t.Error("pasta só com legado não tem v5")
	}
	if got := conteudo(t, caminhoDoLegado(pasta)); got != "LEGADO" {
		t.Errorf("legado = %q", got)
	}
}
