package progresso

import (
	"os"
	"path/filepath"
	"testing"
)

// Ferramentas do Windows gravam JSON com BOM UTF-8; o leitor precisa aceitar esse arquivo.
func TestCarregarAceitaBOMDoWindows(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "progresso.json")
	p := NovoDeTickets("I04", "PLAN.md", []EntradaTicket{
		{ID: "TICK-01.1", EpicID: "E01", Title: "Um", ValidationCmd: "go test ./..."},
	}, "2026-11-22T11:00:00Z")
	if err := Salvar(arq, "", p); err != nil {
		t.Fatalf("Salvar falhou: %v", err)
	}
	raw, err := os.ReadFile(arq)
	if err != nil {
		t.Fatal(err)
	}
	comBOM := append([]byte("\xef\xbb\xbf"), raw...)
	if err := os.WriteFile(arq, comBOM, 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Carregar(arq)
	if err != nil {
		t.Fatalf("Carregar recusou o arquivo com BOM: %v", err)
	}
	if len(got.Tickets) != 1 || got.Tickets[0].ID != "TICK-01.1" {
		t.Errorf("conteúdo perdido: %+v", got.Tickets)
	}
}
