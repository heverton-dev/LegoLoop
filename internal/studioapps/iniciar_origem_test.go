package studioapps

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/a2ui"
	"github.com/heverton-dev/LegoLoop/internal/caminhos"
	"github.com/heverton-dev/LegoLoop/internal/dag"
)

func montarProjetoComProcesso(t *testing.T) (raiz, specPath, dagPath string) {
	t.Helper()
	raiz = t.TempDir()
	dirProc := filepath.Join(raiz, "processos", "legoloop-fiscal")
	dirSpecs := filepath.Join(raiz, "docs", "specs")
	if err := os.MkdirAll(dirProc, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dirSpecs, 0o755); err != nil {
		t.Fatal(err)
	}
	specPath = filepath.Join(dirSpecs, "2026-12-07_SPEC_FISCAL.md")
	dagPath = filepath.Join(dirProc, caminhos.ArquivoDAG)
	if err := os.WriteFile(specPath, []byte(specProcessoExemplo), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dagPath, []byte(dagProcessoExemplo), 0o600); err != nil {
		t.Fatal(err)
	}
	// Processo incompleto (sem SPEC) deve ser ignorado pela listagem.
	dirSemSpec := filepath.Join(raiz, "processos", "legoloop-incompleto")
	if err := os.MkdirAll(dirSemSpec, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dirSemSpec, caminhos.ArquivoDAG), []byte(dagProcessoExemplo), 0o600); err != nil {
		t.Fatal(err)
	}
	return raiz, specPath, dagPath
}

func TestListarProcessosCanonicosFiltraApenasValidos(t *testing.T) {
	raiz, specPath, dagPath := montarProjetoComProcesso(t)
	lista, err := ListarProcessosCanonicos(raiz, "")
	if err != nil {
		t.Fatalf("ListarProcessosCanonicos falhou: %v", err)
	}
	if len(lista) != 1 || lista[0].Slug != "legoloop-fiscal" {
		t.Fatalf("esperava apenas legoloop-fiscal, obtido: %+v", lista)
	}
	if lista[0].Spec != specPath || lista[0].DAG != dagPath {
		t.Fatalf("caminhos inesperados: %+v", lista[0])
	}
}

