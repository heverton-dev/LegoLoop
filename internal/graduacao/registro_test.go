package graduacao

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/processo"
)

type fsSpy struct {
	base      processo.FS
	falhaRen  error
	escritas  []string
	renomeios []string
}

func (f *fsSpy) MkdirAll(p string, perm os.FileMode) error { return f.base.MkdirAll(p, perm) }
func (f *fsSpy) RemoveAll(p string) error                  { return f.base.RemoveAll(p) }
func (f *fsSpy) Stat(n string) (os.FileInfo, error)        { return f.base.Stat(n) }
func (f *fsSpy) WriteFile(n string, d []byte, perm os.FileMode) error {
	f.escritas = append(f.escritas, n)
	return f.base.WriteFile(n, d, perm)
}
func (f *fsSpy) Rename(a, b string) error {
	f.renomeios = append(f.renomeios, b)
	if f.falhaRen != nil {
		return f.falhaRen
	}
	return f.base.Rename(a, b)
}

func TestRegistroValidate(t *testing.T) {
	valido := Registro{
		Schema:   VersaoSchema,
		Processo: "meu-processo",
		Gates: map[string]Estado{
			"sg-01": {GateID: "sg-01", Modo: ModoHumano, Consecutivas: 2, Aprovadas: 2, Execucoes: 2},
		},
		Recibos: []Recibo{
			{Seq: 1, Em: time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC), GateID: "sg-01", Evento: EventoExecucao, Origem: OrigemAutomatico, Consecutivas: 1},
		},
	}
	if err := valido.Validate(); err != nil {
		t.Fatalf("esperava registro válido, obtive %v", err)
	}
	casos := []struct {
		nome string
		mut  func(Registro) Registro
	}{
		{"schema invalido", func(r Registro) Registro { r.Schema = "outro"; return r }},
		{"processo vazio", func(r Registro) Registro { r.Processo = "  "; return r }},
		{"gate id vazio", func(r Registro) Registro { r.Gates = map[string]Estado{" ": {}}; return r }},
		{"execucoes menor que aprovadas", func(r Registro) Registro {
			r.Gates["sg-01"] = Estado{GateID: "sg-01", Aprovadas: 3, Execucoes: 2}
			return r
		}},
		{"consecutivas negativa", func(r Registro) Registro { r.Gates["sg-01"] = Estado{GateID: "sg-01", Consecutivas: -1}; return r }},
		{"recibo seq invalida", func(r Registro) Registro {
			r.Recibos = []Recibo{{Seq: 2, GateID: "sg-01", Evento: EventoExecucao}}
			return r
		}},
		{"recibo evento vazio", func(r Registro) Registro { r.Recibos = []Recibo{{Seq: 1, GateID: "sg-01", Evento: ""}}; return r }},
	}
	for _, tc := range casos {
		if err := tc.mut(valido).Validate(); !errors.Is(err, ErrGraduacaoInvalida) {
			t.Fatalf("%s: esperava ErrGraduacaoInvalida, obtive %v", tc.nome, err)
		}
	}
}

func TestCriacaoTardia_AC_E01_1(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "processos", "meu-proc")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	reg, existe, err := CarregarRegistro(processo.OSFS(), dir)
	if err != nil {
		t.Fatalf("CarregarRegistro falhou: %v", err)
	}
	if existe {
		t.Fatal("esperava existe=false antes do primeiro Stop-Gate")
	}
	if _, statErr := os.Stat(filepath.Join(dir, ArquivoGraduacao)); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("graduacao.json não deveria nascer na leitura: %v", statErr)
	}
	rec := Recibo{Em: time.Date(2026, 11, 28, 13, 0, 0, 0, time.UTC), GateID: "sg-01", Evento: EventoExecucao, Origem: OrigemAutomatico, Motivo: MotivoExecucao, Consecutivas: 1}
	est := Estado{GateID: "sg-01", Modo: ModoHumano, Consecutivas: 1, Aprovadas: 1, Execucoes: 1, ContratoHash: "h1"}
	if _, err := GravarRecibo(processo.OSFS(), dir, reg.Processo, est, rec); err != nil {
		t.Fatalf("GravarRecibo falhou: %v", err)
	}
	apos, existeApos, err := CarregarRegistro(processo.OSFS(), dir)
	if err != nil || !existeApos || len(apos.Recibos) != 1 || apos.Recibos[0].Evento != EventoExecucao || apos.Recibos[0].Seq != 1 {
		t.Fatalf("registro inesperado após gravação: existe=%v len=%d err=%v", existeApos, len(apos.Recibos), err)
	}
}

