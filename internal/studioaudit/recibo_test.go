package studioaudit

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var agoraTeste = time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)

const shaA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
const shaB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"

func checksAprovados() []Check {
	return []Check{{ID: "a", Status: StatusAprovado}, {ID: "b", Status: StatusDispensado, Detalhe: "motivo declarado"}}
}

func gravarTres(t *testing.T, dir, slug, sha string) {
	t.Helper()
	for _, tp := range Tipos() {
		r, err := NovoRecibo(tp, slug, sha, checksAprovados(), agoraTeste)
		if err != nil {
			t.Fatal(err)
		}
		if err := GravarRecibo(dir, r); err != nil {
			t.Fatal(err)
		}
	}
}

func TestNovoReciboCalculaOStatusPelosChecks(t *testing.T) {
	r, err := NovoRecibo(TipoUIUX, "agenda", shaA, checksAprovados(), agoraTeste)
	if err != nil || r.Status != StatusAprovado || r.SchemaVersion != SchemaRecibo || r.CriadoEm != "2026-12-02T10:00:00Z" || r.SHA256Pacote != shaA {
		t.Fatalf("aprovado: %+v %v", r, err)
	}
	checks := append(checksAprovados(), Check{ID: "c", Status: StatusReprovado, Detalhe: "x"})
	if r, err := NovoRecibo(TipoCiber, "agenda", shaA, checks, agoraTeste); err != nil || r.Status != StatusReprovado {
		t.Fatalf("um check reprovado reprova o recibo: %+v %v", r, err)
	}
}

func TestNovoReciboRecusaEntradaInvalida(t *testing.T) {
	casos := map[string]func() error{
		"tipo":       func() error { _, e := NovoRecibo("outro", "agenda", shaA, checksAprovados(), agoraTeste); return e },
		"slug":       func() error { _, e := NovoRecibo(TipoUIUX, "Agenda", shaA, checksAprovados(), agoraTeste); return e },
		"sha curto":  func() error { _, e := NovoRecibo(TipoUIUX, "agenda", "abc", checksAprovados(), agoraTeste); return e },
		"sem checks": func() error { _, e := NovoRecibo(TipoUIUX, "agenda", shaA, nil, agoraTeste); return e },
		"check sem id": func() error {
			_, e := NovoRecibo(TipoUIUX, "agenda", shaA, []Check{{Status: StatusAprovado}}, agoraTeste)
			return e
		},
		"status desconhecido": func() error {
			_, e := NovoRecibo(TipoUIUX, "agenda", shaA, []Check{{ID: "a", Status: "talvez"}}, agoraTeste)
			return e
		},
		"dispensa sem motivo": func() error {
			_, e := NovoRecibo(TipoUIUX, "agenda", shaA, []Check{{ID: "a", Status: StatusDispensado}}, agoraTeste)
			return e
		},
	}
	for nome, f := range casos {
		if err := f(); !errors.Is(err, ErrReciboInvalido) {
			t.Fatalf("%s: esperava ErrReciboInvalido, obteve %v", nome, err)
		}
	}
}

