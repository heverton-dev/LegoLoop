package studioarchitect

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func agoraFixa() time.Time { return time.Date(2026, 12, 2, 22, 0, 0, 0, time.UTC) }

func TestGravarAprovacaoGravaOAprovoDoOperador(t *testing.T) {
	dest := t.TempDir()
	if err := GravarAprovacao(dest, "operador", agoraFixa); err != nil {
		t.Fatal(err)
	}
	if err := VerificarAprovacao(dest); err != nil {
		t.Fatalf("o aprovo gravado deve passar na verificação: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dest, "especificacao.json"))
	if err != nil || !strings.Contains(string(raw), `"aprovado_por": "operador"`) || !strings.Contains(string(raw), "2026-12-02T22:00:00Z") {
		t.Fatalf("conteúdo: %v %s", err, raw)
	}
}

func TestGravarAprovacaoSobrescreveAprovoFalsificadoPeloModelo(t *testing.T) {
	dest := gravarAprovo(t, `{"aprovado": true, "data": "2026-01-01T00:00:00Z", "aprovado_por": "modelo"}`)
	if err := GravarAprovacao(dest, "operador", agoraFixa); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(dest, "especificacao.json"))
	if strings.Contains(string(raw), "modelo") {
		t.Fatalf("o aprovo do operador substitui o que o modelo escreveu: %s", raw)
	}
}

func TestGravarAprovacaoSemOperadorNaoAprova(t *testing.T) {
	dest := gravarAprovo(t, `{"aprovado": true, "data": "2026-12-02T10:00:00Z"}`)
	err := GravarAprovacao(dest, "  ", agoraFixa)
	if err == nil || !strings.Contains(err.Error(), "operador") {
		t.Fatalf("sem operador deve recusar: %v", err)
	}
	raw, _ := os.ReadFile(filepath.Join(dest, "especificacao.json"))
	if !strings.Contains(string(raw), "2026-12-02T10:00:00Z") {
		t.Fatalf("a recusa não pode tocar no arquivo: %s", raw)
	}
}

func TestGravarAprovacaoRecusaPastaForaDaJaula(t *testing.T) {
	if err := GravarAprovacao(filepath.Join(t.TempDir(), "nao-existe"), "operador", agoraFixa); err == nil {
		t.Fatal("pasta inexistente deve falhar")
	}
}
