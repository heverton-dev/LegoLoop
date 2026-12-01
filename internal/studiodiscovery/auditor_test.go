package studiodiscovery

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func criarOndaValidaTeste(t *testing.T) (string, WaveManifest) {
	t.Helper()
	dir := t.TempDir()
	ranq := []CandidatoRanqueado{
		{Ordem: 1, Nome: "Studio FPA", Score: 91.5},
		{Ordem: 2, Nome: "Studio Close", Score: 88.0},
	}
	manifest, err := GerarManifestoOnda(ranq, OpcoesManifesto{
		VerticalAlvo: "Analistas Financeiros",
		AppAncora:    "Studio BI",
		Categoria:    "Financas",
		DirSaida:     dir,
	})
	if err != nil {
		t.Fatalf("GerarManifestoOnda falhou: %v", err)
	}
	for _, app := range manifest.Apps {
		conteudo := "# " + app.Nome + "\n\n```json\n" + `{
  "schema": "studio-app.v1",
  "slug": "` + app.Slug + `",
  "name": "` + app.Nome + `",
  "version": "1.0.0",
  "category": "Financas",
  "tags": ["financas"],
  "api": {"base": "/api"},
  "scopes": ["read"],
  "operations": [],
  "schemas": {},
  "mcp": {"enabled": true},
  "codemode": {"enabled": true}
}` + "\n```\n"
		if err := os.WriteFile(filepath.Join(dir, app.ArquivoSpec), []byte(conteudo), 0o644); err != nil {
			t.Fatalf("gravar spec: %v", err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, manifest.ArquivoHandoff), []byte("# Handoff\n"), 0o644); err != nil {
		t.Fatalf("gravar handoff: %v", err)
	}
	return dir, manifest
}

func TestAuditarLoteValidoGravaRecibo(t *testing.T) {
	dir, manifest := criarOndaValidaTeste(t)
	fixo := func() time.Time { return time.Date(2026, 12, 1, 16, 40, 0, 0, time.UTC) }

	recibo, err := AuditarLote(dir, manifest, nil, OpcoesAuditoria{Alvo: AlvoLocal, Agora: fixo})
	if err != nil {
		t.Fatalf("auditoria valida falhou: %v (violacoes=%v)", err, recibo.Violacoes)
	}
	if !recibo.Aprovado || recibo.CodigoSaida != 0 || recibo.Esperados != 3 || recibo.Encontrados != 3 {
		t.Fatalf("recibo inesperado: %+v", recibo)
	}
	if recibo.SchemaVersion != SchemaDiscoveryReceipt || recibo.GeradoEm != "2026-12-01T16:40:00Z" {
		t.Fatalf("metadados do recibo inesperados: %+v", recibo)
	}
	dados, err := os.ReadFile(filepath.Join(dir, NomeArquivoRecibo))
	if err != nil {
		t.Fatalf("DISCOVERY_RECEIPT.json ausente: %v", err)
	}
	var lido DiscoveryReceipt
	if err := json.Unmarshal(dados, &lido); err != nil {
		t.Fatalf("json invalido no recibo: %v", err)
	}
	if !lido.Aprovado || lido.CodigoSaida != 0 {
		t.Fatalf("recibo gravado diverge: %+v", lido)
	}
}

func TestAuditarLoteChaveProibidaManifesto(t *testing.T) {
	dir, manifest := criarOndaValidaTeste(t)
	specPath := filepath.Join(dir, manifest.Apps[0].ArquivoSpec)
	invalido := "# Spec\n```json\n{\"schema\":\"studio-app.v1\",\"slug\":\"studio-fpa\",\"description\":\"proibido\"}\n```\n"
	if err := os.WriteFile(specPath, []byte(invalido), 0o644); err != nil {
		t.Fatalf("sobrescrever spec: %v", err)
	}
	recibo, err := AuditarLote(dir, manifest, nil)
	if !errors.Is(err, ErrAuditoriaReprovada) {
		t.Fatalf("esperava ErrAuditoriaReprovada, obteve %v", err)
	}
	if recibo.Aprovado || recibo.CodigoSaida != 1 || len(recibo.Violacoes) == 0 {
		t.Fatalf("recibo deveria reprovar: %+v", recibo)
	}
	if !strings.Contains(strings.Join(recibo.Violacoes, " "), "AC-MANIFEST-001") {
		t.Fatalf("violacao deveria citar AC-MANIFEST-001: %v", recibo.Violacoes)
	}
}

func TestAuditarLoteFaltandoArquivoEColisaoPaleta(t *testing.T) {
	dir, manifest := criarOndaValidaTeste(t)
	if err := os.Remove(filepath.Join(dir, manifest.ArquivoHandoff)); err != nil {
		t.Fatalf("remover handoff: %v", err)
	}
	recibo, err := AuditarLote(dir, manifest, []string{manifest.Apps[0].CorHex})
	if !errors.Is(err, ErrAuditoriaReprovada) {
		t.Fatalf("esperava ErrAuditoriaReprovada, obteve %v", err)
	}
	if recibo.CodigoSaida != 1 || recibo.Encontrados != 2 || len(recibo.Violacoes) < 2 {
		t.Fatalf("esperava multiplas violacoes, obteve %+v", recibo)
	}
}

func TestAuditarLoteArtefatoSoltoSlugETaxonomia(t *testing.T) {
	dir, manifest := criarOndaValidaTeste(t)
	if err := os.WriteFile(filepath.Join(dir, "extra_solto.md"), []byte("# solto"), 0o644); err != nil {
		t.Fatalf("gravar solto: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, manifest.ArquivoHandoff), []byte("   "), 0o644); err != nil {
		t.Fatalf("esvaziar handoff: %v", err)
	}
	manifest.Apps[0].Slug = "studio-errado"
	recibo, err := AuditarLote(dir, manifest, nil)
	if !errors.Is(err, ErrAuditoriaReprovada) {
		t.Fatalf("esperava ErrAuditoriaReprovada, obteve %v", err)
	}
	texto := strings.Join(recibo.Violacoes, " | ")
	if !strings.Contains(texto, "artefato solto") || !strings.Contains(texto, "handoff vazio") || !strings.Contains(texto, "identidade divergente") {
		t.Fatalf("violacoes esperadas ausentes: %s", texto)
	}
	if _, err := AuditarLote(filepath.Join(dir, "nao-existe"), manifest, nil); err == nil {
		t.Fatalf("esperava erro para diretorio inexistente")
	}
}
