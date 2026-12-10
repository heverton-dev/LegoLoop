package migrar

import (
	"os"
	"path/filepath"
	"testing"
)

const dagTresNos = `{"id":"a","name":"a","schema_version":2,"nodes":[
 {"id":"n01_ingresso","type":"script","command":["echo"],"output":{"artifact":"a.txt","gate":"exit_code == 0"}},
 {"id":"TICK-1.1","type":"skill","ref":"s","depends_on":["n01_ingresso"],"output":{"artifact":"b.txt","gate":"exit_code == 0"}},
 {"id":"SG-E1","type":"stop_gate","depends_on":["TICK-1.1"],"output":{"artifact":"c.txt","gate":"exit_code == 0"}}]}`

const dagUmNo = `{"id":"b","name":"b","nodes":[
 {"id":"n01_unico","type":"subprocesso","ref":"a","output":{"artifact":"a.txt","gate":"exit_code == 0"}}]}`

func gravarFixture(t *testing.T, raiz, rel, conteudo string) {
	t.Helper()
	caminho := filepath.Join(raiz, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(caminho, []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
}

func raizFixtureInventario(t *testing.T) string {
	t.Helper()
	raiz := t.TempDir()
	gravarFixture(t, raiz, "processos/a/"+nomeDagProcesso, dagTresNos)
	gravarFixture(t, raiz, "processos/b/"+nomeDagProcesso, dagUmNo)
	gravarFixture(t, raiz, "docs/dags/espelho.json", dagTresNos)
	gravarFixture(t, raiz, "docs/dags/historico.json", `{"id":"zzz","name":"z","nodes":[{"id":"x","type":"script"},{"id":"y","type":"script"}]}`)
	gravarFixture(t, raiz, "docs/dags/quebrado.json", `{nao e json`)
	gravarFixture(t, raiz, "docs/examples/e/"+nomeDagProcesso, dagTresNos)
	return raiz
}

func linhaPorCaminho(t *testing.T, inv Inventario, caminho string) Linha {
	t.Helper()
	for _, l := range inv.Linhas {
		if l.Caminho == caminho {
			return l
		}
	}
	t.Fatalf("linha %s ausente", caminho)
	return Linha{}
}

func TestInventarioClasses(t *testing.T) {
	inv, err := GerarInventario(raizFixtureInventario(t))
	if err != nil {
		t.Fatal(err)
	}
	esperado := map[string]string{
		"processos/a/" + nomeDagProcesso:     "C1",
		"processos/b/" + nomeDagProcesso:     "C1",
		"docs/dags/espelho.json":             "C2",
		"docs/dags/historico.json":           "C3",
		"docs/dags/quebrado.json":            "indefinido",
		"docs/examples/e/" + nomeDagProcesso: "C4",
	}
	for caminho, classe := range esperado {
		if got := linhaPorCaminho(t, inv, caminho).Classe; got != classe {
			t.Errorf("%s: classe %q, esperado %q", caminho, got, classe)
		}
	}
}

func TestInventarioNosTiposEBloqueios(t *testing.T) {
	inv, err := GerarInventario(raizFixtureInventario(t))
	if err != nil {
		t.Fatal(err)
	}
	a := linhaPorCaminho(t, inv, "processos/a/"+nomeDagProcesso)
	if a.Nos != 3 || a.Tipos["script"] != 1 || a.Tipos["skill"] != 1 || a.Tipos["stop_gate"] != 1 {
		t.Errorf("nos/tipos errados: %+v", a)
	}
	if a.IDsIncompativeis != 2 || a.SchemaVersion != 2 {
		t.Errorf("ids incompativeis %d, schema %d", a.IDsIncompativeis, a.SchemaVersion)
	}
	b := linhaPorCaminho(t, inv, "processos/b/"+nomeDagProcesso)
	if !contem(b.Bloqueios, "peca_unica") || !contem(b.Bloqueios, "subprocesso") {
		t.Errorf("bloqueios de b: %v", b.Bloqueios)
	}
	q := linhaPorCaminho(t, inv, "docs/dags/quebrado.json")
	if !contem(q.Bloqueios, "ilegivel") {
		t.Errorf("bloqueios de quebrado: %v", q.Bloqueios)
	}
}

func TestInventarioTotaisEOrdem(t *testing.T) {
	inv, err := GerarInventario(raizFixtureInventario(t))
	if err != nil {
		t.Fatal(err)
	}
	soma := 0
	for _, n := range inv.Totais.PorClasse {
		soma += n
	}
	if inv.Totais.Total != 6 || soma != 6 {
		t.Errorf("total %d, soma por classe %d", inv.Totais.Total, soma)
	}
	for i := 1; i < len(inv.Linhas); i++ {
		if inv.Linhas[i-1].Caminho >= inv.Linhas[i].Caminho {
			t.Fatalf("ordem quebrada em %d", i)
		}
	}
}

func contem(lista []string, valor string) bool {
	for _, v := range lista {
		if v == valor {
			return true
		}
	}
	return false
}