func extrairBytesRecibos(t *testing.T, caminho string) [][]byte {
	t.Helper()
	raw, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatal(err)
	}
	var env struct {
		Recibos []json.RawMessage `json:"recibos"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatal(err)
	}
	out := make([][]byte, len(env.Recibos))
	for i, m := range env.Recibos {
		out[i] = []byte(m)
	}
	return out
}

func TestSoDeAcrescimo_AC_E03_1(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "proc-a")
	base := time.Date(2026, 11, 28, 14, 0, 0, 0, time.UTC)
	for i := 1; i <= 3; i++ {
		est := Estado{GateID: "sg-01", Modo: ModoHumano, Consecutivas: i, Aprovadas: i, Execucoes: i, ContratoHash: "h1"}
		rec := Recibo{Em: base.Add(time.Duration(i) * time.Minute), GateID: "sg-01", Evento: EventoExecucao, Origem: OrigemAutomatico, Motivo: MotivoExecucao, Consecutivas: i}
		var antes [][]byte
		caminho := filepath.Join(dir, ArquivoGraduacao)
		if i > 1 {
			antes = extrairBytesRecibos(t, caminho)
		}
		reg, err := GravarRecibo(processo.OSFS(), dir, "proc-a", est, rec)
		if err != nil {
			t.Fatalf("iteração %d falhou: %v", i, err)
		}
		if len(reg.Recibos) != i || reg.Recibos[i-1].Seq != i {
			t.Fatalf("seq esperada %d, obtive len=%d seq=%d", i, len(reg.Recibos), reg.Recibos[i-1].Seq)
		}
		depois := extrairBytesRecibos(t, caminho)
		for j, b := range antes {
			if !bytes.Equal(b, depois[j]) {
				t.Fatalf("recibo %d mudou byte a byte:\nantes=%s\ndepois=%s", j+1, b, depois[j])
			}
		}
	}
}

func TestCaminhoSeguro_AC_NF_2(t *testing.T) {
	if _, err := CaminhoRegistro("", "meu-proc"); !errors.Is(err, ErrGraduacaoInvalida) {
		t.Fatalf("raiz vazia deveria falhar com ErrGraduacaoInvalida, obtive %v", err)
	}
	raiz := t.TempDir()
	hostis := []string{"", ".", "..", "../fora", "a/../b", "a/b", `a\b`, "/tmp/x", `C:\temp\x`, "proc\x00x"}
	for _, slug := range hostis {
		if _, err := CaminhoRegistro(raiz, slug); err == nil {
			t.Fatalf("slug hostil %q deveria falhar", slug)
		}
		if _, _, err := CarregarRegistro(processo.OSFS(), filepath.ToSlash(raiz)+"/processos/"+slug); err == nil && strings.Contains(slug, "..") {
			t.Fatalf("dir com .. (%q) deveria falhar", slug)
		}
	}
	entries, err := os.ReadDir(raiz)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("nenhum arquivo deveria existir na raiz, encontrei %d", len(entries))
	}
	ok, err := CaminhoRegistro(raiz, "legoloop-video-roteiro")
	if err != nil || !strings.HasSuffix(filepath.ToSlash(ok), "/processos/legoloop-video-roteiro/graduacao.json") {
		t.Fatalf("caminho válido inesperado: %q, err=%v", ok, err)
	}
}

func TestArquivoCorrompidoPreservado_AC_NF_3(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "proc-corrupto")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	caminho := filepath.Join(dir, ArquivoGraduacao)
	lixo := []byte("{json quebrado!!!")
	if err := os.WriteFile(caminho, lixo, 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, err := CarregarRegistro(processo.OSFS(), dir)
	if !errors.Is(err, ErrGraduacaoCorrompida) {
		t.Fatalf("esperava ErrGraduacaoCorrompida, obtive %v", err)
	}
	bak, errBak := os.ReadFile(caminho + SufixoBackup)
	if errBak != nil || !bytes.Equal(bak, lixo) {
		t.Fatalf("backup inválido: err=%v bak=%q", errBak, bak)
	}
	atual, _ := os.ReadFile(caminho)
	if !bytes.Equal(atual, lixo) {
		t.Fatalf("graduacao.json foi sobrescrito indevidamente: %q", atual)
	}
	est := Estado{GateID: "sg-01", Modo: ModoHumano, Consecutivas: 1, Aprovadas: 1, Execucoes: 1}
	rec := Recibo{Em: time.Now().UTC(), GateID: "sg-01", Evento: EventoExecucao, Origem: OrigemAutomatico, Consecutivas: 1}
	if _, gerr := GravarRecibo(processo.OSFS(), dir, "proc-corrupto", est, rec); !errors.Is(gerr, ErrGraduacaoCorrompida) {
		t.Fatalf("GravarRecibo deveria recusar arquivo corrompido, obtive %v", gerr)
	}
	apos, _ := os.ReadFile(caminho)
	if !bytes.Equal(apos, lixo) {
		t.Fatalf("GravarRecibo sobrescreveu arquivo corrompido: %q", apos)
	}
}

func TestGravacaoAtomicaFalhaRename(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "proc-atomico")
	spy := &fsSpy{base: processo.OSFS(), falhaRen: errors.New("disco cheio")}
	est := Estado{GateID: "sg-01", Modo: ModoHumano, Consecutivas: 1, Aprovadas: 1, Execucoes: 1}
	rec := Recibo{Em: time.Now().UTC(), GateID: "sg-01", Evento: EventoExecucao, Origem: OrigemAutomatico, Consecutivas: 1}
	if _, err := GravarRecibo(spy, dir, "proc-atomico", est, rec); err == nil {
		t.Fatal("esperava falha simulada no Rename")
	}
	if _, err := os.Stat(filepath.Join(dir, ArquivoGraduacao)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("arquivo final não deveria existir após falha no Rename: %v", err)
	}
}
