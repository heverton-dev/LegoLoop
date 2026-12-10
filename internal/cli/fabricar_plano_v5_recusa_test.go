package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/processo"
)

// exigirRecusaV5 roda o comando e confere o código de saída e o trecho da mensagem.
func exigirRecusaV5(t *testing.T, args []string, codigo int, trecho string) {
	t.Helper()
	code, saida := rodarFabricar(args...)
	if code != codigo || !strings.Contains(saida, trecho) {
		t.Fatalf("esperava código %d com %q, obteve %d: %s", codigo, trecho, code, saida)
	}
}

func gravarProcessoV5(t *testing.T, arq string, p processo.Processo) {
	t.Helper()
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(arq, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

func exigirSemArtefatosV5(t *testing.T, raiz string) {
	t.Helper()
	verificarArtefatosInexistentes(t, raiz)
	dags := filepath.Join(raiz, "docs", "dags", "2026-11-21_DAG_TESTE.v5.json")
	if _, err := os.Stat(dags); !os.IsNotExist(err) {
		t.Fatalf("o DAG v5 não deveria existir após a recusa: %s", dags)
	}
}

func TestFabricarPlanoV5Recusa(t *testing.T) {
	t.Run("v5 sem --processo", func(t *testing.T) {
		raiz, spec, _, _ := ambienteFabricarPlanoV5(t, processoDoPlanoV5(3))
		exigirRecusaV5(t, []string{"plano", "--dialeto", "v5", "--raiz", raiz, "--spec", spec}, 2, "--processo")
		exigirSemArtefatosV5(t, raiz)
	})
	t.Run("v5 com --tickets", func(t *testing.T) {
		raiz, spec, arq, _ := ambienteFabricarPlanoV5(t, processoDoPlanoV5(3))
		exigirRecusaV5(t, argsPlanoV5(raiz, spec, arq, "--tickets", "t.json"), 2, "--tickets")
		exigirSemArtefatosV5(t, raiz)
	})
	t.Run("dialeto desconhecido", func(t *testing.T) {
		raiz, spec, arq, _ := ambienteFabricarPlanoV5(t, processoDoPlanoV5(3))
		exigirRecusaV5(t, []string{"plano", "--dialeto", "v9", "--raiz", raiz, "--spec", spec, "--processo", arq}, 2, "desconhecido")
	})
	t.Run("legado com --processo", func(t *testing.T) {
		raiz, spec, ticketsArq := prepararAmbienteFabricarPlano(t, ticketsDoFabricarPlano)
		args := []string{"plano", "--raiz", raiz, "--spec", spec, "--tickets", ticketsArq, "--processo", "x.processo.json"}
		exigirRecusaV5(t, args, 2, "--dialeto v5")
	})
}

func TestFabricarPlanoV5RecusaDados(t *testing.T) {
	t.Run("processo com 2 etapas", func(t *testing.T) {
		p := processoDoPlanoV5(3)
		raiz, spec, arq, _ := ambienteFabricarPlanoV5(t, p)
		p.Etapas = p.Etapas[:2]
		gravarProcessoV5(t, arq, p)
		exigirRecusaV5(t, argsPlanoV5(raiz, spec, arq), 1, "3 etapas")
		exigirSemArtefatosV5(t, raiz)
	})
	t.Run("processo inexistente", func(t *testing.T) {
		raiz, spec, arq, _ := ambienteFabricarPlanoV5(t, processoDoPlanoV5(3))
		if err := os.Remove(arq); err != nil {
			t.Fatal(err)
		}
		exigirRecusaV5(t, argsPlanoV5(raiz, spec, arq), 1, "erro")
		exigirSemArtefatosV5(t, raiz)
	})
	t.Run("INTENT não aprovada", func(t *testing.T) {
		raiz, spec, arq, _ := ambienteFabricarPlanoV5(t, processoDoPlanoV5(3))
		intencao := filepath.Join(raiz, "docs", "intents", "2026-11-21_INTENT_TESTE.md")
		if err := os.WriteFile(intencao, []byte("---\nid: INTENT-TESTE\nstatus: UNDER_REVIEW\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		exigirRecusaV5(t, argsPlanoV5(raiz, spec, arq), 2, "legoloop-concepcao")
		exigirSemArtefatosV5(t, raiz)
	})
	t.Run("falha ao gravar o DAG v5 limpa tudo", func(t *testing.T) {
		raiz, spec, arq, _ := ambienteFabricarPlanoV5(t, processoDoPlanoV5(3))
		bloqueio := filepath.Join(raiz, "docs", "dags", "2026-11-21_DAG_TESTE.v5.json")
		if err := os.MkdirAll(filepath.Join(bloqueio, "trava"), 0o755); err != nil {
			t.Fatal(err)
		}
		if code, saida := rodarFabricar(argsPlanoV5(raiz, spec, arq)...); code != 1 {
			t.Fatalf("esperava código 1, obteve %d: %s", code, saida)
		}
		verificarArtefatosInexistentes(t, raiz)
	})
}
