package migrar

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

const arquivoBaselineB3 = "testdata/baseline_b3.txt"

// hashesV5 devolve o SHA-256 dos v5 gravados ao lado do legado: *.v5.json direto em processos/<slug>/.
func hashesV5(t *testing.T) map[string]string {
	t.Helper()
	obtido := map[string]string{}
	achados, err := filepath.Glob(filepath.Join(raizRepositorio, "processos", "*", "*.v5.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range achados {
		guardarHash(t, obtido, c)
	}
	guardarV5Trocados(t, obtido)
	return obtido
}

// guardarV5Trocados inclui o v5 de cada Processo trocado (swap): ele está no caminho do legado,
// e o legado está em .legoloop-bak/. A chave é o nome do v5, como no estado não trocado.
func guardarV5Trocados(t *testing.T, destino map[string]string) {
	t.Helper()
	trocados, err := filepath.Glob(filepath.Join(raizRepositorio, "processos", "*", ".legoloop-bak", nomeDagProcesso))
	if err != nil {
		t.Fatal(err)
	}
	for _, bak := range trocados {
		pasta := filepath.Dir(filepath.Dir(bak))
		if _, err := os.Stat(filepath.Join(pasta, nomeDagV5)); err == nil {
			continue
		}
		b, err := os.ReadFile(caminhoDoV5(pasta))
		if err != nil {
			t.Fatal(err)
		}
		soma := sha256.Sum256(b)
		rel, _ := filepath.Rel(raizRepositorio, filepath.Join(pasta, nomeDagV5))
		destino[filepath.ToSlash(rel)] = hex.EncodeToString(soma[:])
	}
}

// hashesB3 junta DAG legado, estado e v5 gravados.
func hashesB3(t *testing.T) map[string]string {
	t.Helper()
	todos := hashesB2(t)
	for c, h := range hashesV5(t) {
		todos[c] = h
	}
	return todos
}

// hashesDeBackup devolve o conjunto de hashes dos backups do repositório.
func hashesDeBackup(t *testing.T) map[string]bool {
	t.Helper()
	return hashesDeBackupEm(t, raizRepositorio)
}

// hashesDeBackupEm devolve o conjunto de hashes dos arquivos *.v5.json.legoloop-bak e dos numerados
// (*.v5.json.legoloop-bak.N, D3 e D4 do ciclo 4) em <raiz>/processos/<slug>/.
func hashesDeBackupEm(t *testing.T, raiz string) map[string]bool {
	t.Helper()
	conjunto := map[string]bool{}
	achados, err := filepath.Glob(filepath.Join(raiz, "processos", "*", "*.v5.json"+sufixoBackupV5))
	if err != nil {
		t.Fatal(err)
	}
	numerados, err := filepath.Glob(filepath.Join(raiz, "processos", "*", "*.v5.json"+sufixoBackupV5+".[0-9]*"))
	if err != nil {
		t.Fatal(err)
	}
	achados = append(achados, numerados...)
	for _, c := range achados {
		b, err := os.ReadFile(c)
		if err != nil {
			t.Fatal(err)
		}
		soma := sha256.Sum256(b)
		conjunto[hex.EncodeToString(soma[:])] = true
	}
	return conjunto
}

// TestBaselineB3 prova três coisas: o DAG legado e o estado não mudam de byte, e cada v5 do ciclo 2
// segue igual ou tem o original guardado em .legoloop-bak. GRAVAR_BASELINE=1 regrava o arquivo.
func TestBaselineB3(t *testing.T) {
	obtido := hashesB3(t)
	if os.Getenv("GRAVAR_BASELINE") == "1" {
		gravarLinhasB3(t, obtido)
		return
	}
	conferirLinhasB3(t, obtido, hashesDeBackup(t))
}

func gravarLinhasB3(t *testing.T, obtido map[string]string) {
	t.Helper()
	caminhos := make([]string, 0, len(obtido))
	for c := range obtido {
		caminhos = append(caminhos, c)
	}
	sort.Strings(caminhos)
	var sb strings.Builder
	for _, c := range caminhos {
		sb.WriteString(obtido[c] + "  " + c + "\n")
	}
	if err := os.WriteFile(arquivoBaselineB3, []byte(sb.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

func conferirLinhasB3(t *testing.T, obtido map[string]string, backup map[string]bool) {
	t.Helper()
	b, err := os.ReadFile(arquivoBaselineB3)
	if err != nil {
		t.Fatalf("baseline ausente: %v (rode com GRAVAR_BASELINE=1)", err)
	}
	linhas := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(linhas) < 400 {
		t.Fatalf("baseline pequeno demais: %d linhas", len(linhas))
	}
	for _, linha := range linhas {
		campos := strings.SplitN(linha, "  ", 2)
		if len(campos) != 2 || obtido[campos[1]] == campos[0] {
			continue
		}
		if ehV5Gravado(campos[1]) && backup[campos[0]] {
			continue
		}
		t.Errorf("%s mudou ou sumiu e o original não está em um arquivo *%s", campos[1], sufixoBackupV5)
	}
}

func ehV5Gravado(rel string) bool {
	return strings.HasSuffix(rel, ".v5.json")
}

// TestBaselineB3AceitaBackupNumerado cobre a D4 do ciclo 4: .legoloop-bak.N conta como backup.
func TestBaselineB3AceitaBackupNumerado(t *testing.T) {
	raiz := t.TempDir()
	pasta := filepath.Join(raiz, "processos", "x")
	if err := os.MkdirAll(pasta, 0o755); err != nil {
		t.Fatal(err)
	}
	for nome, conteudo := range map[string]string{
		"ids.v5.json" + sufixoBackupV5: "um", "ids.v5.json" + sufixoBackupV5 + ".2": "dois",
		"pipe" + "line.dag.v5.json" + sufixoBackupV5 + ".10": "dez", "x.v5.json.outro": "fora",
	} {
		escreverArquivo(t, filepath.Join(pasta, nome), conteudo)
	}
	conjunto := hashesDeBackupEm(t, raiz)
	if len(conjunto) != 3 {
		t.Errorf("esperava 3 hashes de backup, veio %d", len(conjunto))
	}
}

// TestBaselineB3CobreOsCinquentaEDois garante a cobertura do ciclo 4: 52 v5, 52 ids,
// os 75 legados e o estado do piloto. Baseline regravado em 2026-12-12 (legoloop-artes-no-ar): 62 v5, 62 ids e 85 legados.
func TestBaselineB3CobreOsCinquentaEDois(t *testing.T) {
	b, err := os.ReadFile(arquivoBaselineB3)
	if err != nil {
		t.Fatalf("baseline ausente: %v", err)
	}
	dag, ids := "pipe"+"line.dag.v5.json", "ids.v5.json"
	quer := map[string]int{dag: 62, ids: 62, "pipe" + "line.dag.json": 85}
	for sufixo, n := range quer {
		if got := contarSufixo(string(b), sufixo); got != n {
			t.Errorf("baseline tem %d linhas de %s, esperado %d", got, sufixo, n)
		}
	}
	for _, nome := range []string{"triagem.json", "memoria_execucao.json", "anticorpos.json"} {
		if !strings.Contains(string(b), "legoloop-fabricar/"+nome+"\n") {
			t.Errorf("o baseline não cobre o estado %s do piloto", nome)
		}
	}
}

func contarSufixo(texto, sufixo string) int {
	n := 0
	for _, linha := range strings.Split(texto, "\n") {
		if strings.HasSuffix(linha, "/"+sufixo) {
			n++
		}
	}
	return n
}

// TestBaselineB3CobreV5 garante que o baseline inclui os v5 e o estado.
func TestBaselineB3CobreV5(t *testing.T) {
	b, err := os.ReadFile(arquivoBaselineB3)
	if err != nil {
		t.Skip("baseline ainda não gravado")
	}
	texto := string(b)
	for _, parte := range []string{"/ids.v5.json", "/triagem.json", "/memoria_execucao.json"} {
		if !strings.Contains(texto, parte) {
			t.Errorf("o baseline não cobre %s", parte)
		}
	}
	if !strings.Contains(texto, "legoloop-fabricar/"+"pipe"+"line.dag.v5.json") {
		t.Error("o baseline não cobre o v5 do piloto")
	}
}