func TestGravarELerReciboSaoAtomicosEEstritos(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "auditoria")
	r, _ := NovoRecibo(TipoEstresse, "agenda", shaA, checksAprovados(), agoraTeste)
	r.Parecer = "parecer.md"
	if err := GravarRecibo(dir, r); err != nil {
		t.Fatal(err)
	}
	got, err := LerRecibo(dir, TipoEstresse)
	if err != nil || got.Parecer != "parecer.md" || got.Slug != "agenda" || len(got.Checks) != 2 {
		t.Fatalf("releitura: %+v %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "AUDITORIA_ESTRESSE.json")); err != nil {
		t.Fatalf("nome do arquivo: %v", err)
	}
	entradas, _ := os.ReadDir(dir)
	if len(entradas) != 1 {
		t.Fatalf("não pode sobrar temporário: %v", entradas)
	}
	if err := os.WriteFile(filepath.Join(dir, "AUDITORIA_ESTRESSE.json"), []byte(`{"schema_version":"studio_auditoria.v1","extra":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LerRecibo(dir, TipoEstresse); !errors.Is(err, ErrReciboInvalido) {
		t.Fatalf("campo desconhecido: %v", err)
	}
	if _, err := LerRecibo(dir, "outro"); !errors.Is(err, ErrReciboInvalido) {
		t.Fatalf("tipo desconhecido: %v", err)
	}
}

func TestGravarReciboRecusaReciboInvalidoEPastaInacessivel(t *testing.T) {
	if err := GravarRecibo(t.TempDir(), Recibo{}); !errors.Is(err, ErrReciboInvalido) {
		t.Fatalf("recibo vazio: %v", err)
	}
	arq := filepath.Join(t.TempDir(), "arquivo")
	_ = os.WriteFile(arq, []byte("x"), 0o600)
	r, _ := NovoRecibo(TipoUIUX, "agenda", shaA, checksAprovados(), agoraTeste)
	if err := GravarRecibo(filepath.Join(arq, "sub"), r); err == nil {
		t.Fatal("gravar sob um arquivo deve falhar")
	}
}

// AC-E06.8: com os 3 aprovados e o mesmo sha256 do zip, o deploy segue.
func TestExigirRecibosAprovaOsTresComOMesmoSHA(t *testing.T) {
	dir := t.TempDir()
	gravarTres(t, dir, "agenda", shaA)
	if err := ExigirRecibos(dir, "agenda", shaA); err != nil {
		t.Fatal(err)
	}
}

// Recibo ausente ou reprovado: ErrAuditoriaAusente.
func TestExigirRecibosRecusaAusenteEReprovado(t *testing.T) {
	for _, tp := range Tipos() {
		dir := t.TempDir()
		gravarTres(t, dir, "agenda", shaA)
		if err := os.Remove(filepath.Join(dir, NomeArquivo(tp))); err != nil {
			t.Fatal(err)
		}
		err := ExigirRecibos(dir, "agenda", shaA)
		if !errors.Is(err, ErrAuditoriaAusente) || !strings.Contains(err.Error(), string(tp)) {
			t.Fatalf("%s ausente: %v", tp, err)
		}
	}
	dir := t.TempDir()
	gravarTres(t, dir, "agenda", shaA)
	r, _ := NovoRecibo(TipoCiber, "agenda", shaA, []Check{{ID: "govulncheck", Status: StatusReprovado, Detalhe: "GO-2026-1"}}, agoraTeste)
	if err := GravarRecibo(dir, r); err != nil {
		t.Fatal(err)
	}
	if err := ExigirRecibos(dir, "agenda", shaA); !errors.Is(err, ErrAuditoriaAusente) || !strings.Contains(err.Error(), "ciber") {
		t.Fatalf("reprovado: %v", err)
	}
}

func TestExigirRecibosRecusaReciboAdulteradoOuDeOutroApp(t *testing.T) {
	dir := t.TempDir()
	gravarTres(t, dir, "agenda", shaA)
	cam := filepath.Join(dir, NomeArquivo(TipoUIUX))
	raw, _ := os.ReadFile(cam)
	adulterado := strings.Replace(string(raw), `"status": "aprovado"`, `"status": "reprovado"`, 1)
	_ = os.WriteFile(cam, []byte(adulterado), 0o600)
	if err := ExigirRecibos(dir, "agenda", shaA); !errors.Is(err, ErrAuditoriaAusente) {
		t.Fatalf("status reprovado no arquivo: %v", err)
	}
	gravarTres(t, dir, "agenda", shaA)
	raw, _ = os.ReadFile(cam)
	mentira := strings.Replace(string(raw), `"id": "b",
      "status": "dispensado"`, `"id": "b",
      "status": "reprovado"`, 1)
	_ = os.WriteFile(cam, []byte(mentira), 0o600)
	if err := ExigirRecibos(dir, "agenda", shaA); !errors.Is(err, ErrAuditoriaAusente) {
		t.Fatalf("status aprovado com check reprovado: %v", err)
	}
	gravarTres(t, dir, "outro", shaA)
	if err := ExigirRecibos(dir, "agenda", shaA); !errors.Is(err, ErrAuditoriaAusente) || !strings.Contains(err.Error(), "slug") {
		t.Fatalf("recibo de outro app: %v", err)
	}
	_ = os.WriteFile(cam, []byte("{nao json"), 0o600)
	if err := ExigirRecibos(dir, "agenda", shaA); !errors.Is(err, ErrAuditoriaAusente) {
		t.Fatalf("json inválido: %v", err)
	}
}

// sha256_pacote diferente do zip atual: ErrAuditoriaDesatualizada.
func TestExigirRecibosPedeNovaAuditoriaQuandoOZipMudou(t *testing.T) {
	dir := t.TempDir()
	gravarTres(t, dir, "agenda", shaA)
	if err := ExigirRecibos(dir, "agenda", shaB); !errors.Is(err, ErrAuditoriaDesatualizada) {
		t.Fatalf("zip novo: %v", err)
	}
	r, _ := NovoRecibo(TipoEstresse, "agenda", shaB, checksAprovados(), agoraTeste)
	_ = GravarRecibo(dir, r)
	if err := ExigirRecibos(dir, "agenda", shaA); !errors.Is(err, ErrAuditoriaDesatualizada) {
		t.Fatalf("um recibo com hash diferente: %v", err)
	}
	if err := ExigirRecibos(dir, "agenda", "curto"); !errors.Is(err, ErrReciboInvalido) {
		t.Fatalf("sha do zip inválido: %v", err)
	}
}

func TestAusenteTemPrioridadeSobreDesatualizado(t *testing.T) {
	dir := t.TempDir()
	gravarTres(t, dir, "agenda", shaA)
	_ = os.Remove(filepath.Join(dir, NomeArquivo(TipoCiber)))
	if err := ExigirRecibos(dir, "agenda", shaB); !errors.Is(err, ErrAuditoriaAusente) {
		t.Fatalf("ausente primeiro: %v", err)
	}
}

func TestSHA256ArquivoEOrdemDosTipos(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "app.zip")
	_ = os.WriteFile(arq, []byte("abc"), 0o600)
	soma, err := SHA256Arquivo(arq)
	if err != nil || soma != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Fatalf("sha256 de abc: %s %v", soma, err)
	}
	if _, err := SHA256Arquivo(filepath.Join(t.TempDir(), "nao-existe")); err == nil {
		t.Fatal("arquivo ausente deve falhar")
	}
	if got := Tipos(); len(got) != 3 || got[0] != TipoUIUX || got[1] != TipoCiber || got[2] != TipoEstresse {
		t.Fatalf("tipos: %v", got)
	}
}

func TestGravarReciboFalhaNoRenameELimpaOTemporario(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, NomeArquivo(TipoUIUX), "filho"), 0o755); err != nil {
		t.Fatal(err)
	}
	r, _ := NovoRecibo(TipoUIUX, "agenda", shaA, checksAprovados(), agoraTeste)
	if err := GravarRecibo(dir, r); err == nil {
		t.Fatal("rename sobre pasta cheia deve falhar")
	}
	entradas, _ := os.ReadDir(dir)
	for _, e := range entradas {
		if strings.Contains(e.Name(), ".tmp") {
			t.Fatalf("temporário não removido: %s", e.Name())
		}
	}
}

func TestLerReciboRecusaTipoTrocadoENomeSemArquivo(t *testing.T) {
	dir := t.TempDir()
	r, _ := NovoRecibo(TipoCiber, "agenda", shaA, checksAprovados(), agoraTeste)
	if err := GravarRecibo(dir, r); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(dir, NomeArquivo(TipoCiber)), filepath.Join(dir, NomeArquivo(TipoUIUX))); err != nil {
		t.Fatal(err)
	}
	if _, err := LerRecibo(dir, TipoUIUX); !errors.Is(err, ErrReciboInvalido) || !strings.Contains(err.Error(), "ciber") {
		t.Fatalf("tipo trocado: %v", err)
	}
	if _, err := SHA256Arquivo(dir); err == nil {
		t.Fatal("pasta no lugar do arquivo deve falhar")
	}
}

func TestReciboComStatusDesconhecidoOuSchemaErradoNoArquivoEInvalido(t *testing.T) {
	r, _ := NovoRecibo(TipoUIUX, "agenda", shaA, checksAprovados(), agoraTeste)
	r.Status = "talvez"
	if err := GravarRecibo(t.TempDir(), r); !errors.Is(err, ErrReciboInvalido) {
		t.Fatalf("status desconhecido: %v", err)
	}
	dir := t.TempDir()
	ruim := `{"schema_version":"v0","tipo":"uiux","slug":"agenda","sha256_pacote":"` + shaA + `","checks":[],"status":"aprovado","criado_em":"x"}`
	if err := os.WriteFile(filepath.Join(dir, NomeArquivo(TipoUIUX)), []byte(ruim), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LerRecibo(dir, TipoUIUX); !errors.Is(err, ErrReciboInvalido) {
		t.Fatalf("arquivo com schema errado: %v", err)
	}
}
