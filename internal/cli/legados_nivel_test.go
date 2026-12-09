package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

// validaSemNivel repete a validação do validate sem a etapa de nível: é o comportamento de "antes".
func validaSemNivel(path string, d Deps) bool {
	p, err := loadDAG(path)
	if err != nil {
		return false
	}
	return exigirTriagem(path, p) == nil && conferirStudioDerivado(path, nil, d) == nil
}

// AC-E04.1 e AC-E04.2: o validate roda nos DAGs legados de processos/, imprime o nível de cada um que
// passa, não quebra nenhum que passava antes e não muda o SHA-256 de nenhum arquivo.
func TestLegadosRecebemNivelSemMudarArquivo(t *testing.T) {
	arquivos, err := filepath.Glob(filepath.Join("..", "..", "processos", "*", "*.dag.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(arquivos) < 75 {
		t.Fatalf("acervo de legados tem %d DAGs, esperava ao menos 75", len(arquivos))
	}
	antes := map[string]string{}
	for _, f := range arquivos {
		antes[f] = sha256Arquivo(t, f)
	}
	comNivel, semNivel, invalidos, comAviso := 0, 0, 0, 0
	for _, f := range arquivos {
		d, out, errb := deps(t)
		passavaAntes := validaSemNivel(f, d)
		code := run(t, d, "validate", f)
		switch {
		case passavaAntes && code != 0:
			t.Errorf("%s passava antes e agora falha (code=%d): %s", f, code, errb.String())
		case !passavaAntes:
			invalidos++
			if strings.Contains(errb.String(), "nivel") {
				t.Errorf("%s falha por causa do nivel: %s", f, errb.String())
			}
		case strings.Contains(out.String(), "nivel: "):
			comNivel++
			if strings.Contains(errb.String(), "aviso:") {
				comAviso++
			}
		case strings.Contains(errb.String(), "aviso: nivel não calculado"):
			semNivel++
			t.Logf("nivel nao calculado: %s: %s", f, strings.TrimSpace(errb.String()))
		default:
			t.Errorf("%s passou sem imprimir nivel nem avisar:\nout=%s\nerr=%s", f, out.String(), errb.String())
		}
	}
	t.Logf("legados: %d DAGs, %d com nivel, %d com nivel nao calculado, %d invalidos desde antes, %d com aviso de faixa", len(arquivos), comNivel, semNivel, invalidos, comAviso)
	if comNivel == 0 {
		t.Fatal("nenhum legado recebeu nivel")
	}
	for f, h := range antes {
		if sha256Arquivo(t, f) != h {
			t.Errorf("o SHA-256 de %s mudou", f)
		}
	}
}
