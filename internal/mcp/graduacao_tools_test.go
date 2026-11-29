package mcp

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/caminhos"
	"github.com/heverton-dev/LegoLoop/internal/graduacao"
)

func TestGraduacaoToolViaGateway_AC_E02_1_E02_4(t *testing.T) {
	r := gatewayRouter(t)
	raiz := t.TempDir()
	txt, erro := textoDe(t, gwServe(t, r, chamadaTool(1, "legoloop", "graduacao", map[string]any{
		"acao": "graduar", "slug": "proc-mcp", "gate": "sg-01", "raiz": raiz,
	}))[0])
	if erro {
		t.Fatalf("graduar via MCP falhou: %s", txt)
	}
	var est graduacao.Estado
	if err := json.Unmarshal([]byte(txt), &est); err != nil || est.Modo != graduacao.ModoMecanico {
		t.Fatalf("esperava modo mecânico, obtive %s (%v)", txt, err)
	}
	reg, _, err := graduacao.CarregarRegistro(nil, filepath.Join(raiz, caminhos.DirProcessos, "proc-mcp"))
	if err != nil || reg.Recibos[0].Origem != graduacao.OrigemAgente {
		t.Fatalf("esperava origem agente, obtive reg=%+v err=%v", reg, err)
	}
	txtRev, erroRev := textoDe(t, gwServe(t, r, chamadaTool(2, "legoloop", "graduacao", map[string]any{
		"acao": "reverter", "slug": "proc-mcp", "gate": "sg-01", "raiz": raiz,
	}))[0])
	if erroRev || !strings.Contains(txtRev, graduacao.ModoHumano) {
		t.Fatalf("reverter via MCP inesperado: err=%v txt=%s", erroRev, txtRev)
	}
}

func TestGraduacaoToolAvaliarEImune_AC_NF_1(t *testing.T) {
	r := gatewayRouter(t)
	raiz := t.TempDir()
	txtAv, erroAv := textoDe(t, gwServe(t, r, chamadaTool(1, "legoloop", "graduacao", map[string]any{
		"acao": "avaliar", "slug": "proc-mcp", "gate_id": "sg-01", "aprovado_humano": true, "sombra_concorda": true, "raiz": raiz,
	}))[0])
	if erroAv || !strings.Contains(txtAv, `"consecutivas": 1`) {
		t.Fatalf("avaliar via MCP inesperado: err=%v txt=%s", erroAv, txtAv)
	}
	txtImune, erroImune := textoDe(t, gwServe(t, r, chamadaTool(2, "legoloop", "graduacao", map[string]any{
		"acao": "graduar", "slug": "proc-mcp", "gate": "sg-pub", "categoria": graduacao.CategoriaPublica, "raiz": raiz,
	}))[0])
	if !erroImune || !strings.Contains(txtImune, "nunca gradua") {
		t.Fatalf("esperava erro de gate imune via MCP, obtive err=%v txt=%s", erroImune, txtImune)
	}
}

func TestGraduacaoToolStatusESlugHostil(t *testing.T) {
	r := gatewayRouter(t)
	raiz := t.TempDir()
	txt, erro := textoDe(t, gwServe(t, r, chamadaTool(1, "legoloop", "graduacao", map[string]any{
		"acao": "status", "slug": "proc-limpo", "raiz": raiz,
	}))[0])
	if erro || !strings.Contains(txt, `"existe": false`) {
		t.Fatalf("status via MCP inesperado: err=%v txt=%s", erro, txt)
	}
	_, erroHostil := textoDe(t, gwServe(t, r, chamadaTool(2, "legoloop", "graduacao", map[string]any{
		"acao": "graduar", "slug": "../fora", "gate": "sg-01", "raiz": raiz,
	}))[0])
	if !erroHostil {
		t.Fatal("esperava erro em slug hostil via MCP")
	}
}
