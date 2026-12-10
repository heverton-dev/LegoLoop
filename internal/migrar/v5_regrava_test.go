package migrar

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag/v5"
)

func raizComV5Antigo(t *testing.T) (string, string, string) {
	t.Helper()
	raiz, legado := raizComUm(t, "x-misto", "script", "skill", "stop_gate")
	dir := filepath.Join(raiz, "processos")
	pasta := filepath.Join(dir, "x-misto")
	for nome, conteudo := range map[string]string{nomeDagV5: "v5 antigo", nomeIDsV5: "ids antigo"} {
		if err := os.WriteFile(filepath.Join(pasta, nome), []byte(conteudo), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir, pasta, legado
}

func TestRegravarV5SubstituiComBackup(t *testing.T) {
	dir, pasta, legado := raizComV5Antigo(t)
	if _, err := RegravarV5(dir, "x-misto"); err != nil {
		t.Fatal(err)
	}
	if _, err := v5.Decodificar([]byte(lerArquivo(t, filepath.Join(pasta, nomeDagV5)))); err != nil {
		t.Errorf("o v5 novo não decodifica: %v", err)
	}
	if lerArquivo(t, filepath.Join(pasta, nomeDagV5+sufixoBackupV5)) != "v5 antigo" {
		t.Error("o backup do v5 não guarda o original")
	}
	if lerArquivo(t, filepath.Join(pasta, nomeIDsV5+sufixoBackupV5)) != "ids antigo" {
		t.Error("o backup de ids.v5.json não guarda o original")
	}
	if lerArquivo(t, filepath.Join(pasta, nomeDagProcesso)) != legado {
		t.Error("o DAG legado mudou")
	}
}

func TestRegravarV5Idempotente(t *testing.T) {
	dir, pasta, _ := raizComV5Antigo(t)
	for i := 0; i < 2; i++ {
		if _, err := RegravarV5(dir, "x-misto"); err != nil {
			t.Fatalf("regravação %d: %v", i+1, err)
		}
	}
	if lerArquivo(t, filepath.Join(pasta, nomeDagV5+sufixoBackupV5)) != "v5 antigo" {
		t.Error("a segunda regravação mexeu no backup")
	}
}

func TestRegravarV5SemArquivoAntigoNaoCriaBackup(t *testing.T) {
	raiz, _ := raizComUm(t, "x-misto", "script", "skill", "stop_gate")
	dir := filepath.Join(raiz, "processos")
	if _, err := RegravarV5(dir, "x-misto"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "x-misto", nomeDagV5+sufixoBackupV5)); err == nil {
		t.Error("não deveria haver backup sem arquivo antigo")
	}
}

func escreverArquivo(t *testing.T, caminho, conteudo string) {
	t.Helper()
	if err := os.WriteFile(caminho, []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestRegravarV5BackupDiferenteGuardaNumerado cobre a D3 do ciclo 4: backup existente e diferente
// nunca muda; o original atual vai para .legoloop-bak.2.
func TestRegravarV5BackupDiferenteGuardaNumerado(t *testing.T) {
	dir, pasta, _ := raizComV5Antigo(t)
	backup := filepath.Join(pasta, nomeDagV5+sufixoBackupV5)
	escreverArquivo(t, backup, "outro backup")
	if _, err := RegravarV5(dir, "x-misto"); err != nil {
		t.Fatalf("a regravação deveria passar: %v", err)
	}
	if lerArquivo(t, backup) != "outro backup" {
		t.Error("o backup existente mudou")
	}
	if lerArquivo(t, backup+".2") != "v5 antigo" {
		t.Error("o original não foi para .legoloop-bak.2")
	}
}

func TestRegravarV5BackupNumeradoSegueAteOLivre(t *testing.T) {
	dir, pasta, _ := raizComV5Antigo(t)
	backup := filepath.Join(pasta, nomeDagV5+sufixoBackupV5)
	escreverArquivo(t, backup, "a")
	escreverArquivo(t, backup+".2", "b")
	if _, err := RegravarV5(dir, "x-misto"); err != nil {
		t.Fatal(err)
	}
	if lerArquivo(t, backup) != "a" || lerArquivo(t, backup+".2") != "b" || lerArquivo(t, backup+".3") != "v5 antigo" {
		t.Error("os backups 1 e 2 devem ficar intactos e o original ir para .3")
	}
}

func TestRegravarV5ReusaBackupNumeradoIgual(t *testing.T) {
	dir, pasta, _ := raizComV5Antigo(t)
	backup := filepath.Join(pasta, nomeDagV5+sufixoBackupV5)
	escreverArquivo(t, backup, "a")
	escreverArquivo(t, backup+".2", "v5 antigo")
	if _, err := RegravarV5(dir, "x-misto"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(backup + ".3"); err == nil {
		t.Error("não deveria criar .3 quando .2 já guarda o original")
	}
}

func TestRegravarV5NaoAceitoNaoMexe(t *testing.T) {
	raiz, _ := raizComUm(t, "pequeno", "script", "skill")
	dir := filepath.Join(raiz, "processos")
	alvo := filepath.Join(dir, "pequeno", nomeDagV5)
	if err := os.WriteFile(alvo, []byte("v5 antigo"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := RegravarV5(dir, "pequeno"); !errors.Is(err, ErrNaoAceitoV5) {
		t.Fatalf("esperava ErrNaoAceitoV5, veio %v", err)
	}
	if lerArquivo(t, alvo) != "v5 antigo" {
		t.Error("o arquivo mudou")
	}
}
