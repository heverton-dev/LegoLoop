package studioarchitect

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const (
	dirReferenciasApps = "docs/references/ref-legoloop-studio-apps"
	arquivoSpecV8      = "spec_suite_studio_apps_v8.md"
	arquivoSpecAntiga  = "spec_suite_studio_apps.md"
)

type refEntrada struct {
	ID           string `json:"id"`
	Arquivo      string `json:"arquivo"`
	Origem       string `json:"origem,omitempty"`
	OrigemSHA256 string `json:"origem_sha256,omitempty"`
	SHA256       string `json:"sha256"`
	Data         string `json:"data"`
}

type refArquivo struct {
	SchemaVersion string       `json:"schema_version"`
	Entradas      []refEntrada `json:"entradas"`
}

func caminhoReferencia(nome string) string {
	return filepath.Join("..", "..", filepath.FromSlash(dirReferenciasApps), nome)
}

func hashArquivo(t *testing.T, caminho string) string {
	t.Helper()
	dados, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatalf("ler %s: %v", caminho, err)
	}
	soma := sha256.Sum256(dados)
	return hex.EncodeToString(soma[:])
}

func carregarReferencias(t *testing.T) map[string]refEntrada {
	t.Helper()
	dados, err := os.ReadFile(caminhoReferencia("REFERENCIAS.json"))
	if err != nil {
		t.Fatalf("ler REFERENCIAS.json: %v", err)
	}
	dec := json.NewDecoder(bytes.NewReader(dados))
	dec.DisallowUnknownFields()
	var arq refArquivo
	if err := dec.Decode(&arq); err != nil {
		t.Fatalf("decodificar REFERENCIAS.json: %v", err)
	}
	if arq.SchemaVersion != "referencias.v1" {
		t.Fatalf("schema_version = %q, quer referencias.v1", arq.SchemaVersion)
	}
	mapa := make(map[string]refEntrada, len(arq.Entradas))
	for _, e := range arq.Entradas {
		mapa[e.ID] = e
	}
	return mapa
}

func textoSpecV8(t *testing.T) string {
	t.Helper()
	dados, err := os.ReadFile(caminhoReferencia(arquivoSpecV8))
	if err != nil {
		t.Fatalf("ler spec v8: %v", err)
	}
	return string(dados)
}

// trechoSecao devolve o texto entre o título e o próximo título de nível 2 ou 3.
func trechoSecao(t *testing.T, texto, titulo string) string {
	t.Helper()
	ini := strings.Index(texto, titulo)
	if ini < 0 {
		t.Fatalf("título %q ausente", titulo)
	}
	resto := texto[ini+len(titulo):]
	fim := regexp.MustCompile(`(?m)^#{2,3} `).FindStringIndex(resto)
	if fim == nil {
		return resto
	}
	return resto[:fim[0]]
}

// AC-E01.1: a spec v8 entra como cópia nova, com origem e SHA-256 registrados.
func TestReferenciasRegistramSpecV8(t *testing.T) {
	mapa := carregarReferencias(t)
	e, ok := mapa["spec_suite_studio_apps_v8"]
	if !ok {
		t.Fatal("entrada spec_suite_studio_apps_v8 ausente em REFERENCIAS.json")
	}
	if e.Arquivo != arquivoSpecV8 || e.Origem == "" || (e.Data != "2026-12-02" && e.Data != "2026-12-03") {
		t.Fatalf("entrada incompleta: %+v", e)
	}
	if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(e.OrigemSHA256) {
		t.Fatalf("origem_sha256 inválido: %q", e.OrigemSHA256)
	}
	if got := hashArquivo(t, caminhoReferencia(arquivoSpecV8)); got != e.SHA256 {
		t.Fatalf("sha256 do arquivo = %s, registrado = %s", got, e.SHA256)
	}
}

