package migrar

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
)

func somaDe(t *testing.T, caminho string) string {
	t.Helper()
	b, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatal(err)
	}
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// copiaDoPiloto copia a pasta do piloto real para um diretório temporário (D8). Devolve dir e slug.
func copiaDoPiloto(t *testing.T) (string, string) {
	t.Helper()
	slug, err := SelecionarPiloto(raizRepositorio)
	if err != nil {
		t.Fatal(err)
	}
	origem := filepath.Join(raizRepositorio, "processos", slug)
	dir := filepath.Join(t.TempDir(), "processos")
	destino := filepath.Join(dir, slug)
	if err := os.MkdirAll(destino, 0o755); err != nil {
		t.Fatal(err)
	}
	entradas, err := os.ReadDir(origem)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entradas {
		if e.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(origem, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(destino, e.Name()), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	restaurarEstadoLegado(t, origem, destino)
	return dir, slug
}

// restaurarEstadoLegado devolve a cópia ao estado "legado no caminho e v5 ao lado" quando o acervo
// de origem está trocado (swap): o v5 está no caminho do legado e o legado em .legoloop-bak/.
func restaurarEstadoLegado(t *testing.T, origem, destino string) {
	t.Helper()
	legado := caminhoDoLegado(origem)
	if legado == filepath.Join(origem, nomeDagProcesso) {
		return
	}
	v5 := mustLer(t, filepath.Join(origem, nomeDagProcesso))
	if err := os.WriteFile(filepath.Join(destino, nomeDagV5), v5, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(destino, nomeDagProcesso), mustLer(t, legado), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSwapV5FazLerDevolverOV5(t *testing.T) {
	dir, slug := copiaDoPiloto(t)
	pasta := filepath.Join(dir, slug)
	esperado := jsonCanonico(t, lerPorParse(t, filepath.Join(pasta, nomeDagProcesso)))
	somaLegado := somaDe(t, filepath.Join(pasta, nomeDagProcesso))
	if err := SwapV5(dir, slug); err != nil {
		t.Fatal(err)
	}
	if jsonCanonico(t, lerPorLer(t, filepath.Join(pasta, nomeDagProcesso))) != esperado {
		t.Error("depois do swap, Ler no nome do legado não devolve o mesmo DAG")
	}
	if somaDe(t, filepath.Join(pasta, pastaBackupV5, nomeDagProcesso)) != somaLegado {
		t.Error("o backup não guarda o legado original")
	}
	if existe(filepath.Join(pasta, nomeDagV5)) || !existe(filepath.Join(pasta, nomeIDsV5)) {
		t.Error("o v5 deve ter sido renomeado e ids.v5.json deve ficar")
	}
}

func TestReverterV5DevolveOsBytesOriginais(t *testing.T) {
	dir, slug := copiaDoPiloto(t)
	pasta := filepath.Join(dir, slug)
	somaLegado := somaDe(t, filepath.Join(pasta, nomeDagProcesso))
	somaV5 := somaDe(t, filepath.Join(pasta, nomeDagV5))
	if err := SwapV5(dir, slug); err != nil {
		t.Fatal(err)
	}
	if err := ReverterV5(dir, slug); err != nil {
		t.Fatal(err)
	}
	if somaDe(t, filepath.Join(pasta, nomeDagProcesso)) != somaLegado || somaDe(t, filepath.Join(pasta, nomeDagV5)) != somaV5 {
		t.Error("reverter não devolveu os bytes originais")
	}
	if existe(filepath.Join(pasta, pastaBackupV5)) {
		t.Error("a pasta de backup vazia deveria sumir")
	}
	baseline := hashesB3(t)["processos/"+slug+"/"+nomeDagProcesso]
	if baseline == "" || baseline != somaLegado {
		t.Errorf("o legado da cópia difere do baseline: %q x %q", baseline, somaLegado)
	}
}

func TestSwapV5SemV5Recusa(t *testing.T) {
	dir, slug := copiaDoPiloto(t)
	pasta := filepath.Join(dir, slug)
	if err := os.Remove(filepath.Join(pasta, nomeDagV5)); err != nil {
		t.Fatal(err)
	}
	soma := somaDe(t, filepath.Join(pasta, nomeDagProcesso))
	if err := SwapV5(dir, slug); !errors.Is(err, ErrSwapV5) {
		t.Fatalf("esperava ErrSwapV5, veio %v", err)
	}
	if somaDe(t, filepath.Join(pasta, nomeDagProcesso)) != soma {
		t.Error("o legado mudou apesar da recusa")
	}
}

func TestSwapV5DuasVezesRecusa(t *testing.T) {
	dir, slug := copiaDoPiloto(t)
	if err := SwapV5(dir, slug); err != nil {
		t.Fatal(err)
	}
	soma := somaDe(t, filepath.Join(dir, slug, nomeDagProcesso))
	if err := SwapV5(dir, slug); !errors.Is(err, ErrSwapV5) {
		t.Fatalf("esperava ErrSwapV5, veio %v", err)
	}
	if somaDe(t, filepath.Join(dir, slug, nomeDagProcesso)) != soma {
		t.Error("o segundo swap mexeu no arquivo")
	}
}

func TestSwapV5ComV5DivergenteRecusa(t *testing.T) {
	dir, slug := copiaDoPiloto(t)
	caminho := filepath.Join(dir, slug, nomeDagProcesso)
	b, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	m["description"] = "alterado depois de gravar o v5"
	alterado, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(caminho, alterado, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := SwapV5(dir, slug); !errors.Is(err, ErrSwapV5) {
		t.Fatalf("esperava ErrSwapV5, veio %v", err)
	}
	depois, _ := os.ReadFile(caminho)
	if !bytes.Equal(depois, alterado) || existe(filepath.Join(dir, slug, pastaBackupV5)) {
		t.Error("a recusa não pode mexer em nada")
	}
}

func TestReverterV5SemSwapRecusa(t *testing.T) {
	dir, slug := copiaDoPiloto(t)
	if err := ReverterV5(dir, slug); !errors.Is(err, ErrSwapV5) {
		t.Fatalf("esperava ErrSwapV5, veio %v", err)
	}
}

func TestReverterV5ComV5NoCaminhoRecusa(t *testing.T) {
	dir, slug := copiaDoPiloto(t)
	if err := SwapV5(dir, slug); err != nil {
		t.Fatal(err)
	}
	outro := filepath.Join(dir, slug, nomeDagV5)
	if err := os.WriteFile(outro, []byte("outro"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ReverterV5(dir, slug); !errors.Is(err, ErrConflitoV5) {
		t.Fatalf("esperava ErrConflitoV5, veio %v", err)
	}
	if _, err := dag.Ler(mustLer(t, filepath.Join(dir, slug, nomeDagProcesso))); err != nil {
		t.Errorf("o swap deveria seguir intacto: %v", err)
	}
}

func mustLer(t *testing.T, caminho string) []byte {
	t.Helper()
	b, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
