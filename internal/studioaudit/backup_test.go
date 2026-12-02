package studioaudit

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func rodarBackup(t *testing.T, tier int, dados string, d DepsEstresse, semSQLite string) Check {
	t.Helper()
	cfg := ConfigEstresse{Slug: "agenda", SemSQLite: semSQLite}
	return checarBackup(context.Background(), cfg, d, dados, tier, nil)
}

// AC-E06.7: Tier 1 grava <slug>_data.vN.bak.json e restaura com os mesmos dados.
func TestBackupTier1GravaOBakEDevolveOsMesmosDados(t *testing.T) {
	dados := t.TempDir()
	escreverDest(t, dados, "agenda_data.json", `{"schemaVersion": 3, "itens": [{"id": "1"}]}`)
	ch := rodarBackup(t, 1, dados, DepsEstresse{}, "")
	if ch.ID != "backup-restauracao" || ch.Status != StatusAprovado || !strings.Contains(ch.Detalhe, "agenda_data.v3.bak.json") {
		t.Fatalf("tier 1: %+v", ch)
	}
	if _, err := os.Stat(filepath.Join(dados, "agenda_data.v3.bak.json")); err != nil {
		t.Fatalf("o bak vN: %v", err)
	}
	sem := t.TempDir()
	escreverDest(t, sem, "agenda_data.json", `{"itens": []}`)
	if ch := rodarBackup(t, 1, sem, DepsEstresse{}, ""); ch.Status != StatusAprovado || !strings.Contains(ch.Detalhe, ".v1.bak.json") {
		t.Fatalf("sem schemaVersion vale v1: %+v", ch)
	}
}

func TestBackupTier1ReprovaDadosAusentesOuCorrompidos(t *testing.T) {
	if ch := rodarBackup(t, 1, t.TempDir(), DepsEstresse{}, ""); ch.Status != StatusReprovado {
		t.Fatalf("sem dados: %+v", ch)
	}
	ruim := t.TempDir()
	escreverDest(t, ruim, "agenda_data.json", "{nao json")
	if ch := rodarBackup(t, 1, ruim, DepsEstresse{}, ""); ch.Status != StatusReprovado || !strings.Contains(ch.Detalhe, "corrompido") {
		t.Fatalf("corrompido: %+v", ch)
	}
	arq := filepath.Join(t.TempDir(), "arquivo")
	_ = os.WriteFile(arq, []byte("x"), 0o600)
	sob := filepath.Join(arq, "dados")
	if ch := rodarBackup(t, 1, sob, DepsEstresse{}, ""); ch.Status != StatusReprovado {
		t.Fatalf("pasta inacessível: %+v", ch)
	}
}

func TestBackupTier2IgualaAContagemDeLinhasPorTabela(t *testing.T) {
	dados := t.TempDir()
	escreverDest(t, dados, "agenda.db", "itens\nitens\nusuarios\n")
	ch := rodarBackup(t, 2, dados, DepsEstresse{SQLite: sqliteFalso{}}, "")
	if ch.Status != StatusAprovado || !strings.Contains(ch.Detalhe, "2 tabelas") {
		t.Fatalf("tier 2: %+v", ch)
	}
	if _, err := os.Stat(filepath.Join(dados, "restaurado", "agenda.db")); err != nil {
		t.Fatalf("restaurado em pasta nova: %v", err)
	}
}

func TestBackupTier2Falhas(t *testing.T) {
	if ch := rodarBackup(t, 2, t.TempDir(), DepsEstresse{SQLite: sqliteFalso{}}, ""); ch.Status != StatusReprovado || !strings.Contains(ch.Detalhe, "não criou o banco") {
		t.Fatalf("sem banco: %+v", ch)
	}
	dados := t.TempDir()
	escreverDest(t, dados, "agenda.sqlite", "t\n")
	if ch := rodarBackup(t, 2, dados, DepsEstresse{SQLite: sqliteFalso{errSnap: errors.New("disk full")}}, ""); ch.Status != StatusReprovado || !strings.Contains(ch.Detalhe, "disk full") {
		t.Fatalf("snapshot falho: %+v", ch)
	}
	diverge := divergente{sqliteFalso{}}
	if ch := rodarBackup(t, 2, dados, DepsEstresse{SQLite: diverge}, ""); ch.Status != StatusReprovado || !strings.Contains(ch.Detalhe, "diverge") {
		t.Fatalf("contagem diferente: %+v", ch)
	}
}

// divergente devolve uma contagem a mais no banco restaurado.
type divergente struct{ sqliteFalso }

func (d divergente) Contagens(ctx context.Context, db string) (map[string]int64, error) {
	m, err := d.sqliteFalso.Contagens(ctx, db)
	if strings.Contains(db, "restaurado") {
		m["t"]++
	}
	return m, err
}