// AC-E01.1 (revisado em 2026-12-09): a spec antiga fica byte a byte como está registrada. Ela virou um
// ponteiro de 3 linhas no commit 2baa9e52, e o hash registrado é o do ponteiro. O original de 889 linhas
// fica só no histórico do git (commit 1a468ed7), por decisão do usuário.
func TestSpecAntigaIntacta(t *testing.T) {
	mapa := carregarReferencias(t)
	e, ok := mapa["spec_suite_studio_apps"]
	if !ok {
		t.Fatal("entrada spec_suite_studio_apps ausente em REFERENCIAS.json")
	}
	if got := hashArquivo(t, caminhoReferencia(arquivoSpecAntiga)); got != e.SHA256 {
		t.Fatalf("spec antiga mudou: sha256 = %s, registrado = %s", got, e.SHA256)
	}
}

// AC-E01.2: as Leis 10 a 14 e os IDs de design entram na spec v8.
func TestSpecV8LeisDeDesign(t *testing.T) {
	texto := textoSpecV8(t)
	for _, id := range []string{"AC-HEADER-001", "AC-FOOTER-001", "AC-BOTNAV-001", "AC-SCROLL-001", "AC-PDF-001"} {
		if !strings.Contains(texto, id) {
			t.Errorf("ID %s ausente na spec v8", id)
		}
	}
	for _, lei := range []string{"**Lei 10**", "**Lei 11**", "**Lei 12**", "**Lei 13**", "**Lei 14**"} {
		if !strings.Contains(texto, "| "+lei+" |") {
			t.Errorf("linha da %s ausente na tabela de leis", lei)
		}
	}
	if !strings.Contains(texto, "As 14 Leis Invioláveis") {
		t.Error("título deve citar as 14 Leis")
	}
}

// AC-E01.2: o rodapé de créditos tem a licença à esquerda e o desenvolvedor à direita.
func TestSpecV8RodapeDeCreditos(t *testing.T) {
	sec := trechoSecao(t, textoSpecV8(t), "### 2.3 Licença e Rodapé")
	lic, dev := strings.Index(sec, "Licença MIT"), strings.Index(sec, "Desenvolvido por Heverton Eduardo Peres")
	if lic < 0 || dev < 0 || lic > dev {
		t.Fatalf("rodapé deve citar Licença MIT antes do desenvolvedor: lic=%d dev=%d", lic, dev)
	}
	if strings.Contains(sec, "• Licença MIT") {
		t.Error("rodapé em uma linha só não vale mais")
	}
	if !strings.Contains(sec, "AC-FOOTER-001") {
		t.Error("seção 2.3 deve citar AC-FOOTER-001")
	}
}

// AC-E01.2: cabeçalho sem badge e botão de ação por tamanho de tela.
func TestSpecV8Cabecalho(t *testing.T) {
	sec := trechoSecao(t, textoSpecV8(t), "### 7.3 Contrato de Cabeçalho, Rodapé, Navegação Inferior, Scrollbar e PDF")
	for _, quer := range []string{"badge", "ícone e rótulo", "só ícone", "Tema", "Roteador", "Menu", "480", "1024"} {
		if !strings.Contains(sec, quer) {
			t.Errorf("seção 7.3 sem %q", quer)
		}
	}
}

// AC-E01.2: scrollbar invisível no mobile e discreta fora dele.
func TestSpecV8Scrollbar(t *testing.T) {
	texto := textoSpecV8(t)
	if strings.Contains(texto, "scrollbar `<= 3px`") {
		t.Error("Lei 8 ainda traz a regra antiga de scrollbar")
	}
	for _, quer := range []string{"--kf-scroll-thumb:", "opacidade de 30%", "invisível"} {
		if !strings.Contains(texto, quer) {
			t.Errorf("spec v8 sem %q", quer)
		}
	}
}

// AC-E01.2: todo PDF sai em preto e branco ou em escala de cinza.
func TestSpecV8PDF(t *testing.T) {
	sec := trechoSecao(t, textoSpecV8(t), "### 7.3 Contrato de Cabeçalho, Rodapé, Navegação Inferior, Scrollbar e PDF")
	for _, quer := range []string{"preto e branco", "escala de cinza", "logo"} {
		if !strings.Contains(sec, quer) {
			t.Errorf("regra de PDF sem %q", quer)
		}
	}
}