func TestIniciarPerguntaOrigemEProcessoEValidaHashes(t *testing.T) {
	raiz, specPath, _ := montarProjetoComProcesso(t)
	mestre, _ := mestreDeTeste(t)
	dest := t.TempDir()

	// Via agente: primeira pergunta é "origem".
	depsAgente := depsDeTeste(t, PerguntadorPendente{})
	depsAgente.Processos = func() ([]ProcessoCanonico, error) { return ListarProcessosCanonicos(raiz, "") }
	resPendente, err := Iniciar(context.Background(), Config{Via: ViaAgente, Dest: dest, Mestre: mestre}, depsAgente)
	if err != nil || resPendente.Pendente == nil || resPendente.Pendente.ID != "origem" {
		t.Fatalf("primeira pergunta deve ser origem: res=%+v err=%v", resPendente, err)
	}

	// Via roteiro: escolhe processo -> legoloop-fiscal -> harness.
	rot := &roteiro{respostas: []string{"processo", "legoloop-fiscal", "harness"}}
	deps := depsDeTeste(t, rot)
	deps.Processos = func() ([]ProcessoCanonico, error) { return ListarProcessosCanonicos(raiz, "") }
	res, err := Iniciar(context.Background(), Config{Via: ViaCLI, Dest: dest, Mestre: mestre}, deps)
	if err != nil || res.Escolha == nil {
		t.Fatalf("Iniciar processo falhou: res=%+v err=%v", res, err)
	}
	if res.Escolha.Origem != OrigemProcesso || res.Escolha.Processo != "legoloop-fiscal" {
		t.Fatalf("escolha inesperada: %+v", res.Escolha)
	}
	if res.Escolha.SpecOrigem == nil || res.Escolha.DAGOrigem == nil || res.Escolha.SpecOrigem.SHA256 == "" || res.Escolha.DAGOrigem.SHA256 == "" {
		t.Fatalf("hashes ausentes em MODO.json: %+v", res.Escolha)
	}

	// ConfirmarModo aprova com arquivos intactos.
	if _, err := ConfirmarModo(dest, ModoHarness, ""); err != nil {
		t.Fatalf("ConfirmarModo reprovou arquivos íntegros: %v", err)
	}

	// Alterar SPEC de origem deve reprovar ConfirmarModo.
	if err := os.WriteFile(specPath, []byte(specProcessoExemplo+"\n# alterado\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ConfirmarModo(dest, ModoHarness, ""); !errors.Is(err, ErrModoAusente) {
		t.Fatalf("esperava ErrModoAusente após alteração da SPEC, obtido: %v", err)
	}
}

func TestIniciarViaA2UIRespondeOrigemProcessoEModo(t *testing.T) {
	raiz, _, _ := montarProjetoComProcesso(t)
	mestre, _ := mestreDeTeste(t)
	dest := t.TempDir()
	hub := a2ui.NewHub(a2ui.DefaultCatalog())

	go func() {
		respostas := []struct{ id, val string }{
			{"origem", "processo"},
			{"processo", "legoloop-fiscal"},
			{"modo", "harness"},
		}
		for _, r := range respostas {
			aguardarSuperficie(t, hub, "sess-origem", r.id)
			enviarAcao(t, hub, "sess-origem", r.id, "escolher", map[string]any{"valor": r.val})
		}
	}()

	deps := depsDeTeste(t, PerguntadorA2UI{Hub: hub, SessaoID: "sess-origem"})
	deps.Processos = func() ([]ProcessoCanonico, error) { return ListarProcessosCanonicos(raiz, "") }
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	res, err := Iniciar(ctx, Config{Via: ViaStudio, Dest: dest, Mestre: mestre}, deps)
	if err != nil || res.Escolha == nil || res.Escolha.Origem != OrigemProcesso || res.Escolha.Processo != "legoloop-fiscal" {
		t.Fatalf("Iniciar A2UI falhou: res=%+v err=%v", res, err)
	}
}

func TestPrepararOndaDespachaProcessoEBloqueiaCorCatalogo(t *testing.T) {
	raiz, _, _ := montarProjetoComProcesso(t)
	mestre, _ := mestreDeTeste(t)
	dirOnda := t.TempDir()
	dirModo := filepath.Join(dirOnda, "n00_confirmar_modo")
	dirN01 := filepath.Join(dirOnda, "n01_studio_discovery")

	deps := depsDeTeste(t, PerguntadorPendente{})
	deps.Processos = func() ([]ProcessoCanonico, error) { return ListarProcessosCanonicos(raiz, "") }
	if _, err := Iniciar(context.Background(), Config{
		Origem: "processo", Processo: "legoloop-fiscal", Modo: "harness", Via: ViaCLI, Dest: dirModo, Mestre: mestre,
	}, deps); err != nil {
		t.Fatalf("Iniciar falhou: %v", err)
	}

	// EstadoDaOnda deve expor origem=processo e apontar preparar-onda.
	est, err := EstadoDaOnda(dirOnda, "onda-fiscal")
	if err != nil {
		t.Fatalf("EstadoDaOnda falhou: %v", err)
	}
	if est.Origem != "processo" || est.Processo != "legoloop-fiscal" {
		t.Fatalf("EstadoDaOnda sem origem/processo: %+v", est)
	}
	if !strings.Contains(est.Proximo, "preparar-onda") {
		t.Fatalf("Proximo esperado preparar-onda, obtido: %s", est.Proximo)
	}

	// Catálogo existente bloqueando a primeira cor padrão (#38BDF8).
	catPath := filepath.Join(raiz, "CATALOGO_SUITE.json")
	catJSON, err := json.Marshal(map[string]any{"apps": []map[string]string{{"slug": "studio-outro", "cor": "#38BDF8"}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(catPath, catJSON, 0o600); err != nil {
		t.Fatal(err)
	}

	res, err := PrepararOnda(ConfigPrepararOnda{
		DirModo: dirModo, DirSaida: dirN01, Categoria: "Financas", CatalogoSuite: catPath,
	})
	if err != nil {
		t.Fatalf("PrepararOnda falhou: %v", err)
	}
	if res.UsarDiscovery || res.Adaptacao == nil || !res.Adaptacao.Recibo.Aprovado {
		t.Fatalf("esperava adaptação aprovada: %+v", res)
	}
	if res.Adaptacao.App.CorHex == "#38BDF8" {
		t.Fatalf("cor não respeitou bloqueio do catálogo: %s", res.Adaptacao.App.CorHex)
	}
	if res.Adaptacao.Porte != "medio" || res.Adaptacao.Tier != 2 {
		t.Fatalf("porte inferido inesperado: %s tier %d", res.Adaptacao.Porte, res.Adaptacao.Tier)
	}
}

func TestInferirPorte(t *testing.T) {
	micro := &dag.DAG{Nodes: []dag.Node{{ID: "e01", Type: dag.TypeScript}}}
	if p, tier := InferirPorte(micro); p != "micro" || tier != 1 {
		t.Fatalf("micro: obteve %s %d", p, tier)
	}
	medio := &dag.DAG{Nodes: []dag.Node{{ID: "e01", Type: dag.TypeScript}, {ID: "e02", Type: dag.TypeScript}}}
	if p, tier := InferirPorte(medio); p != "medio" || tier != 2 {
		t.Fatalf("medio: obteve %s %d", p, tier)
	}
	complexo := &dag.DAG{Nodes: []dag.Node{{ID: "e01", Type: dag.TypeSubprocesso}}}
	if p, tier := InferirPorte(complexo); p != "complexo" || tier != 3 {
		t.Fatalf("complexo: obteve %s %d", p, tier)
	}
}