func TestBackupTier2SemSQLite3DispensaSoComMotivo(t *testing.T) {
	t.Setenv("PATH", t.TempDir()) // nenhum sqlite3 à vista
	dados := t.TempDir()
	escreverDest(t, dados, "agenda.db", "conteudo")
	if ch := rodarBackup(t, 2, dados, DepsEstresse{}, ""); ch.Status != StatusReprovado || !strings.Contains(ch.Detalhe, "sqlite3 ausente") {
		t.Fatalf("sem motivo reprova: %+v", ch)
	}
	if ch := rodarBackup(t, 2, dados, DepsEstresse{}, "CI sem sqlite3"); ch.Status != StatusDispensado || !strings.Contains(ch.Detalhe, "CI sem sqlite3") {
		t.Fatalf("com motivo dispensa: %+v", ch)
	}
}

func TestBackupTier3DispensaComMotivoERoteiaTierInvalido(t *testing.T) {
	if ch := rodarBackup(t, 3, t.TempDir(), DepsEstresse{}, ""); ch.Status != StatusDispensado || !strings.Contains(ch.Detalhe, "Tier 3 sem DSN de teste") {
		t.Fatalf("tier 3: %+v", ch)
	}
	cfg := ConfigEstresse{Slug: "agenda"}
	if ch := checarBackup(context.Background(), cfg, DepsEstresse{}, t.TempDir(), 0, errors.New("tier desconhecido")); ch.Status != StatusReprovado {
		t.Fatalf("tier inválido: %+v", ch)
	}
}

func TestLerTierDoPorte(t *testing.T) {
	dest := t.TempDir()
	if _, err := lerTierDoPorte(dest); err == nil {
		t.Fatal("sem porte.json deve falhar")
	}
	for conteudo, quer := range map[string]int{`{"tier": 2}`: 2, `{"tier": 3}`: 3} {
		escreverDest(t, dest, "porte.json", conteudo)
		if got, err := lerTierDoPorte(dest); err != nil || got != quer {
			t.Fatalf("%s: %d %v", conteudo, got, err)
		}
	}
	escreverDest(t, dest, "porte.json", `{"tier": 9}`)
	if _, err := lerTierDoPorte(dest); err == nil {
		t.Fatal("tier 9 é inválido")
	}
}

func TestSQLiteCLIRealQuandoOBinarioExiste(t *testing.T) {
	if _, err := exec.LookPath("sqlite3"); err != nil {
		t.Skip("sqlite3 ausente neste ambiente")
	}
	dir := t.TempDir()
	db := filepath.Join(dir, "a.db")
	s := SQLiteCLI{}
	if _, err := s.rodar(context.Background(), db, "CREATE TABLE itens(id INTEGER); INSERT INTO itens VALUES (1),(2);"); err != nil {
		t.Fatal(err)
	}
	snap := filepath.Join(dir, "snap.db")
	if err := s.Snapshot(context.Background(), db, snap); err != nil {
		t.Fatal(err)
	}
	c, err := s.Contagens(context.Background(), snap)
	if err != nil || c["itens"] != 2 {
		t.Fatalf("contagens do snapshot: %v %v", c, err)
	}
	if _, err := s.rodar(context.Background(), db, "SELECT * FROM nao_existe;"); err == nil || errors.Is(err, ErrSQLiteAusente) {
		t.Fatalf("consulta inválida: %v", err)
	}
}

func TestSQLiteCLISemBinarioDevolveErroConhecido(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	s := SQLiteCLI{}
	if err := s.Snapshot(context.Background(), "x.db", "y.db"); !errors.Is(err, ErrSQLiteAusente) {
		t.Fatalf("snapshot: %v", err)
	}
	if _, err := s.Contagens(context.Background(), "x.db"); !errors.Is(err, ErrSQLiteAusente) {
		t.Fatalf("contagens: %v", err)
	}
}

func TestSQLiteCLIContagensComExecutorFalso(t *testing.T) {
	ctx := context.Background()
	falso := func(_ context.Context, _, consulta string) (string, error) {
		switch {
		case strings.Contains(consulta, "sqlite_master"):
			return "itens\nusuarios\n", nil
		case strings.Contains(consulta, `"itens"`):
			return "3\n", nil
		}
		return "0\n", nil
	}
	c, err := SQLiteCLI{Executor: falso}.Contagens(ctx, "x.db")
	if err != nil || c["itens"] != 3 || c["usuarios"] != 0 {
		t.Fatalf("contagens: %v %v", c, err)
	}
	errFixo := errors.New("falhou")
	if _, err := (SQLiteCLI{Executor: func(context.Context, string, string) (string, error) { return "", errFixo }}).Contagens(ctx, "x.db"); !errors.Is(err, errFixo) {
		t.Fatalf("erro da lista: %v", err)
	}
	segunda := func(_ context.Context, _, consulta string) (string, error) {
		if strings.Contains(consulta, "sqlite_master") {
			return "itens", nil
		}
		return "", errFixo
	}
	if _, err := (SQLiteCLI{Executor: segunda}).Contagens(ctx, "x.db"); !errors.Is(err, errFixo) {
		t.Fatalf("erro da contagem: %v", err)
	}
	lixo := func(_ context.Context, _, consulta string) (string, error) {
		if strings.Contains(consulta, "sqlite_master") {
			return "itens", nil
		}
		return "abc", nil
	}
	if _, err := (SQLiteCLI{Executor: lixo}).Contagens(ctx, "x.db"); err == nil {
		t.Fatal("contagem não numérica deve falhar")
	}
}
